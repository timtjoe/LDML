package tests

import "testing"

func TestParserParsesValidEntryDocument(t *testing.T) {
	input := `<entry id="e1" version="0.1">
		<title>Forum Title</title>
		<metadata>
			<author>Jane</author>
		</metadata>
		<content>
			<paragraph>Welcome to <marker type="fact">the forum</marker>.</paragraph>
			<section>
				<heading level="2">Notes</heading>
				<paragraph><breakpoint id="bp-1" type="question">Question?</breakpoint></paragraph>
			</section>
		</content>
	</entry>`

	root := mustParse(t, input)
	if root == nil || root.Name != "entry" {
		t.Fatal("Parse() did not return a valid root <entry> node")
	}
	if got := root.Attributes["id"]; got != "e1" {
		t.Fatalf("root id = %q, want %q", got, "e1")
	}

	title := findFirstChild(root, "title")
	if title == nil || firstTextValue(title) != "Forum Title" {
		t.Fatal("title node not parsed correctly")
	}

	author := findFirstChild(root, "author")
	if author == nil || firstTextValue(author) != "Jane" {
		t.Fatal("author node not parsed correctly")
	}

	marker := findFirstChild(root, "marker")
	if marker == nil || marker.Attributes["type"] != "fact" {
		t.Fatal("marker node not parsed correctly")
	}

	bp := findFirstChild(root, "breakpoint")
	if bp == nil || bp.Attributes["id"] != "bp-1" {
		t.Fatal("breakpoint node not parsed correctly")
	}
}

func TestParserAcceptsNestedSectionAndParagraphStructure(t *testing.T) {
	input := `<entry id="doc-2">
		<title>Nested structure</title>
		<content>
			<section>
				<paragraph>Alpha</paragraph>
				<paragraph>Bravo</paragraph>
			</section>
		</content>
	</entry>`

	root := mustParse(t, input)
	if findFirstChild(root, "section") == nil {
		t.Fatal("section node should be present")
	}
	if findFirstChild(root, "paragraph") == nil {
		t.Fatal("paragraph node should be present")
	}
}
