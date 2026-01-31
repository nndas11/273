# Root Makefile for Week 1 Lab (Go)
# Assumes structure:
#   service-a/cmd/service-a/main.go
#   service-b/cmd/service-b/main.go

SHELL := /bin/bash

SERVICE_A_DIR := serviceA
SERVICE_B_DIR := serviceB

SERVICE_A_CMD := ./cmd/
SERVICE_B_CMD := ./cmd/


SERVICE_A_PORT ?= 5001
SERVICE_B_PORT ?= 5002
SERVICE_A_URL  ?= http://localhost:$(SERVICE_A_PORT)

PIDS_DIR := .pids
PID_A := $(PIDS_DIR)/service-a.pid
PID_B := $(PIDS_DIR)/service-b.pid

.PHONY: help run-a run-b run run-bg stop-bg status curl down-a-demo tidy fmt test clean logs

help:
	@echo "Targets:"
	@echo "  make run-a         Run Service A (foreground)"
	@echo "  make run-b         Run Service B (foreground)"
	@echo "  make run           Instructions to run both in two terminals"
	@echo "  make run-bg        Run both in background (stores PIDs + logs)"
	@echo "  make stop-bg       Stop background services"
	@echo "  make status        Show whether background PIDs are running"
	@echo "  make logs          Tail background logs"
	@echo "  make curl          Call Service B: /api/v1/greeting"
	@echo "  make down-a-demo   Stop A (bg) then call B to show 503 handling"
	@echo "  make tidy          go mod tidy for both"
	@echo "  make fmt           gofmt for both"
	@echo "  make test          go test for both"
	@echo "  make clean         Remove PID/log directory"

run-a:
	@echo "Starting Service A on port $(SERVICE_A_PORT)..."
	@cd $(SERVICE_A_DIR) && PORT=$(SERVICE_A_PORT) go run $(SERVICE_A_CMD)

run-b:
	@echo "Starting Service B on port $(SERVICE_B_PORT) (calling A at $(SERVICE_A_URL))..."
	@cd $(SERVICE_B_DIR) && PORT=$(SERVICE_B_PORT) SERVICE_A_BASE_URL=$(SERVICE_A_URL) go run $(SERVICE_B_CMD)

run:
	@echo "Run both services in two terminals:"
	@echo "  Terminal 1: make run-a"
	@echo "  Terminal 2: make run-b"
	@echo "Then test: make curl"

run-bg:
	@mkdir -p $(PIDS_DIR)
	@echo "Starting Service A in background..."
	@cd $(SERVICE_A_DIR) && PORT=$(SERVICE_A_PORT) nohup go run $(SERVICE_A_CMD) > ../$(PIDS_DIR)/service-a.log 2>&1 & echo $$! > ../$(PID_A)
	@sleep 0.3
	@echo "Starting Service B in background..."
	@cd $(SERVICE_B_DIR) && PORT=$(SERVICE_B_PORT) SERVICE_A_BASE_URL=$(SERVICE_A_URL) nohup go run $(SERVICE_B_CMD) > ../$(PIDS_DIR)/service-b.log 2>&1 & echo $$! > ../$(PID_B)
	@echo "Done."
	@echo "Logs: $(PIDS_DIR)/service-a.log and $(PIDS_DIR)/service-b.log"

stop-bg:
	@echo "Stopping background services (if running)..."
	@if [ -f $(PID_B) ]; then pid=$$(cat $(PID_B)); if kill -0 $$pid >/dev/null 2>&1; then echo "Stopping B (pid=$$pid)"; kill $$pid; fi; rm -f $(PID_B); else echo "No B pid file"; fi
	@if [ -f $(PID_A) ]; then pid=$$(cat $(PID_A)); if kill -0 $$pid >/dev/null 2>&1; then echo "Stopping A (pid=$$pid)"; kill $$pid; fi; rm -f $(PID_A); else echo "No A pid file"; fi

status:
	@if [ -f $(PID_A) ]; then pid=$$(cat $(PID_A)); if kill -0 $$pid >/dev/null 2>&1; then echo "A running (pid=$$pid)"; else echo "A NOT running (pid=$$pid)"; fi; else echo "A pid file not found"; fi
	@if [ -f $(PID_B) ]; then pid=$$(cat $(PID_B)); if kill -0 $$pid >/dev/null 2>&1; then echo "B running (pid=$$pid)"; else echo "B NOT running (pid=$$pid)"; fi; else echo "B pid file not found"; fi

logs:
	@echo "Tailing logs (Ctrl+C to stop)..."
	@tail -n 200 -f $(PIDS_DIR)/service-a.log $(PIDS_DIR)/service-b.log

curl:
	@echo "Calling Service B /api/v1/greeting ..."
	@curl -sS http://localhost:$(SERVICE_B_PORT)/api/v1/greeting | cat
	@echo

down-a-demo:
	@echo "Demo: stop A (background) then call B (should return 503)..."
	@if [ -f $(PID_A) ]; then pid=$$(cat $(PID_A)); if kill -0 $$pid >/dev/null 2>&1; then echo "Stopping A (pid=$$pid)"; kill $$pid; fi; rm -f $(PID_A); else echo "No A pid file. Start with: make run-bg"; fi
	@echo "Calling B..."
	@curl -i http://localhost:$(SERVICE_B_PORT)/api/v1/greeting | cat
	@echo

tidy:
	@cd $(SERVICE_A_DIR) && go mod tidy
	@cd $(SERVICE_B_DIR) && go mod tidy

fmt:
	@cd $(SERVICE_A_DIR) && gofmt -w .
	@cd $(SERVICE_B_DIR) && gofmt -w .

test:
	@cd $(SERVICE_A_DIR) && go test ./...
	@cd $(SERVICE_B_DIR) && go test ./...

clean:
	@rm -rf $(PIDS_DIR)
	@echo "Removed $(PIDS_DIR)"