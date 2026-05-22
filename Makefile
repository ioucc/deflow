SHELL := /bin/bash

BACKEND_PORT ?= 8080
FRONTEND_PORT ?= 3000
BACKEND_ADDR ?= :$(BACKEND_PORT)
BACKEND_URL ?= http://127.0.0.1:$(BACKEND_PORT)
FRONTEND_URL ?= http://127.0.0.1:$(FRONTEND_PORT)
DATA_PATH ?= $(abspath data/deflow.store.json)

RUN_DIR := .tmp/run
LOG_DIR := .tmp/logs
BIN_DIR := .tmp/bin
GO_CACHE := $(abspath .tmp/go-build)
BACKEND_PID := $(RUN_DIR)/backend.pid
FRONTEND_PID := $(RUN_DIR)/frontend.pid
BACKEND_LOG := $(LOG_DIR)/backend.log
FRONTEND_LOG := $(LOG_DIR)/frontend.log
BACKEND_BIN := $(BIN_DIR)/deflow-backend

.DEFAULT_GOAL := help

.PHONY: help start stop restart status backend-build backend-start backend-stop frontend-start frontend-stop logs clean-runtime

help:
	@echo "DeFlow local commands"
	@echo ""
	@echo "  make start          Start backend and frontend in the background"
	@echo "  make stop           Stop services started by this Makefile"
	@echo "  make restart        Stop then start both services"
	@echo "  make status         Show service status and URLs"
	@echo "  make logs           Tail backend and frontend logs"
	@echo ""
	@echo "Variables:"
	@echo "  BACKEND_PORT=$(BACKEND_PORT) FRONTEND_PORT=$(FRONTEND_PORT)"
	@echo "  DATA_PATH=$(DATA_PATH)"
	@echo "  DEFLOW_LLM_API_BASE=https://api.openai.com/v1 (optional LLM upstream)"

start: backend-start frontend-start status

stop: frontend-stop backend-stop

restart: stop start

status:
	@printf "backend:  "
	@if [ -f "$(BACKEND_PID)" ] && kill -0 "$$(cat "$(BACKEND_PID)")" 2>/dev/null; then \
		echo "running pid=$$(cat "$(BACKEND_PID)") $(BACKEND_URL)"; \
	else \
		echo "stopped"; \
	fi
	@printf "frontend: "
	@if [ -f "$(FRONTEND_PID)" ] && kill -0 "$$(cat "$(FRONTEND_PID)")" 2>/dev/null; then \
		echo "running pid=$$(cat "$(FRONTEND_PID)") $(FRONTEND_URL)"; \
	else \
		echo "stopped"; \
	fi

$(RUN_DIR) $(LOG_DIR) $(BIN_DIR):
	@mkdir -p "$@"

backend-build: $(BIN_DIR)
	@echo "Building backend..."
	@mkdir -p "$(GO_CACHE)"
	@cd backend && GOCACHE="$(GO_CACHE)" go build -o "../$(BACKEND_BIN)" ./cmd/server

backend-start: $(RUN_DIR) $(LOG_DIR) backend-build
	@if [ -f "$(BACKEND_PID)" ] && kill -0 "$$(cat "$(BACKEND_PID)")" 2>/dev/null; then \
		echo "Backend already running pid=$$(cat "$(BACKEND_PID)")"; \
	else \
		rm -f "$(BACKEND_PID)"; \
		echo "Starting backend on $(BACKEND_URL)"; \
		setsid env HTTP_ADDR="$(BACKEND_ADDR)" DEFLOW_DATA_PATH="$(DATA_PATH)" "$(abspath $(BACKEND_BIN))" >"$(BACKEND_LOG)" 2>&1 & echo $$! >"$(BACKEND_PID)"; \
		pid=$$(cat "$(BACKEND_PID)"); \
		for i in {1..40}; do \
			if ! kill -0 "$$pid" 2>/dev/null; then echo "Backend exited. See $(BACKEND_LOG)"; exit 1; fi; \
			if curl -fsS "$(BACKEND_URL)/healthz" >/dev/null 2>&1; then echo "Backend ready"; exit 0; fi; \
			sleep 0.25; \
		done; \
		echo "Backend did not become ready. See $(BACKEND_LOG)"; \
		exit 1; \
	fi

backend-stop:
	@if [ -f "$(BACKEND_PID)" ]; then \
		pid=$$(cat "$(BACKEND_PID)"); \
		if kill -0 "$$pid" 2>/dev/null; then \
			echo "Stopping backend pid=$$pid"; \
			kill -TERM -$$pid 2>/dev/null || kill -TERM "$$pid" 2>/dev/null || true; \
		else \
			echo "Backend pid file was stale"; \
		fi; \
		rm -f "$(BACKEND_PID)"; \
	else \
		echo "Backend not running"; \
	fi

frontend-start: $(RUN_DIR) $(LOG_DIR)
	@if [ -f "$(FRONTEND_PID)" ] && kill -0 "$$(cat "$(FRONTEND_PID)")" 2>/dev/null; then \
		echo "Frontend already running pid=$$(cat "$(FRONTEND_PID)")"; \
	else \
		rm -f "$(FRONTEND_PID)"; \
		if [ ! -d frontend/node_modules ]; then echo "Installing frontend dependencies..."; cd frontend && npm install; cd ..; fi; \
		echo "Starting frontend on $(FRONTEND_URL)"; \
		setsid bash -lc 'cd frontend && exec npm run dev -- --host 0.0.0.0 --port "$(FRONTEND_PORT)"' >"$(FRONTEND_LOG)" 2>&1 & echo $$! >"$(FRONTEND_PID)"; \
		pid=$$(cat "$(FRONTEND_PID)"); \
		for i in {1..60}; do \
			if ! kill -0 "$$pid" 2>/dev/null; then echo "Frontend exited. See $(FRONTEND_LOG)"; exit 1; fi; \
			if curl -fsS "$(FRONTEND_URL)" >/dev/null 2>&1; then echo "Frontend ready"; exit 0; fi; \
			sleep 0.25; \
		done; \
		echo "Frontend did not become ready. See $(FRONTEND_LOG)"; \
		exit 1; \
	fi

frontend-stop:
	@if [ -f "$(FRONTEND_PID)" ]; then \
		pid=$$(cat "$(FRONTEND_PID)"); \
		if kill -0 "$$pid" 2>/dev/null; then \
			echo "Stopping frontend pid=$$pid"; \
			kill -TERM -$$pid 2>/dev/null || kill -TERM "$$pid" 2>/dev/null || true; \
		else \
			echo "Frontend pid file was stale"; \
		fi; \
		rm -f "$(FRONTEND_PID)"; \
	else \
		echo "Frontend not running"; \
	fi

logs: $(LOG_DIR)
	@tail -n 80 -f "$(BACKEND_LOG)" "$(FRONTEND_LOG)"

clean-runtime: stop
	@rm -rf "$(RUN_DIR)" "$(LOG_DIR)" "$(BIN_DIR)"
