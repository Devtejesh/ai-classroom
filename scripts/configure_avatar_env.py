#!/usr/bin/env python3
"""Add only avatar settings to existing local .env files. Never print secrets."""
import argparse
import os
import secrets
import shutil
from datetime import datetime
from pathlib import Path

from dotenv import dotenv_values, set_key


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--project", default=".")
    parser.add_argument("--session-seconds", type=int, default=180)
    args = parser.parse_args()
    if not 60 <= args.session_seconds <= 900:
        parser.error("--session-seconds must be 60–900")
    root = Path(args.project).resolve()
    names = ("backend", "ai-engine", "interview-engine")
    paths = {name: root / name / ".env" for name in names}
    for name, path in paths.items():
        if not path.is_file():
            raise SystemExit(f"Missing {name}/.env; restore your existing configuration first.")
    values = {name: dotenv_values(path, encoding="utf-8-sig") for name, path in paths.items()}
    worker = values["interview-engine"]
    livekit_keys = ("LIVEKIT_URL", "LIVEKIT_API_KEY", "LIVEKIT_API_SECRET")
    for key in livekit_keys:
        if not worker.get(key):
            raise SystemExit(f"Missing {key} in interview-engine/.env")
        if values["backend"].get(key) not in (None, "", worker[key]):
            raise SystemExit(f"Conflicting {key} in backend/.env. Use the same LiveKit project in both files, then retry.")
    if not values["ai-engine"].get("GROQ_API_KEY"):
        raise SystemExit("Missing GROQ_API_KEY in ai-engine/.env. Configure the existing AI Engine first.")
    known = {value for env in values.values() if (value := env.get("AVATAR_INTERNAL_SECRET"))}
    if len(known) > 1 or any(len(value) < 32 for value in known):
        raise SystemExit("Conflicting or short AVATAR_INTERNAL_SECRET values. Set one matching secret of at least 32 characters in all three files.")
    shared = next(iter(known), None) or secrets.token_hex(32)
    settings = {name: {"AVATAR_INTERNAL_SECRET": shared} for name in names}
    settings["backend"].update({key: worker[key] for key in livekit_keys})
    settings["backend"]["AVATAR_SESSION_SECONDS"] = str(args.session_seconds)
    settings["interview-engine"].update({
        "AVATAR_BACKEND_URL": "http://127.0.0.1:" + (values["backend"].get("SERVER_PORT") or "8081") + "/api",
        "AVATAR_AI_ENGINE_URL": "http://127.0.0.1:8000/api",
    })
    settings["ai-engine"].update({
        "AVATAR_TUTOR_GROQ_MODEL": worker.get("INTERVIEW_FALLBACK_MODEL") or "openai/gpt-oss-20b",
        "AVATAR_TUTOR_GEMINI_MODEL": worker.get("INTERVIEW_LLM_MODEL") or values["ai-engine"].get("GEMINI_MODEL") or "gemini-3.6-flash",
    })
    # Preserve explicitly configured avatar URLs/models unless missing.
    changes = {name: {k: v for k, v in items.items() if not values[name].get(k) or
                      (k == "AVATAR_SESSION_SECONDS" and values[name].get(k) != v)}
               for name, items in settings.items()}
    if not any(changes.values()):
        print("Avatar environment already configured; no changes needed.")
        return
    backup = Path.home() / "ai-classroom-avatar-backups" / ("env-" + datetime.now().strftime("%Y%m%d-%H%M%S-%f"))
    backup.mkdir(parents=True, mode=0o700)
    for name, items in changes.items():
        if not items:
            continue
        path = paths[name]
        copy = backup / (name + ".env")
        shutil.copy2(path, copy)
        os.chmod(copy, 0o600)
        encoding = "utf-8-sig" if path.read_bytes().startswith(b"\xef\xbb\xbf") else "utf-8"
        for key, value in items.items():
            set_key(str(path), key, value, quote_mode="always", encoding=encoding)
        os.chmod(path, 0o600)
        print(f"{name}/.env: updated {len(items)} avatar settings (values hidden)")
    print(f"Private environment backup: {backup}")
    print("AVATAR ENVIRONMENT: PASS")


if __name__ == "__main__":
    main()
