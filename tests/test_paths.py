from pathlib import Path

import pytest

from agent.tools.paths import resolve_workspace_path


def test_rejects_path_outside_workspace(tmp_path: Path) -> None:
    with pytest.raises(ValueError, match="вне workspace"):
        resolve_workspace_path(tmp_path, "../secret.txt")


def test_rejects_symlink_outside_workspace(tmp_path: Path) -> None:
    outside = tmp_path.parent / "outside"
    outside.mkdir(exist_ok=True)
    (tmp_path / "link").symlink_to(outside, target_is_directory=True)

    with pytest.raises(ValueError, match="вне workspace"):
        resolve_workspace_path(tmp_path, "link/secret.txt")
