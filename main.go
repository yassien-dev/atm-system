package main

import (
	"fmt"
)

var (
	currentPIN   = "1234"
	balance      = 2000.0
	customerName = "Ahmed"
	lastOp       = "None"
	lastReceiver = ""
	lastAmount   = 0.0
)

func main() {
	if !Authenticate() {
		return
	}

	for {
		DisplayDashboard()

		var choice int
		fmt.Print("Choose an option: ")
    	_, err := fmt.Scan(&choice)

		if err != nil {
			fmt.Println("Error: Invalid input! Please enter a number between 1 and 6.")
			var discard string
			fmt.Scanln(&discard)
			continue
		}

		switch choice {
		case 1:
			checkBalance()
		case 2:
			deposit()
		case 3:
			withdraw()
		case 4:
			transferMoney()
		case 5:
			changePIN()
		case 6:
			fmt.Println("======================================")
			fmt.Println("Thank you for using Mini ATM. Goodbye!")
			fmt.Println("======================================")
			return
		default:
			fmt.Println("Error: Invalid menu choice! Please select an option between 1 and 6.")
		}
	}
}
