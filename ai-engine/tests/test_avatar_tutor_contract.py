"""Test the new voice endpoint with fake LLMs, without spending API tokens."""
import os
import sys
import types
import unittest
from unittest.mock import AsyncMock, Mock, patch
from fastapi import HTTPException

# This test is independent of cloud SDK installation and .env secrets.
text_provider = types.ModuleType("app.services.llm")
text_provider.generate_response = Mock(return_value="Original text answer")
voice_provider = types.ModuleType("app.services.voice_llm")
voice_provider.generate_voice_answer = AsyncMock(return_value="A lesson-based spoken answer.")
with patch.dict(sys.modules, {"app.services.llm": text_provider}):
    from app.routes import tutor


class VoiceTutorContractTests(unittest.IsolatedAsyncioTestCase):
    def setUp(self):
        self.secret = "a" * 64
        self.request = tutor.VoiceTutorRequest(
            segments=[{"start": 10, "end": 15, "text": "A database index speeds up some lookups."}],
            question="What is an index?", target_language="en", current_timestamp=12,
            video_title="PostgreSQL tutorial", partial_context=True,
        )

    async def test_voice_requires_internal_secret(self):
        with patch.dict(os.environ, {"AVATAR_INTERNAL_SECRET": self.secret}):
            with self.assertRaises(HTTPException) as error:
                await tutor.ask_voice_tutor(self.request, authorization="Bearer student-token")
            self.assertEqual(error.exception.status_code, 401)

    async def test_voice_grounding_and_response(self):
        voice_provider.generate_voice_answer.reset_mock()
        with patch.dict(os.environ, {"AVATAR_INTERNAL_SECRET": self.secret}), patch.dict(sys.modules, {"app.services.voice_llm": voice_provider}):
            result = await tutor.ask_voice_tutor(self.request, authorization="Bearer " + self.secret)
        self.assertTrue(result["success"])
        self.assertEqual(result["answer"], "A lesson-based spoken answer.")
        prompt = voice_provider.generate_voice_answer.call_args.args[0]
        self.assertIn("database index speeds up", prompt)
        self.assertIn("12.0 seconds", prompt)
        self.assertIn("VOICE MODE OVERRIDES", prompt)
        self.assertIn("bounded excerpt", prompt)
        self.assertIn("What is an index?", prompt)

    async def test_non_english_voice_rejected(self):
        self.request.target_language = "te"
        with patch.dict(os.environ, {"AVATAR_INTERNAL_SECRET": self.secret}):
            with self.assertRaises(HTTPException) as error:
                await tutor.ask_voice_tutor(self.request, authorization="Bearer " + self.secret)
            self.assertEqual(error.exception.status_code, 400)

    async def test_original_text_route_still_works(self):
        result = await tutor.ask_tutor(tutor.TutorRequest(segments=self.request.segments, question="Explain the index", target_language="en"))
        self.assertEqual(result["answer"], "Original text answer")
        prompt = text_provider.generate_response.call_args.args[0]
        self.assertNotIn("VOICE MODE OVERRIDES", prompt)
        self.assertIn("RESPONSE FORMATTING RULES", prompt)


if __name__ == "__main__":
    unittest.main()
