package tests

import "testing"

func TestParserRejectsUppercaseTagInStrictMode(t *testing.T) {
	input := `<ENTRY id="bad"><title>Broken</title></ENTRY>`
	if err := parseAndError(t, input); err == nil {
		t.Fatal("Parse() expected error for uppercase tag but got nil")
	}
}

func TestParserRejectsMismatchedClosingTag(t *testing.T) {
	input := `<entry id="e1"><title>Bad</paragraph></entry>`
	if err := parseAndError(t, input); err == nil {
		t.Fatal("Parse() expected error for mismatched closing tag but got nil")
	}
}

func TestParserRejectsIllegalEntityReference(t *testing.T) {
	input := `<entry id="e1"><title>Bad &bogus;</title></entry>`
	if err := parseAndError(t, input); err == nil {
		t.Fatal("Parse() expected error for invalid entity reference but got nil")
	}
}

func TestParserRejectsUnexpectedRootElement(t *testing.T) {
	input := `<paragraph>Not allowed at root</paragraph>`
	if err := parseAndError(t, input); err == nil {
		t.Fatal("Parse() expected error for invalid root element but got nil")
	}
}
