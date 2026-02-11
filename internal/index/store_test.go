package index

import (
	"testing"

	"github.com/DanielJohnsson87/closure-ls/internal/parser"
)

func sym(fqn, file string, line int) parser.Symbol {
	return parser.Symbol{
		FQN:      fqn,
		FilePath: file,
		Line:     line,
		Col:      0,
		EndLine:  line,
		EndCol:   len(fqn),
	}
}

func TestMemoryStore(t *testing.T) {

	t.Run("Add and ByFQN", func(t *testing.T) {
		s := NewMemoryStore()
		s.Add(sym("my.ns.Foo", "/a.js", 1))

		got, ok := s.ByFQN("my.ns.Foo")
		if !ok {
			t.Fatal("expected ByFQN to find symbol")
		}
		if got.FQN != "my.ns.Foo" {
			t.Errorf("FQN = %q, want %q", got.FQN, "my.ns.Foo")
		}
		if got.FilePath != "/a.js" {
			t.Errorf("FilePath = %q, want %q", got.FilePath, "/a.js")
		}
	})

	t.Run("Add and ByFile", func(t *testing.T) {
		s := NewMemoryStore()
		s.Add(sym("my.ns.Foo", "/a.js", 1))
		s.Add(sym("my.ns.Bar", "/a.js", 5))

		got := s.ByFile("/a.js")
		if len(got) != 2 {
			t.Fatalf("expected 2 symbols, got %d", len(got))
		}
		if got[0].FQN != "my.ns.Foo" {
			t.Errorf("got[0].FQN = %q, want %q", got[0].FQN, "my.ns.Foo")
		}
		if got[1].FQN != "my.ns.Bar" {
			t.Errorf("got[1].FQN = %q, want %q", got[1].FQN, "my.ns.Bar")
		}
	})

	t.Run("ByFQN miss returns false", func(t *testing.T) {
		s := NewMemoryStore()

		_, ok := s.ByFQN("no.such.Symbol")
		if ok {
			t.Error("expected ok=false for missing FQN")
		}
	})

	t.Run("ByFile miss returns nil", func(t *testing.T) {
		s := NewMemoryStore()

		got := s.ByFile("/no-such-file.js")
		if got != nil {
			t.Errorf("expected nil for unknown file, got %v", got)
		}
	})

	t.Run("ClearFile removes from both maps", func(t *testing.T) {
		s := NewMemoryStore()
		s.Add(sym("my.ns.Foo", "/a.js", 1))
		s.Add(sym("my.ns.Bar", "/a.js", 5))

		s.ClearFile("/a.js")

		if _, ok := s.ByFQN("my.ns.Foo"); ok {
			t.Error("expected my.ns.Foo to be cleared from byFQN")
		}
		if _, ok := s.ByFQN("my.ns.Bar"); ok {
			t.Error("expected my.ns.Bar to be cleared from byFQN")
		}
		if got := s.ByFile("/a.js"); got != nil {
			t.Errorf("expected nil from ByFile after clear, got %v", got)
		}
	})

	t.Run("ClearFile does not affect other files", func(t *testing.T) {
		s := NewMemoryStore()
		s.Add(sym("my.ns.Foo", "/a.js", 1))
		s.Add(sym("my.ns.Bar", "/b.js", 1))

		s.ClearFile("/a.js")

		if _, ok := s.ByFQN("my.ns.Foo"); ok {
			t.Error("expected my.ns.Foo to be cleared")
		}
		got, ok := s.ByFQN("my.ns.Bar")
		if !ok {
			t.Fatal("expected my.ns.Bar to survive")
		}
		if got.FilePath != "/b.js" {
			t.Errorf("FilePath = %q, want %q", got.FilePath, "/b.js")
		}
	})

	t.Run("ClearFile with shared FQN deletes from byFQN", func(t *testing.T) {
		// This scenario shouldn't happen in a well-structured Closure codebase:
		// each goog.provide('my.ns.Foo') should exist in exactly one file.
		// Duplicate provides across files is a bug in user code, not ours.
		//
		// This test documents current behavior: ClearFile deletes the FQN
		// from byFQN unconditionally because it iterates over the file's
		// symbols and removes each FQN. It doesn't check whether another
		// file also provides that FQN. Acceptable since this case implies
		// the user's codebase is already broken.
		s := NewMemoryStore()
		s.Add(sym("my.ns.Foo", "/a.js", 1))
		s.Add(sym("my.ns.Foo", "/b.js", 1))

		// byFQN points to /b.js (last write wins)
		got, _ := s.ByFQN("my.ns.Foo")
		if got.FilePath != "/b.js" {
			t.Fatalf("expected byFQN to point to /b.js, got %q", got.FilePath)
		}

		// Clearing /a.js removes the FQN even though /b.js also has it
		s.ClearFile("/a.js")
		_, ok := s.ByFQN("my.ns.Foo")
		if ok {
			t.Error("expected FQN to be deleted after clearing /a.js")
		}
	})

	t.Run("duplicate FQN overwrites in byFQN", func(t *testing.T) {
		// This scenario shouldn't happen in normal operation: the re-index
		// flow is ClearFile then Add, so a file's symbols are always
		// removed before being re-added. If Add is called twice without
		// a ClearFile in between, byFQN silently overwrites (last write
		// wins) while byFile accumulates duplicates. This is acceptable
		// since the ClearFile-then-reindex pattern prevents it.
		s := NewMemoryStore()
		s.Add(sym("my.ns.Foo", "/a.js", 1))
		s.Add(sym("my.ns.Foo", "/a.js", 10))

		// byFQN keeps the last one
		got, ok := s.ByFQN("my.ns.Foo")
		if !ok {
			t.Fatal("expected ByFQN to find symbol")
		}
		if got.Line != 10 {
			t.Errorf("Line = %d, want 10 (last write wins)", got.Line)
		}

		// byFile accumulates both
		byFile := s.ByFile("/a.js")
		if len(byFile) != 2 {
			t.Fatalf("expected 2 entries in byFile, got %d", len(byFile))
		}
	})

	t.Run("ClearFile on unknown path does not panic", func(t *testing.T) {
		s := NewMemoryStore()
		// Should be a no-op, not a panic
		s.ClearFile("/nonexistent.js")
	})

	t.Run("Search returns matching symbols", func(t *testing.T) {
		s := NewMemoryStore()
		s.Add(sym("my.app.User", "/a.js", 1))
		s.Add(sym("my.app.UserList", "/b.js", 1))
		s.Add(sym("my.app.Admin", "/c.js", 1))

		got := s.Search("User", 0)
		if len(got) != 2 {
			t.Fatalf("expected 2 results, got %d", len(got))
		}
	})

	t.Run("Search respects limit", func(t *testing.T) {
		s := NewMemoryStore()
		s.Add(sym("my.app.User", "/a.js", 1))
		s.Add(sym("my.app.UserList", "/b.js", 1))
		s.Add(sym("my.app.UserSettings", "/c.js", 1))

		got := s.Search("User", 2)
		if len(got) != 2 {
			t.Fatalf("expected 2 results (limit), got %d", len(got))
		}
	})

	t.Run("Search with no matches returns nil", func(t *testing.T) {
		s := NewMemoryStore()
		s.Add(sym("my.app.User", "/a.js", 1))

		got := s.Search("Zzzzz", 0)
		if got != nil {
			t.Errorf("expected nil for no matches, got %v", got)
		}
	})

	t.Run("ChildrenOf returns direct children", func(t *testing.T) {
		s := NewMemoryStore()
		s.Add(sym("my.app.User", "/a.js", 1))
		s.Add(sym("my.app.User.create", "/a.js", 5))
		s.Add(sym("my.app.User.prototype.getName", "/a.js", 10))
		s.Add(sym("my.app.Admin", "/b.js", 1))

		got := s.ChildrenOf("my.app.User")
		if len(got) != 1 {
			t.Fatalf("expected 1 direct child, got %d", len(got))
		}
		if got[0].FQN != "my.app.User.create" {
			t.Errorf("FQN = %q, want %q", got[0].FQN, "my.app.User.create")
		}
	})

	t.Run("ChildrenOf returns namespace members", func(t *testing.T) {
		s := NewMemoryStore()
		s.Add(sym("my.app.User", "/a.js", 1))
		s.Add(sym("my.app.Admin", "/b.js", 1))
		s.Add(sym("my.app.util.format", "/c.js", 1))

		got := s.ChildrenOf("my.app")
		if len(got) != 2 {
			t.Fatalf("expected 2 children of my.app, got %d", len(got))
		}
	})

	t.Run("ChildrenOf with no children returns nil", func(t *testing.T) {
		s := NewMemoryStore()
		s.Add(sym("my.app.User", "/a.js", 1))

		got := s.ChildrenOf("other.ns")
		if got != nil {
			t.Errorf("expected nil for no children, got %v", got)
		}
	})
}
