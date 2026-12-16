"""Trusted application session context. Dispatch metadata is only a session ID."""
import json
import os
import re
from datetime import datetime

import aiohttp

from app.models import InterviewConfig, JobRole, ExperienceLevel, Difficulty


class BackendSession:
    def __init__(self, session_id: str):
        if not re.fullmatch(r"[a-f0-9]{32}", session_id):
            raise ValueError("Invalid application session ID")
        self.id = session_id
        self.base = os.getenv("AVATAR_BACKEND_URL", "http://127.0.0.1:8081/api").rstrip("/")
        self.secret = os.getenv("AVATAR_INTERNAL_SECRET", "")
        if len(self.secret) < 32:
            raise RuntimeError("AVATAR_INTERNAL_SECRET is missing")
        self.context = None
        self.mode = None
        self.identity = f"student-{self.id}"
        self.expires_at = None
        self.current_timestamp = None

    @classmethod
    def from_job(cls, metadata: str, room_name: str):
        # Keep console-based interview testing, but never treat an invalid app room as a console room.
        if not room_name.startswith("ac-"):
            return None
        data = json.loads(metadata or "{}")
        client = cls(data.get("session_id", ""))
        if room_name != f"ac-{client.id}":
            raise ValueError("Dispatch room/session mismatch")
        return client

    async def request(self, method: str, suffix: str = "", payload=None):
        endpoint = f"{self.base}/internal/avatar/sessions/{self.id}{suffix}"
        async with aiohttp.ClientSession(timeout=aiohttp.ClientTimeout(total=60 if suffix == "/claim" else 6)) as client:
            async with client.request(method, endpoint, json=payload,
                                      headers={"Authorization": "Bearer " + self.secret},
                                      allow_redirects=False) as response:
                if response.status >= 400:
                    raise RuntimeError(f"Avatar backend returned HTTP {response.status}")
                if response.status == 204:
                    return None
                return await response.json()

    async def claim(self):
        data = await self.request("POST", "/claim")
        if data["id"] != self.id or data["identity"] != self.identity or data["mode"] not in ("interview", "tutor"):
            raise ValueError("Invalid session context returned by backend")
        self.mode = data["mode"]
        self.context = data["context"]
        self.expires_at = datetime.fromisoformat(data["expires_at"].replace("Z", "+00:00"))
        self.current_timestamp = data.get("current_timestamp")

    def interview_config(self):
        if self.mode != "interview":
            raise ValueError("Not an interview session")
        c = self.context
        return InterviewConfig(role=JobRole(c["role"]), experience=ExperienceLevel(c["experience"]),
                               difficulty=Difficulty(c["difficulty"]), max_questions=c["max_questions"],
                               custom_role=c.get("custom_role", ""), round=c.get("round") or "technical",
                               company=c.get("company", ""), resume_text=c.get("resume_text", ""))

    async def status(self):
        data = await self.request("GET")
        self.current_timestamp = data.get("current_timestamp")
        return data["status"]

    async def save_report(self, report: dict):
        await self.request("POST", "/report", report)

    async def end(self):
        await self.request("POST", "/end")
