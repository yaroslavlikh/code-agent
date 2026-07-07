from pathlib import Path

from agent.llm.client import create_orchestrator_model

from .schema import OrchestratorDecision, OrchestratorRequest

PROMPT_PATH = (Path(__file__).resolve().parents[1] / "prompts" / "orchestrator.md").resolve()
PROMPT = PROMPT_PATH.read_text(encoding="utf-8")


def classify_request(request: OrchestratorRequest) -> OrchestratorDecision:
    model = create_orchestrator_model()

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
    if text.startswith("```json"):
        return text.removeprefix("```json").removesuffix("```").strip()
    if text.startswith("```"):
        return text.removeprefix("```").removesuffix("```").strip()
    return text
