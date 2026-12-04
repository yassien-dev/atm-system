package main

import "fmt"

// عرض الرصيد الحالي
func checkBalance() {
	fmt.Printf("\nYour current balance is: %.2f EGP\n", balance)
}

// دالة الإيداع
func deposit() {
	var amount float64
	fmt.Print("Enter amount to deposit: ")
	fmt.Scan(&amount)

	// Level 4 Validation
	if amount <= 0 {
		fmt.Println("Error: Invalid deposit amount! Amount must be greater than zero.")
		return
	}

	balance += amount
	lastOp = "Deposit"
	lastReceiver = ""
	lastAmount = amount

	fmt.Printf("Successfully deposited %.2f EGP. Updated balance: %.2f EGP\n", amount, balance)
}

// دالة السحب
func withdraw() {
	var amount float64
	fmt.Print("Enter amount to withdraw: ")
	fmt.Scan(&amount)

	// Level 4 Validation
	if amount <= 0 {
		fmt.Println("Error: Invalid withdrawal amount! Amount must be greater than zero.")
		return
	}
	if amount > balance {
		fmt.Println("Error: Insufficient balance for this transaction!")
		return
	}

	balance -= amount
	lastOp = "Withdraw"
	lastReceiver = ""
	lastAmount = amount

	fmt.Printf("Successfully withdrew %.2f EGP. Remaining balance: %.2f EGP\n", amount, balance)
}
