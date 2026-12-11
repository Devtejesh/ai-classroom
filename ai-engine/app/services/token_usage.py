import logging

logger = logging.getLogger(__name__)


def track_token_usage(
    provider,
    model,
    response,
    feature="unknown",
    request_id=None,
):
    usage = getattr(response, "usage", None)

    if usage is None:
        usage = getattr(response, "usage_metadata", None)

    if usage is None:
        logger.warning("Token usage unavailable")
        return None

    if provider == "gemini":
        input_tokens = getattr(
            usage, "total_input_tokens",
            getattr(usage, "prompt_token_count", None)
        )
        output_tokens = getattr(
            usage, "total_output_tokens",
            getattr(usage, "candidates_token_count", None)
        )

    elif provider == "groq":
        input_tokens = getattr(usage, "prompt_tokens", None)
        output_tokens = getattr(usage, "completion_tokens", None)

    else:
        return None

    total_tokens = getattr(
        usage, "total_tokens",
        getattr(usage, "total_token_count", None)
    )

    if total_tokens is None:
        if input_tokens is not None and output_tokens is not None:
            total_tokens = input_tokens + output_tokens

    token_data = {
        "provider": provider,
        "model": model,
        "feature": feature,
        "request_id": request_id,
        "input_tokens": input_tokens,
        "output_tokens": output_tokens,
        "total_tokens": total_tokens,
    }

    logger.info("TOKEN_USAGE | %s", token_data)

    return token_data
