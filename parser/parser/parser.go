package parser

import (
	"fmt"
	"strings"

	"theforum/parser/ast"
	"theforum/parser/lexer"
	"theforum/parser/token"
)

type Parser struct {
	lex        *lexer.Lexer
	cur        token.Token
	stack      []*ast.Node
	StrictMode bool
}

// ParseError carries the position of the offending token so tooling (e.g. an LSP)
// can turn it into a diagnostic range instead of just a flat message.
type ParseError struct {
	Msg               string
	Line, Col, Offset int
}

func (e *ParseError) Error() string { return e.Msg }

func (p *Parser) errorf(format string, args ...any) error {
	return &ParseError{Msg: fmt.Sprintf(format, args...), Line: p.cur.Line, Col: p.cur.Col, Offset: p.cur.Offset}
}

func New(l *lexer.Lexer, strict bool) *Parser {
	p := &Parser{lex: l, StrictMode: strict, stack: make([]*ast.Node, 0)}
	p.cur = p.lex.Next()
	return p
}

func (p *Parser) Parse() (*ast.Node, error) {
	var root *ast.Node

	for p.cur.Type != token.EOF {
		switch p.cur.Type {
		case token.Error:
			return nil, p.errorf("%s", p.cur.Value)
		case token.Comment:
			p.cur = p.lex.Next()
			continue
		case token.StartTag:
			if len(p.stack) == 0 && p.cur.Name != "entry" {
				return nil, p.errorf("fml error: root element MUST be <entry>")
			}
			if p.StrictMode && !allowed(p.cur.Name) {
				return nil, p.errorf("strict mode: unknown element <%s>", p.cur.Name)
			}
			node := &ast.Node{
				Type:       ast.Element,
				Name:       p.cur.Name,
				Attributes: copyAttrs(p.cur.Attributes),
				Start:      ast.Span{Line: p.cur.Line, Col: p.cur.Col, Offset: p.cur.Offset},
			}
			if len(p.stack) > 0 {
				p.stack[len(p.stack)-1].Children = append(p.stack[len(p.stack)-1].Children, node)
			} else {
				root = node
			}
			p.stack = append(p.stack, node)
			if p.cur.IsSelfClosing {
				p.stack = p.stack[:len(p.stack)-1]
				node.End = ast.Span{Line: p.cur.Line, Col: p.cur.Col, Offset: p.cur.Offset}
			}
		case token.EndTag:
			if len(p.stack) == 0 {
				return nil, p.errorf("mismatched closing tag </%s>", p.cur.Name)
			}
			if p.stack[len(p.stack)-1].Name != p.cur.Name {
				return nil, p.errorf("mismatched closing tag </%s>", p.cur.Name)
			}
			p.stack[len(p.stack)-1].End = ast.Span{Line: p.cur.Line, Col: p.cur.Col, Offset: p.cur.Offset}
			p.stack = p.stack[:len(p.stack)-1]
		case token.Text:
			if len(p.stack) == 0 {
				p.cur = p.lex.Next()
				continue
			}
			if strings.TrimSpace(p.cur.Value) == "" {
				p.cur = p.lex.Next()
				continue
			}
			textNode := &ast.Node{Type: ast.Text, Value: p.cur.Value, Start: ast.Span{Line: p.cur.Line, Col: p.cur.Col, Offset: p.cur.Offset}}
			textNode.End = ast.Span{Line: p.cur.Line, Col: p.cur.Col + len(p.cur.Value), Offset: p.cur.Offset + len(p.cur.Value)}
			p.stack[len(p.stack)-1].Children = append(p.stack[len(p.stack)-1].Children, textNode)
		}
		p.cur = p.lex.Next()
	}

	if len(p.stack) != 0 {
		return nil, p.errorf("unclosed tag <%s>", p.stack[len(p.stack)-1].Name)
	}
	if root == nil {
		return nil, p.errorf("fml error: missing root <entry>")
	}
	return root, nil
}

// CoreElements is the FML 0.1 core vocabulary, exported so tooling (e.g. an LSP's
// completion provider) doesn't need to duplicate this list.
var CoreElements = map[string]bool{
	"entry":      true,
	"title":      true,
	"metadata":   true,
	"author":     true,
	"content":    true,
	"section":    true,
	"heading":    true,
	"paragraph":  true,
	"quote":      true,
	"list":       true,
	"item":       true,
	"marker":     true,
	"breakpoint": true,
	"source":     true,
	"reference":  true,
	"switch":     true,
	"case":       true,
	"default":    true,
}

func allowed(name string) bool {
	if strings.HasPrefix(name, "ext:") {
		return true
	}
	return CoreElements[name]
}

func copyAttrs(attrs map[string]string) map[string]string {
	if len(attrs) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(attrs))
	for k, v := range attrs {
		out[k] = v
	}
	return out
}