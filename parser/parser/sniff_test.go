package parser

import "testing"

func TestLooksLikeFML_EntryRoot_ReturnsTrue(t *testing.T) {
	if !LooksLikeFML(`<entry id="e1"></entry>`) {
		t.Fatal("LooksLikeFML() = false, want true for a document rooted at <entry>")
	}
}

func TestLooksLikeFML_PlainHTML_ReturnsFalse(t *testing.T) {
	if LooksLikeFML(`<!DOCTYPE html><html><body>hi</body></html>`) {
		t.Fatal("LooksLikeFML() = true, want false for plain HTML")
	}
}

func TestLooksLikeFML_LeadingWhitespace_IsSkipped(t *testing.T) {
	if !LooksLikeFML("\n\t  <entry id=\"e1\"></entry>") {
		t.Fatal("LooksLikeFML() = false, want true when <entry> follows leading whitespace")
	}
}

func TestLooksLikeFML_LeadingComment_IsSkipped(t *testing.T) {
	if !LooksLikeFML(`<!-- note --><entry id="e1"></entry>`) {
		t.Fatal("LooksLikeFML() = false, want true when <entry> follows a leading comment")
	}
}

func TestLooksLikeFML_ByteOrderMark_IsSkipped(t *testing.T) {
	if !LooksLikeFML("\uFEFF<entry id=\"e1\"></entry>") {
		t.Fatal("LooksLikeFML() = false, want true when a BOM precedes <entry>")
	}
}

func TestLooksLikeFML_TagNamePrefixMismatch_ReturnsFalse(t *testing.T) {
	if LooksLikeFML(`<entrypoint></entrypoint>`) {
		t.Fatal("LooksLikeFML() = true, want false for a tag that merely starts with 'entry'")
	}
}

func TestLooksLikeFML_UnterminatedLeadingComment_ReturnsFalse(t *testing.T) {
	if LooksLikeFML(`<!-- never closed <entry id="e1"></entry>`) {
		t.Fatal("LooksLikeFML() = true, want false when the leading comment never closes")
	}
}
