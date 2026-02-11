package index

import (
	"strings"
	"sync"

	"github.com/DanielJohnsson87/closure-ls/internal/parser"
)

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

func (s *MemoryStore) Search(pattern string, limit int) []parser.Symbol {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var results []parser.Symbol
	for fqn, sym := range s.byFQN {
		if strings.Contains(fqn, pattern) {
			results = append(results, sym)
			if limit > 0 && len(results) >= limit {
				break
			}
		}
	}
	return results
}

func (s *MemoryStore) ChildrenOf(prefix string) []parser.Symbol {
	s.mu.RLock()
	defer s.mu.RUnlock()
	childPrefix := prefix + "."
	var results []parser.Symbol
	for fqn, sym := range s.byFQN {
		if strings.HasPrefix(fqn, childPrefix) {
			// Only direct children: no further dots after the prefix
			rest := fqn[len(childPrefix):]
			if !strings.Contains(rest, ".") {
				results = append(results, sym)
			}
		}
	}
	return results
}
