from pathlib import Path


def read_text_file(path: Path) -> str:
    if not path.is_file():
        raise FileNotFoundError(f"Файл не найден: {path}")
    return path.read_text(encoding="utf-8")


def create_text_file(path: Path, content: str) -> None:
    if path.exists():
        raise FileExistsError(f"Файл уже существует: {path}")
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8")


def replace_text_file(path: Path, content: str) -> None:
    if not path.is_file():
        raise FileNotFoundError(f"Файл не найден: {path}")
    path.write_text(content, encoding="utf-8")
