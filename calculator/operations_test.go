// test-driven-calculator/calculator/operations_test.go
package calculator

import (
	"testing"
)

// TestAdd tests the Add function with table-driven tests
func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive numbers", 2, 3, 5},
		{"negative numbers", -2, -3, -5},
		{"mixed signs", -2, 5, 3},
		{"zero", 0, 0, 0},
		{"decimal numbers", 2.5, 3.1, 5.6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Add(tt.a, tt.b)
			if err != nil {
				t.Errorf("Add(%v, %v) unexpected error: %v", tt.a, tt.b, err)
			}
			if !floatEquals(result, tt.expected) {
				t.Errorf("Add(%v, %v) = %v, want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// TestSubtract tests the Subtract function
func TestSubtract(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive result", 5, 3, 2},
		{"negative result", 3, 5, -2},
		{"zero result", 5, 5, 0},
		{"negative numbers", -3, -5, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Subtract(tt.a, tt.b)
			if err != nil {
				t.Errorf("Subtract(%v, %v) unexpected error: %v", tt.a, tt.b, err)
			}
			if !floatEquals(result, tt.expected) {
				t.Errorf("Subtract(%v, %v) = %v, want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// TestMultiply tests the Multiply function
func TestMultiply(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive numbers", 2, 3, 6},
		{"with zero", 5, 0, 0},
		{"negative numbers", -2, 3, -6},
		{"two negatives", -2, -3, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Multiply(tt.a, tt.b)
			if err != nil {
				t.Errorf("Multiply(%v, %v) unexpected error: %v", tt.a, tt.b, err)
			}
			if !floatEquals(result, tt.expected) {
				t.Errorf("Multiply(%v, %v) = %v, want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// TestDivide tests the Divide function
func TestDivide(t *testing.T) {
	tests := []struct {
		name        string
		a, b        float64
		expected    float64
		expectError bool
	}{
		{"normal division", 6, 3, 2, false},
		{"division by zero", 6, 0, 0, true},
		{"decimal result", 5, 2, 2.5, false},
		{"negative division", -6, 3, -2, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Divide(tt.a, tt.b)

			if tt.expectError {
				if err == nil {
					t.Errorf("Divide(%v, %v) expected error, got nil", tt.a, tt.b)
				}
			} else {
				if err != nil {
					t.Errorf("Divide(%v, %v) unexpected error: %v", tt.a, tt.b, err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("Divide(%v, %v) = %v, want %v", tt.a, tt.b, result, tt.expected)
				}
			}
		})
	}
}

// TestPower tests the Power function
func TestPower(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive exponent", 2, 3, 8},
		{"zero exponent", 5, 0, 1},
		{"negative exponent", 2, -1, 0.5},
		{"fractional exponent", 4, 0.5, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Power(tt.a, tt.b)
			if err != nil {
				t.Errorf("Power(%v, %v) unexpected error: %v", tt.a, tt.b, err)
			}
			if !floatEquals(result, tt.expected) {
				t.Errorf("Power(%v, %v) = %v, want %v", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

// TestSquareRoot tests the SquareRoot function
func TestSquareRoot(t *testing.T) {
	tests := []struct {
		name        string
		a           float64
		expected    float64
		expectError bool
	}{
		{"positive number", 4, 2, false},
		{"perfect square", 9, 3, false},
		{"decimal square", 2.25, 1.5, false},
		{"negative number", -4, 0, true},
		{"zero", 0, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := SquareRoot(tt.a)

			if tt.expectError {
				if err == nil {
					t.Errorf("SquareRoot(%v) expected error, got nil", tt.a)
				}
			} else {
				if err != nil {
					t.Errorf("SquareRoot(%v) unexpected error: %v", tt.a, err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("SquareRoot(%v) = %v, want %v", tt.a, result, tt.expected)
				}
			}
		})
	}
}

// TestAverage tests the Average function
func TestAverage(t *testing.T) {
	tests := []struct {
		name        string
		numbers     []float64
		expected    float64
		expectError bool
	}{
		{"positive numbers", []float64{1, 2, 3, 4, 5}, 3, false},
		{"single number", []float64{5}, 5, false},
		{"empty slice", []float64{}, 0, true},
		{"negative numbers", []float64{-1, -2, -3}, -2, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Average(tt.numbers)

			if tt.expectError {
				if err == nil {
					t.Errorf("Average(%v) expected error, got nil", tt.numbers)
				}
			} else {
				if err != nil {
					t.Errorf("Average(%v) unexpected error: %v", tt.numbers, err)
				}
				if !floatEquals(result, tt.expected) {
					t.Errorf("Average(%v) = %v, want %v", tt.numbers, result, tt.expected)
				}
			}
		})
	}
}
