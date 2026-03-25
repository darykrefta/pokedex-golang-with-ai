package usecase

import (
	"strings"
	"unicode/utf8"

	"pokedex.com.br/internal/pokedex/domain"
)

type CreatePokemon struct {
	repo domain.PokemonRepository
}

func NewCreatePokemon(repo domain.PokemonRepository) *CreatePokemon {
	return &CreatePokemon{repo: repo}
}

func (c *CreatePokemon) Execute(in CreatePokemonInput) (CreatePokemonOutput, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) < 2 {
		return CreatePokemonOutput{}, domain.ErrInvalidName
	}
	pokemonType := strings.TrimSpace(in.Type)
	if pokemonType == "" {
		return CreatePokemonOutput{}, domain.ErrInvalidType
	}
	rawURL := strings.TrimSpace(in.URL)
	if rawURL == "" {
		return CreatePokemonOutput{}, domain.ErrInvalidURL
	}
	saved, err := c.repo.Save(domain.Pokemon{Name: name, Type: pokemonType, URL: rawURL})
	if err != nil {
		return CreatePokemonOutput{}, err
	}
	return CreatePokemonOutput{Pokemon: saved}, nil
}
