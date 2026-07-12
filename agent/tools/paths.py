from pathlib import Path


def resolve_workspace(workspace: str | Path) -> Path:
    workspace_path = Path(workspace).expanduser().resolve()
    if not workspace_path.is_dir():
        raise ValueError(f"Workspace не найден: {workspace_path}")
    return workspace_path


def resolve_workspace_path(workspace: Path, raw_path: str) -> Path:
    if not raw_path.strip():
        raise ValueError("Путь к файлу не указан")

    candidate = (workspace / raw_path).resolve()
    if not candidate.is_relative_to(workspace):
        raise ValueError(f"Путь находится вне workspace: {raw_path}")
    return candidate


def relative_workspace_path(workspace: Path, path: Path) -> str:
    return path.relative_to(workspace).as_posix()
