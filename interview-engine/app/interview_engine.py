from app.models import (
    InterviewConfig,
    InterviewStatus
)

from app.session_manager import SessionManager
from app.question_generator import QuestionGenerator


class InterviewEngine:

    def __init__(self, generator=None):

        self.manager = SessionManager()

        self.generator = (
            generator or QuestionGenerator()
        )

        self.pending_questions = {}

        self.evaluations = {}

    async def start_interview(
        self,
        config: InterviewConfig
    ):

        session = self.manager.create_session(config)

        self.manager.start_session(session.session_id)

        self.evaluations[session.session_id] = []

        question = await self.generator.generate_question(
            session
        )

        self.pending_questions[session.session_id] = question

        return {
            "session_id": session.session_id,
            "status": session.status.value,
            "question": question,
            "question_number": 1,
            "difficulty": session.config.difficulty.value
        }

    async def submit_answer(
        self,
        session_id: str,
        answer: str
    ):

        session = self.manager.get_session(session_id)

        if session.status != InterviewStatus.IN_PROGRESS:
            raise ValueError("Interview is not active")

        if not answer.strip():
            raise ValueError("Answer cannot be empty")

        question = self.pending_questions[session_id]

        if type(self.generator) is QuestionGenerator:
            assessment = await self.generator.evaluate_answer(question, answer, session.config)
        else:
            assessment = await self.generator.evaluate_answer(question, answer)

        session = self.manager.add_answer(
            session_id,
            question,
            answer
        )

        self.evaluations[session_id].append(
            assessment
        )

        self.pending_questions.pop(session_id, None)

        if session.status == InterviewStatus.COMPLETED:

            return self.get_report(session_id)

        session.config.difficulty = (
            self.generator.adjust_difficulty(
                session.config.difficulty,
                assessment.score
            )
        )

        next_question = await self.generator.generate_question(
            session
        )

        self.pending_questions[session_id] = next_question

        return {
            "session_id": session_id,
            "status": session.status.value,
            "question": next_question,
            "question_number": session.answered_questions + 1,
            "difficulty": session.config.difficulty.value
        }

    def get_report(self, session_id: str):

        session = self.manager.get_session(session_id)

        assessments = self.evaluations[session_id]

        scores = [
            item.score for item in assessments
        ]

        average = (
            sum(scores) / len(scores)
            if scores else None
        )

        return {
            "session_id": session_id,
            "role": session.config.custom_role or session.config.role.value,
            "status": session.status.value,
            "answered_questions": session.answered_questions,
            "overall_score": (
                round(average, 2)
                if average is not None else None
            ),
            "feedback": [
                item.feedback
                for item in assessments
            ]
        }

    async def close(self):
        await self.generator.close()