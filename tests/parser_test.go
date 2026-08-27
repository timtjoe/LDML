package tests

import (
	"strings"
	"testing"

	"theforum/parser/ast"
	"theforum/parser/lexer"
	"theforum/parser/parser"
)

func mustParse(t *testing.T, input string) *ast.Node {
	t.Helper()
	root, err := parser.New(lexer.New(input), true).Parse()
	if err != nil {
		t.Fatalf("Parse() returned error for valid FML: %v", err)
	}
	return root
}

func parseAndError(t *testing.T, input string) error {
	t.Helper()
	_, err := parser.New(lexer.New(input), true).Parse()
	return err
}

func findFirstChild(node *ast.Node, name string) *ast.Node {
	for _, child := range node.Children {
		if child.Name == name {
			return child
		}
		if found := findFirstChild(child, name); found != nil {
			return found
		}
	}
	return nil
}

func firstTextValue(node *ast.Node) string {
	if node == nil {
		return ""
	}
	for _, child := range node.Children {
		if child.Type == ast.Text {
			return strings.TrimSpace(child.Value)
		}
	}
	return ""
}
