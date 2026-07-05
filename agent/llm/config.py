import os

from dotenv import load_dotenv


def load_llm_config() -> dict:
    load_dotenv()

    api_key = os.getenv("GEMINI_API_KEY")
    if not api_key:
        raise ValueError("Токен модели отсутствует")

    return {"api_key": api_key}
