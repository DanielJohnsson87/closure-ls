package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
)

type Indexer interface {
	IndexAll() error
}

type Server struct {
	ctx     context.Context
	cancel  context.CancelFunc
	reader  *bufio.Reader
	writer  *io.Writer
	logger  *log.Logger
	indexer Indexer
}

func NewServer(input io.Reader, output io.Writer, indexer Indexer) *Server {
	ctx, cancel := context.WithCancel(context.Background())

	return &Server{
		ctx:     ctx,
		cancel:  cancel,
		reader:  bufio.NewReader(input),
		writer:  &output,
		logger:  log.New(io.Discard, "", 0),
		indexer: indexer,
	}
}

func (s *Server) SetLogger(l *log.Logger) {
	s.logger = l
}

func (s *Server) Run() error {
	msgs := make(chan *Message)
	errs := make(chan error)

	go func() {
		for {
			msg, err := readMessage(s)
			if err != nil {
				errs <- err
				return
			}
			msgs <- msg
		}
	}()

	for {
		select {
		case <-s.ctx.Done():
			return nil
		case err := <-errs:
			return err
		case msg := <-msgs:
			s.handleMessage(msg)
		}
	}
}

func (s *Server) Shutdown() {
	s.cancel()
}

func readMessage(s *Server) (*Message, error) {
	var contentLength int
	for {
		line, err := s.reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if strings.HasPrefix(line, "Content-Length:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "Content-Length:"))
			contentLength, _ = strconv.Atoi(val)
		}
	}

	body := make([]byte, contentLength)
	_, err := io.ReadFull(s.reader, body)
	if err != nil {
		return nil, err
	}

	var msg Message
	json.Unmarshal(body, &msg)
	return &msg, nil
}

func (s *Server) sendResponse(id json.RawMessage, result any) {
	resp := Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
	body, err := json.Marshal(resp)
	if err != nil {
		s.logger.Printf("ERROR marshalling response: %v", err)
		return
	}
	frame := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(body), body)
	fmt.Fprint(*s.writer, frame)
}

func (s *Server) handleMessage(msg *Message) {
	s.logger.Printf("← %s %s", msg.Method, string(msg.Params))

	switch msg.Method {
	case "initialize":
		result := map[string]any{
			"capabilities": Capabilities(),
		}
		s.sendResponse(msg.ID, result)
	case "initialized":
		go s.indexer.IndexAll()
		// No response expected
	case "shutdown":
		s.sendResponse(msg.ID, nil)

	case "exit":
		s.Shutdown()
	}
}

func Capabilities() ServerCapabilities {
	return ServerCapabilities{
		TextDocumentSync: TextDocumentSyncOptions{
			OpenClose: true,
			Change:    TextDocumentSyncKindFull,
		},
	}
}
