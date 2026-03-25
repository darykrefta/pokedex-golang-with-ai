package usecase

import "pokedex.com.br/internal/pokedex/domain"

type SearchPokemon struct {
	repo domain.PokemonRepository
}

func NewSearchPokemon(repo domain.PokemonRepository) *SearchPokemon {
	return &SearchPokemon{repo: repo}
}

func (s *SearchPokemon) Execute(in SearchPokemonInput) (SearchPokemonOutput, error) {
	filter := domain.PokemonFilter{
		ID:   in.ID,
		Name: in.Name,
		Type: in.Type,
	}
	list := s.repo.Search(filter)
	return SearchPokemonOutput{Pokemons: list}, nil
}
