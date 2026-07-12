from agent.scenarios.common import call_structured, load_prompt

from .schema import ExplainFileResult

PROMPT = load_prompt("explain_file.md")


def run_explain_file(model, message: str, path: str, content: str) -> ExplainFileResult:
    prompt = (
        f"{PROMPT}\n\nЗапрос пользователя:\n{message}\n\n"
        f"Путь файла:\n{path}\n\nСодержимое файла:\n```\n{content}\n```\n"
    )
    return call_structured(model, prompt, ExplainFileResult)
