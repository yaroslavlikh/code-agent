.PHONY: backend install install-go install-python lint lint-go lint-python format format-go format-python lint-and-format

backend:
	@$(MAKE) -C backend

install: install-python install-go

install-python:
	@python3 -m pip install -r requirements.txt

install-go:
	@go mod download

lint: lint-go lint-python

lint-go:
	@files=$$(gofmt -l backend); if [ -n "$$files" ]; then echo "$$files"; exit 1; fi
	@go test ./...

lint-python:
	@python3 -m ruff check agent
	@python3 -m ruff format --check agent

format: format-go format-python

format-go:
	@gofmt -w backend

format-python:
	@python3 -m ruff check --fix agent
	@python3 -m ruff format agent

lint-and-format: format lint
