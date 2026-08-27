package tests

import (
	"strings"
	"testing"

	"theforum/parser/lexer"
	"theforum/parser/parser"
	"theforum/parser/render"
)

func TestHTMLRendererPreservesSemanticMarkup(t *testing.T) {
	input := `<entry id="doc-1">
		<title>Article</title>
		<content>
			<paragraph>Read <marker type="fact">this</marker> and <reference target="src-1">source</reference>.</paragraph>
			<source id="src-1"><paragraph>Primary source</paragraph></source>
			<paragraph><breakpoint id="bp-7" type="note">Note</breakpoint></paragraph>
		</content>
	</entry>`

	root, err := parser.New(lexer.New(input), true).Parse()
	if err != nil {
		t.Fatalf("Parse() returned error: %v", err)
	}

	htmlOut := render.New().Render(root)
	if !strings.Contains(htmlOut, `class="fml-marker`) {
		t.Fatal("HTML output should preserve marker semantics")
	}
	if !strings.Contains(htmlOut, `data-fml-kind="breakpoint"`) {
		t.Fatal("HTML output should preserve breakpoint semantics")
	}
	if !strings.Contains(htmlOut, `class="fml-reference"`) {
		t.Fatal("HTML output should preserve reference semantics")
	}
	if !strings.Contains(htmlOut, `class="fml-source"`) {
		t.Fatal("HTML output should preserve source semantics")
	}
}
