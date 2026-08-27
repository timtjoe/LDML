package render

import (
	"strings"
	"testing"

	"theforum/parser/ast"
)

func text(value string) *ast.Node { return &ast.Node{Type: ast.Text, Value: value} }

func elem(name string, attrs map[string]string, children ...*ast.Node) *ast.Node {
	return &ast.Node{Type: ast.Element, Name: name, Attributes: attrs, Children: children}
}

func TestRender_TextNode_EscapesHTML(t *testing.T) {
	out := New().Render(text("<script>"))
	if out != "&lt;script&gt;" {
		t.Fatalf("Render(text) = %q, want escaped output", out)
	}
}

func TestRender_UnregisteredElement_FallsBackToForumUnknown(t *testing.T) {
	out := New().Render(elem("mystery", nil))
	if !strings.Contains(out, `<forum-unknown data-tag="mystery"`) {
		t.Fatalf("Render(unknown) = %q, want a forum-unknown fallback wrapper", out)
	}
}

func TestRender_Entry_RendersArticleWithID(t *testing.T) {
	out := New().Render(elem("entry", map[string]string{"id": "e1"}))
	if !strings.Contains(out, `<article class="fml-entry"`) || !strings.Contains(out, `data-fml-id="e1"`) {
		t.Fatalf("Render(entry) = %q, want an <article> tagged with the entry id", out)
	}
}

func TestRender_Heading_UsesLevelAttributeForTagName(t *testing.T) {
	out := New().Render(elem("heading", map[string]string{"level": "3"}, text("Notes")))
	if !strings.HasPrefix(out, "<h3 ") || !strings.HasSuffix(out, "</h3>") {
		t.Fatalf("Render(heading level=3) = %q, want an <h3>...</h3> wrapper", out)
	}
}

func TestRender_Heading_DefaultsToLevelOneWhenAttributeMissing(t *testing.T) {
	out := New().Render(elem("heading", nil, text("Notes")))
	if !strings.HasPrefix(out, "<h1 ") {
		t.Fatalf("Render(heading) = %q, want a default <h1> when level is unset", out)
	}
}

func TestRender_OrderedList_RendersAsOL(t *testing.T) {
	out := New().Render(elem("list", map[string]string{"type": "ordered"}))
	if !strings.HasPrefix(out, "<ol ") {
		t.Fatalf("Render(list type=ordered) = %q, want <ol>", out)
	}
}

func TestRender_UnorderedList_RendersAsUL(t *testing.T) {
	out := New().Render(elem("list", nil))
	if !strings.HasPrefix(out, "<ul ") {
		t.Fatalf("Render(list) = %q, want <ul> by default", out)
	}
}

func TestRender_Marker_EscapesTypeAttribute(t *testing.T) {
	out := New().Render(elem("marker", map[string]string{"type": `"><img>`}))
	if strings.Contains(out, `<img>`) {
		t.Fatalf("Render(marker) = %q, marker type attribute was not escaped", out)
	}
}

func TestRender_Reference_LinksToTargetFragment(t *testing.T) {
	out := New().Render(elem("reference", map[string]string{"target": "src-1"}, text("cite")))
	if !strings.Contains(out, `href="#src-1"`) {
		t.Fatalf("Render(reference) = %q, want href pointing at #src-1", out)
	}
}

func TestRender_NilNode_ReturnsEmptyString(t *testing.T) {
	if out := New().Render(nil); out != "" {
		t.Fatalf("Render(nil) = %q, want empty string", out)
	}
}

func TestRenderChildren_ConcatenatesEachChildInOrder(t *testing.T) {
	out := New().RenderChildren(elem("content", nil, text("a"), text("b")))
	if out != "ab" {
		t.Fatalf("RenderChildren = %q, want %q", out, "ab")
	}
}

func TestRegister_OverridesRendererForGivenTagName(t *testing.T) {
	r := New()
	r.Register("paragraph", func(n *ast.Node, r *Renderer) string { return "custom" })
	if out := r.Render(elem("paragraph", nil)); out != "custom" {
		t.Fatalf("Render(paragraph) = %q, want the overridden renderer output %q", out, "custom")
	}
}
