import argparse
from pathlib import Path

from agent.runner import AgentResult, AgentRunner


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Консольный код-агент")
    parser.add_argument("workspace", nargs="?", default=".", help="Путь к workspace")
    return parser.parse_args()


def print_result(result: AgentResult) -> None:
    if result.answer:
        print(f"\n{result.answer}\n")
        return

    if result.explanation:
        print(f"\n{result.explanation}")
    if result.action == "create_file":
        print(f"\n--- {result.path} ---\n{result.content}")
    elif result.diff:
        print(f"\n{result.diff}")


def confirm_change() -> bool:
    return input("\nПрименить изменение? [y/N]: ").strip().lower() in {"y", "yes", "д", "да"}


def main() -> None:
    args = parse_args()
    runner = AgentRunner(Path(args.workspace))

    print(f"Workspace: {runner.workspace}")
    print("Для выхода введи exit")

    while True:
        try:
            message = input("\ncode-agent> ").strip()
        except (EOFError, KeyboardInterrupt):
            print()
            break

        if message.lower() in {"exit", "quit", "выход"}:
            break
        if not message:
            continue

        try:
            result = runner.process(message)
            print_result(result)
            if result.needs_confirmation:
                if confirm_change():
                    runner.apply(result)
                    print(f"Готово: {result.path}")
                else:
                    print("Изменение отменено")
        except Exception as exc:
            print(f"Ошибка: {exc}")


if __name__ == "__main__":
    main()
