package ir

type Usage struct {
	Service string

	Method string
	Path   string

	Request *Schema

	Location CodeLocation
}
