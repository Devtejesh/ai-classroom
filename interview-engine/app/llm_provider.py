import os
import json
import time
import asyncio
import logging

from google import genai
from google.genai import types
from groq import AsyncGroq

from app.config import validate_config

logger = logging.getLogger(__name__)


class LLMProvider:

    def __init__(self):

        validate_config()

        self.gemini_model = os.getenv(
            "INTERVIEW_LLM_MODEL",
            "gemini-3.6-flash"
        )

        self.groq_model = os.getenv(
            "INTERVIEW_FALLBACK_MODEL",
            "openai/gpt-oss-20b"
        )

        self.gemini_timeout = float(
            os.getenv("INTERVIEW_LLM_TIMEOUT", "10")
        )

        self.groq_timeout = float(
            os.getenv("INTERVIEW_GROQ_TIMEOUT", "20")
        )

        self.cooldown = float(
            os.getenv("INTERVIEW_CIRCUIT_COOLDOWN", "120")
        )

        self.mode = os.getenv(
            "INTERVIEW_LLM_PROVIDER", "auto"
        ).lower()

        if self.mode not in ("auto", "gemini", "groq"):
            raise ValueError("Invalid LLM provider mode")

        self.gemini = genai.Client(
            api_key=os.environ["GOOGLE_API_KEY"],
            http_options=types.HttpOptions(
                api_version="v1beta"
            )
        )

        self.groq = AsyncGroq(
            api_key=os.environ["GROQ_API_KEY"],
            timeout=self.groq_timeout,
            max_retries=0,
        )

        self.gemini_blocked_until = 0.0

        self.usage = {
            "gemini": self.empty_usage(),
            "groq": self.empty_usage()
        }

    @staticmethod
    def empty_usage():

        return {
            "requests": 0,
            "failures": 0,
            "input_tokens": 0,
            "output_tokens": 0,
            "total_tokens": 0,
        }

    def track_usage(
        self,
        provider,
        input_tokens,
        output_tokens,
        total_tokens
    ):

        usage = self.usage[provider]

        usage["requests"] += 1
        usage["input_tokens"] += input_tokens or 0
        usage["output_tokens"] += output_tokens or 0
        usage["total_tokens"] += total_tokens or 0

        logger.info(
            "LLM_USAGE provider=%s input=%s output=%s total=%s",
            provider,
            input_tokens,
            output_tokens,
            total_tokens
        )

    async def generate(
        self,
        system_prompt,
        user_prompt,
        json_schema=None
    ):

        errors = []

        gemini_available = (
            time.monotonic() >= self.gemini_blocked_until
        )

        if self.mode == "gemini" or (
            self.mode == "auto" and gemini_available
        ):

            try:

                return await asyncio.wait_for(
                    self.generate_gemini(
                        system_prompt,
                        user_prompt,
                        json_schema
                    ),
                    timeout=self.gemini_timeout
                )

            except Exception as exc:

                self.usage["gemini"]["failures"] += 1

                errors.append(
                    f"Gemini: {type(exc).__name__}"
                )

                self.gemini_blocked_until = (
                    time.monotonic() + self.cooldown
                )

                logger.warning(
                    "Gemini failed: %s. Cooldown: %ss",
                    type(exc).__name__,
                    self.cooldown
                )

                if self.mode == "gemini":
                    raise

        if self.mode in ("auto", "groq"):

            try:

                return await asyncio.wait_for(
                    self.generate_groq(
                        system_prompt,
                        user_prompt,
                        json_schema
                    ),
                    timeout=self.groq_timeout
                )

            except Exception as exc:

                self.usage["groq"]["failures"] += 1

                errors.append(
                    f"Groq: {type(exc).__name__}"
                )

                logger.exception("Groq generation failed")

                if self.mode == "groq":
                    raise

        raise RuntimeError(
            "LLM providers failed: " + "; ".join(errors)
        )

    async def generate_gemini(
        self,
        system_prompt,
        user_prompt,
        json_schema=None
    ):

        options = {
            "system_instruction": system_prompt,
        }

        if json_schema is not None:

            options["response_mime_type"] = "application/json"
            options["response_schema"] = json_schema

        response = await self.gemini.aio.models.generate_content(
            model=self.gemini_model,
            contents=user_prompt,
            config=types.GenerateContentConfig(**options)
        )

        usage = response.usage_metadata

        self.track_usage(
            "gemini",
            getattr(usage, "prompt_token_count", 0),
            getattr(usage, "candidates_token_count", 0),
            getattr(usage, "total_token_count", 0)
        )

        text = (response.text or "").strip()

        if not text:
            raise RuntimeError("Empty Gemini response")

        if json_schema is not None:
            json_schema.model_validate_json(text)

        logger.info("LLM provider selected: Gemini")

        return text

    async def generate_groq(
        self,
        system_prompt,
        user_prompt,
        json_schema=None
    ):

        options = {
            "reasoning_effort": "low",
            "max_completion_tokens": 2048,
        }

        if json_schema is not None:

            system_prompt += (
                "\nReturn only a JSON object matching this schema:\n"
                + json.dumps(json_schema.model_json_schema())
            )

            options["response_format"] = {
                "type": "json_object"
            }

        response = await self.groq.chat.completions.create(
            model=self.groq_model,
            messages=[
                {
                    "role": "system",
                    "content": system_prompt
                },
                {
                    "role": "user",
                    "content": user_prompt
                }
            ],
            **options
        )

        usage = response.usage

        self.track_usage(
            "groq",
            getattr(usage, "prompt_tokens", 0),
            getattr(usage, "completion_tokens", 0),
            getattr(usage, "total_tokens", 0)
        )

        text = (
            response.choices[0].message.content or ""
        ).strip()

        if not text:
            raise RuntimeError("Empty Groq response")

        if json_schema is not None:
            json_schema.model_validate_json(text)

        logger.info("LLM provider selected: Groq")

        return text

    def get_usage(self):

        return {
            name: dict(values)
            for name, values in self.usage.items()
        }

    async def close(self):

        try:
            await self.gemini.aio.aclose()
            self.gemini.close()

        finally:
            await self.groq.close()
