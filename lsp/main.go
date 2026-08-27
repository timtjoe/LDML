package main

import (
	"encoding/json"
	"log"
	"os"
	"sort"

	"theforum/parser/ast"
	"theforum/parser/lexer"
	"theforum/parser/parser"
)

// server holds per-connection state. A real editor opens one connection per
// workspace, so a single in-memory map keyed by document URI is sufficient.
type server struct {
	in   *rpcReader
	out  *rpcWriter
	docs map[string]string
}

func main() {
	s := &server{in: newRPCReader(os.Stdin), out: newRPCWriter(os.Stdout), docs: map[string]string{}}
	s.run()
}

func (s *server) run() {
	for {
		msg, err := s.in.Read()
		if err != nil {
			log.Println("fml-lsp: connection closed:", err)
			return
		}
		s.handle(msg)
	}
}

func (s *server) handle(msg *rpcMessage) {
	switch msg.Method {
	case "initialize":
		_ = s.out.reply(msg.ID, initializeResult{Capabilities: serverCapabilities{
			TextDocumentSync:   1,
			HoverProvider:      true,
			CompletionProvider: struct{}{},
		}})
	case "initialized":
		// no-op: nothing to do once the client confirms the handshake.
	case "shutdown":
		_ = s.out.reply(msg.ID, nil)
	case "exit":
		os.Exit(0)
	case "textDocument/didOpen":
		var p didOpenParams
		if err := json.Unmarshal(msg.Params, &p); err != nil {
			return
		}
		s.docs[p.TextDocument.URI] = p.TextDocument.Text
		s.publishDiagnostics(p.TextDocument.URI)
	case "textDocument/didChange":
		var p didChangeParams
		if err := json.Unmarshal(msg.Params, &p); err != nil {
			return
		}
		if len(p.ContentChanges) == 0 {
			return
		}
		// Full-document sync only: the last change carries the entire new text.
		s.docs[p.TextDocument.URI] = p.ContentChanges[len(p.ContentChanges)-1].Text
		s.publishDiagnostics(p.TextDocument.URI)
	case "textDocument/didClose":
		var p didCloseParams
		if err := json.Unmarshal(msg.Params, &p); err != nil {
			return
		}
		delete(s.docs, p.TextDocument.URI)
	case "textDocument/hover":
		s.hover(msg)
	case "textDocument/completion":
		s.completion(msg)
	default:
		if msg.ID != nil {
			_ = s.out.replyError(msg.ID, -32601, "method not found: "+msg.Method)
		}
	}
}

func (s *server) publishDiagnostics(uri string) {
	text := s.docs[uri]
	diags := []diagnostic{}

	if parser.LooksLikeFML(text) {
		if _, err := parser.New(lexer.New(text), true).Parse(); err != nil {
			diags = append(diags, newDiagnostic(err))
		}
	}
	// Plain HTML documents bypass the FML parser entirely, so there is nothing to lint.

	_ = s.out.notify("textDocument/publishDiagnostics", publishDiagnosticsParams{URI: uri, Diagnostics: diags})
}

func newDiagnostic(err error) diagnostic {
	line, col := 0, 0
	if pe, ok := err.(*parser.ParseError); ok {
		line = nonNeg(pe.Line - 1)
		col = nonNeg(pe.Col - 1)
	}
	return diagnostic{
		Range:    lspRange{Start: position{Line: line, Character: col}, End: position{Line: line, Character: col + 1}},
		Severity: 1,
		Source:   "fml",
		Message:  err.Error(),
	}
}

func nonNeg(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

func (s *server) hover(msg *rpcMessage) {
	var p textDocumentPositionParams
	if err := json.Unmarshal(msg.Params, &p); err != nil {
		_ = s.out.reply(msg.ID, nil)
		return
	}
	text := s.docs[p.TextDocument.URI]
	if !parser.LooksLikeFML(text) {
		_ = s.out.reply(msg.ID, nil)
		return
	}
	root, err := parser.New(lexer.New(text), false).Parse()
	if err != nil {
		_ = s.out.reply(msg.ID, nil)
		return
	}
	node := nodeAt(root, p.Position.Line+1, p.Position.Character+1)
	if node == nil {
		_ = s.out.reply(msg.ID, nil)
		return
	}
	_ = s.out.reply(msg.ID, hoverResult{Contents: markupContent{Kind: "markdown", Value: describe(node)}})
}

// nodeAt walks the AST for the innermost element whose span contains (line, col).
func nodeAt(n *ast.Node, line, col int) *ast.Node {
	if n == nil || n.Type != ast.Element {
		return nil
	}
	if !within(n, line, col) {
		return nil
	}
	best := n
	for _, child := range n.Children {
		if found := nodeAt(child, line, col); found != nil {
			best = found
		}
	}
	return best
}

func within(n *ast.Node, line, col int) bool {
	start, end := n.Start, n.End
	if line < start.Line || line > end.Line {
		return false
	}
	if line == start.Line && col < start.Col {
		return false
	}
	if line == end.Line && col > end.Col {
		return false
	}
	return true
}

func describe(n *ast.Node) string {
	desc := "`<" + n.Name + ">` (FML element)"
	if len(n.Attributes) > 0 {
		desc += "\n\nAttributes:"
		keys := make([]string, 0, len(n.Attributes))
		for k := range n.Attributes {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			desc += "\n- `" + k + "` = `" + n.Attributes[k] + "`"
		}
	}
	return desc
}

func (s *server) completion(msg *rpcMessage) {
	names := make([]string, 0, len(parser.CoreElements))
	for name := range parser.CoreElements {
		names = append(names, name)
	}
	sort.Strings(names)

	items := make([]completionItem, 0, len(names))
	for _, name := range names {
		items = append(items, completionItem{
			Label:            name,
			Kind:             14, // Keyword
			Detail:           "FML element",
			InsertText:       name + ">$0</" + name + ">",
			InsertTextFormat: 2,
		})
	}
	_ = s.out.reply(msg.ID, items)
}
