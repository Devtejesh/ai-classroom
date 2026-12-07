"""Offline tests: no cloud calls, no API tokens or avatar minutes."""
import json
import os
import unittest
from unittest.mock import AsyncMock, patch

from app.models import JobRole, ExperienceLevel, Difficulty
from app.session_config import BackendSession
from app.tutor_client import select_transcript, TutorClient


class SessionTests(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        self.env = patch.dict(os.environ, {"AVATAR_INTERNAL_SECRET": "x" * 64})
        self.env.start()
        self.addCleanup(self.env.stop)
        self.session_id = "a" * 32

    def test_console_and_room_binding(self):
        self.assertIsNone(BackendSession.from_job("{}", "console-example"))
        metadata = json.dumps({"session_id": self.session_id})
        client = BackendSession.from_job(metadata, "ac-" + self.session_id)
        self.assertEqual(client.identity, "student-" + self.session_id)
        with self.assertRaises(ValueError):
            BackendSession.from_job(metadata, "ac-" + "b" * 32)
        with self.assertRaises(ValueError):
            BackendSession.from_job("{}", "ac-" + self.session_id)

    async def test_config_comes_from_backend(self):
        client = BackendSession(self.session_id)
        client.request = AsyncMock(return_value={
            "id": self.session_id, "identity": client.identity, "mode": "interview",
            "context": {"role": "python_backend_engineer", "experience": "fresher", "difficulty": "hard", "max_questions": 4},
            "expires_at": "2026-12-07T10:30:00Z", "current_timestamp": None,
        })
        await client.claim()
        config = client.interview_config()
        self.assertEqual(config.role, JobRole.PYTHON_BACKEND)
        self.assertEqual(config.experience, ExperienceLevel.FRESHER)
        self.assertEqual(config.difficulty, Difficulty.HARD)
        self.assertEqual(config.max_questions, 4)
        client.request.assert_awaited_once_with("POST", "/claim")

    async def test_closed_session_does_not_call_tutor(self):
        client = BackendSession(self.session_id)
        client.status = AsyncMock(return_value="ended")
        with self.assertRaises(RuntimeError):
            await TutorClient(client).answer("Explain this lesson")

    def test_short_transcript_preserved(self):
        segments = [{"start": 0, "end": 5, "text": "Example"}]
        self.assertEqual(select_transcript(segments, 2), (segments, False))

    def test_long_transcript_prioritizes_playback(self):
        segments = [{"start": i*10, "end": i*10+9, "text": "segment " + str(i) + "x"*500} for i in range(30)]
        selected, partial = select_transcript(segments, 255, 2000)
        self.assertTrue(partial)
        self.assertIn(segments[25], selected)
        self.assertLessEqual(len(json.dumps(selected, ensure_ascii=False)), 2000)
        self.assertEqual(selected, sorted(selected, key=lambda item: item["start"]))


if __name__ == "__main__":
    unittest.main()
