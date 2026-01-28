.PHONY: test coverage fmt lint vet clean help

# Default target
help:
    @echo "GoSchemaEnv - Make targets:"
    @echo ""
    @echo "  make test       - Run all tests with verbose output"
    @echo "  make coverage   - Generate test coverage report (HTML)"
    @echo "  make fmt        - Format code with gofmt"
    @echo "  make lint       - Run golangci-lint"
    @echo "  make vet        - Run go vet"
    @echo "  make clean      - Clean build artifacts"
    @echo "  make help       - Show this help message"

# Run tests
test:
    @echo "Running tests..."
    go test ./... -v -race

# Generate coverage report
coverage:
    @echo "Generating coverage report..."
    go test ./... -v -cover -coverprofile=coverage.out
    go tool cover -html=coverage.out -o coverage.html
    @echo "✓ Coverage report generated: coverage.html"

# Format code
fmt:
    @echo "Formatting code..."
    gofmt -s -w .
    go fmt ./...
    @echo "✓ Code formatted"

# Run linter
lint:
    @echo "Running linter..."
    golangci-lint run ./...

# Run go vet
vet:
    @echo "Running go vet..."
    go vet ./...
    @echo "✓ Go vet passed"

# Clean artifacts
clean:
    @echo "Cleaning artifacts..."
    rm -f coverage.out coverage.html
    go clean -testcache
    @echo "✓ Cleanup complete"

# Run all checks
check: fmt vet lint test
    @echo "✓ All checks passed!"