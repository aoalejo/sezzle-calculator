# Full-Stack Calculator

React + TypeScript frontend and Go REST backend for basic and advanced arithmetic.

> 🚧 Work in progress. Sections below are completed when the assessment is finished.

## Setup

Requirements: Go 1.27+, Node 22+.

```bash
# Backend (port 8080)
cd backend && go run ./cmd/server

# Frontend (port 5173, proxies /api to the backend)
cd frontend && npm install && npm run dev
```

## Tests and coverage

```bash
cd backend && go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
cd frontend && npm run coverage
```

## API

_Endpoints, request/response shapes and `curl` examples._

## Design decisions and assumptions

## AI usage

Built with Claude Code using spec-driven development (GitHub Spec Kit). Every prompt is logged in [`PROMPTS.md`](PROMPTS.md); the process, reviews and agent mistakes caught are in [`docs/AI_USAGE.md`](docs/AI_USAGE.md).
