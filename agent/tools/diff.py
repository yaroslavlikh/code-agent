from difflib import unified_diff


def build_diff(path: str, old_content: str, new_content: str) -> str:
    return "".join(
        unified_diff(
            old_content.splitlines(keepends=True),
            new_content.splitlines(keepends=True),
            fromfile=f"a/{path}",
            tofile=f"b/{path}",
        )
    )
