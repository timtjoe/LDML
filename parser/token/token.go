package token

type Type string

const (
	StartTag Type = "StartTag"
	EndTag   Type = "EndTag"
	Text     Type = "Text"
	Comment  Type = "Comment"
	EOF      Type = "EOF"
	Error    Type = "Error"
)

type Token struct {
	Type          Type
	Name          string
	Value         string
	Attributes    map[string]string
	Line          int
	Col           int
	Offset        int
	IsSelfClosing bool
}