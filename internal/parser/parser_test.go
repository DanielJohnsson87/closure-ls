package parser

import (
	"os"
	"path/filepath"
	"testing"
)

// writeFixture creates a temp .js file with the given content and returns its path.
func writeFixture(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.js")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestParseFile(t *testing.T) {

	t.Run("single goog.provide", func(t *testing.T) {
		path := writeFixture(t, `goog.provide('my.ns.Foo');
`)
		syms, err := ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(syms) != 1 {
			t.Fatalf("expected 1 symbol, got %d", len(syms))
		}
		s := syms[0]
		if s.FQN != "my.ns.Foo" {
			t.Errorf("FQN = %q, want %q", s.FQN, "my.ns.Foo")
		}
		if s.Line != 1 {
			t.Errorf("Line = %d, want 1", s.Line)
		}
		// goog.provide('my.ns.Foo') — FQN starts at index 14
		if s.Col != 14 {
			t.Errorf("Col = %d, want 14", s.Col)
		}
		if s.EndCol != 14+len("my.ns.Foo") {
			t.Errorf("EndCol = %d, want %d", s.EndCol, 14+len("my.ns.Foo"))
		}
		if s.FilePath != path {
			t.Errorf("FilePath = %q, want %q", s.FilePath, path)
		}
	})

	t.Run("multiple goog.provide", func(t *testing.T) {
		path := writeFixture(t, `goog.provide('my.ns.Foo');
goog.provide('my.ns.Bar');
`)
		syms, err := ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(syms) != 2 {
			t.Fatalf("expected 2 symbols, got %d", len(syms))
		}
		if syms[0].FQN != "my.ns.Foo" {
			t.Errorf("syms[0].FQN = %q, want %q", syms[0].FQN, "my.ns.Foo")
		}
		if syms[1].FQN != "my.ns.Bar" {
			t.Errorf("syms[1].FQN = %q, want %q", syms[1].FQN, "my.ns.Bar")
		}
		if syms[0].Line != 1 {
			t.Errorf("syms[0].Line = %d, want 1", syms[0].Line)
		}
		if syms[1].Line != 2 {
			t.Errorf("syms[1].Line = %d, want 2", syms[1].Line)
		}
	})

	t.Run("goog.require marks file as Closure", func(t *testing.T) {
		path := writeFixture(t, `goog.require('some.dep');
`)
		syms, err := ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// require doesn't produce symbols, but the file IS recognized as Closure
		// so we should get an empty (non-nil) slice
		if syms == nil {
			t.Fatal("expected non-nil slice for Closure file, got nil")
		}
		if len(syms) != 0 {
			t.Errorf("expected 0 symbols, got %d", len(syms))
		}
	})

	t.Run("function assignment", func(t *testing.T) {
		path := writeFixture(t, `goog.provide('my.ns.Foo');
my.ns.Foo = function() {
};
`)
		syms, err := ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(syms) != 2 {
			t.Fatalf("expected 2 symbols, got %d", len(syms))
		}
		assign := syms[1]
		if assign.FQN != "my.ns.Foo" {
			t.Errorf("FQN = %q, want %q", assign.FQN, "my.ns.Foo")
		}
		if assign.Line != 2 {
			t.Errorf("Line = %d, want 2", assign.Line)
		}
		if assign.Col != 0 {
			t.Errorf("Col = %d, want 0", assign.Col)
		}
		if assign.EndCol != len("my.ns.Foo") {
			t.Errorf("EndCol = %d, want %d", assign.EndCol, len("my.ns.Foo"))
		}
	})

	t.Run("prototype method", func(t *testing.T) {
		path := writeFixture(t, `goog.provide('my.ns.Foo');
my.ns.Foo.prototype.bar = function(a, b) {
};
`)
		syms, err := ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(syms) != 2 {
			t.Fatalf("expected 2 symbols, got %d", len(syms))
		}
		proto := syms[1]
		if proto.FQN != "my.ns.Foo.prototype.bar" {
			t.Errorf("FQN = %q, want %q", proto.FQN, "my.ns.Foo.prototype.bar")
		}
		if proto.Line != 2 {
			t.Errorf("Line = %d, want 2", proto.Line)
		}
		if proto.Col != 0 {
			t.Errorf("Col = %d, want 0", proto.Col)
		}
		if proto.EndCol != len("my.ns.Foo.prototype.bar") {
			t.Errorf("EndCol = %d, want %d", proto.EndCol, len("my.ns.Foo.prototype.bar"))
		}
	})

	t.Run("non-Closure file returns nil", func(t *testing.T) {
		path := writeFixture(t, `var x = 1;
function foo() {}
`)
		syms, err := ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if syms != nil {
			t.Errorf("expected nil for non-Closure file, got %v", syms)
		}
	})

	t.Run("empty file returns nil", func(t *testing.T) {
		path := writeFixture(t, "")
		syms, err := ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if syms != nil {
			t.Errorf("expected nil for empty file, got %v", syms)
		}
	})

	t.Run("mixed content", func(t *testing.T) {
		path := writeFixture(t, `goog.provide('my.ns.App');
goog.require('my.ns.Util');

// Constructor
my.ns.App = function(config) {
};

// Method
my.ns.App.prototype.start = function() {
};
`)
		syms, err := ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(syms) != 3 {
			t.Fatalf("expected 3 symbols, got %d", len(syms))
		}
		want := []struct {
			fqn  string
			line int
		}{
			{"my.ns.App", 1},
			{"my.ns.App", 5},
			{"my.ns.App.prototype.start", 9},
		}
		for i, w := range want {
			if syms[i].FQN != w.fqn {
				t.Errorf("syms[%d].FQN = %q, want %q", i, syms[i].FQN, w.fqn)
			}
			if syms[i].Line != w.line {
				t.Errorf("syms[%d].Line = %d, want %d", i, syms[i].Line, w.line)
			}
		}
	})

	t.Run("column accuracy with double-quote provide", func(t *testing.T) {
		path := writeFixture(t, `goog.provide("my.ns.Foo");
`)
		syms, err := ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(syms) != 1 {
			t.Fatalf("expected 1 symbol, got %d", len(syms))
		}
		// goog.provide("my.ns.Foo") — FQN starts at index 14 regardless of quote style
		if syms[0].Col != 14 {
			t.Errorf("Col = %d, want 14", syms[0].Col)
		}
		if syms[0].EndCol != 14+len("my.ns.Foo") {
			t.Errorf("EndCol = %d, want %d", syms[0].EndCol, 14+len("my.ns.Foo"))
		}
	})

	t.Run("nonexistent file returns error", func(t *testing.T) {
		_, err := ParseFile("/no/such/file.js")
		if err == nil {
			t.Fatal("expected error for nonexistent file, got nil")
		}
	})

	t.Run("provide on later line has correct line number", func(t *testing.T) {
		path := writeFixture(t, `// copyright notice
// more comments
// blank line

goog.provide('my.ns.Late');
`)
		syms, err := ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if len(syms) != 1 {
			t.Fatalf("expected 1 symbol, got %d", len(syms))
		}
		if syms[0].Line != 5 {
			t.Errorf("Line = %d, want 5", syms[0].Line)
		}
	})

	t.Run("assignment without provide or require is not Closure", func(t *testing.T) {
		// A file with function assignments but no goog.provide/require
		// is NOT considered a Closure file
		path := writeFixture(t, `my.ns.Foo = function() {
};
`)
		syms, err := ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if syms != nil {
			t.Errorf("expected nil for file without provide/require, got %v", syms)
		}
	})
}
