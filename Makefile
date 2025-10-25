.PHONY: all clean test
include .env
export $(shell sed 's/=.*//' .env)

init:
	uvx pre-commit install

dev:
	env
	wgo run ./cmd/api/main.go

start:
	go run ./cmd/api/main.go

infra.up:
	docker compose up -d

i install:
	@echo "Installing dependencies..."
	go mod download

tidy:
	go mod tidy -v

c clean:
	rm -f covprofile*.out covprofile*.xml covprofile*.html
	rm -rf tmp

lint:
	# Run go vet to examine Go source code and report suspicious constructs
	go vet ./...
	# Format Go code using go fmt to ensure standard style
	go fmt ./...
	# Run additional tools if available (install gosec: go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest)
	@if command -v gosec > /dev/null 2>&1; then \
		echo "# Running gosec for security checks"; \
		gosec ./...; \
	else \
		echo "# gosec not installed - skipping security checks (install with: go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest)"; \
	fi
	# Run golangci-lint if available (install: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	@if command -v golangci-lint > /dev/null 2>&1; then \
		echo "# Running golangci-lint for comprehensive linting"; \
		golangci-lint run; \
	else \
		echo "# golangci-lint not installed - skipping (install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)"; \
	fi

f fmt:
	go fmt ./...

g generate:
	@go generate ./...
	@echo 'Generating sqlc code...'
	@go run github.com/sqlc-dev/sqlc/cmd/sqlc generate
	@echo 'Generating mocks with mockery...'
	@go tool mockery --config .mockery.yaml
	@go tool swag init -g cmd/api/main.go

b build:
	go build -o apiserver ./api/cmd

t test:
	# for clear cache `-count=1`
	@GIN_MODE=test go test -short $$(go list ./... | grep -v '/mock' | grep -v '/tests/integration')
