from .config import load_agent_llm_config, load_llm_config, load_orchestrator_llm_config
from .model import LLMModel


class GeminiModel:
    def __init__(self, client, model_name: str):
        self.client = client
        self.model_name = model_name

    def generate_content(self, contents: str):
        return self.client.models.generate_content(
            model=self.model_name,
            contents=contents,
        )


def create_llm_client(config: dict | None = None):
    config = config or load_llm_config()

    try:
        from google import genai
    except Exception as exc:
        raise RuntimeError(
            "google-genai не установлено долбаеб нажми pip install google-genai"
        ) from exc

    return genai.Client(api_key=config["api_key"])


def create_gemini_model(config: dict) -> GeminiModel:
    client = create_llm_client(config)
    return GeminiModel(client=client, model_name=config["model_name"])


def create_orchestrator_model() -> LLMModel:
    return create_gemini_model(load_orchestrator_llm_config())


def create_agent_model() -> LLMModel:
    return create_gemini_model(load_agent_llm_config())
