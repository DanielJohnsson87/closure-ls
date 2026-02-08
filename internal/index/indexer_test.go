package index

import (
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/DanielJohnsson87/closure-ls/internal/parser"
)

func TestGetDefinition(t *testing.T) {

	t.Run("happy path", func(t *testing.T) {
		store := NewMemoryStore()
		store.Add(parser.Symbol{
			FQN:      "my.ns.Foo",
			FilePath: "/src/foo.js",
			Line:     3,
			Col:      0,
			EndLine:  3,
			EndCol:   9,
		})
		svc := New("", nil, nil, store, log.New(os.Stderr, "", 0))

		content := "var x = my.ns.Foo();"
		// "my.ns.Foo" starts at col 8, cursor at col 10 (inside the expression)
		got, err := svc.GetDefinition(content, 0, 10)
		if err != nil {
			t.Fatal(err)
		}
		if got == nil {
			t.Fatal("expected symbol, got nil")
		}
		if got.FQN != "my.ns.Foo" {
			t.Errorf("FQN = %q, want %q", got.FQN, "my.ns.Foo")
		}
		if got.FilePath != "/src/foo.js" {
			t.Errorf("FilePath = %q, want %q", got.FilePath, "/src/foo.js")
		}
	})

	t.Run("symbol not found", func(t *testing.T) {
		store := NewMemoryStore()
		svc := New("", nil, nil, store, log.New(os.Stderr, "", 0))

		content := "var x = my.ns.Unknown();"
		got, err := svc.GetDefinition(content, 0, 10)
		if err != nil {
			t.Fatal(err)
		}
		if got != nil {
			t.Errorf("expected nil for unknown symbol, got %v", got)
		}
	})

	t.Run("cursor on whitespace", func(t *testing.T) {
		store := NewMemoryStore()
		svc := New("", nil, nil, store, log.New(os.Stderr, "", 0))

		content := "var x = my.ns.Foo();"
		// col 7 is the space before "my"
		got, err := svc.GetDefinition(content, 0, 7)
		if err != nil {
			t.Fatal(err)
		}
		if got != nil {
			t.Errorf("expected nil when cursor is on whitespace, got %v", got)
		}
	})

	t.Run("empty content", func(t *testing.T) {
		store := NewMemoryStore()
		svc := New("", nil, nil, store, log.New(os.Stderr, "", 0))

		got, err := svc.GetDefinition("", 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got != nil {
			t.Errorf("expected nil for empty content, got %v", got)
		}
	})

	t.Run("multiline content", func(t *testing.T) {
		store := NewMemoryStore()
		store.Add(parser.Symbol{
			FQN:      "my.ns.Bar",
			FilePath: "/src/bar.js",
			Line:     1,
			Col:      0,
			EndLine:  1,
			EndCol:   9,
		})
		svc := New("", nil, nil, store, log.New(os.Stderr, "", 0))

		content := "var a = 1;\nvar b = my.ns.Bar();\nvar c = 3;"
		// line 1, "my.ns.Bar" starts at col 8
		got, err := svc.GetDefinition(content, 1, 10)
		if err != nil {
			t.Fatal(err)
		}
		if got == nil {
			t.Fatal("expected symbol, got nil")
		}
		if got.FQN != "my.ns.Bar" {
			t.Errorf("FQN = %q, want %q", got.FQN, "my.ns.Bar")
		}
	})
}

// writeFile creates a file with content inside dir and returns its absolute path.
func writeFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	return abs
}

func TestFindFiles(t *testing.T) {

	t.Run("extension filtering", func(t *testing.T) {
		dir := t.TempDir()
		jsPath := writeFile(t, dir, "app.js", "// js")
		writeFile(t, dir, "style.css", "/* css */")
		writeFile(t, dir, "readme.txt", "hello")

		got, err := FindFiles(dir, []string{".js"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 {
			t.Fatalf("expected 1 file, got %d: %v", len(got), got)
		}
		if got[0] != jsPath {
			t.Errorf("got %q, want %q", got[0], jsPath)
		}
	})

	t.Run("multiple extensions", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, dir, "app.js", "// js")
		writeFile(t, dir, "app.jsx", "// jsx")
		writeFile(t, dir, "style.css", "/* css */")

		got, err := FindFiles(dir, []string{".js", ".jsx"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 2 {
			t.Fatalf("expected 2 files, got %d: %v", len(got), got)
		}
	})

	t.Run("directory exclusion", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, dir, "app.js", "// root")
		writeFile(t, dir, "node_modules/dep.js", "// dep")

		got, err := FindFiles(dir, []string{".js"}, []string{"node_modules"})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 {
			t.Fatalf("expected 1 file, got %d: %v", len(got), got)
		}
	})

	t.Run("nested directories", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, dir, "a.js", "")
		writeFile(t, dir, "sub/b.js", "")
		writeFile(t, dir, "sub/deep/c.js", "")

		got, err := FindFiles(dir, []string{".js"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 3 {
			t.Fatalf("expected 3 files, got %d: %v", len(got), got)
		}
	})

	t.Run("empty directory", func(t *testing.T) {
		dir := t.TempDir()

		got, err := FindFiles(dir, []string{".js"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 0 {
			t.Errorf("expected 0 files, got %d: %v", len(got), got)
		}
	})

	t.Run("case insensitive extension matching", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, dir, "app.JS", "// uppercase")

		got, err := FindFiles(dir, []string{".js"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 {
			t.Fatalf("expected 1 file (case-insensitive), got %d", len(got))
		}
	})
}
