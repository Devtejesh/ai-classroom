import asyncio
import json

from app.models import (
    InterviewConfig,
    JobRole,
    Difficulty,
    ExperienceLevel,
)

from app.interview_engine import InterviewEngine


async def main():

    engine = InterviewEngine()

    try:
        config = InterviewConfig(
            role=JobRole.GO_BACKEND,
            experience=ExperienceLevel.FRESHER,
            difficulty=Difficulty.EASY,
            max_questions=2,
        )

        result = await engine.start_interview(config)

        session_id = result["session_id"]

        assert result["status"] == "in_progress"

        print("\nInterview started: PASS")
        print("Session ID:", session_id)

        while result["status"] == "in_progress":

            print("\n" + "=" * 50)

            print("Question No:", result["question_number"])
            print("Difficulty:", result["difficulty"])
            print("AI:", result["question"])

            answer = await asyncio.to_thread(
                input,
                "\nYour answer: "
            )

            if not answer.strip():
                print("Please enter an answer.")
                continue

            result = await engine.submit_answer(
                session_id,
                answer
            )

            print("\nAnswer submitted: PASS")

        assert result["status"] == "completed"
        assert result["answered_questions"] == 2
        assert 0 <= result["overall_score"] <= 100

        print("\n===== INTERVIEW REPORT =====")

        print(json.dumps(result, indent=4))

        print("\nREAL GEMINI INTEGRATION: PASS")

    finally:
        await engine.close()


if __name__ == "__main__":
    asyncio.run(main())