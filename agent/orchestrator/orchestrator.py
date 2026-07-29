import re
from pathlib import Path

from agent.llm.client import create_orchestrator_model
from agent.llm.model import LLMModel

from .schema import OrchestratorDecision, OrchestratorRequest

AGENT_PATH = Path(__file__).resolve().parent.parent
PROMPT_PATH = (AGENT_PATH / "prompts" / "orchestrator.md").resolve()
PROMPT = PROMPT_PATH.read_text(encoding="utf-8")
JSON_MARKDOWN_BLOCK = re.compile(r"\A```(?:json)?\s*(.*?)\s*```\Z", re.IGNORECASE | re.DOTALL)


def classify_request(
    request: OrchestratorRequest, model: LLMModel | None = None
) -> OrchestratorDecision:
    model = model or create_orchestrator_model()

    response = model.generate_content(contents=build_prompt(request))

    response_text = getattr(response, "text", None)
    if not response_text:
        raise ValueError("LLM returned empty orchestrator response")

    return OrchestratorDecision.model_validate_json(strip_json_markdown(response_text))


def build_prompt(request: OrchestratorRequest) -> str:
    selected_file = request.selected_file or "<нет выбранного файла>"

    return (
        f"{PROMPT}\n\nЗапрос пользователя:\n{request.message}\n\nВыбранный файл:\n{selected_file}\n"
    )


def strip_json_markdown(text: str) -> str:
    text = text.strip()
    match = JSON_MARKDOWN_BLOCK.fullmatch(text)
    if match:
        return match.group(1).strip()
    return text
