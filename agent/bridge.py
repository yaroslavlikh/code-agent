import json
import sys
from dataclasses import asdict
from pathlib import Path

from pydantic import BaseModel, Field

from agent.runner import AgentResult, AgentRunner


class BridgeRequest(BaseModel):
    id: str = Field(min_length=1)
    type: str = Field(min_length=1)
    message: str | None = None
    selected_file: str | None = None
    request_id: str | None = None


class AgentBridge:
    def __init__(self, workspace: str | Path, runner: AgentRunner | None = None):
        self.runner = runner or AgentRunner(workspace)
        self.pending: dict[str, AgentResult] = {}

    def handle(self, request: BridgeRequest) -> dict:
        if request.type == "process":
            if not request.message:
                raise ValueError("Сообщение не может быть пустым")
            result = self.runner.process(request.message, request.selected_file)
            if result.needs_confirmation:
                self.pending[request.id] = result
            return {"id": request.id, "ok": True, "result": asdict(result)}

        if request.type == "apply":
            result = self._take_pending(request.request_id)
            self.runner.apply(result)
            return {"id": request.id, "ok": True, "applied_path": result.path}

        if request.type == "reject":
            result = self._take_pending(request.request_id)
            return {"id": request.id, "ok": True, "rejected_path": result.path}

        raise ValueError(f"Неизвестный тип команды: {request.type}")

    def _take_pending(self, request_id: str | None) -> AgentResult:
        if not request_id or request_id not in self.pending:
            raise ValueError("Подготовленное изменение не найдено")
        return self.pending.pop(request_id)


def write_response(response: dict) -> None:
    print(json.dumps(response, ensure_ascii=False), flush=True)


def main() -> None:
    if len(sys.argv) != 2:
        raise SystemExit("Использование: python -m agent.bridge <workspace>")

    bridge = AgentBridge(sys.argv[1])
    for line in sys.stdin:
        try:
            request = BridgeRequest.model_validate_json(line)
            write_response(bridge.handle(request))
        except Exception as exc:
            request_id = locals().get("request")
            write_response(
                {
                    "id": getattr(request_id, "id", None),
                    "ok": False,
                    "error": str(exc),
                }
            )


if __name__ == "__main__":
    main()
