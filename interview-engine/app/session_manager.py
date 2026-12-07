from app.models import (
    InterviewConfig,
    InterviewSession,
    InterviewStatus,
    InterviewTurn,
)


class SessionManager:

    def __init__(self):
        self.sessions: dict[str, InterviewSession] = {}

    def create_session(
        self,
        config: InterviewConfig
    ) -> InterviewSession:

        session = InterviewSession(config=config)

        self.sessions[session.session_id] = session

        return session

    def get_session(
        self,
        session_id: str
    ) -> InterviewSession:

        if session_id not in self.sessions:
            raise KeyError("Interview session not found")

        return self.sessions[session_id]

    def start_session(self, session_id: str):

        session = self.get_session(session_id)

        if session.status != InterviewStatus.CREATED:
            raise ValueError("Invalid session state")

        session.status = InterviewStatus.IN_PROGRESS

    def add_answer(
        self,
        session_id: str,
        question: str,
        answer: str
    ):

        session = self.get_session(session_id)

        if session.status != InterviewStatus.IN_PROGRESS:
            raise ValueError("Interview is not active")

        if not question.strip() or not answer.strip():
            raise ValueError("Question and answer required")

        session.history.append(
            InterviewTurn(
                question=question,
                answer=answer,
            )
        )

        if (
            session.answered_questions
            >= session.config.max_questions
        ):
            session.status = InterviewStatus.COMPLETED

        return session

    def complete_session(self, session_id: str):

        session = self.get_session(session_id)

        if session.status != InterviewStatus.IN_PROGRESS:
            raise ValueError("Interview is not active")

        session.status = InterviewStatus.COMPLETED

        return session

    def cancel_session(self, session_id: str):

        session = self.get_session(session_id)

        if session.status not in (
            InterviewStatus.CREATED,
            InterviewStatus.IN_PROGRESS,
        ):
            raise ValueError("Interview cannot be cancelled")

        session.status = InterviewStatus.CANCELLED

        return session