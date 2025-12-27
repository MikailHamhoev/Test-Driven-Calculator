// test-driven-calculator/calculator/calculator_test.go
package calculator

import (
	"fmt"
	"math"
	"testing"
)

// TestCalculatorMemory tests the Calculator struct methods
func TestCalculatorMemory(t *testing.T) {
	calc := New()

	// Test initial memory is zero
	if calc.GetMemory() != 0 {
		t.Errorf("New calculator memory should be 0, got %v", calc.GetMemory())
	}

	// Test AddToMemory
	calc.AddToMemory(5)
	if !floatEquals(calc.GetMemory(), 5) {
		t.Errorf("Memory should be 5 after AddToMemory(5), got %v", calc.GetMemory())
	}

	calc.AddToMemory(3.5)
	if !floatEquals(calc.GetMemory(), 8.5) {
		t.Errorf("Memory should be 8.5 after AddToMemory(3.5), got %v", calc.GetMemory())
	}

	// Test ClearMemory
	calc.ClearMemory()
	if calc.GetMemory() != 0 {
		t.Errorf("Memory should be 0 after ClearMemory, got %v", calc.GetMemory())
	}
}

// Benchmark tests for performance
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(2.5, 3.7)
	}
}

func BenchmarkMultiply(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Multiply(2.5, 3.7)
	}
}

func BenchmarkPower(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Power(2.5, 3.0)
	}
}

// Helper function to compare floats with tolerance (used in operations_test.go)
func floatEquals(a, b float64) bool {
	const tolerance = 1e-9
	return math.Abs(a-b) < tolerance
}

// Example tests (these appear in documentation)
func ExampleAdd() {
	result, _ := Add(2, 3)
	fmt.Println(result)
	// Output: 5
}

func ExampleDivide() {
	result, err := Divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err.Error())
	} else {
		fmt.Println(result)
	}
	// Output: 5
}
