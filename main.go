package main

import (
	"log"
	"os"

	"github.com/DanielJohnsson87/closure-ls/internal/lsp"
)

func main() {
	logFile, err := os.OpenFile("/tmp/closure-ls.log", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer logFile.Close()

	logger := log.New(logFile, "[closure-ls] ", log.Ldate|log.Ltime)

	server := lsp.NewServer(os.Stdin, os.Stdout)
	server.SetLogger(logger)

	logger.Println("Server starting")
	if err := server.Run(); err != nil {
		logger.Printf("Server exited with error: %v", err)
		os.Exit(1)
	}
	logger.Println("Server stopped")
}
