package usecase

import "pokedex.com.br/internal/pokedex/domain"

type CreatePokemonInput struct {
	Name string
	Type string
	URL  string
}

type CreatePokemonOutput struct {
	Pokemon domain.Pokemon
}

type DeletePokemonInput struct {
	ID int
}

type DeletePokemonOutput struct {
	DeletedName string
	Remaining   []domain.Pokemon
}

type UpdatePokemonInput struct {
	ID   int
	Name *string
	Type *string
	URL  *string
}

type UpdatePokemonOutput struct {
	Pokemon domain.Pokemon
}

type SearchPokemonInput struct {
	ID   *int
	Name *string
	Type *string
}

type SearchPokemonOutput struct {
	Pokemons []domain.Pokemon
}
