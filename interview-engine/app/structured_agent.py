import asyncio
import logging
import re
import textwrap

from livekit.agents import Agent
from livekit.agents.llm import StopResponse

from app.interview_engine import InterviewEngine

from app.models import (
    InterviewConfig,
    JobRole,
    ExperienceLevel,
    Difficulty,
)


logger = logging.getLogger(__name__)


ROLE_ALIASES = {
    JobRole.GO_BACKEND: [
        "go", "golang", "go backend"
    ],
    JobRole.PYTHON_BACKEND: [
        "python", "python backend", "django", "fastapi"
    ],
    JobRole.JAVA_FULLSTACK: [
        "java", "java full stack", "spring boot"
    ],
    JobRole.AI_ENGINEER: [
        "ai engineer", "artificial intelligence"
    ],
    JobRole.LLM_ENGINEER: [
        "llm", "llm engineer", "large language model"
    ],
    JobRole.GENERATIVE_AI: [
        "generative ai", "gen ai", "genai"
    ],
    JobRole.ML_ENGINEER: [
        "ml engineer", "machine learning"
    ],
}


NUMBER_WORDS = {
    "one": 1,
    "two": 2,
    "three": 3,
    "four": 4,
    "five": 5,
    "six": 6,
    "seven": 7,
    "eight": 8,
    "nine": 9,
    "ten": 10,
    "eleven": 11,
    "twelve": 12,
    "thirteen": 13,
    "fourteen": 14,
    "fifteen": 15,
    "sixteen": 16,
    "seventeen": 17,
    "eighteen": 18,
    "nineteen": 19,
    "twenty": 20,
    "thirty": 30,
}


class StructuredInterviewer(Agent):

    def __init__(self, config: InterviewConfig | None = None, report_callback=None):

        super().__init__(
            instructions=(
                "You are a professional AI Classroom "
                "technical interviewer."
            )
        )

        self.engine = InterviewEngine()

        self.interview_id = None
        self.completed = False

        self.stage = "role"

        self.role = None
        self.experience = None
        self.difficulty = None
        self.max_questions = None

        self.lock = asyncio.Lock()
        self.initial_config = config
        self.report_callback = report_callback

    # Speak without sending oversized TTS requests
    def speak(self, message):

        for chunk in textwrap.wrap(
            message,
            width=180,
            break_long_words=True,
            break_on_hyphens=False,
        ):

            self.session.say(
                chunk,
                allow_interruptions=False,
            )

    # Automatically called when session starts
    async def on_enter(self):

        if self.initial_config is not None:
            self.role = self.initial_config.role
            self.experience = self.initial_config.experience
            self.difficulty = self.initial_config.difficulty
            self.max_questions = self.initial_config.max_questions
            try:
                await self.start_dynamic_interview()
            except Exception:
                logger.exception("Could not start application interview")
                self.completed = True
                self.stage = "failed"
                self.speak("The interview could not start. Please try again later.")
                self.session.shutdown(drain=True)
            return

        self.speak(
            "Welcome to AI Classroom! "
            "I am your AI interviewer. "
            "Which job role are you preparing for?"
        )

        logger.info("Waiting for candidate role selection")

    @staticmethod
    def parse_role(answer):

        normalized = re.sub(
            r"[^a-z0-9\s]",
            " ",
            answer.lower()
        )

        matches = []

        for role, aliases in ROLE_ALIASES.items():

            for alias in aliases:

                if re.search(
                    r"\b" + re.escape(alias) + r"\b",
                    normalized
                ):

                    matches.append(
                        (len(alias), role)
                    )

        if not matches:
            return None

        matches.sort(
            key=lambda item: item[0],
            reverse=True
        )

        return matches[0][1]

    @staticmethod
    def parse_experience(answer):

        answer = answer.lower()

        if any(
            word in answer
            for word in [
                "fresher",
                "beginner",
                "entry level",
                "no experience"
            ]
        ):
            return ExperienceLevel.FRESHER

        if any(
            word in answer
            for word in [
                "intermediate",
                "mid level"
            ]
        ):
            return ExperienceLevel.INTERMEDIATE

        if any(
            word in answer
            for word in [
                "experienced",
                "senior",
                "professional"
            ]
        ):
            return ExperienceLevel.EXPERIENCED

        return None

    @staticmethod
    def parse_difficulty(answer):

        answer = answer.lower()

        if "easy" in answer:
            return Difficulty.EASY

        if "medium" in answer:
            return Difficulty.MEDIUM

        if "hard" in answer:
            return Difficulty.HARD

        return None

    @staticmethod
    def parse_question_count(answer):

        numbers = re.findall(r"\b\d+\b", answer)

        if numbers:

            count = int(numbers[0])

            if 1 <= count <= 30:
                return count

            return None

        words = re.findall(
            r"\b[a-z]+\b",
            answer.lower()
        )

        values = [
            NUMBER_WORDS[word]
            for word in words
            if word in NUMBER_WORDS
        ]

        count = sum(values)

        if 1 <= count <= 30:
            return count

        return None

    async def collect_preferences(self, answer):

        # Stage 1: Collect role
        if self.stage == "role":

            role = self.parse_role(answer)

            if role is None:

                self.speak(
                    "Please select AI Engineer, Go Backend, "
                    "Python Backend, Java Full Stack, "
                    "LLM Engineer, Generative AI, "
                    "or Machine Learning Engineer."
                )

                return

            self.role = role
            self.stage = "experience"

            self.speak(
                "What is your experience level? "
                "Fresher, intermediate, or experienced?"
            )

            return

        # Stage 2: Collect experience
        if self.stage == "experience":

            experience = self.parse_experience(answer)

            if experience is None:

                self.speak(
                    "Please select fresher, "
                    "intermediate, or experienced."
                )

                return

            self.experience = experience
            self.stage = "difficulty"

            self.speak(
                "Which difficulty would you prefer? "
                "Easy, medium, or hard?"
            )

            return

        # Stage 3: Collect difficulty
        if self.stage == "difficulty":

            difficulty = self.parse_difficulty(answer)

            if difficulty is None:

                self.speak(
                    "Please select easy, medium, or hard."
                )

                return

            self.difficulty = difficulty
            self.stage = "question_count"

            self.speak(
                "How many questions would you like? "
                "You can choose between one and thirty."
            )

            return

        # Stage 4: Collect question count
        if self.stage == "question_count":

            count = self.parse_question_count(answer)

            if count is None:

                self.speak(
                    "Please choose a number "
                    "between one and thirty."
                )

                return

            self.max_questions = count

            await self.start_dynamic_interview()

    async def start_dynamic_interview(self):

        config = self.initial_config or InterviewConfig(
            role=self.role,
            experience=self.experience,
            difficulty=self.difficulty,
            max_questions=self.max_questions,
        )

        logger.info(
            "Starting interview role=%s experience=%s "
            "difficulty=%s questions=%s",
            self.role.value,
            self.experience.value,
            self.difficulty.value,
            self.max_questions,
        )

        self.stage = "starting"

        self.speak(
            "Thank you. Your personalized "
            "interview is about to begin."
        )

        result = await self.engine.start_interview(config)

        self.interview_id = result["session_id"]

        self.stage = "interview"

        self.speak(result["question"])

    async def on_user_turn_completed(
        self,
        turn_ctx,
        new_message,
    ):

        answer = (
            new_message.text_content or ""
        ).strip()

        if not answer:

            raise StopResponse()

        async with self.lock:

            if self.completed:

                raise StopResponse()

            try:

                # Stop interview by voice
                if answer.lower().rstrip(".!?") in (
                    "stop the interview",
                    "end the interview",
                    "finish the interview",
                    "cancel interview",
                ):

                    if self.interview_id:

                        self.engine.manager.complete_session(
                            self.interview_id
                        )

                        report = self.engine.get_report(
                            self.interview_id
                        )

                        await self.finish_report(report)

                    else:

                        self.speak("Interview cancelled.")
                        if self.initial_config is not None:
                            self.session.shutdown(drain=True)

                    self.completed = True
                    self.stage = "completed"

                    raise StopResponse()

                # Collect candidate configuration
                if self.stage != "interview":

                    await self.collect_preferences(answer)

                    raise StopResponse()

                # Evaluate actual interview answer
                result = await self.engine.submit_answer(
                    self.interview_id,
                    answer
                )

                if result["status"] == "completed":

                    self.completed = True
                    self.stage = "completed"

                    await self.finish_report(result)

                else:

                    logger.info(
                        "Question=%s Difficulty=%s",
                        result["question_number"],
                        result["difficulty"],
                    )

                    self.speak(result["question"])

            except StopResponse:

                raise

            except Exception:

                logger.exception(
                    "Interview processing failed"
                )

                self.completed = True
                self.stage = "failed"

                self.speak(
                    "A technical error occurred. "
                    "Please restart your interview."
                )
                if self.initial_config is not None:
                    self.session.shutdown(drain=True)

        # Prevent an unnecessary default LLM reply
        raise StopResponse()

    async def finish_for_deadline(self):
        async with self.lock:
            if self.completed or not self.interview_id:
                return
            self.engine.manager.complete_session(self.interview_id)
            self.completed = True
            self.stage = "completed"
            if self.report_callback is not None:
                await self.report_callback(self.engine.get_report(self.interview_id))

    async def finish_report(self, report):
        if self.report_callback is not None:
            try:
                await self.report_callback(report)
            except Exception:
                logger.exception("Could not save interview report")
                self.speak("Your score could not be saved to history, but I can still read it to you.")
        self.speak_report(report)
        if self.initial_config is not None:
            self.session.shutdown(drain=True)

    def speak_report(self, report):

        score = report["overall_score"]

        if score is None:

            self.speak(
                "The interview has ended. "
                "There are not enough answers to evaluate."
            )

            return

        self.speak(
            f"Your interview is completed. "
            f"Your overall score is {score} out of 100."
        )

        if self.initial_config is None:
            for feedback in report["feedback"]:
                self.speak(feedback)
        else:
            self.speak("Your question-by-question feedback is available in the interview report.")

        self.speak(
            "Thank you for attending AI Classroom."
        )

    async def on_exit(self):

        await self.engine.close()