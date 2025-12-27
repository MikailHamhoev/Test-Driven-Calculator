// test-driven-calculator/main.go
package main

import (
	"flag"
	"fmt"
	"os"
	"test-driven-calculator/calculator"
)

func main() {
	// Define CLI flags
	operation := flag.String("op", "", "Operation (add, sub, mul, div, pow, sqrt)")
	a := flag.Float64("a", 0, "First number")
	b := flag.Float64("b", 0, "Second number (for binary operations)")
	flag.Parse()

	// Validate operation
	if *operation == "" {
		fmt.Println("Error: Operation is required")
		fmt.Println("Usage: calculator -op=<operation> -a=<number> [-b=<number>]")
		fmt.Println("Operations: add, sub, mul, div, pow, sqrt")
		os.Exit(1)
	}

	// Perform the requested operation
	var result float64
	var err error

	switch *operation {
	case "add":
		result, err = calculator.Add(*a, *b)
	case "sub":
		result, err = calculator.Subtract(*a, *b)
	case "mul":
		result, err = calculator.Multiply(*a, *b)
	case "div":
		result, err = calculator.Divide(*a, *b)
	case "pow":
		result, err = calculator.Power(*a, *b)
	case "sqrt":
		result, err = calculator.SquareRoot(*a)
	default:
		fmt.Printf("Error: Unknown operation '%s'\n", *operation)
		os.Exit(1)
	}

	// Handle errors
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// Print result
	if *operation == "sqrt" {
		fmt.Printf("sqrt(%.2f) = %.2f\n", *a, result)
	} else {
		fmt.Printf("%.2f %s %.2f = %.2f\n", *a, *operation, *b, result)
	}
}
