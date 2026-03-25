package domain

// Pokemon is the core domain entity (agnostic of JSON, HTTP, storage).
type Pokemon struct {
	ID   int
	Name string
	Type string
	URL  string
}
