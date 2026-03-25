package memory

import (
	"strings"
	"sync"

	"pokedex.com.br/internal/pokedex/domain"
)

type PokemonRepository struct {
	mu       sync.RWMutex
	nextID   int
	pokemons []domain.Pokemon
}

func NewPokemonRepository() *PokemonRepository {
	return &PokemonRepository{nextID: 1}
}

func (r *PokemonRepository) Save(pokemon domain.Pokemon) (domain.Pokemon, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	pokemon.ID = r.nextID
	r.nextID++
	r.pokemons = append(r.pokemons, pokemon)
	return pokemon, nil
}

func (r *PokemonRepository) GetByID(id int) (domain.Pokemon, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, p := range r.pokemons {
		if p.ID == id {
			return p, nil
		}
	}
	return domain.Pokemon{}, domain.ErrPokemonNotFound
}

func (r *PokemonRepository) DeleteByID(id int) (deletedName string, remaining []domain.Pokemon, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, p := range r.pokemons {
		if p.ID != id {
			continue
		}
		deletedName = p.Name
		r.pokemons = append(r.pokemons[:i], r.pokemons[i+1:]...)
		remaining = cloneSlice(r.pokemons)
		return deletedName, remaining, nil
	}
	return "", nil, domain.ErrPokemonNotFound
}

func (r *PokemonRepository) UpdateByID(id int, name, pokemonType, url *string) (domain.Pokemon, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.pokemons {
		if r.pokemons[i].ID != id {
			continue
		}
		if name != nil {
			r.pokemons[i].Name = *name
		}
		if pokemonType != nil {
			r.pokemons[i].Type = *pokemonType
		}
		if url != nil {
			r.pokemons[i].URL = *url
		}
		return r.pokemons[i], nil
	}
	return domain.Pokemon{}, domain.ErrPokemonNotFound
}

func (r *PokemonRepository) Search(filter domain.PokemonFilter) []domain.Pokemon {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []domain.Pokemon
	for _, p := range r.pokemons {
		if matchesFilter(p, filter) {
			out = append(out, p)
		}
	}
	return cloneSlice(out)
}

func matchesFilter(p domain.Pokemon, f domain.PokemonFilter) bool {
	if f.ID != nil && p.ID != *f.ID {
		return false
	}
	if f.Name != nil {
		needle := strings.ToLower(strings.TrimSpace(*f.Name))
		if needle != "" && !strings.Contains(strings.ToLower(p.Name), needle) {
			return false
		}
	}
	if f.Type != nil {
		if normalizeType(p.Type) != normalizeType(*f.Type) {
			return false
		}
	}
	return true
}

func normalizeType(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func cloneSlice(src []domain.Pokemon) []domain.Pokemon {
	return append([]domain.Pokemon(nil), src...)
}
