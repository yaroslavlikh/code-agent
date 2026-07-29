from dataclasses import dataclass
from pathlib import Path
from typing import Literal

from agent.llm.client import create_agent_model
from agent.llm.model import LLMModel
from agent.orchestrator.orchestrator import classify_request
from agent.orchestrator.schema import OrchestratorRequest
from agent.scenarios.chat.handler import run_chat
from agent.scenarios.create_file.handler import run_create_file
from agent.scenarios.edit_file.handler import run_edit_file
from agent.scenarios.explain_file.handler import run_explain_file
from agent.tools.diff import build_diff
from agent.tools.files import create_text_file, read_text_file, replace_text_file
from agent.tools.paths import relative_workspace_path, resolve_workspace, resolve_workspace_path


@dataclass(frozen=True)
class AgentResult:
    action: Literal["chat", "create_file", "edit_file"]
    answer: str | None = None
    path: str | None = None
    content: str | None = None
    diff: str | None = None
    explanation: str | None = None

    @property
    def needs_confirmation(self) -> bool:
        return self.action in {"create_file", "edit_file"}


class AgentRunner:
    def __init__(self, workspace: str | Path, model: LLMModel | None = None):
        self.workspace = resolve_workspace(workspace)
        self.model = model or create_agent_model()

    def process(self, message: str, selected_file: str | None = None) -> AgentResult:
        request = OrchestratorRequest(message=message, selected_file=selected_file)
        decision = classify_request(request, model=self.model)

        if decision.request_type == "error":
            raise ValueError(decision.reason or "Не удалось определить сценарий запроса")
        if decision.request_type == "chat":
            result = run_chat(self.model, message)
            return AgentResult(action="chat", answer=result.answer)

        target = self._target_path(decision.target_files, selected_file)
        absolute_path = resolve_workspace_path(self.workspace, target)
        normalized_path = relative_workspace_path(self.workspace, absolute_path)

        if decision.request_type == "explain_file":
            content = read_text_file(absolute_path)
            result = run_explain_file(self.model, message, normalized_path, content)
            return AgentResult(action="chat", answer=result.answer, path=normalized_path)

        if decision.request_type == "create_file":
            if absolute_path.exists():
                raise FileExistsError(f"Файл уже существует: {normalized_path}")
            result = run_create_file(self.model, message, normalized_path)
            self._ensure_same_path(normalized_path, result.path)
            return AgentResult(
                action="create_file",
                path=normalized_path,
                content=result.content,
                explanation=result.explanation,
            )

        old_content = read_text_file(absolute_path)
        result = run_edit_file(self.model, message, normalized_path, old_content)
        self._ensure_same_path(normalized_path, result.path)
        return AgentResult(
            action="edit_file",
            path=normalized_path,
            content=result.new_content,
            diff=build_diff(normalized_path, old_content, result.new_content),
            explanation=result.explanation,
        )

    def apply(self, result: AgentResult) -> None:
        if not result.needs_confirmation or result.path is None or result.content is None:
            raise ValueError("В результате нет изменения для применения")

        absolute_path = resolve_workspace_path(self.workspace, result.path)
        if result.action == "create_file":
            create_text_file(absolute_path, result.content)
        else:
            replace_text_file(absolute_path, result.content)

    @staticmethod
    def _target_path(target_files: list[str], selected_file: str | None) -> str:
        if target_files:
            return target_files[0]
        if selected_file:
            return selected_file
        raise ValueError("Укажи путь к файлу в запросе")

    @staticmethod
    def _ensure_same_path(expected: str, actual: str) -> None:
        if Path(actual).as_posix() != expected:
            raise ValueError(f"LLM изменила путь файла: ожидался {expected}, получен {actual}")
