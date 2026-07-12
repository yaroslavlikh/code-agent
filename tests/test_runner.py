import json
from pathlib import Path
from types import SimpleNamespace

import pytest

from agent.runner import AgentRunner


class FakeModel:
    def __init__(self, *responses: dict):
        self.responses = list(responses)

    def generate_content(self, contents: str):
        return SimpleNamespace(text=json.dumps(self.responses.pop(0), ensure_ascii=False))


def decision(request_type: str, target_files: list[str] | None = None) -> dict:
    return {
        "request_type": request_type,
        "requires_files": request_type in {"explain_file", "edit_file"},
        "target_files": target_files or [],
        "needs_confirmation": request_type in {"create_file", "edit_file"},
        "reason": None,
    }


def test_chat(tmp_path: Path) -> None:
    model = FakeModel(decision("chat"), {"answer": "Привет"})

    result = AgentRunner(tmp_path, model=model).process("Привет")

    assert result.answer == "Привет"
    assert not result.needs_confirmation


def test_explain_file(tmp_path: Path) -> None:
    (tmp_path / "main.py").write_text("print('hello')\n", encoding="utf-8")
    model = FakeModel(
        decision("explain_file", ["main.py"]),
        {"answer": "Файл выводит приветствие"},
    )

    result = AgentRunner(tmp_path, model=model).process("Объясни main.py")

    assert result.path == "main.py"
    assert result.answer == "Файл выводит приветствие"


def test_create_file_only_after_apply(tmp_path: Path) -> None:
    model = FakeModel(
        decision("create_file", ["new.py"]),
        {"path": "new.py", "content": "value = 1\n", "explanation": "Создан файл"},
    )
    runner = AgentRunner(tmp_path, model=model)

    result = runner.process("Создай new.py")

    assert not (tmp_path / "new.py").exists()
    runner.apply(result)
    assert (tmp_path / "new.py").read_text(encoding="utf-8") == "value = 1\n"


def test_edit_file_only_after_apply(tmp_path: Path) -> None:
    path = tmp_path / "main.py"
    path.write_text("value = 1\n", encoding="utf-8")
    model = FakeModel(
        decision("edit_file", ["main.py"]),
        {"path": "main.py", "new_content": "value = 2\n", "explanation": "Изменено"},
    )
    runner = AgentRunner(tmp_path, model=model)

    result = runner.process("Измени main.py")

    assert path.read_text(encoding="utf-8") == "value = 1\n"
    assert "-value = 1" in result.diff
    assert "+value = 2" in result.diff
    runner.apply(result)
    assert path.read_text(encoding="utf-8") == "value = 2\n"


def test_runner_rejects_path_outside_workspace(tmp_path: Path) -> None:
    model = FakeModel(decision("edit_file", ["../secret.txt"]))

    with pytest.raises(ValueError, match="вне workspace"):
        AgentRunner(tmp_path, model=model).process("Измени ../secret.txt")
