package render

import (
	"bytes"
	"fmt"
	"html"
	"strings"

	"theforum/parser/ast"
)

type RenderFunc func(node *ast.Node, r *Renderer) string

type Renderer struct {
	registry map[string]RenderFunc
}

func New() *Renderer {
	r := &Renderer{registry: make(map[string]RenderFunc)}
	r.RegisterCore()
	return r
}

func (r *Renderer) Register(name string, fn RenderFunc) { r.registry[name] = fn }

func (r *Renderer) Render(node *ast.Node) string {
	if node == nil { return "" }
	if node.Type == ast.Text { return html.EscapeString(node.Value) }

	if fn, ok := r.registry[node.Name]; ok {
		return fn(node, r)
	}
	return fmt.Sprintf(`<forum-unknown data-tag="%s" data-fml-kind="unknown">%s</forum-unknown>`, html.EscapeString(node.Name), r.RenderChildren(node))
}

func (r *Renderer) RenderChildren(node *ast.Node) string {
	var buf bytes.Buffer
	for _, child := range node.Children {
		buf.WriteString(r.Render(child))
	}
	return buf.String()
}

func (r *Renderer) RegisterCore() {
	r.Register("entry", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<article class="fml-entry" data-fml-kind="entry" data-fml-id="%s">%s</article>`, html.EscapeString(n.Attributes["id"]), r.RenderChildren(n))
	})
	r.Register("title", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<h1 class="fml-title" data-fml-kind="title">%s</h1>`, r.RenderChildren(n))
	})
	r.Register("metadata", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<header class="fml-metadata" data-fml-kind="metadata">%s</header>`, r.RenderChildren(n))
	})
	r.Register("author", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<address class="fml-author" data-fml-kind="author">%s</address>`, r.RenderChildren(n))
	})
	r.Register("content", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<main class="fml-content" data-fml-kind="content">%s</main>`, r.RenderChildren(n))
	})
	r.Register("section", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<section class="fml-section" data-fml-kind="section">%s</section>`, r.RenderChildren(n))
	})
	r.Register("heading", func(n *ast.Node, r *Renderer) string {
		level := n.Attributes["level"]
		if level == "" {
			level = "1"
		}
		return fmt.Sprintf(`<h%s class="fml-heading" data-fml-kind="heading">%s</h%s>`, level, r.RenderChildren(n), level)
	})
	r.Register("paragraph", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<p class="fml-paragraph" data-fml-kind="paragraph">%s</p>`, r.RenderChildren(n))
	})
	r.Register("quote", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<blockquote class="fml-quote" data-fml-kind="quote">%s</blockquote>`, r.RenderChildren(n))
	})
	r.Register("list", func(n *ast.Node, r *Renderer) string {
		listType := strings.ToLower(n.Attributes["type"])
		if listType == "ordered" {
			return fmt.Sprintf(`<ol class="fml-list" data-fml-kind="list" data-fml-list-type="ordered">%s</ol>`, r.RenderChildren(n))
		}
		return fmt.Sprintf(`<ul class="fml-list" data-fml-kind="list" data-fml-list-type="unordered">%s</ul>`, r.RenderChildren(n))
	})
	r.Register("item", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<li class="fml-item" data-fml-kind="item">%s</li>`, r.RenderChildren(n))
	})
	r.Register("marker", func(n *ast.Node, r *Renderer) string {
		markerType := html.EscapeString(n.Attributes["type"])
		return fmt.Sprintf(`<mark class="fml-marker fml-marker-%s" data-fml-kind="marker" data-fml-type="%s">%s</mark>`, markerType, markerType, r.RenderChildren(n))
	})
	r.Register("breakpoint", func(n *ast.Node, r *Renderer) string {
		breakType := html.EscapeString(n.Attributes["type"])
		id := html.EscapeString(n.Attributes["id"])
		return fmt.Sprintf(`<forum-breakpoint class="fml-breakpoint" id="%s" data-fml-kind="breakpoint" data-fml-type="%s">%s</forum-breakpoint>`, id, breakType, r.RenderChildren(n))
	})
	r.Register("source", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<aside class="fml-source" data-fml-kind="source" id="%s">%s</aside>`, html.EscapeString(n.Attributes["id"]), r.RenderChildren(n))
	})
	r.Register("reference", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<a class="fml-reference" data-fml-kind="reference" href="#%s">%s</a>`, html.EscapeString(n.Attributes["target"]), r.RenderChildren(n))
	})
	r.Register("switch", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<div class="fml-switch" data-fml-kind="switch">%s</div>`, r.RenderChildren(n))
	})
	r.Register("case", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<div class="fml-case" data-fml-kind="case" data-fml-condition="%s">%s</div>`, html.EscapeString(n.Attributes["condition"]), r.RenderChildren(n))
	})
	r.Register("default", func(n *ast.Node, r *Renderer) string {
		return fmt.Sprintf(`<div class="fml-default" data-fml-kind="default">%s</div>`, r.RenderChildren(n))
	})
}