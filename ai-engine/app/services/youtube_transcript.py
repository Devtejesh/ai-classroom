
import os
import logging

import requests

from dotenv import load_dotenv
from fastapi import HTTPException


load_dotenv()

logger = logging.getLogger(__name__)

SUPADATA_URL = "https://api.supadata.ai/v1/transcript"


def fetch_supadata_transcript(
    video_id: str,
    language_code: str | None = None,
) -> dict:

    api_key = os.getenv("SUPADATA_API_KEY")

    if not api_key:
        raise HTTPException(
            status_code=503,
            detail="Transcript fallback is not configured.",
        )

    params = {
        "url": f"https://www.youtube.com/watch?v={video_id}",
        "text": "false",
        "mode": "native",
    }

    if language_code:
        params["lang"] = language_code

    try:
        response = requests.get(
            SUPADATA_URL,
            headers={
                "x-api-key": api_key,
            },
            params=params,
            timeout=(10, 60),
        )

    except requests.RequestException:

        logger.warning("Supadata connection failed")

        raise HTTPException(
            status_code=503,
            detail="Transcript provider is unavailable.",
        )

    logger.info(
        "Supadata response status: %s",
        response.status_code,
    )

    if response.status_code == 429:
        raise HTTPException(
            status_code=429,
            detail="Transcript provider rate limit reached.",
        )

    if response.status_code in (401, 403, 402):
        raise HTTPException(
            status_code=503,
            detail="Transcript provider configuration or quota issue.",
        )

    if response.status_code == 202:
        raise HTTPException(
            status_code=503,
            detail="Transcript is not immediately available.",
        )

    if response.status_code != 200:
        raise HTTPException(
            status_code=503,
            detail="Unable to retrieve transcript from fallback provider.",
        )

    try:
        data = response.json()

        content = data.get("content", [])

        if not isinstance(content, list) or not content:
            raise ValueError("Empty transcript")

        segments = []

        for item in content:

            start = float(item["offset"]) / 1000
            duration = float(item["duration"]) / 1000

            segments.append({
                "start": start,
                "end": start + duration,
                "text": item["text"],
            })

        source_language = (
            data.get("lang")
            or language_code
            or "unknown"
        )

        available_languages = [
            {
                "language_code": lang,
                "language": lang,
                "is_generated": None,
            }
            for lang in data.get("availableLangs", [])
        ]

        logger.info(
            "Supadata transcript retrieved: %s segments",
            len(segments),
        )

        return {
            "segments": segments,
            "source_language": source_language,
            "source_language_name": source_language,
            "is_generated": None,
            "available_languages": available_languages,
        }

    except (ValueError, KeyError, TypeError, AttributeError):

        logger.warning("Invalid Supadata transcript response")

        raise HTTPException(
            status_code=502,
            detail="Transcript provider returned invalid data.",
        )
