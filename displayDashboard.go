package main

import (
	"fmt"
)

func DisplayDashboard() {
	fmt.Println("======================================")
	fmt.Println("             MINI ATM                 ")
	fmt.Println("======================================")

	fmt.Printf("Welcome, %s\n", customerName)

	if lastOp != "None" {
		fmt.Printf("Last Operation: %s\n", lastOp)
		fmt.Printf("Amount: %.0f\n", lastAmount)

		if lastReceiver != "" {
			fmt.Printf("Receiver: %s\n", lastReceiver)
		}
	}

	fmt.Println("====================================")

	option := []string{
		"Check Balance",
		"Deposit",
		"Withdraw",
		"Transfer Money",
		"Change PIN",
		"Exit",
	}

	for i, v := range option {
		fmt.Printf("%d.  %s\n", i+1, v)
	}

	fmt.Println("\n====================================")
}
