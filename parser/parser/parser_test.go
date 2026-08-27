package parser

import (
	"testing"

	"theforum/parser/lexer"
)

func TestParse_RootMustBeEntry_ReturnsParseError(t *testing.T) {
	_, err := New(lexer.New(`<paragraph>text</paragraph>`), true).Parse()
	if err == nil {
		t.Fatal("Parse() error = nil, want error for non-entry root element")
	}
}

func TestParse_ValidEntryDocument_ReturnsRootNode(t *testing.T) {
	root, err := New(lexer.New(`<entry id="e1"><title>T</title><content></content></entry>`), true).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v, want nil", err)
	}
	if root.Name != "entry" {
		t.Fatalf("root.Name = %q, want %q", root.Name, "entry")
	}
}

func TestParse_SelfClosingTag_ClosesWithoutRequiringEndTag(t *testing.T) {
	root, err := New(lexer.New(`<entry id="e1"><marker/></entry>`), true).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v, want nil", err)
	}
	if len(root.Children) != 1 || root.Children[0].Name != "marker" {
		t.Fatalf("root.Children = %+v, want a single self-closed <marker>", root.Children)
	}
}

func TestParse_MismatchedClosingTag_ReturnsParseError(t *testing.T) {
	_, err := New(lexer.New(`<entry id="e1"><title>Bad</paragraph></entry>`), true).Parse()
	if err == nil {
		t.Fatal("Parse() error = nil, want error for mismatched closing tag")
	}
}

func TestParse_UnclosedTag_ReturnsParseError(t *testing.T) {
	_, err := New(lexer.New(`<entry id="e1"><title>Unclosed`), true).Parse()
	if err == nil {
		t.Fatal("Parse() error = nil, want error for unclosed tag")
	}
}

func TestParse_StrictMode_RejectsUnknownElement(t *testing.T) {
	_, err := New(lexer.New(`<entry id="e1"><bogus/></entry>`), true).Parse()
	if err == nil {
		t.Fatal("Parse() error = nil, want error for unknown element in strict mode")
	}
}

func TestParse_TolerantMode_AcceptsUnknownElement(t *testing.T) {
	_, err := New(lexer.New(`<entry id="e1"><bogus/></entry>`), false).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v, want nil for unknown element in tolerant mode", err)
	}
}

func TestParse_ExtensionElement_IsAlwaysAllowedInStrictMode(t *testing.T) {
	_, err := New(lexer.New(`<entry id="e1"><ext:poll/></entry>`), true).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v, want nil for ext: prefixed element", err)
	}
}

func TestParse_WhitespaceOnlyTextBetweenBlocks_IsStripped(t *testing.T) {
	root, err := New(lexer.New("<entry id=\"e1\">\n  <title>T</title>\n</entry>"), true).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v, want nil", err)
	}
	if len(root.Children) != 1 {
		t.Fatalf("root.Children = %+v, want whitespace-only text nodes stripped", root.Children)
	}
}

func TestParse_MissingRootEntry_ReturnsParseError(t *testing.T) {
	_, err := New(lexer.New(""), true).Parse()
	if err == nil {
		t.Fatal("Parse() error = nil, want error for empty document missing <entry>")
	}
}

func TestParseError_Error_ReturnsMessage(t *testing.T) {
	_, err := New(lexer.New(""), true).Parse()
	pe, ok := err.(*ParseError)
	if !ok {
		t.Fatalf("error type = %T, want *ParseError", err)
	}
	if pe.Error() != pe.Msg {
		t.Fatalf("Error() = %q, want %q", pe.Error(), pe.Msg)
	}
}

func TestParseError_MismatchedClosingTag_CarriesTokenPosition(t *testing.T) {
	_, err := New(lexer.New(`<entry id="e1"></wrong>`), true).Parse()
	pe, ok := err.(*ParseError)
	if !ok {
		t.Fatalf("error type = %T, want *ParseError", err)
	}
	if pe.Line == 0 {
		t.Fatal("ParseError.Line = 0, want a 1-based line number")
	}
}
