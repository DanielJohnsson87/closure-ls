package lsp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/DanielJohnsson87/closure-ls/internal/parser"
)

// uriToPath converts a file:// URI to an OS file path.
// Handles percent-encoding and Windows drive letters.
func uriToPath(uri string) string {
	u, err := url.Parse(uri)
	if err != nil {
		return strings.TrimPrefix(uri, "file://")
	}
	// url.Parse decodes percent-encoding in the Path field.
	p := u.Path
	// On Windows, /C:/foo → C:\foo
	if runtime.GOOS == "windows" && len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return filepath.FromSlash(p)
}

// pathToURI converts an OS file path to a file:// URI.
func pathToURI(p string) string {
	p = filepath.ToSlash(p)
	// Windows absolute paths need an extra leading slash: C:/foo → /C:/foo
	if len(p) >= 2 && p[1] == ':' {
		p = "/" + p
	}
	return "file://" + p
}

type Indexer interface {
	GetDefinition(content string, line int, character int) (*parser.Symbol, error)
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
		s.handleInitialize(msg)
	case "initialized":
		s.handleInitialized(msg)
		// No response expected
	case "textDocument/definition":
		s.handleTextDocumentDefinition(msg)
	case "shutdown":
		s.handleShutdown(msg)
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
		DefinitionProvider: true,
	}
}

func (s *Server) handleInitialize(msg *Message) {
	// TODO - We should probably handle the client's capabilities here and adjust our capabilities accordingly. For now we just return everything.
	result := map[string]any{
		"capabilities": Capabilities(),
	}
	s.sendResponse(msg.ID, result)
}

func (s *Server) handleInitialized(_ *Message) {
	go s.indexer.IndexAll()
	// No response expected
}

func (s *Server) handleTextDocumentDefinition(msg *Message) {
	var params DefinitionParams
	err := json.Unmarshal(msg.Params, &params)
	if err != nil {
		s.logger.Printf("ERROR parsing params for %s: %v", msg.Method, err)
		s.sendResponse(msg.ID, nil)
		return
	}
	s.logger.Printf("Definition request for %s at %d:%d", params.TextDocument.URI, params.Position.Line, params.Position.Character)

	filePath := uriToPath(params.TextDocument.URI)
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		s.logger.Printf("ERROR reading file %s: %v", filePath, err)
		s.sendResponse(msg.ID, nil)
		return
	}

	def, err := s.indexer.GetDefinition(string(fileContent), params.Position.Line, params.Position.Character)
	if err != nil {
		s.logger.Printf("ERROR getting definition: %v", err)
		s.sendResponse(msg.ID, nil)
		return
	}

	if def == nil {
		s.logger.Printf("No definition found")
		s.sendResponse(msg.ID, nil)
		return
	}
	s.logger.Printf("Definition result: %v", def)
	loc := Location{
		URI: pathToURI(def.FilePath),
		Range: Range{
			Start: Position{
				Line:      def.Line - 1,
				Character: def.Col,
			},
			End: Position{
				Line:      def.EndLine - 1,
				Character: def.EndCol,
			},
		},
	}

	s.sendResponse(msg.ID, []Location{loc})
}

func (s *Server) handleShutdown(msg *Message) {
	s.sendResponse(msg.ID, nil)
}
