package lsp_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/DanielJohnsson87/closure-ls/internal/lsp"
	"github.com/DanielJohnsson87/closure-ls/internal/parser"
)

type mockNilIndexer struct{}

func (m *mockNilIndexer) GetDefinition(content string, line int, character int) (*parser.Symbol, error) {
	return nil, nil
}

func (m *mockNilIndexer) IndexAll() error {
	return nil
}

func TestServer(t *testing.T) {

	t.Run("Responds to Initialize", func(t *testing.T) {
		id := json.RawMessage(`1`)
		message := fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"method":"initialize"}`, id)
		frame := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(message), message)

		pipeRead, pipeWrite := io.Pipe()
		stdout := &bytes.Buffer{}
		server := lsp.NewServer(pipeRead, stdout, &mockNilIndexer{})

		done := make(chan error, 1)
		go func() {
			done <- server.Run()
		}()

		fmt.Fprint(pipeWrite, frame)
		pipeWrite.Close()

		select {
		case err := <-done:
			if err != nil && err != io.EOF {
				t.Fatalf("Server stopped with unexpected error: %v", err)
			}
		case <-time.After(time.Second):
			t.Error("Server did not stop in time")
			server.Shutdown()
		}

		response := stdout.String()
		resp := lsp.Response{
			JSONRPC: "2.0",
			ID:      id,
			Result: map[string]any{
				"capabilities": lsp.Capabilities(),
			},
		}
		body, err := json.Marshal(resp)
		if err != nil {
			t.Fatalf("Failed to marshal expected response: %v", err)
		}

		expected := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body)

		if response != expected {
			t.Errorf("Expected response:\n%s\ngot:\n%s", expected, response)
		}
	})

	t.Run("Shutdown", func(t *testing.T) {
		msg := `{"jsonrpc":"2.0","id":1,"method":"initialize"}`
		frame := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(msg), msg)

		pipeRead, pipeWrite := io.Pipe()
		stdout := &bytes.Buffer{}
		server := lsp.NewServer(pipeRead, stdout, &mockNilIndexer{})

		done := make(chan error, 1)
		go func() {
			done <- server.Run()
		}()

		fmt.Fprint(pipeWrite, frame) // server reads, processes, loops back
		fmt.Fprint(pipeWrite, frame) // server reads, processes, loops back
		server.Shutdown()            // cancel context
		pipeWrite.Close()            // Clean up

		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("expected nil from context cancellation, got: %v", err)
			}
		case <-time.After(time.Second):
			t.Error("Server did not shut down in time")
		}
	})

	t.Run("Shutdown on EOF", func(t *testing.T) {
		message := `{"jsonrpc":"2.0","id":1,"method":"initialize"}`
		input := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(message), message)

		stdin := bytes.NewBufferString(input)
		stdout := &bytes.Buffer{}

		server := lsp.NewServer(stdin, stdout, &mockNilIndexer{})

		// Run server with timeout
		done := make(chan error)
		go func() {
			done <- server.Run()
		}()

		select {
		case err := <-done:

			if err != nil {
				if err != io.EOF {
					t.Fatalf("Server stopped with unexpected error: %v", err)
				}
			}
		case <-time.After(time.Second):
			t.Error("Server did not stop in time")
			server.Shutdown()
		}
	})
}
