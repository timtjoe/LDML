package lexer

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"theforum/parser/token"
)

// Lexer processes FML characters into tokens based on the state machine[cite: 2].
type Lexer struct {
	input   []byte
	pos     int
	readPos int
	ch      rune
	line    int
	col     int
}

// New initializes the Lexer and discards the BOM if present[cite: 2].
func New(input string) *Lexer {
	l := &Lexer{input: []byte(input), line: 1, col: 0}
	l.readChar()
	// Discard Byte Order Mark (BOM) U+FEFF during tokenization[cite: 2].
	if l.ch == '\uFEFF' {
		l.readChar()
	}
	return l
}

func (l *Lexer) readChar() {
	if l.readPos >= len(l.input) {
		l.ch = 0
	} else {
		r, size := utf8.DecodeRune(l.input[l.readPos:])
		if l.isIllegalControl(r) {
			l.ch = -1 // Trigger strict mode error for illegal control chars
			return
		}
		l.ch = r
		l.pos = l.readPos
		l.readPos += size
		l.col++
		if l.ch == '\n' {
			l.line++
			l.col = 0
		}
	}
}

// isIllegalControl checks for prohibited control characters[cite: 2].
func (l *Lexer) isIllegalControl(r rune) bool {
	return (r >= 0x0000 && r <= 0x0008) || (r >= 0x000B && r <= 0x000C) ||
		(r >= 0x000E && r <= 0x001F) || (r >= 0x007F && r <= 0x009F)
}

// Next implements the Tokenizer State Machine[cite: 2].
func (l *Lexer) Next() token.Token {
	if l.ch == -1 {
		return l.errToken("illegal control character")
	}
	if l.ch == 0 {
		return token.Token{Type: token.EOF}
	}

	// DATA State[cite: 2]
	if l.ch == '<' {
		startLine, startCol, startPos := l.line, l.col, l.pos
		l.readChar()
		// TAG_OPEN State[cite: 2]
		if l.ch == '!' {
			return l.readComment(startLine, startCol, startPos)
		}
		if l.ch == '/' {
			return l.readEndTag(startLine, startCol, startPos)
		}
		if l.ch >= 'a' && l.ch <= 'z' {
			return l.readStartTag(startLine, startCol, startPos)
		}
		return l.errToken("fatal syntax error in TAG_OPEN")
	}

	return l.readText()
}

func (l *Lexer) readStartTag(line, col, pos int) token.Token {
	tok := token.Token{
		Type:       token.StartTag,
		Line:       line,
		Col:        col,
		Offset:     pos,
		Attributes: make(map[string]string),
	}

	// TAG_NAME State[cite: 2]
	var nameBuf bytes.Buffer
	for (l.ch >= 'a' && l.ch <= 'z') || (l.ch >= '0' && l.ch <= '9') || l.ch == '-' || l.ch == '_' || l.ch == ':' {
		nameBuf.WriteRune(l.ch)
		l.readChar()
	}
	tok.Name = nameBuf.String()

	// Parse Attributes
	for {
		l.skipWhitespace()
		if l.ch == '/' {
			l.readChar()
			if l.ch == '>' {
				l.readChar()
				tok.IsSelfClosing = true
				break
			}
			return l.errToken("expected '>' after '/' in self-closing tag")
		}
		if l.ch == '>' {
			l.readChar()
			break
		}
		if l.ch == 0 {
			return l.errToken("unexpected EOF in start tag")
		}

		// ATTR_NAME State[cite: 2]
		var attrBuf bytes.Buffer
		for (l.ch >= 'a' && l.ch <= 'z') || (l.ch >= '0' && l.ch <= '9') || l.ch == '-' || l.ch == '_' || l.ch == ':' {
			attrBuf.WriteRune(l.ch)
			l.readChar()
		}
		attrName := attrBuf.String()
		if attrName == "" {
			return l.errToken("invalid attribute name")
		}

		l.skipWhitespace()
		if l.ch != '=' {
			return l.errToken("expected '=' after attribute name")
		}
		l.readChar() // skip '='
		l.skipWhitespace()

		// ATTR_VALUE_BEFORE State[cite: 2]
		if l.ch != '"' && l.ch != '\'' {
			return l.errToken("unquoted attribute values are prohibited") // Strict compliance[cite: 2]
		}
		quote := l.ch
		l.readChar()

		// ATTR_VALUE State[cite: 2]
		var valBuf bytes.Buffer
		for l.ch != quote && l.ch != 0 {
			if l.ch == '&' {
				ent, err := l.readEntity()
				if err != nil {
					return l.errToken(err.Error())
				}
				valBuf.WriteString(ent)
			} else {
				valBuf.WriteRune(l.ch)
				l.readChar()
			}
		}
		if l.ch == 0 {
			return l.errToken("unexpected EOF in attribute value")
		}
		l.readChar() // skip closing quote
		tok.Attributes[attrName] = valBuf.String()
	}
	return tok
}

func (l *Lexer) readEndTag(line, col, pos int) token.Token {
	l.readChar() // skip '/'
	var nameBuf bytes.Buffer
	for (l.ch >= 'a' && l.ch <= 'z') || (l.ch >= '0' && l.ch <= '9') || l.ch == '-' || l.ch == '_' || l.ch == ':' {
		nameBuf.WriteRune(l.ch)
		l.readChar()
	}
	if l.ch != '>' {
		return l.errToken("expected '>' closing tag")
	}
	l.readChar()
	return token.Token{Type: token.EndTag, Name: nameBuf.String(), Line: line, Col: col, Offset: pos}
}

func (l *Lexer) readText() token.Token {
	tok := token.Token{Type: token.Text, Line: l.line, Col: l.col, Offset: l.pos}
	var valBuf bytes.Buffer
	for l.ch != '<' && l.ch != 0 {
		if l.ch == '&' {
			ent, err := l.readEntity()
			if err != nil {
				return l.errToken(err.Error())
			}
			valBuf.WriteString(ent)
		} else {
			valBuf.WriteRune(l.ch)
			l.readChar()
		}
	}
	tok.Value = valBuf.String()
	return tok
}

func (l *Lexer) readComment(line, col, pos int) token.Token {
	if !strings.HasPrefix(string(l.input[l.pos:]), "!--") {
		return l.errToken("invalid comment start")
	}
	l.readChar() // !
	l.readChar() // -
	l.readChar() // -

	var valBuf bytes.Buffer
	for {
		if l.ch == 0 {
			return l.errToken("unclosed comment")
		}
		if l.ch == '-' && strings.HasPrefix(string(l.input[l.pos:]), "-->") {
			l.readChar() // -
			l.readChar() // -
			l.readChar() // >
			break
		}
		valBuf.WriteRune(l.ch)
		l.readChar()
	}

	if strings.Contains(valBuf.String(), "--") {
		return l.errToken("sequence '--' must not appear inside comment")
	}

	return token.Token{Type: token.Comment, Value: valBuf.String(), Line: line, Col: col, Offset: pos}
}

func (l *Lexer) readEntity() (string, error) {
	l.readChar() // skip '&'
	var entBuf bytes.Buffer
	for l.ch != ';' && l.ch != 0 {
		entBuf.WriteRune(l.ch)
		l.readChar()
	}
	if l.ch == 0 {
		return "", fmt.Errorf("unclosed entity reference")
	}
	l.readChar() // skip ';'

	entStr := entBuf.String()
	switch entStr {
	case "amp":
		return "&", nil
	case "lt":
		return "<", nil
	case "gt":
		return ">", nil
	case "quot":
		return "\"", nil
	case "apos":
		return "'", nil
	}

	if strings.HasPrefix(entStr, "#x") {
		val, err := strconv.ParseInt(entStr[2:], 16, 32)
		if err == nil {
			return string(rune(val)), nil
		}
	} else if strings.HasPrefix(entStr, "#") {
		val, err := strconv.ParseInt(entStr[1:], 10, 32)
		if err == nil {
			return string(rune(val)), nil
		}
	}

	return "", fmt.Errorf("invalid or prohibited entity reference: &%s;", entStr)
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

func (l *Lexer) errToken(msg string) token.Token {
	return token.Token{
		Type:  token.Error,
		Value: fmt.Sprintf("Line %d, Col %d: %s", l.line, l.col, msg),
		Line:  l.line,
		Col:   l.col,
	}
}