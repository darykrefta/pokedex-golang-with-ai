package pokedexhttp

import "pokedex.com.br/internal/pokedex/domain"

type ErrorBody struct {
	Error string `json:"error"`
}

type PokemonResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	URL  string `json:"url"`
}

type DeleteResponse struct {
	DeletedName string            `json:"deleted_name"`
	Remaining   []PokemonResponse `json:"remaining"`
}

func pokemonToResponse(p domain.Pokemon) PokemonResponse {
	return PokemonResponse{ID: p.ID, Name: p.Name, Type: p.Type, URL: p.URL}
}

func pokemonsToResponse(ps []domain.Pokemon) []PokemonResponse {
	out := make([]PokemonResponse, len(ps))
	for i := range ps {
		out[i] = pokemonToResponse(ps[i])
	}
	return out
}
