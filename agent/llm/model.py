from typing import Protocol


class LLMResponse(Protocol):
    text: str | None


class LLMModel(Protocol):
    def generate_content(self, contents: str) -> LLMResponse: ...
