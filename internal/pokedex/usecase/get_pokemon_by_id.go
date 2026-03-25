package usecase

import "pokedex.com.br/internal/pokedex/domain"

type GetPokemonByID struct {
	repo domain.PokemonRepository
}

func NewGetPokemonByID(repo domain.PokemonRepository) *GetPokemonByID {
	return &GetPokemonByID{repo: repo}
}

func (g *GetPokemonByID) Execute(id int) (domain.Pokemon, error) {
	return g.repo.GetByID(id)
}
