from .config import load_llm_config


def create_llm_client(config: dict | None = None):
    config = config or load_llm_config()

    try:
        from google import genai
    except Exception as exc:
        raise RuntimeError("google-genai не установлено долбаеб нажми pip install google-genai") from exc

    return genai.Client(api_key=config["api_key"])
