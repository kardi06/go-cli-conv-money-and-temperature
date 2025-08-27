# conv — Temperature & Money Converter (CLI)

### Commands
- Temp:  `conv temp --from C --to F --value 37`
- Money: `conv money --from IDR --to USD --amount 1500000`

> **Money precision:** no floats. We parse decimal input into integer cents and convert using rational rates with half‑up rounding. Rates are static for the exercise.

---

### Run directly (without building)
From the project root:

```bash
go run ./cmd/conv temp --from C --to F --value 37
# 98.600000

go run ./cmd/conv money --from IDR --to USD --amount 1500000
# USD 15,000.00   (with example 1 USD = 15,000 IDR)
```

---

### Build & Run
```bash
go build -o conv ./cmd/conv

./conv temp --from C --to F --value 37
# 98.600000

./conv money --from IDR --to USD --amount 1500000
# USD 15,000.00   (with example 1 USD = 15,000 IDR)