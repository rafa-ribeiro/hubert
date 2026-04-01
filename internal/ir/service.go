package ir

type Service struct {
	Name     string
	Path     string
	Language string

	Endpoints []*Endpoint
}
