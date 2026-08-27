package lexer

import (
	"testing"

	"theforum/parser/token"
)

func TestNext_StartTag_ReadsName(t *testing.T) {
	tok := New(`<entry>`).Next()
	if tok.Type != token.StartTag {
		t.Fatalf("Type = %v, want StartTag", tok.Type)
	}
	if tok.Name != "entry" {
		t.Fatalf("Name = %q, want %q", tok.Name, "entry")
	}
}

func TestNext_StartTag_ReadsQuotedAttribute(t *testing.T) {
	tok := New(`<entry id="e1">`).Next()
	if got := tok.Attributes["id"]; got != "e1" {
		t.Fatalf("Attributes[id] = %q, want %q", got, "e1")
	}
}

func TestNext_StartTag_SingleQuotedAttributeIsAccepted(t *testing.T) {
	tok := New(`<entry id='e1'>`).Next()
	if got := tok.Attributes["id"]; got != "e1" {
		t.Fatalf("Attributes[id] = %q, want %q", got, "e1")
	}
}

func TestNext_StartTag_UnquotedAttributeIsRejected(t *testing.T) {
	tok := New(`<entry id=e1>`).Next()
	if tok.Type != token.Error {
		t.Fatalf("Type = %v, want Error for unquoted attribute value", tok.Type)
	}
}

func TestNext_SelfClosingTag_SetsIsSelfClosing(t *testing.T) {
	tok := New(`<marker/>`).Next()
	if !tok.IsSelfClosing {
		t.Fatal("IsSelfClosing = false, want true for '<marker/>'")
	}
}

func TestNext_EndTag_ReadsName(t *testing.T) {
	tok := New(`</entry>`).Next()
	if tok.Type != token.EndTag {
		t.Fatalf("Type = %v, want EndTag", tok.Type)
	}
	if tok.Name != "entry" {
		t.Fatalf("Name = %q, want %q", tok.Name, "entry")
	}
}

func TestNext_Text_StopsBeforeNextTag(t *testing.T) {
	tok := New(`hello<entry>`).Next()
	if tok.Value != "hello" {
		t.Fatalf("Value = %q, want %q", tok.Value, "hello")
	}
}

func TestNext_Text_ExpandsPredefinedEntity(t *testing.T) {
	tok := New(`a &amp; b`).Next()
	if tok.Value != "a & b" {
		t.Fatalf("Value = %q, want %q", tok.Value, "a & b")
	}
}

func TestNext_Text_ExpandsDecimalCharacterReference(t *testing.T) {
	tok := New(`&#65;`).Next()
	if tok.Value != "A" {
		t.Fatalf("Value = %q, want %q", tok.Value, "A")
	}
}

func TestNext_Text_ExpandsHexCharacterReference(t *testing.T) {
	tok := New(`&#x41;`).Next()
	if tok.Value != "A" {
		t.Fatalf("Value = %q, want %q", tok.Value, "A")
	}
}

func TestNext_Text_RejectsUnknownEntity(t *testing.T) {
	tok := New(`&bogus;`).Next()
	if tok.Type != token.Error {
		t.Fatalf("Type = %v, want Error for unknown entity", tok.Type)
	}
}

func TestNext_Comment_IsCapturedAsCommentToken(t *testing.T) {
	tok := New(`<!-- note -->`).Next()
	if tok.Type != token.Comment {
		t.Fatalf("Type = %v, want Comment", tok.Type)
	}
	if tok.Value != " note " {
		t.Fatalf("Value = %q, want %q", tok.Value, " note ")
	}
}

func TestNext_Comment_RejectsDoubleDashInsideBody(t *testing.T) {
	tok := New(`<!-- a -- b -->`).Next()
	if tok.Type != token.Error {
		t.Fatalf("Type = %v, want Error for '--' inside a comment", tok.Type)
	}
}

func TestNext_IllegalControlCharacter_ProducesErrorToken(t *testing.T) {
	tok := New("\x01").Next()
	if tok.Type != token.Error {
		t.Fatalf("Type = %v, want Error for illegal control character", tok.Type)
	}
}

func TestNew_DiscardsLeadingByteOrderMark(t *testing.T) {
	tok := New("\uFEFF<entry>").Next()
	if tok.Type != token.StartTag || tok.Name != "entry" {
		t.Fatalf("BOM was not discarded before tokenizing: %+v", tok)
	}
}

func TestNext_EmptyInput_ReturnsEOF(t *testing.T) {
	tok := New("").Next()
	if tok.Type != token.EOF {
		t.Fatalf("Type = %v, want EOF for empty input", tok.Type)
	}
}
