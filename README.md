# Test-Driven Calculator

A mathematical calculator developed using test-driven development with 100% test coverage.

## Skills
Table-driven tests, benchmarks, test coverage, error handling, CLI interface

## Features
- 100% test coverage  
- Table-driven unit tests  
- Performance benchmarks  
- Robust error handling (division by zero, negative square roots)  
- CLI for real-world use  

## Operations
- **Basic**: Add, Subtract, Multiply, Divide  
- **Advanced**: Power, Square Root  
- **Statistics**: Average, Min, Max  

## Testing
```bash
go test ./...                    # Run all tests
go test -cover ./...             # With coverage
go test -bench=. ./...           # Run benchmarks
go test -v ./...                 # Verbose output
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out # View coverage report
```

## CLI Usage
```bash
calculator -op=add -a=5 -b=3
calculator -op=sub -a=10 -b=4
calculator -op=mul -a=7 -b=6
calculator -op=div -a=15 -b=3
calculator -op=pow -a=2 -b=3
calculator -op=sqrt -a=25
```

## Structure
```
calculator/
├── operations.go      # Core functions
├── operations_test.go # Table-driven tests
├── calculator.go      # Calculator struct
└── calculator_test.go # Benchmarks & examples
main.go                # CLI entry point
```

## Dependencies
Pure Go standard library — no external dependencies.

MIT License