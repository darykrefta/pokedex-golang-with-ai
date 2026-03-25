package usecase

import "pokedex.com.br/internal/pokedex/domain"

type DeletePokemon struct {
	repo domain.PokemonRepository
}

func NewDeletePokemon(repo domain.PokemonRepository) *DeletePokemon {
	return &DeletePokemon{repo: repo}
}

func (d *DeletePokemon) Execute(in DeletePokemonInput) (DeletePokemonOutput, error) {
	deletedName, remaining, err := d.repo.DeleteByID(in.ID)
	if err != nil {
		return DeletePokemonOutput{}, err
	}
	return DeletePokemonOutput{DeletedName: deletedName, Remaining: remaining}, nil
}
