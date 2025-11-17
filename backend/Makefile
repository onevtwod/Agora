.PHONY: swagger
swagger:
	@echo "Generating Swagger documentation..."
	@swag init -g cmd/server/main.go -o docs --parseDependency --parseInternal
	@echo "Swagger documentation generated successfully!"

.PHONY: run
run:
	@go run cmd/server/main.go

.PHONY: build
build:
	@go build -o bin/server cmd/server/main.go

.PHONY: test
test:
	@echo "Running all tests..."
	@go test ./... -v

.PHONY: test-unit
test-unit:
	@echo "Running unit tests..."
	@go test ./internal/... -v -short

.PHONY: test-integration
test-integration:
	@echo "Running integration tests..."
	@go test ./test/integration/... -v

.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test ./... -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

.PHONY: test-coverage-html
test-coverage-html: test-coverage
	@echo "Opening coverage report..."
	@start coverage.html || open coverage.html || xdg-open coverage.html

.PHONY: test-coverage-text
test-coverage-text:
	@echo "Test coverage:"
	@go test ./... -cover | grep -E "coverage:|total:"

.PHONY: test-watch
test-watch:
	@echo "Watching for changes and running tests..."
	@which gotestsum > /dev/null || go install gotest.tools/gotestsum@latest
	@gotestsum --watch
