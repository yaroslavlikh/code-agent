from agent.scenarios.common import call_structured, load_prompt

from .schema import CreateFileResult

PROMPT = load_prompt("create_file.md")


def run_create_file(model, message: str, path: str) -> CreateFileResult:
    prompt = f"{PROMPT}\n\nЗапрос пользователя:\n{message}\n\nПуть нового файла:\n{path}\n"
    return call_structured(model, prompt, CreateFileResult)
