# ATM System

A command-line ATM simulator in Go with PIN login, deposits, withdrawals and transfers.

## Features

- PIN login with 3 attempts before the account is locked
- Dashboard menu that shows the last operation (type, amount, receiver)
- Check balance (EGP)
- Deposit and withdraw, rejecting zero or negative amounts and overdrafts
- Transfer money to another account number
- Change PIN: checks the current PIN, and the new PIN must be exactly 4 digits
- Handles non-numeric menu input without crashing

## How to run

Requires Go.

```bash
go run .
```

The demo account starts with a balance of 2000 EGP and the PIN `1234`.

## Credits

Built in Go with my team during the 01 Talent Piscine (Sep–Oct 2026), NextEra Education, Egypt.
