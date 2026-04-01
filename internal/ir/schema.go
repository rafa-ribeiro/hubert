package ir

type Schema struct {
	Name   string
	Fields []Field
}

type Field struct {
	Name string
	Type string
}
