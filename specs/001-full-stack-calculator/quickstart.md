# Quickstart: validate the calculator end to end

Prerequisites: Go 1.22+ and Node 22+ (or only Docker: `docker compose up --build`, then http://localhost:8080).

## Run

API on port 8080:

```bash
cd backend && go run ./cmd/server
```

UI on port 5173, with `/api` proxied to 8080:

```bash
cd frontend && npm install && npm run dev
```

## Validate

| Scenario | Steps | Expected |
|---|---|---|
| P1 precedence | Press `1 + 2 × 5 =` | `11` |
| P1 exact decimals | Press `0.1 + 0.2 =` | `0.3` |
| P1 rounding | Press `1 ÷ 3 =`, then `C`, `1 ÷ 3 × 3 =` | `0.3333333333`, then `1` |
| P1 continue | Press `1 + 2 =`, then `× 5 =` | `3`, then `15` |
| P1 negatives | Press `3 × − 2 =` | `-6` |
| P1 keyboard | Type `2+3` and Enter; type `-5*2` and Enter | `5`; `-10` |
| P2 division by zero | Press `5 ÷ 0 =` | "Cannot divide by zero"; expression kept |
| P2 incomplete | Press `2 + =` | "Complete the expression"; no request |
| P2 unavailable | Stop the Go server, press `2 + 3 =` | "Service unavailable. Try again." |
| P2 mobile | Narrow the window to 375 px | No horizontal page scroll |
| P4 operations | `2 ^ 10 =`, `√ 16 =`, `3 ˣ√ 8 =`, `15 % of 200 =`, `√ − 4 =` | `1024`, `4`, `2`, `30`, "No real result" |

API checks: run the `curl` examples in [contracts/http-api.md](contracts/http-api.md) and compare
with the expected-output table there.

## Tests and coverage

```bash
cd backend && go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
```

```bash
cd frontend && npm run coverage
```

Targets: see the test plan in [plan.md](plan.md); the committed report is `docs/COVERAGE.md`.
