// test-driven-calculator/calculator/operations.go
package calculator

import (
	"errors"
	"math"
)

// Add returns the sum of two numbers
func Add(a, b float64) (float64, error) {
	return a + b, nil
}

// Subtract returns the difference of two numbers (a - b)
func Subtract(a, b float64) (float64, error) {
	return a - b, nil
}

// Multiply returns the product of two numbers
func Multiply(a, b float64) (float64, error) {
	return a * b, nil
}

// Divide returns the quotient of two numbers (a / b)
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// Power returns a raised to the power of b
func Power(a, b float64) (float64, error) {
	return math.Pow(a, b), nil
}

// SquareRoot returns the square root of a number
func SquareRoot(a float64) (float64, error) {
	if a < 0 {
		return 0, errors.New("square root of negative number")
	}
	return math.Sqrt(a), nil
}

// Average returns the mean of a slice of numbers
func Average(numbers []float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, errors.New("empty slice")
	}

	var sum float64
	for _, num := range numbers {
		sum += num
	}
	return sum / float64(len(numbers)), nil
}

// Max returns the maximum value from a slice of numbers
func Max(numbers []float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, errors.New("empty slice")
	}

	max := numbers[0]
	for _, num := range numbers {
		if num > max {
			max = num
		}
	}
	return max, nil
}

// Min returns the minimum value from a slice of numbers
func Min(numbers []float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, errors.New("empty slice")
	}

	min := numbers[0]
	for _, num := range numbers {
		if num < min {
			min = num
		}
	}
	return min, nil
}
