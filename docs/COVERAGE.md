# Coverage report

Generated on 2026-12-08 from `main` at commit `6cb21ad` (all features merged: P1, P2, P3, P4).

## Summary

| Layer | Scope | Statements / lines |
|---|---|---|
| Go | `internal/calc` | 98.3 % |
| Go | `internal/httpapi` | 94.2 % |
| Go | `cmd/server` | 83.8 % (only `main` itself is not run by tests) |
| Go | total | 95.1 % |
| Frontend | all files (284 tests) | 100 % lines, 97.44 % branches |
| Frontend | `src/calculator` | 100 % lines, 100 % branches |
| Frontend | `src/api` | 100 % lines, 93.93 % branches |
| Frontend | `src/components` | 100 % lines, 93.33 % branches |

Targets (plan): Go `calc` ≥ 95 %, `httpapi` ≥ 90 %; frontend ≥ 90 % lines in `src/calculator` and `src/api`, ≥ 85 % overall (enforced in `vite.config.ts`).

Reproduce:

```bash
cd backend && go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
```

```bash
cd frontend && npm run coverage
```

## Go (`go tool cover -func`)

```text
cmd/server/main.go:16:		main			0.0%
cmd/server/main.go:33:		newHandler		100.0%
cmd/server/main.go:61:		Open			86.7%
cmd/server/main.go:83:		envOr			100.0%
internal/calc/errors.go:19:	String			100.0%
internal/calc/errors.go:46:	Error			100.0%
internal/calc/eval.go:19:		Eval			100.0%
internal/calc/eval.go:40:		apply			100.0%
internal/calc/expr.go:24:		isExpr			0.0%
internal/calc/expr.go:25:		isExpr			0.0%
internal/calc/expr.go:44:		ParseOp			100.0%
internal/calc/format.go:17:	Format			100.0%
internal/calc/format.go:33:	roundSig		100.0%
internal/calc/format.go:49:	decimalExponent		100.0%
internal/calc/format.go:57:	pow10Rat		100.0%
internal/calc/format.go:65:	roundInteger		100.0%
internal/calc/number.go:22:	ParseNumber		100.0%
internal/calc/number.go:38:	InRange			100.0%
internal/calc/number.go:46:	pow10			100.0%
internal/calc/power.go:21:		power			100.0%
internal/calc/power.go:61:		exactPower		100.0%
internal/calc/power.go:73:		floatPower		81.8%
internal/calc/power.go:92:		nearOne			100.0%
internal/calc/power.go:98:		log10Rat		100.0%
internal/calc/power.go:106:	abs64			100.0%
internal/calc/power.go:113:	outOfRange		100.0%
internal/calc/root.go:17:		root			100.0%
internal/calc/root.go:56:		exactRoot		92.3%
internal/httpapi/decode.go:21:	readBody		100.0%
internal/httpapi/decode.go:38:	decodeExpression	92.3%
internal/httpapi/decode.go:84:	token			75.0%
internal/httpapi/decode.go:92:	key			80.0%
internal/httpapi/decode.go:105:	expression		90.9%
internal/httpapi/decode.go:126:	operation		95.7%
internal/httpapi/decode.go:172:	opName			90.0%
internal/httpapi/decode.go:189:	invalidExpression	100.0%
internal/httpapi/errors.go:67:	statusFor		100.0%
internal/httpapi/errors.go:74:	newError		100.0%
internal/httpapi/errors.go:80:	fromCalc		100.0%
internal/httpapi/errors.go:106:	writeJSON		100.0%
internal/httpapi/errors.go:117:	writeError		100.0%
internal/httpapi/handler.go:13:	NewHandler		100.0%
internal/httpapi/handler.go:17:	route			100.0%
internal/httpapi/handler.go:28:	handleHealth		100.0%
internal/httpapi/handler.go:38:	handleCalculate		90.9%
internal/httpapi/handler.go:68:	handleNotFound		100.0%
internal/httpapi/middleware.go:13:	recoverJSON		100.0%
total:										(statements)		95.1%
```

## Frontend (Vitest, v8)

`types.ts` holds only TypeScript types, so it has no runtime statements.

```text
 % Coverage report from v8
------------------|---------|----------|---------|---------|-------------------
File              | % Stmts | % Branch | % Funcs | % Lines | Uncovered Line #s
------------------|---------|----------|---------|---------|-------------------
All files         |     100 |    97.44 |     100 |     100 |
 src              |     100 |      100 |     100 |     100 |
  App.tsx         |     100 |      100 |     100 |     100 |
 src/api          |     100 |    93.93 |     100 |     100 |
  calculate.ts    |     100 |     91.3 |     100 |     100 | 16,49
  serialize.ts    |     100 |      100 |     100 |     100 |
  types.ts        |       0 |        0 |       0 |       0 |
 src/calculator   |     100 |      100 |     100 |     100 |
  keypad.ts       |     100 |      100 |     100 |     100 |
  messages.ts     |     100 |      100 |     100 |     100 |
  toExpression.ts |     100 |      100 |     100 |     100 |
  tokens.ts       |     100 |      100 |     100 |     100 |
 src/components   |     100 |    93.33 |     100 |     100 |
  Calculator.tsx  |     100 |    85.71 |     100 |     100 | 57-58,63
  Display.tsx     |     100 |      100 |     100 |     100 |
  Keypad.tsx      |     100 |      100 |     100 |     100 |
  Spinner.tsx     |     100 |      100 |     100 |     100 |
------------------|---------|----------|---------|---------|-------------------
```
