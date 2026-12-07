import os
from pathlib import Path

from dotenv import load_dotenv


BASE_DIR = Path(__file__).resolve().parent.parent

load_dotenv(BASE_DIR / ".env", override=True)


def validate_config():
    required_keys = [
        "BEY_API_KEY",
        "BEY_AVATAR_ID",
        "LIVEKIT_URL",
        "LIVEKIT_API_KEY",
        "LIVEKIT_API_SECRET",
        "GROQ_API_KEY",
    ]

    missing = [
        key for key in required_keys
        if not os.getenv(key)
    ]

    google_key = (
        os.getenv("GOOGLE_API_KEY")
        or os.getenv("GEMINI_API_KEY")
    )

    if not google_key:
        missing.append("GOOGLE_API_KEY / GEMINI_API_KEY")
    else:
        os.environ["GOOGLE_API_KEY"] = google_key

    if missing:
        raise RuntimeError(
            f"Missing configuration: {', '.join(missing)}"
        )

    print("Interview configuration: PASS")