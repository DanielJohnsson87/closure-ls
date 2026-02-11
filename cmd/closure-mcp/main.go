package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/DanielJohnsson87/closure-ls/internal/index"
	"github.com/DanielJohnsson87/closure-ls/internal/parser"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	logFile, err := os.OpenFile(filepath.Join(os.TempDir(), "closure-mcp.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	logger := log.New(logFile, "[closure-mcp] ", log.Ldate|log.Ltime)

	store := index.NewMemoryStore()
	indexService := index.New(".", []string{".js", ".ts"}, []string{"node_modules", "dist", "build"}, store, logger)

	logger.Println("Indexing workspace...")
	if err := indexService.IndexAll(); err != nil {
		logger.Printf("Indexing error: %v", err)
	}

	s := server.NewMCPServer(
		"closure-mcp",
		"0.1.0",
		server.WithToolCapabilities(false),
	)

	s.AddTool(
		mcp.NewTool("lookup_symbol",
			mcp.WithDescription("Look up a Closure symbol by its fully qualified name (e.g. 'my.app.User'). Returns the file path, line, and column where it is defined."),
			mcp.WithString("fqn",
				mcp.Required(),
				mcp.Description("Fully qualified name of the symbol"),
			),
		),
		makeLookupSymbolHandler(store, logger),
	)

	s.AddTool(
		mcp.NewTool("list_file_symbols",
			mcp.WithDescription("List all Closure symbols defined in a file (goog.provide namespaces and function assignments)."),
			mcp.WithString("filePath",
				mcp.Required(),
				mcp.Description("Absolute path to the file"),
			),
		),
		makeListFileSymbolsHandler(store, logger),
	)

	s.AddTool(
		mcp.NewTool("search_symbols",
			mcp.WithDescription("Search for Closure symbols whose fully qualified name contains the given substring. Returns up to 50 results."),
			mcp.WithString("pattern",
				mcp.Required(),
				mcp.Description("Substring to search for in symbol FQNs"),
			),
		),
		makeSearchSymbolsHandler(store, logger),
	)

	s.AddTool(
		mcp.NewTool("list_children",
			mcp.WithDescription("List direct children of a Closure namespace. For example, 'my.app.User' returns 'my.app.User.create', 'my.app.User.MAX_LENGTH', etc. (but not 'my.app.User.prototype.getName')."),
			mcp.WithString("namespace",
				mcp.Required(),
				mcp.Description("Parent namespace to list children of"),
			),
		),
		makeListChildrenHandler(store, logger),
	)

	logger.Println("MCP server starting on stdio")
	if err := server.ServeStdio(s); err != nil {
		logger.Printf("Server error: %v", err)
		os.Exit(1)
	}
}

type symbolResult struct {
	FQN      string `json:"fqn"`
	FilePath string `json:"filePath"`
	Line     int    `json:"line"`
	Col      int    `json:"col"`
}

func toResult(sym parser.Symbol) symbolResult {
	return symbolResult{
		FQN:      sym.FQN,
		FilePath: sym.FilePath,
		Line:     sym.Line,
		Col:      sym.Col,
	}
}

func makeLookupSymbolHandler(store *index.MemoryStore, logger *log.Logger) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		fqn, err := request.RequireString("fqn")
		if err != nil {
			return mcp.NewToolResultError("missing required parameter: fqn"), nil
		}

		logger.Printf("lookup_symbol: %s", fqn)

		sym, ok := store.ByFQN(fqn)
		if !ok {
			return mcp.NewToolResultText(fmt.Sprintf("Symbol %q not found", fqn)), nil
		}

		data, _ := json.Marshal(toResult(sym))
		return mcp.NewToolResultText(string(data)), nil
	}
}

func makeListFileSymbolsHandler(store *index.MemoryStore, logger *log.Logger) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		filePath, err := request.RequireString("filePath")
		if err != nil {
			return mcp.NewToolResultError("missing required parameter: filePath"), nil
		}

		logger.Printf("list_file_symbols: %s", filePath)

		syms := store.ByFile(filePath)
		if len(syms) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No symbols found in %q", filePath)), nil
		}

		results := make([]symbolResult, len(syms))
		for i, sym := range syms {
			results[i] = toResult(sym)
		}

		data, _ := json.Marshal(results)
		return mcp.NewToolResultText(string(data)), nil
	}
}

func makeSearchSymbolsHandler(store *index.MemoryStore, logger *log.Logger) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pattern, err := request.RequireString("pattern")
		if err != nil {
			return mcp.NewToolResultError("missing required parameter: pattern"), nil
		}

		logger.Printf("search_symbols: %s", pattern)

		syms := store.Search(pattern, 50)
		if len(syms) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No symbols matching %q", pattern)), nil
		}

		results := make([]symbolResult, len(syms))
		for i, sym := range syms {
			results[i] = toResult(sym)
		}

		data, _ := json.Marshal(results)
		return mcp.NewToolResultText(string(data)), nil
	}
}

func makeListChildrenHandler(store *index.MemoryStore, logger *log.Logger) server.ToolHandlerFunc {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		namespace, err := request.RequireString("namespace")
		if err != nil {
			return mcp.NewToolResultError("missing required parameter: namespace"), nil
		}

		logger.Printf("list_children: %s", namespace)

		syms := store.ChildrenOf(namespace)
		if len(syms) == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No children found for %q", namespace)), nil
		}

		results := make([]symbolResult, len(syms))
		for i, sym := range syms {
			results[i] = toResult(sym)
		}

		data, _ := json.Marshal(results)
		return mcp.NewToolResultText(string(data)), nil
	}
}
