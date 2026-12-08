# Quickstart: validate the calculator end to end

Prerequisites: Go 1.22+ and Node 22+ (or only Docker, for P3).

## Run

```bash
cd backend && go run ./cmd/server          # API on :8080
```

```bash
cd frontend && npm install && npm run dev  # UI on :5173, /api proxied to :8080
```

With Docker (P3):

```bash
docker compose up --build                  # UI and API on :8080
```

## Validate

| Scenario | Steps | Expected |
|---|---|---|
| P1 precedence | Press `1 + 2 × 5 =` | `11` |
| P1 exact decimals | Press `0.1 + 0.2 =` | `0.3` |
| P1 rounding | Press `1 ÷ 3 =`, then `C`, `1 ÷ 3 × 3 =` | `0.3333333333`, then `1` |
| P1 continue | Press `1 + 2 =`, then `× 5 =` | `3`, then `15` |
| P1 keyboard | Type `2+3` and Enter | `5` |
| P2 division by zero | Press `5 ÷ 0 =` | "Cannot divide by zero"; expression kept |
| P2 incomplete | Press `2 + =` | "Complete the expression"; no request |
| P2 unavailable | Stop the Go server, press `2 + 3 =` | "Service unavailable. Try again." |
| P2 mobile | Narrow the window to 375 px | No horizontal page scroll |
| P4 operations | `2 ^ 10 =`, `√ 16 =`, `3 ˣ√ 8 =`, `15 % of 200 =` | `1024`, `4`, `2`, `30` |

API checks: run the `curl` examples in [contracts/http-api.md](contracts/http-api.md); each response
must match the comment under it.

## Tests and coverage

```bash
cd backend && go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
```

```bash
cd frontend && npm run coverage
```

Targets: see the test plan in [plan.md](plan.md).
