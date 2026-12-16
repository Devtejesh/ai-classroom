from dataclasses import dataclass, field
from datetime import datetime, timezone
from enum import Enum
from uuid import uuid4


class JobRole(str, Enum):
    CUSTOM = "custom"
    AI_ENGINEER = "ai_engineer"
    GO_BACKEND = "go_backend_engineer"
    JAVA_FULLSTACK = "java_fullstack_engineer"
    PYTHON_BACKEND = "python_backend_engineer"
    LLM_ENGINEER = "llm_engineer"
    GENERATIVE_AI = "generative_ai_engineer"
    ML_ENGINEER = "machine_learning_engineer"


class ExperienceLevel(str, Enum):
    FRESHER = "fresher"
    INTERMEDIATE = "intermediate"
    EXPERIENCED = "experienced"


class Difficulty(str, Enum):
    EASY = "easy"
    MEDIUM = "medium"
    HARD = "hard"


class InterviewStatus(str, Enum):
    CREATED = "created"
    IN_PROGRESS = "in_progress"
    COMPLETED = "completed"
    CANCELLED = "cancelled"


@dataclass
class InterviewConfig:
    role: JobRole

    experience: ExperienceLevel = ExperienceLevel.FRESHER

    difficulty: Difficulty = Difficulty.EASY

    max_questions: int = 5
    custom_role: str = ""
    round: str = "technical"
    company: str = ""
    resume_text: str = ""

    def __post_init__(self):
        if self.round not in ("screening", "technical", "hr") or len(self.resume_text)>6000 or len(self.custom_role)>100 or len(self.company)>100:
            raise ValueError("Invalid interview context")
        if self.role == JobRole.CUSTOM and not self.custom_role.strip():
            raise ValueError("Custom role required")
        if not 1 <= self.max_questions <= 30:
            raise ValueError("Invalid question limit")


@dataclass
class InterviewTurn:
    question: str
    answer: str

    created_at: datetime = field(
        default_factory=lambda: datetime.now(timezone.utc)
    )


@dataclass
class InterviewSession:
    config: InterviewConfig

    session_id: str = field(
        default_factory=lambda: str(uuid4())
    )

    status: InterviewStatus = InterviewStatus.CREATED

    history: list[InterviewTurn] = field(
        default_factory=list
    )

    created_at: datetime = field(
        default_factory=lambda: datetime.now(timezone.utc)
    )

    @property
    def answered_questions(self) -> int:
        return len(self.history)