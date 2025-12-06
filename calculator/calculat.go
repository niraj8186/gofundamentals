package main

import (
	"fmt"
)


func add(a, b float64) float64 {
	return a + b
}

func subtract(a, b float64) float64 {
	return a - b
}

func multiply(a, b float64) float64 {
	return a * b
}

func divide(a, b float64) float64 {
	return a / b
}

func main() {

	
	for {
		fmt.Println("\n--- Calculator ---")
		fmt.Println("1. Add")
		fmt.Println("2. Subtract")
		fmt.Println("3. Multiply")
		fmt.Println("4. Divide")
		fmt.Println("5. Exit")

		var choice int
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)

		if choice == 5 {
			fmt.Println("Calculator Closed.")
			break 
		}

		var num1, num2 float64
		fmt.Print("Enter first number: ")
		fmt.Scan(&num1)

		fmt.Print("Enter second number: ")
		fmt.Scan(&num2)

		switch choice {
		case 1:
			fmt.Println("Result:", add(num1, num2))
		case 2:
			fmt.Println("Result:", subtract(num1, num2))
		case 3:
			fmt.Println("Result:", multiply(num1, num2))
		case 4:
			if num2 == 0 {
				fmt.Println("Error: Cannot divide by zero!")
			} else {
				fmt.Println("Result:", divide(num1, num2))
			}
		default:
			fmt.Println("Invalid choice! Try again.")
		}
	}
}
