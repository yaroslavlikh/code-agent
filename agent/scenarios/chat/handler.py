from agent.scenarios.common import call_structured, load_prompt

from .schema import ChatResult

PROMPT = load_prompt("chat.md")


def run_chat(model, message: str) -> ChatResult:
    return call_structured(model, f"{PROMPT}\n\nЗапрос пользователя:\n{message}\n", ChatResult)
