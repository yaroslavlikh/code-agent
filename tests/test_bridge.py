from pathlib import Path

from agent.bridge import AgentBridge, BridgeRequest
from agent.runner import AgentResult


class FakeRunner:
    def __init__(self, result: AgentResult):
        self.result = result
        self.applied: AgentResult | None = None

    def process(self, message: str, selected_file: str | None = None) -> AgentResult:
        return self.result

    def apply(self, result: AgentResult) -> None:
        self.applied = result


def test_bridge_keeps_change_until_apply(tmp_path: Path) -> None:
    result = AgentResult(action="create_file", path="new.py", content="value = 1\n")
    runner = FakeRunner(result)
    bridge = AgentBridge(tmp_path, runner=runner)

    response = bridge.handle(BridgeRequest(id="request-1", type="process", message="Создай"))

    assert response["result"]["path"] == "new.py"
    assert runner.applied is None

    response = bridge.handle(BridgeRequest(id="apply-1", type="apply", request_id="request-1"))

    assert response["applied_path"] == "new.py"
    assert runner.applied == result
