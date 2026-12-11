
import os
import logging

import requests

from dotenv import load_dotenv
from fastapi import Header, HTTPException

load_dotenv()

logger = logging.getLogger(__name__)


def require_authenticated_user(
    authorization: str | None = Header(default=None),
) -> dict:

    if not authorization:

        raise HTTPException(
            status_code=401,
            detail="Authentication is required.",
        )

    parts = authorization.split()

    if (
        len(parts) != 2
        or parts[0].lower() != "bearer"
    ):

        raise HTTPException(
            status_code=401,
            detail="Invalid authorization header.",
        )

    backend_url = os.getenv(
        "AUTH_BACKEND_URL",
        "http://127.0.0.1:8081/api",
    ).rstrip("/")

    try:

        response = requests.get(
            f"{backend_url}/auth/profile",
            headers={
                "Authorization": f"Bearer {parts[1]}"
            },
            timeout=(5, 10),
            allow_redirects=False,
        )

    except requests.RequestException:

        logger.warning(
            "Authentication backend unavailable"
        )

        raise HTTPException(
            status_code=503,
            detail="Authentication service unavailable.",
        )

    if response.status_code in (401, 403):

        raise HTTPException(
            status_code=401,
            detail="Invalid or expired session. Please login again.",
        )

    if response.status_code != 200:

        raise HTTPException(
            status_code=503,
            detail="Unable to validate user session.",
        )

    try:

        data = response.json()

        user = data.get("user", data)

        if not isinstance(user, dict) or not user.get("id"):
            raise ValueError("Invalid user profile")

        return user

    except (ValueError, TypeError, AttributeError):

        raise HTTPException(
            status_code=503,
            detail="Invalid authentication response.",
        )
