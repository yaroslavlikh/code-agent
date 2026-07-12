from agent.scenarios.common import call_structured, load_prompt

from .schema import EditFileResult

PROMPT = load_prompt("edit_file.md")


def run_edit_file(model, message: str, path: str, content: str) -> EditFileResult:
    prompt = (
        f"{PROMPT}\n\nЗапрос пользователя:\n{message}\n\n"
        f"Путь изменяемого файла:\n{path}\n\nТекущее содержимое:\n```\n{content}\n```\n"
    )
    return call_structured(model, prompt, EditFileResult)
