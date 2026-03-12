.PHONY: build test install clean run

# Build the binary
build:
	go build -o bin/diceware ./cmd/diceware

# Run tests
test:
	go test -v ./...

# Install to GOPATH/bin
install:
	go install ./cmd/diceware

# Clean build artifacts
clean:
	rm -rf bin/

# Run the tool (for quick testing)
run:
	go run ./cmd/diceware

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o bin/diceware-linux-amd64 ./cmd/diceware
	GOOS=darwin GOARCH=amd64 go build -o bin/diceware-darwin-amd64 ./cmd/diceware
	GOOS=darwin GOARCH=arm64 go build -o bin/diceware-darwin-arm64 ./cmd/diceware
	GOOS=windows GOARCH=amd64 go build -o bin/diceware-windows-amd64.exe ./cmd/diceware
