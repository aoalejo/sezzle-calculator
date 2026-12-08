# Coverage report

Generated on 2026-12-08 from `main` at commit `873cb8d` (everything merged: P1–P4, the final review fixes and the preview).

## Summary

| Layer | Scope | Statements / lines |
|---|---|---|
| Go | `internal/calc` | 98.3 % |
| Go | `internal/httpapi` | 94.2 % |
| Go | `cmd/server` | 84.5 % (only `main` itself is not run by tests) |
| Go | total | 94.6 % |
| Frontend | all files (304 tests) | 100 % lines, 97.45 % branches |
| Frontend | `src/calculator` | 100 % lines, 100 % branches |
| Frontend | `src/api` | 100 % lines, 93.93 % branches |
| Frontend | `src/components` | 100 % lines, 94.79 % branches |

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
cmd/server/main.go:21:		main			0.0%
cmd/server/main.go:30:		run			100.0%
cmd/server/main.go:52:		serve			80.0%
cmd/server/main.go:79:		newHandler		100.0%
cmd/server/main.go:107:		Open			86.7%
cmd/server/main.go:129:		envOr			100.0%
internal/calc/errors.go:19:	String			100.0%
internal/calc/errors.go:46:	Error			100.0%
internal/calc/eval.go:19:		Eval			100.0%
internal/calc/eval.go:40:		apply			100.0%
internal/calc/eval.go:86:		approximate		100.0%
internal/calc/expr.go:24:		isExpr			0.0%
internal/calc/expr.go:25:		isExpr			0.0%
internal/calc/expr.go:44:		ParseOp			100.0%
internal/calc/format.go:17:	Format			100.0%
internal/calc/format.go:33:	roundSig		100.0%
internal/calc/format.go:49:	decimalExponent		100.0%
internal/calc/format.go:57:	pow10Rat		100.0%
internal/calc/format.go:65:	roundInteger		100.0%
internal/calc/number.go:23:	ParseNumber		100.0%
internal/calc/number.go:39:	inRange			100.0%
internal/calc/number.go:47:	pow10			100.0%
internal/calc/power.go:21:		power			100.0%
internal/calc/power.go:61:		exactPower		100.0%
internal/calc/power.go:73:		floatPower		81.8%
internal/calc/power.go:92:		nearOne			100.0%
internal/calc/power.go:98:		log10Rat		100.0%
internal/calc/power.go:106:	abs64			100.0%
internal/calc/power.go:113:	outOfRange		100.0%
internal/calc/root.go:17:		root			100.0%
internal/calc/root.go:56:		exactRoot		92.3%
internal/httpapi/decode.go:23:	readBody		100.0%
internal/httpapi/decode.go:40:	decodeExpression	92.3%
internal/httpapi/decode.go:86:	token			75.0%
internal/httpapi/decode.go:94:	key			80.0%
internal/httpapi/decode.go:107:	expression		90.9%
internal/httpapi/decode.go:128:	operation		95.7%
internal/httpapi/decode.go:174:	opName			90.0%
internal/httpapi/decode.go:191:	invalidExpression	100.0%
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
total:										(statements)		94.6%
```

## Frontend (Vitest, v8)

`types.ts` holds only TypeScript types, so it has no runtime statements.

```text
Test Files  10 passed (10)
     Tests  304 passed (304)

------------------|---------|----------|---------|---------|-------------------
File              | % Stmts | % Branch | % Funcs | % Lines | Uncovered Line #s 
------------------|---------|----------|---------|---------|-------------------
All files         |     100 |    97.45 |     100 |     100 |                   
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
 src/components   |     100 |    94.79 |     100 |     100 |                   
  Calculator.tsx  |     100 |    89.79 |     100 |     100 | 71,88-89,94       
  Display.tsx     |     100 |      100 |     100 |     100 |                   
  Keypad.tsx      |     100 |      100 |     100 |     100 |                   
  Spinner.tsx     |     100 |      100 |     100 |     100 |                   
------------------|---------|----------|---------|---------|-------------------
```
