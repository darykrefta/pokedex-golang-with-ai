package pokedex_test

import (
	"errors"
	"testing"

	"pokedex.com.br/internal/pokedex/domain"
	"pokedex.com.br/internal/pokedex/repository/memory"
	"pokedex.com.br/internal/pokedex/usecase"
)

func TestDeletePokemon_RemovesExisting(t *testing.T) {
	repo := memory.NewPokemonRepository()
	create := usecase.NewCreatePokemon(repo)
	del := usecase.NewDeletePokemon(repo)

	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Snorlax", Type: "Normal", URL: "https://example.com/snorlax"})
	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Mewtwo", Type: "Psychic", URL: "https://example.com/mewtwo"})

	out, err := del.Execute(usecase.DeletePokemonInput{ID: 1})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.DeletedName != "Snorlax" {
		t.Fatalf("DeletedName: got %q want Snorlax", out.DeletedName)
	}
	if len(out.Remaining) != 1 {
		t.Fatalf("Remaining len: got %d want 1", len(out.Remaining))
	}
	if out.Remaining[0].ID != 2 || out.Remaining[0].Name != "Mewtwo" {
		t.Fatalf("Remaining[0]: %+v", out.Remaining[0])
	}
}

func TestDeletePokemon_NotFound(t *testing.T) {
	repo := memory.NewPokemonRepository()
	del := usecase.NewDeletePokemon(repo)

	_, err := del.Execute(usecase.DeletePokemonInput{ID: 99})
	if !errors.Is(err, domain.ErrPokemonNotFound) {
		t.Fatalf("got %v want %v", err, domain.ErrPokemonNotFound)
	}
}
