package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/DanielJohnsson87/closure-ls/internal/index"
	"github.com/DanielJohnsson87/closure-ls/internal/lsp"
)

func main() {
	logFile, err := os.OpenFile(filepath.Join(os.TempDir(), "closure-ls.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	logger := log.New(logFile, "[closure-ls] ", log.Ldate|log.Ltime)

	// TODO - Make these configurable
	indexRoot := "."
	fileExtensions := []string{".js", ".ts"}
	excludeDirs := []string{"node_modules", "dist", "build"}

	store := index.NewMemoryStore()
	indexService := index.New(indexRoot, fileExtensions, excludeDirs, store, logger)
	server := lsp.NewServer(os.Stdin, os.Stdout, indexService)
	server.SetLogger(logger)

	logger.Println("Server starting")
	if err := server.Run(); err != nil {
		logger.Printf("Server exited with error: %v", err)
		os.Exit(1)
	}
	logger.Println("Server stopped")
}
