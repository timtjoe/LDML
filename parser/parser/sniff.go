package parser

import "strings"

// LooksLikeFML sniffs a document the same way an HTML engine reads a doctype: past
// a leading BOM, whitespace and comments, does it declare a root <entry> tag? This
// lets any consumer (the frontend, an LSP, a CLI) decide whether to run the FML
// parser at all without duplicating the check.
func LooksLikeFML(input string) bool {
	s := strings.TrimPrefix(input, "\uFEFF")
	for {
		s = strings.TrimLeft(s, " \t\r\n")
		if strings.HasPrefix(s, "<!--") {
			if end := strings.Index(s, "-->"); end != -1 {
				s = s[end+len("-->"):]
				continue
			}
			return false
		}
		break
	}
	if !strings.HasPrefix(s, "<entry") {
		return false
	}
	rest := s[len("<entry"):]
	return rest == "" || rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\r' || rest[0] == '\n' || rest[0] == '>' || rest[0] == '/'
}
