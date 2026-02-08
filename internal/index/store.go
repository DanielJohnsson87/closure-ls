package index

import (
	"sync"

	"github.com/DanielJohnsson87/closure-ls/internal/parser"
)

// Store is the interface for symbol storage, injectable for testability.
type Store interface {
	Add(sym parser.Symbol)
	ByFQN(fqn string) (parser.Symbol, bool)
	ByFile(path string) []parser.Symbol
	ClearFile(path string)
}

// MemoryStore is a thread-safe in-memory implementation of Store.
type MemoryStore struct {
	mu     sync.RWMutex
	byFQN  map[string]parser.Symbol
	byFile map[string][]parser.Symbol
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		byFQN:  make(map[string]parser.Symbol),
		byFile: make(map[string][]parser.Symbol),
	}
}

func (s *MemoryStore) Add(sym parser.Symbol) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byFQN[sym.FQN] = sym
	s.byFile[sym.FilePath] = append(s.byFile[sym.FilePath], sym)
}

func (s *MemoryStore) ByFQN(fqn string) (parser.Symbol, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sym, ok := s.byFQN[fqn]
	return sym, ok
}

func (s *MemoryStore) ByFile(path string) []parser.Symbol {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.byFile[path]
}

func (s *MemoryStore) ClearFile(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, sym := range s.byFile[path] {
		delete(s.byFQN, sym.FQN)
	}
	delete(s.byFile, path)
}
