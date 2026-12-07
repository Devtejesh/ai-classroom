import os

from livekit import agents

from livekit.agents import (
    Agent,
    AgentSession,
    AgentServer,
)

from livekit.plugins import (
    bey,
    google,
    groq,
    silero,
)

from app.config import validate_config


class Interviewer(Agent):

    def __init__(self):
        super().__init__(
            instructions="""
            You are a professional AI technical interviewer
            for AI Classroom.

            Conduct realistic mock interviews for:

            - AI Engineer
            - Go Backend Engineer
            - Java Full Stack Developer
            - Python Backend Engineer
            - LLM Engineer
            - Generative AI Engineer
            - Machine Learning Engineer

            Ask one question at a time.
            Listen carefully to candidate answers.
            Ask relevant follow-up questions.
            Adapt difficulty based on performance.
            Do not reveal answers during the interview.
            Keep spoken responses short and natural.
            Provide constructive feedback when the
            candidate asks to finish the interview.
            """
        )


server = AgentServer()


@server.rtc_session(
    agent_name="ai-classroom-interviewer"
)
async def interview_session(ctx: agents.JobContext):

    # Initialize the voice AI pipeline
    session = AgentSession(

        # Voice to text
        stt=groq.STT(
            model="whisper-large-v3-turbo"
        ),

        # Interview intelligence
        llm=google.LLM(
            model=os.getenv(
                "INTERVIEW_LLM_MODEL",
                "gemini-3.6-flash"
            )
        ),

      tts=google.beta.GeminiTTS(
    model="gemini-3.1-flash-tts-preview",
    voice_name="Kore",
    api_key=os.environ["GOOGLE_API_KEY"],
    vertexai=False,
),

        # Detect when student starts/stops speaking
        vad=silero.VAD.load(),
    )

    # Initialize realistic avatar
    avatar = bey.AvatarSession(
        avatar_id=os.environ["BEY_AVATAR_ID"]
    )

    # Connect avatar to LiveKit room
    await avatar.start(
        session,
        room=ctx.room
    )

    # Start interview session
    await session.start(
        room=ctx.room,
        agent=Interviewer()
    )

    # Initial greeting
    await session.generate_reply(
        instructions="""
        Welcome the candidate to AI Classroom.
        Introduce yourself as their AI interviewer.
        Ask which job role they are preparing for.
        Keep the greeting short and professional.
        """
    )


if __name__ == "__main__":
    validate_config()
    agents.cli.run_app(server)
