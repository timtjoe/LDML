package ast

type Type string

const (
	Element Type = "element"
	Text    Type = "text"
)

type Span struct {
	Line, Col, Offset int
}

type Node struct {
	Type       Type
	Name       string
	Attributes map[string]string
	Children   []*Node
	Value      string
	Start, End Span
}