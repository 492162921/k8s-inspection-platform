.PHONY: help test test-cover backend-test frontend-build verify

help:
	@echo "Targets:"
	@echo "  make test          - run backend tests"
	@echo "  make test-cover    - backend tests with coverage"
	@echo "  make backend-test  - alias of test"
	@echo "  make frontend-build- build frontend"
	@echo "  make verify        - full quality gate (backend + frontend)"

backend-test test:
	cd backend && go test ./... -count=1

test-cover:
	cd backend && go test ./... -count=1 -coverprofile=coverage.out
	cd backend && go tool cover -func=coverage.out

frontend-build:
	cd frontend && npm run build

verify: backend-test frontend-build
	@echo "All quality gates passed."
