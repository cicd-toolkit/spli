APP_NAME := spli
GO := go

.PHONY: all build docs test lint vuln fmt vet clean release

all: build docs test

build: clean fmt
	@echo "Building the binary..."
	$(GO) build -o $(APP_NAME) .

# Regenerate the command reference from the commands themselves.
docs: build
	@echo "Building docs"
	@rm -rf ./docs/
	@mkdir ./docs
	@./$(APP_NAME) docs --path ./docs

# Unit tests always run. The integration tests in cmd/integration_test.go run
# too when SPLUNK_VERSION names the version of the configured Splunk instance.
test:
	@echo "Running tests..."
	$(GO) test ./... -v

clean:
	@echo "Cleaning up..."
	@rm -rf $(APP_NAME)

release:
	@echo "Cleaning up..."
	@rm -rf dist
	@goreleaser release --snapshot --clean

fmt:
	@echo "Formatting the code..."
	$(GO) fmt ./...

vet:
	@echo "Vet the code..."
	$(GO) vet ./...

lint:
	@echo "Linting the code..."
	@golangci-lint run ./...

# Report known vulnerabilities in the code paths spli actually calls.
vuln:
	@echo "Scanning for vulnerabilities..."
	$(GO) run golang.org/x/vuln/cmd/govulncheck@latest ./...
