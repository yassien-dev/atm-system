package main

import (
	"fmt"
)


func Authenticate() bool {
	attempts := 0
	const maxAttempts = 3

	for attempts < maxAttempts {
		var inputPIN string
		fmt.Print("Enter PIN: ")
		fmt.Scan(&inputPIN)

		if inputPIN == currentPIN {
			fmt.Println("\nLogin successful!")
			return true
		}

		attempts++
		remaining := maxAttempts - attempts
		if remaining > 0 {
			fmt.Printf("Invalid PIN! Remaining attempts: %d\n", remaining)
		}
	}

	fmt.Println("\nAccount locked! Too many incorrect PIN attempts.")
	return false
}