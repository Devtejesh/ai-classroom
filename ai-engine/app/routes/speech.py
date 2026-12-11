from fastapi import Depends
from app.security.auth import require_authenticated_user


import base64
import logging

from fastapi import APIRouter, HTTPException
from fastapi.responses import Response
from pydantic import BaseModel

from app.config import GEMINI_API_KEY, TTS_MODEL

logger = logging.getLogger(__name__)

router = APIRouter()


class SpeechRequest(BaseModel):
    text: str
    voice: str = "Kore"


def generate_speech(
    text: str,
    voice: str = "Kore",
) -> bytes:

    if not text or not text.strip():
        raise ValueError("Text cannot be empty.")

    if not GEMINI_API_KEY:
        raise RuntimeError(
            "Gemini TTS is not configured. "
            "Add GEMINI_API_KEY to ai-engine/.env."
        )

    from google import genai

    tts_client = genai.Client(
        api_key=GEMINI_API_KEY,
        http_options={"api_version": "v1beta"},
    )

    interaction = tts_client.interactions.create(
        model=TTS_MODEL,
        input=[
            {
                "type": "user_input",
                "content": [
                    {
                        "type": "text",
                        "text": text.strip(),
                        "annotations": [
                            {
                                "type": "speech_metadata",
                                "style": (
                                    "warm, friendly, clear "
                                    "and natural teacher voice"
                                ),
                            }
                        ],
                    }
                ],
            }
        ],
        response_format={"type": "audio"},
        generation_config={
            "speech_config": [
                {"voice": voice}
            ]
        },
    )

    audio_data = interaction.output_audio

    if not audio_data or not audio_data.data:
        raise RuntimeError("TTS returned empty audio.")

    logger.info(
        "TTS audio data type: %s",
        type(audio_data.data)
    )

    logger.info(
        "TTS audio data length: %s",
        len(audio_data.data)
    )

    logger.info(
        "TTS audio MIME type: %s",
        getattr(audio_data, "mime_type", None)
    )

    audio_bytes = base64.b64decode(audio_data.data)

    if not audio_bytes:
        raise RuntimeError("Decoded audio is empty.")

    return audio_bytes


@router.post("/speech", dependencies=[Depends(require_authenticated_user)])
@router.post("/tutor/speak", dependencies=[Depends(require_authenticated_user)])
async def create_speech(request: SpeechRequest):

    try:
        audio = generate_speech(
            request.text,
            request.voice,
        )

        return Response(
            content=audio,
            media_type="audio/wav",
        )

    except RuntimeError as error:
        logger.exception("Speech generation configuration error")
        raise HTTPException(
            status_code=503,
            detail=str(error),
        )

    except Exception:
        logger.exception("Speech generation failed")
        raise HTTPException(
            status_code=500,
            detail="Speech generation failed.",
        )
