from agent.orchestrator.orchestrator import strip_json_markdown


def test_strips_json_markdown_block() -> None:
    text = '```json\n{"request_type": "chat"}\n```'

    assert strip_json_markdown(text) == '{"request_type": "chat"}'


def test_keeps_plain_json() -> None:
    text = '{"request_type": "chat"}'

    assert strip_json_markdown(text) == text
