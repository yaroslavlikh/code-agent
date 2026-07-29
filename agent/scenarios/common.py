from pathlib import Path

from pydantic import BaseModel

from agent.llm.model import LLMModel
from agent.orchestrator.orchestrator import strip_json_markdown

AGENT_PATH = Path(__file__).resolve().parent.parent
PROMPTS_PATH = (AGENT_PATH / "prompts").resolve()


def load_prompt(name: str) -> str:
    return (PROMPTS_PATH / name).read_text(encoding="utf-8")


def call_structured(model: LLMModel, prompt: str, schema: type[BaseModel]):
    response = model.generate_content(contents=prompt)
    response_text = getattr(response, "text", None)
    if not response_text:
        raise ValueError("LLM вернула пустой ответ")
    return schema.model_validate_json(strip_json_markdown(response_text))
