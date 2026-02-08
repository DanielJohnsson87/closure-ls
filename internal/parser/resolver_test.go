package parser_test

import (
	"testing"

	"github.com/DanielJohnsson87/closure-ls/internal/parser"
)

func TestExtractDottedExpression(t *testing.T) {

	t.Run("Simple dotted expression", func(t *testing.T) {
		content := "var x = foo.bar.baz;"
		result := parser.ExtractDottedExpression(content, 0, 10)
		expected := "foo.bar.baz"
		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}
	})

	t.Run("Cursor at start of expression", func(t *testing.T) {
		content := "var x = foo.bar.baz;"
		result := parser.ExtractDottedExpression(content, 0, 8)
		expected := "foo.bar.baz"
		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}
	})

	t.Run("Cursor at end of expression", func(t *testing.T) {
		content := "var x = foo.bar.baz;"
		result := parser.ExtractDottedExpression(content, 0, 18)
		expected := "foo.bar.baz"
		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}
	})

	t.Run("Multiline content", func(t *testing.T) {
		content := "var a = 1;\nmy.ns.Foo.doSomething();\nvar b = 2;"
		result := parser.ExtractDottedExpression(content, 1, 5)
		expected := "my.ns.Foo.doSomething"
		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}
	})

	t.Run("Single identifier no dots", func(t *testing.T) {
		content := "var x = something;"
		result := parser.ExtractDottedExpression(content, 0, 10)
		expected := "something"
		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}
	})

	t.Run("Cursor on whitespace returns empty", func(t *testing.T) {
		content := "foo.bar   baz.qux"
		result := parser.ExtractDottedExpression(content, 0, 8)
		expected := ""
		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}
	})

	t.Run("Out of bounds line returns empty", func(t *testing.T) {
		content := "foo.bar"
		result := parser.ExtractDottedExpression(content, 5, 0)
		expected := ""
		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}
	})

	t.Run("Prototype method call", func(t *testing.T) {
		content := "  this.myService.doThing(arg1, arg2);"
		result := parser.ExtractDottedExpression(content, 0, 20)
		expected := "this.myService.doThing"
		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}
	})

	t.Run("Assignment LHS", func(t *testing.T) {
		content := "my.ns.Foo.prototype.bar = function(a, b) {"
		result := parser.ExtractDottedExpression(content, 0, 0)
		expected := "my.ns.Foo.prototype.bar"
		if result != expected {
			t.Errorf("Expected %q, got %q", expected, result)
		}
	})
}
