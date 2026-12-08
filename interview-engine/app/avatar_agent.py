import os
import sys
import asyncio
from datetime import datetime, timezone
import logging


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

server = AgentServer(
    num_idle_processes=0,
)


@server.rtc_session(
    agent_name="ai-classroom-interviewer"
)
async def interview_session(ctx: agents.JobContext):

    logger.info("Initializing AI Classroom avatar session")
    # App sessions are authenticated and claimed exactly once. Console tests keep
    # the existing voice-based role selection.
    app_session = None
    try:
        app_session = BackendSession.from_job(ctx.job.metadata, ctx.job.room.name)
        if app_session is not None:
            await app_session.claim()
    except Exception as exc:
        logger.warning("Rejected avatar dispatch: %s", type(exc).__name__)
        ctx.shutdown(reason="invalid or inactive avatar session")
        return

    watchdog_task = None
    if app_session is not None:
        async def cleanup(reason=None):
            if watchdog_task is not None:
                watchdog_task.cancel()
            try:
                await app_session.end()
            except Exception as exc:
                logger.warning("Could not mark avatar session ended: %s", type(exc).__name__)
        ctx.add_shutdown_callback(cleanup)
        try:
            await asyncio.wait_for(ctx.connect(), timeout=15)
            await asyncio.wait_for(ctx.wait_for_participant(identity=app_session.identity), timeout=12)
        except Exception:
            ctx.shutdown(reason="student did not connect")
            return

    # Initialize the voice AI pipeline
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
                        "gemini-3.6-flash"
                    )
                ),
                groq.LLM(
                    model=os.getenv(
                        "INTERVIEW_FALLBACK_MODEL",
                        "openai/gpt-oss-20b"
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

    logger.info("Voice AI pipeline initialized")

    # Create an avatar only after the authorized student has connected.
    try:
        startup_timeout = 30
        if app_session is not None:
            remaining = (app_session.expires_at - datetime.now(timezone.utc)).total_seconds()
            if remaining <= 0 or await app_session.status() != "active" or app_session.identity not in ctx.room.remote_participants:
                raise RuntimeError("Student left or avatar session expired before startup")
            startup_timeout = min(startup_timeout, remaining)
        avatar = bey.AvatarSession(avatar_id=os.environ["BEY_AVATAR_ID"])
        await asyncio.wait_for(avatar.start(session, room=ctx.room), timeout=startup_timeout)
        if app_session is None:
            await session.start(room=ctx.room, agent=StructuredInterviewer())
        else:
            if app_session.mode == "tutor":
                agent = VideoTutor(app_session)
            else:
                agent = StructuredInterviewer(config=app_session.interview_config(), report_callback=app_session.save_report)
            await session.start(
                room=ctx.room,
                agent=agent,
                room_options=room_io.RoomOptions(
                    participant_identity=app_session.identity,
                    text_input=(app_session.mode == "tutor"),
                    close_on_disconnect=True,
                    delete_room_on_close=True,
                ),
                record=False,
            )
            # Extra cleanup guard for network loss, user End, and session expiry.
            async def watchdog():
                failures = 0
                missing_student = 0
                while True:
                    if datetime.now(timezone.utc) >= app_session.expires_at:
                        session.shutdown(drain=False)
                        return
                    try:
                        if await app_session.status() != "active":
                            session.shutdown(drain=False)
                            return
                        failures = 0
                    except Exception:
                        failures += 1
                        if failures >= 2:
                            session.shutdown(drain=False)
                            return
                    if app_session.identity not in ctx.room.remote_participants:
                        missing_student += 1
                        if missing_student >= 2:
                            session.shutdown(drain=False)
                            return
                    else:
                        missing_student = 0
                    await asyncio.sleep(4)
            watchdog_task = asyncio.create_task(watchdog())
        logger.info("Avatar session started")
    except Exception:
        logger.exception("Avatar startup failed")
        if app_session is not None:
            try:
                await ctx.delete_room()
            except Exception:
                logger.warning("Could not delete failed avatar room")
        ctx.shutdown(reason="avatar startup failed")


if __name__ == "__main__":

    logging.basicConfig(
        level=logging.INFO
    )

    if "download-files" not in sys.argv[1:]:
        validate_config()

    agents.cli.run_app(server)