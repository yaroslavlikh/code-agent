PYTHON := python3
VENV := .venv
VENV_PYTHON := $(VENV)/bin/python

.PHONY: backend install install-go install-python install-extension lint lint-go lint-python lint-extension format format-go format-python lint-and-format run-agent test test-python package-extension

backend:
	@$(MAKE) -C backend

install: install-python install-go

install-python:
	@$(PYTHON) -m venv $(VENV)
	@$(VENV_PYTHON) -m pip install --upgrade pip
	@$(VENV_PYTHON) -m pip install -r requirements.txt

install-go:
	@go mod download

install-extension:
	@npm --prefix extension install

lint: lint-go lint-python

lint-go:
	@files=$$(gofmt -l backend); if [ -n "$$files" ]; then echo "$$files"; exit 1; fi
	@go test ./...

lint-python:
	@$(VENV_PYTHON) -m ruff check agent tests
	@$(VENV_PYTHON) -m ruff format --check agent tests

lint-extension:
	@npm --prefix extension run check

format: format-go format-python

format-go:
	@gofmt -w backend

format-python:
	@$(VENV_PYTHON) -m ruff check --fix agent tests
	@$(VENV_PYTHON) -m ruff format agent tests

lint-and-format: format lint

run-agent:
	@$(VENV_PYTHON) -m agent.cli .

test: test-python

test-python:
	@$(VENV_PYTHON) -m pytest

package-extension:
	@npm --prefix extension run package
