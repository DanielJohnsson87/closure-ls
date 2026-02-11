package index

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/DanielJohnsson87/closure-ls/internal/parser"
)

// Store is the interface for symbol storage, injectable for testability.
type Store interface {
	Add(sym parser.Symbol)
	ByFQN(fqn string) (parser.Symbol, bool)
	ByFile(path string) []parser.Symbol
	ClearFile(path string)
	Search(pattern string, limit int) []parser.Symbol
	ChildrenOf(prefix string) []parser.Symbol
}

type Service struct {
	Root        string
	Extensions  []string
	ExcludeDirs []string
	Store       Store
	logger      *log.Logger
}

func New(root string, extensions []string, excludeDirs []string, store Store, logger *log.Logger) *Service {
	return &Service{
		Root:        root,
		Extensions:  extensions,
		ExcludeDirs: excludeDirs,
		Store:       store,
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
			absPath, err := filepath.Abs(path)
			if err != nil {
				return err
			}
			matches = append(matches, absPath)
		}
		return nil
	})

	return matches, err
}

func (i *Service) GetDefinition(content string, line int, character int) (*parser.Symbol, error) {
	dottedExpression := parser.ExtractDottedExpression(content, line, character)
	if dottedExpression == "" {
		return nil, nil
	}

	sym, ok := i.Store.ByFQN(dottedExpression)
	if !ok {
		return nil, nil
	}

	return &sym, nil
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

	for symList := range symbols {
		for _, sym := range symList {
			i.Store.Add(sym)
			i.logger.Printf("Indexed symbol: %s (%s:%d)", sym.FQN, sym.FilePath, sym.Line)
		}
	}
	i.logger.Println("Indexing complete.")

	return nil
}
