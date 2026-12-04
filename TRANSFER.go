package main

import "fmt"

func transferMoney() {
	var receiverAccount string
	var amount float64

	fmt.Print("Enter receiver account number: ")
	fmt.Scan(&receiverAccount)

	fmt.Print("Enter amount to transfer: ")
	fmt.Scan(&amount)

	// Level 4 Validation
	if amount <= 0 {
		fmt.Println("Error: Invalid transfer amount! Amount must be greater than zero.")
		return
	}
	if amount > balance {
		fmt.Println("Error: Insufficient balance! Transfer canceled.")
		return
	}

	balance -= amount
	lastOp = "Transfer"
	lastReceiver = receiverAccount
	lastAmount = amount

	fmt.Printf("Successfully transferred %.2f EGP to account %s\n", amount, receiverAccount)
	fmt.Printf("Updated balance: %.2f EGP .\n", balance)
}

// دالة تغيير الرمز السري
func changePIN() {
	var oldPIN, newPIN string

	fmt.Print("Enter your current PIN: ")
	fmt.Scan(&oldPIN)

	if oldPIN != currentPIN {
		fmt.Println("Error: Incorrect current PIN!")
		return
	}

	fmt.Print("Enter new 4-digit PIN: ")
	fmt.Scan(&newPIN)

	if len(newPIN) != 4 {
		fmt.Println("Error: PIN must be exactly 4 digits!")
		return
	}

	for _, ch := range newPIN {
		if ch < '0' || ch > '9' {
			fmt.Println("Error: PIN must contain only digits!")
			return
		}
	}

	currentPIN = newPIN
	fmt.Println("PIN changed successfully! Use your new PIN for future logins.")
}
