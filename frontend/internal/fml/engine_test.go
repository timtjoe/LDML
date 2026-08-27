package fml

import "testing"

func TestIsFML_EntryDocument_ReturnsTrue(t *testing.T) {
	if !IsFML(`<entry id="e1"></entry>`) {
		t.Fatal("IsFML() = false, want true for a document rooted at <entry>")
	}
}

func TestIsFML_PlainHTML_ReturnsFalse(t *testing.T) {
	if IsFML(`<p>hello</p>`) {
		t.Fatal("IsFML() = true, want false for plain HTML")
	}
}

func TestRender_ValidFML_ProducesHTMLAndDetectsFML(t *testing.T) {
	doc, err := Render(`<entry id="e1"><title>T</title><content></content></entry>`)
	if err != nil {
		t.Fatalf("Render() error = %v, want nil", err)
	}
	if !doc.IsFML {
		t.Fatal("doc.IsFML = false, want true for an <entry> document")
	}
}

func TestRender_ValidFML_ExtractsTitleFromTitleElement(t *testing.T) {
	doc, err := Render(`<entry id="e1"><title>My Title</title><content></content></entry>`)
	if err != nil {
		t.Fatalf("Render() error = %v, want nil", err)
	}
	if doc.Title != "My Title" {
		t.Fatalf("doc.Title = %q, want %q", doc.Title, "My Title")
	}
}

func TestRender_ValidFML_RendersSemanticHTML(t *testing.T) {
	doc, err := Render(`<entry id="e1"><title>T</title><content><paragraph>Hi</paragraph></content></entry>`)
	if err != nil {
		t.Fatalf("Render() error = %v, want nil", err)
	}
	if !contains(doc.HTML, `class="fml-paragraph"`) {
		t.Fatalf("doc.HTML = %q, want rendered <paragraph> markup", doc.HTML)
	}
}

func TestRender_InvalidFML_ReturnsParseError(t *testing.T) {
	_, err := Render(`<entry id="e1"><title>Unclosed`)
	if err == nil {
		t.Fatal("Render() error = nil, want a parse error for malformed FML")
	}
}

func TestRender_PlainHTML_IsNotTreatedAsFML(t *testing.T) {
	doc, err := Render(`<p>hello</p>`)
	if err != nil {
		t.Fatalf("Render() error = %v, want nil", err)
	}
	if doc.IsFML {
		t.Fatal("doc.IsFML = true, want false for plain HTML input")
	}
}

func TestRender_PlainHTML_SanitizesScriptTags(t *testing.T) {
	doc, err := Render(`<p>hi</p><script>alert(1)</script>`)
	if err != nil {
		t.Fatalf("Render() error = %v, want nil", err)
	}
	if contains(doc.HTML, "<script") {
		t.Fatalf("doc.HTML = %q, want <script> stripped", doc.HTML)
	}
}

func TestRender_PlainHTML_ExtractsTitleTag(t *testing.T) {
	doc, err := Render(`<html><head><title>Page Title</title></head><body></body></html>`)
	if err != nil {
		t.Fatalf("Render() error = %v, want nil", err)
	}
	if doc.Title != "Page Title" {
		t.Fatalf("doc.Title = %q, want %q", doc.Title, "Page Title")
	}
}

func TestValidate_ValidFML_ReturnsNilError(t *testing.T) {
	if err := Validate(`<entry id="e1"><title>T</title><content></content></entry>`); err != nil {
		t.Fatalf("Validate() error = %v, want nil", err)
	}
}

func TestValidate_MalformedFML_ReturnsError(t *testing.T) {
	if err := Validate(`<entry id="e1"><title>Unclosed`); err == nil {
		t.Fatal("Validate() error = nil, want error for malformed FML")
	}
}

func TestValidate_PlainHTML_ReturnsNilError(t *testing.T) {
	if err := Validate(`<p>hello</p>`); err != nil {
		t.Fatalf("Validate() error = %v, want nil for plain HTML passthrough", err)
	}
}

func TestPreview_ValidFML_ReturnsHTMLAndTitle(t *testing.T) {
	html, title, err := Preview(`<entry id="e1"><title>T</title><content></content></entry>`)
	if err != nil {
		t.Fatalf("Preview() error = %v, want nil", err)
	}
	if title != "T" {
		t.Fatalf("title = %q, want %q", title, "T")
	}
	if !contains(html, "fml-entry") {
		t.Fatalf("html = %q, want rendered entry markup", html)
	}
}

func TestTitle_MalformedInput_ReturnsEmptyString(t *testing.T) {
	if got := Title(`<entry id="e1"><title>Unclosed`); got != "" {
		t.Fatalf("Title() = %q, want empty string on parse error", got)
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && (needle == "" || indexOf(haystack, needle) >= 0)
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
