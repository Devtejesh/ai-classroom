"""Reuse the AI engine's video tutor API, with bounded transcript context."""
import json
import os

import aiohttp


def select_transcript(segments: list[dict], timestamp: float | None, max_chars: int = 18000):
    """No embedding or RAG database. Use all short lessons, or a time-local excerpt."""
    if len(json.dumps(segments, ensure_ascii=False)) <= max_chars:
        return segments, False
    ordered = list(enumerate(segments))
    if timestamp is not None:
        ordered.sort(key=lambda item: min(abs(item[1]["start"] - timestamp), abs(item[1]["end"] - timestamp))
                     if not item[1]["start"] <= timestamp <= item[1]["end"] else 0)
    selected = []
    used = 2
    for index, segment in ordered:
        size = len(json.dumps(segment, ensure_ascii=False)) + 2
        if used + size > max_chars:
            continue
        selected.append((index, segment))
        used += size
    selected.sort(key=lambda item: item[0])
    return [segment for _, segment in selected], True


class TutorClient:
    def __init__(self, backend_session):
        self.session = backend_session
        self.base = os.getenv("AVATAR_AI_ENGINE_URL", "http://127.0.0.1:8000/api").rstrip("/")
        self.history = []

    async def answer(self, question: str):
        if await self.session.status() != "active":
            raise RuntimeError("Avatar session is closed")
        context = self.session.context
        timestamp = self.session.current_timestamp
        segments, partial = select_transcript(context["segments"], timestamp)
        if not segments:
            raise RuntimeError("Lesson transcript is empty")
        payload = {"segments": segments, "question": question[:5000],
                   "target_language": "en", "current_timestamp": timestamp,
                   "partial_context": partial, "video_title": context.get("video_title", "")[:500],
                   "recent_conversation": self.history[-6:]}
        async with aiohttp.ClientSession(timeout=aiohttp.ClientTimeout(total=38)) as client:
            async with client.post(self.base + "/tutor/voice", json=payload,
                                   headers={"Authorization": "Bearer " + self.session.secret},
                                   allow_redirects=False) as response:
                if response.status != 200:
                    raise RuntimeError(f"Voice tutor API returned HTTP {response.status}")
                result = await response.json()
        answer = (result.get("answer") or "").strip()
        if not result.get("success") or not answer:
            raise RuntimeError("Voice tutor returned an empty answer")
        self.history.extend([{"role": "user", "text": question[:1400]},
                             {"role": "assistant", "text": answer[:1400]}])
        self.history = self.history[-6:]
        return answer
