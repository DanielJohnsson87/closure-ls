.PHONY: build install test clean cross-compile ext-package

build:
	go build -o bin/closure-ls ./cmd/closure-ls
	go build -o bin/closure-mcp ./cmd/closure-mcp

install:
	go install ./cmd/closure-ls
	go install ./cmd/closure-mcp

test:
	go test ./...

clean:
	rm -rf bin/

VSCODE_BIN = editors/vscode/bin
PLATFORMS = darwin-arm64 darwin-amd64 linux-amd64 windows-amd64

cross-compile:
	GOOS=darwin  GOARCH=arm64 go build -o $(VSCODE_BIN)/darwin-arm64/closure-ls   ./cmd/closure-ls
	GOOS=darwin  GOARCH=amd64 go build -o $(VSCODE_BIN)/darwin-amd64/closure-ls   ./cmd/closure-ls
	GOOS=linux   GOARCH=amd64 go build -o $(VSCODE_BIN)/linux-amd64/closure-ls    ./cmd/closure-ls
	GOOS=windows GOARCH=amd64 go build -o $(VSCODE_BIN)/windows-amd64/closure-ls.exe ./cmd/closure-ls

ext-package: cross-compile
	cd editors/vscode && npm install && npx vsce package
