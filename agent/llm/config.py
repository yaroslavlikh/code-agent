import os

from dotenv import load_dotenv


def load_llm_config() -> dict:
    load_dotenv()

    api_key = os.getenv("GEMINI_API_KEY")
    if not api_key:
        raise ValueError("Токен модели отсутствует")

    return {"api_key": api_key}


def load_orchestrator_llm_config() -> dict:
    config = load_llm_config()
    config["model_name"] = os.getenv("GEMINI_ORCHESTRATOR_MODEL", "gemini-2.5-flash-lite")

    return config


def load_agent_llm_config() -> dict:
    config = load_llm_config()
    config["model_name"] = os.getenv(
        "GEMINI_AGENT_MODEL",
        os.getenv("GEMINI_ORCHESTRATOR_MODEL", "gemini-2.5-flash-lite"),
    )

    return config
