package index

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/DanielJohnsson87/closure-ls/internal/parser"
)

// Lookup table for symbols by their fully qualified name (FQN) and by file.
type SymbolTable struct {
	ByFQN       map[string]parser.Symbol
	FileSymbols map[string][]parser.Symbol
}

type Service struct {
	Root        string
	Extensions  []string
	ExcludeDirs []string
	logger      *log.Logger
}

func New(root string, extensions []string, excludeDirs []string, logger *log.Logger) *Service {
	return &Service{
		Root:        root,
		Extensions:  extensions,
		ExcludeDirs: excludeDirs,
		logger:      logger,
	}
}

func FindFiles(root string, extensions []string, excludeDirs []string) ([]string, error) {
	var matches []string

	extMap := make(map[string]bool)
	for _, ext := range extensions {
		extMap[strings.ToLower(ext)] = true
	}

	excludeMap := make(map[string]bool)
	for _, dir := range excludeDirs {
		excludeMap[dir] = true
	}

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			name := d.Name()
			if excludeMap[name] {
				return filepath.SkipDir
			}
			return nil
		}

		ext := strings.ToLower(filepath.Ext(d.Name()))
		if extMap[ext] {
			matches = append(matches, path)
		}
		return nil
	})

	return matches, err
}

func (i *Service) IndexAll() error {
	files, err := FindFiles(i.Root, i.Extensions, i.ExcludeDirs)
	if err != nil {
		return err
	}

	// TODO: Semaphore to limit concurrency if we have a very large number of files
	// TODO: Error handling - How should we handle errors?
	var wg sync.WaitGroup
	// symbols := []parser.Symbol{}
	symbols := make(chan []parser.Symbol, len(files))
	for _, file := range files {
		wg.Add(1)
		go func(file string) {
			defer wg.Done()
			fileSymbols, err := parser.ParseFile(file)
			if err != nil {
				// return err
			}
			if len(fileSymbols) > 0 {
				// symbols = append(symbols, fileSymbols...)
				symbols <- fileSymbols
			}
		}(file)
	}

	wg.Wait()
	close(symbols)

	i.logger.Println("Indexing complete. Found symbols:")
	for symList := range symbols {
		for _, sym := range symList {
			i.logger.Printf("- (FQN: %s, Line: %d, EndLine: %d, Col: %d, EndCol: %d, File: %s)", sym.FQN, sym.Line, sym.EndLine, sym.Col, sym.EndCol, sym.FilePath)
		}
	}

	return nil
}
