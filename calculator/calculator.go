// test-driven-calculator/calculator/calculator.go
package calculator

// This file serves as the main package file
// All operations are defined in operations.go

// Calculator struct could be used for stateful operations
type Calculator struct {
	Memory float64
}

// New creates a new Calculator instance
func New() *Calculator {
	return &Calculator{Memory: 0}
}

// AddToMemory adds a value to the calculator's memory
func (c *Calculator) AddToMemory(value float64) {
	c.Memory += value
}

// ClearMemory resets the calculator's memory to zero
func (c *Calculator) ClearMemory() {
	c.Memory = 0
}

// GetMemory returns the current memory value
func (c *Calculator) GetMemory() float64 {
	return c.Memory
}
