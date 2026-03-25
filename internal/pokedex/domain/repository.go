package domain

// PokemonRepository persists and queries Pokémon without exposing storage details.
type PokemonRepository interface {
	Save(pokemon Pokemon) (Pokemon, error)
	DeleteByID(id int) (deletedName string, remaining []Pokemon, err error)
	UpdateByID(id int, name, pokemonType, url *string) (Pokemon, error)
	Search(filter PokemonFilter) []Pokemon
	GetByID(id int) (Pokemon, error)
}

// PokemonFilter describes optional search criteria (all specified fields apply as AND).
type PokemonFilter struct {
	ID   *int
	Name *string
	Type *string
}
