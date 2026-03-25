package usecase

import (
	"strings"
	"unicode/utf8"

	"pokedex.com.br/internal/pokedex/domain"
)

type UpdatePokemon struct {
	repo domain.PokemonRepository
}

func NewUpdatePokemon(repo domain.PokemonRepository) *UpdatePokemon {
	return &UpdatePokemon{repo: repo}
}

func (u *UpdatePokemon) Execute(in UpdatePokemonInput) (UpdatePokemonOutput, error) {
	if in.Name == nil && in.Type == nil && in.URL == nil {
		return UpdatePokemonOutput{}, domain.ErrNoFieldsToUpdate
	}

	var name *string
	if in.Name != nil {
		v := strings.TrimSpace(*in.Name)
		if v == "" || utf8.RuneCountInString(v) < 2 {
			return UpdatePokemonOutput{}, domain.ErrInvalidName
		}
		name = &v
	}

	var pokemonType *string
	if in.Type != nil {
		v := strings.TrimSpace(*in.Type)
		if v == "" {
			return UpdatePokemonOutput{}, domain.ErrInvalidType
		}
		pokemonType = &v
	}

	var urlPtr *string
	if in.URL != nil {
		v := strings.TrimSpace(*in.URL)
		if v == "" {
			return UpdatePokemonOutput{}, domain.ErrInvalidURL
		}
		urlPtr = &v
	}

	updated, err := u.repo.UpdateByID(in.ID, name, pokemonType, urlPtr)
	if err != nil {
		return UpdatePokemonOutput{}, err
	}
	return UpdatePokemonOutput{Pokemon: updated}, nil
}
