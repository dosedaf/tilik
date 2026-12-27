SHELL := /bin/bash

GO ?= go
RUFF ?= .venv/bin/ruff
TRANSFORM_DIR := transformation
TRANSFORM_PYTHON := $(TRANSFORM_DIR)/.venv/bin/python

.PHONY: check check-go check-py

check: check-go check-py

check-go:
	cd ingestion && $(GO) vet ./...
	cd ingestion && $(GO) test ./...

check-py:
	cd $(TRANSFORM_DIR) && .venv/bin/python -m unittest discover -s tests -v
	cd $(TRANSFORM_DIR) && .venv/bin/python -m mypy
	$(RUFF) check .
