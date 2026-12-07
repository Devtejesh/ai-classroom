import logging

logger = logging.getLogger(__name__)


def track_token_usage(provider, model, response):

    usage = getattr(response, "usage", None)

    if usage is None:
        logger.warning("Token usage unavailable")
        return None

    if provider == "gemini":
        input_tokens = usage.total_input_tokens
        output_tokens = usage.total_output_tokens

    elif provider == "groq":
        input_tokens = usage.prompt_tokens
        output_tokens = usage.completion_tokens

    else:
        return None

    token_data = {
        "provider": provider,
        "model": model,
        "input_tokens": input_tokens,
        "output_tokens": output_tokens,
        "total_tokens": usage.total_tokens,
    }

    logger.info("TOKEN_USAGE | %s", token_data)

    return token_data