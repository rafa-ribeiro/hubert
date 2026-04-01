package ir

type Endpoint struct {
	Method string
	Path   string

	Request  *Schema
	Response *Schema

	Location CodeLocation
}
