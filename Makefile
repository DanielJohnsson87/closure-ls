.PHONY: build install test clean

build:
	go build -o bin/closure-ls .
	go build -o bin/closure-mcp ./cmd/closure-mcp

install:
	go install .
	go install ./cmd/closure-mcp

test:
	go test ./...

clean:
	rm -rf bin/
