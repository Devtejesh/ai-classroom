import os
import logging

from livekit import agents

from livekit.agents import (
    AgentSession,
    AgentServer,
    llm,
)

from livekit.plugins import (
    bey,
    google,
    groq,
    silero,
)

from app.config import validate_config
from app.structured_agent import StructuredInterviewer


logger = logging.getLogger(__name__)

server = AgentServer()


@server.rtc_session(
    agent_name="ai-classroom-interviewer"
)
async def interview_session(ctx: agents.JobContext):

    logger.info("Initializing AI Classroom interview")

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

    # Initialize Beyond Presence avatar
    avatar = bey.AvatarSession(
        avatar_id=os.environ["BEY_AVATAR_ID"]
    )

    # Connect avatar to LiveKit room
    await avatar.start(
        session,
        room=ctx.room,
    )

    logger.info("Beyond Presence avatar connected")

    # Start structured interview
    await session.start(
        room=ctx.room,
        agent=StructuredInterviewer(),
    )

    logger.info("Structured interview session started")

    # Greeting and first question are handled
    # automatically by StructuredInterviewer.on_enter().
    #
    # Do not call session.generate_reply() here.
    # It would trigger an unnecessary LLM request.


if __name__ == "__main__":

    logging.basicConfig(
        level=logging.INFO
    )

    validate_config()

    agents.cli.run_app(server)