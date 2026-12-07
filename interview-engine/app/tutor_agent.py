import asyncio
import logging
import textwrap

from livekit.agents import Agent
from livekit.agents.llm import StopResponse
from app.tutor_client import TutorClient

logger = logging.getLogger(__name__)


class VideoTutor(Agent):
    def __init__(self, backend_session):
        super().__init__(instructions="You are the AI Classroom video tutor. Answer questions from the lesson through the tutor service.")
        self.client = TutorClient(backend_session)
        self.lock = asyncio.Lock()
        self.completed = False

    def speak(self, message: str):
        for chunk in textwrap.wrap(message, width=180, break_long_words=True, break_on_hyphens=False):
            self.session.say(chunk, allow_interruptions=False)

    async def on_enter(self):
        self.speak("Welcome! I am your AI video tutor. Ask me a question about this lesson, and I will explain it in simple words.")

    async def on_user_turn_completed(self, turn_ctx, new_message):
        question = (new_message.text_content or "").strip()
        if not question:
            raise StopResponse()
        async with self.lock:
            if self.completed:
                raise StopResponse()
            if question.lower().rstrip(".!?") in ("end session", "end the session", "stop tutoring", "finish tutoring"):
                self.completed = True
                self.speak("Thanks for learning with AI Classroom. Goodbye!")
                self.session.shutdown(drain=True)
                raise StopResponse()
            try:
                answer = await self.client.answer(question)
                # Prevent a misbehaving model from reading pages of text aloud.
                if len(answer) > 1400:
                    answer = answer[:1400].rsplit(" ", 1)[0] + ". Please use Text Tutor for more details."
                self.speak(answer)
            except Exception as exc:
                logger.warning("Video tutor request failed: %s", type(exc).__name__)
                self.speak("I could not get an answer right now. Please try asking again, or use the text tutor.")
        raise StopResponse()
