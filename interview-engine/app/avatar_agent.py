
import os
import sys
import asyncio
import logging

from datetime import datetime, timezone

from livekit import agents

from livekit.agents import (
    AgentSession,
    AgentServer,
    llm,
    room_io,
)

from livekit.plugins import (
    bey,
    google,
    groq,
    silero,
)

from app.config import validate_config
from app.structured_agent import StructuredInterviewer
from app.session_config import BackendSession
from app.tutor_agent import VideoTutor


logger = logging.getLogger(__name__)


# LiveKit worker configuration
server = AgentServer(
    num_idle_processes=0,
)


# Convert LiveKit URL into WebSocket format
def get_livekit_websocket_url():

    url = os.environ["LIVEKIT_URL"].strip().rstrip("/")

    if url.startswith("https://"):
        url = "wss://" + url[len("https://"):]

    elif url.startswith("http://"):
        url = "ws://" + url[len("http://"):]

    if not url.startswith(("wss://", "ws://")):
        raise ValueError(
            "Invalid LiveKit WebSocket URL"
        )

    return url


@server.rtc_session(
    agent_name="ai-classroom-interviewer"
)
async def interview_session(ctx: agents.JobContext):

    logger.info(
        "Initializing AI Classroom avatar session"
    )

    # Authenticate and claim application session
    app_session = None

    try:

        app_session = BackendSession.from_job(
            ctx.job.metadata,
            ctx.job.room.name,
        )

        if app_session is not None:
            await app_session.claim()

    except Exception as exc:

        logger.warning(
            "Rejected avatar dispatch: %s",
            type(exc).__name__,
        )

        ctx.shutdown(
            reason="invalid or inactive avatar session"
        )

        return

    watchdog_task = None

    if app_session is not None:

        async def cleanup(reason=None):

            if watchdog_task is not None:
                watchdog_task.cancel()

            try:
                await app_session.end()

            except Exception as exc:

                logger.warning(
                    "Could not mark avatar session ended: %s",
                    type(exc).__name__,
                )

        ctx.add_shutdown_callback(cleanup)

        try:

            await asyncio.wait_for(
                ctx.connect(),
                timeout=15,
            )

            await asyncio.wait_for(
                ctx.wait_for_participant(
                    identity=app_session.identity
                ),
                timeout=12,
            )

        except Exception:

            ctx.shutdown(
                reason="student did not connect"
            )

            return

    # Initialize voice AI pipeline
    session = AgentSession(

        # Speech-to-Text
        stt=groq.STT(
            model="whisper-large-v3-turbo"
        ),

        # Gemini primary + Groq fallback
        llm=llm.FallbackAdapter(

            llm=[

                google.LLM(
                    model=os.getenv(
                        "INTERVIEW_LLM_MODEL",
                        "gemini-3.6-flash",
                    )
                ),

                groq.LLM(
                    model=os.getenv(
                        "INTERVIEW_FALLBACK_MODEL",
                        "openai/gpt-oss-20b",
                    )
                ),

            ],

            attempt_timeout=10.0,
            max_retry_per_llm=0,

        ),

        # Text-to-Speech
        tts=groq.TTS(
            model="canopylabs/orpheus-v1-english",
            voice="hannah",
        ),

        # Voice Activity Detection
        vad=silero.VAD.load(),

    )

    logger.info(
        "Voice AI pipeline initialized"
    )

    # Initialize Beyond Presence Avatar
    try:

        startup_timeout = 30

        if app_session is not None:

            remaining = (
                app_session.expires_at
                - datetime.now(timezone.utc)
            ).total_seconds()

            if (
                remaining <= 0
                or await app_session.status() != "active"
                or app_session.identity
                not in ctx.room.remote_participants
            ):

                raise RuntimeError(
                    "Student left or avatar session "
                    "expired before startup"
                )

            startup_timeout = min(
                startup_timeout,
                remaining,
            )

        # Create Beyond Presence avatar
        avatar = bey.AvatarSession(
            avatar_id=os.environ["BEY_AVATAR_ID"]
        )

        # FIX: LiveKit Cloud may provide an HTTPS URL.
        # Beyond Presence requires a WebSocket URL.
        livekit_url = get_livekit_websocket_url()

        logger.info(
            "Starting Beyond Presence avatar with URL: %s",
            livekit_url,
        )

        await asyncio.wait_for(

            avatar.start(
                session,
                room=ctx.room,
                livekit_url=livekit_url,
            ),

            timeout=startup_timeout,

        )

        # Console-based interview testing
        if app_session is None:

            await session.start(
                room=ctx.room,
                agent=StructuredInterviewer(),
            )

        else:

            # Select AI Tutor or Mock Interview
            if app_session.mode == "tutor":

                agent = VideoTutor(
                    app_session
                )

            else:

                agent = StructuredInterviewer(

                    config=app_session.interview_config(),

                    report_callback=app_session.save_report,

                )

            # Start the selected agent
            await session.start(

                room=ctx.room,

                agent=agent,

                room_options=room_io.RoomOptions(

                    participant_identity=app_session.identity,

                    text_input=(
                        app_session.mode == "tutor"
                    ),

                    close_on_disconnect=True,

                    delete_room_on_close=True,

                ),

                record=False,

            )

            # Session lifecycle monitoring
            async def watchdog():

                failures = 0
                missing_student = 0

                while True:

                    # Session expiration check
                    if (
                        datetime.now(timezone.utc)
                        >= app_session.expires_at
                    ):

                        session.shutdown(drain=False)
                        return

                    if app_session.mode == "interview" and 0 < (app_session.expires_at - datetime.now(timezone.utc)).total_seconds() <= 20:
                        try:
                            remaining = (app_session.expires_at - datetime.now(timezone.utc)).total_seconds()
                            await asyncio.wait_for(agent.finish_for_deadline(), timeout=max(0.1, min(8, remaining - 2)))
                        except Exception:
                            logger.warning("Partial interview report unavailable at deadline")
                        session.shutdown(drain=False)
                        return

                    # Backend session status check
                    try:

                        if (
                            await app_session.status()
                            != "active"
                        ):

                            session.shutdown(drain=False)
                            return

                        failures = 0

                    except Exception:

                        failures += 1

                        if failures >= 2:

                            session.shutdown(drain=False)
                            return

                    # Student connection check
                    if (
                        app_session.identity
                        not in ctx.room.remote_participants
                    ):

                        missing_student += 1

                        if missing_student >= 2:

                            session.shutdown(drain=False)
                            return

                    else:

                        missing_student = 0

                    await asyncio.sleep(4)

            watchdog_task = asyncio.create_task(
                watchdog()
            )

        logger.info(
            "Avatar session started"
        )

    except Exception:

        logger.exception(
            "Avatar startup failed"
        )

        if app_session is not None:

            try:
                await ctx.delete_room()

            except Exception:

                logger.warning(
                    "Could not delete failed avatar room"
                )

        ctx.shutdown(
            reason="avatar startup failed"
        )


# Application entry point
if __name__ == "__main__":

    logging.basicConfig(
        level=logging.INFO
    )

    # Model downloads do not require API credentials.
    if "download-files" not in sys.argv[1:]:

        validate_config()

    agents.cli.run_app(server)
