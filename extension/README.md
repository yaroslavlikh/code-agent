# Code Agent

Локальная VS Code-панель для Python-агента этого проекта.

## Подготовка

Из корня `code-agent`:

```bash
make install-python
make install-extension
make package-extension
```

После установки `.vsix` открой корень проекта в VS Code и выбери **Code Agent** в Activity Bar.

Расширение по умолчанию запускает `.venv/bin/python -m agent.bridge`. Другой интерпретатор можно указать через настройку `codeAgent.pythonPath`.
