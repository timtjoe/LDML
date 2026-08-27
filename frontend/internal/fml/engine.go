package fml

import (
	"regexp"
	"strings"

	"theforum/parser/ast"
	"theforum/parser/lexer"
	"theforum/parser/parser"
	"theforum/parser/render"
)

var htmlTitleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

func Parse(input string) (*ast.Node, error) {
	return parser.New(lexer.New(input), true).Parse()
}

func Validate(input string) error {
	_, err := Render(input)
	return err
}

// IsFML sniffs the document the same way an HTML engine reads a doctype: it looks
// past a leading BOM, whitespace and comments for a root <entry> tag. Anything else
// is treated as plain HTML and never touches the FML parser.
func IsFML(input string) bool {
	return parser.LooksLikeFML(input)
}

// Doc is the result of running a document through the pipeline: FML source is parsed
// and rendered to HTML, plain HTML source is sanitized and passed through untouched
// from the consumer's point of view - either way the caller only ever sees HTML.
type Doc struct {
	HTML  string
	Title string
	IsFML bool
}

// Render implements the "create a file as either HTML or FML" pipeline: FML input is
// parsed/validated and rendered to HTML; plain HTML input bypasses the FML parser
// entirely and is only sanitized. Consumers (frontend, API clients) never need to
// know which source language produced the HTML they receive.
func Render(input string) (Doc, error) {
	if IsFML(input) {
		root, err := Parse(input)
		if err != nil {
			return Doc{}, err
		}
		return Doc{HTML: render.New().Render(root), Title: title(root), IsFML: true}, nil
	}
	return Doc{HTML: sanitize(input), Title: htmlTitle(input), IsFML: false}, nil
}

// Preview is kept for callers that only need the rendered HTML and title.
func Preview(input string) (string, string, error) {
	doc, err := Render(input)
	if err != nil {
		return "", "", err
	}
	return doc.HTML, doc.Title, nil
}

func Title(input string) string {
	doc, err := Render(input)
	if err != nil {
		return ""
	}
	return doc.Title
}

func htmlTitle(input string) string {
	m := htmlTitleRe.FindStringSubmatch(input)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(m[1])
}

func title(node *ast.Node) string {
	if node == nil {
		return ""
	}
	if node.Name == "title" {
		for _, child := range node.Children {
			if child.Type == ast.Text {
				return strings.TrimSpace(child.Value)
			}
		}
	}
	for _, child := range node.Children {
		if result := title(child); result != "" {
			return result
		}
	}
	return ""
}
