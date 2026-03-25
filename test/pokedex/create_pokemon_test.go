package pokedex_test

import (
	"errors"
	"testing"

	"pokedex.com.br/internal/pokedex/domain"
	"pokedex.com.br/internal/pokedex/repository/memory"
	"pokedex.com.br/internal/pokedex/usecase"
)

func TestCreatePokemon_IncrementalID(t *testing.T) {
	repo := memory.NewPokemonRepository()
	uc := usecase.NewCreatePokemon(repo)

	out1, err := uc.Execute(usecase.CreatePokemonInput{Name: "Pikachu", Type: "Electric", URL: "https://example.com/pikachu"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out1.Pokemon.ID != 1 {
		t.Fatalf("first id: got %d want 1", out1.Pokemon.ID)
	}

	out2, err := uc.Execute(usecase.CreatePokemonInput{Name: "Eevee", Type: "Normal", URL: "https://example.com/eevee"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out2.Pokemon.ID != 2 {
		t.Fatalf("second id: got %d want 2", out2.Pokemon.ID)
	}
}

func TestCreatePokemon_EmptyName(t *testing.T) {
	repo := memory.NewPokemonRepository()
	uc := usecase.NewCreatePokemon(repo)

	_, err := uc.Execute(usecase.CreatePokemonInput{Name: "", Type: "Fire", URL: "https://example.com/x"})
	if !errors.Is(err, domain.ErrInvalidName) {
		t.Fatalf("got %v want %v", err, domain.ErrInvalidName)
	}
}

func TestCreatePokemon_EmptyType(t *testing.T) {
	repo := memory.NewPokemonRepository()
	uc := usecase.NewCreatePokemon(repo)

	_, err := uc.Execute(usecase.CreatePokemonInput{Name: "Charmander", Type: "", URL: "https://example.com/x"})
	if !errors.Is(err, domain.ErrInvalidType) {
		t.Fatalf("got %v want %v", err, domain.ErrInvalidType)
	}
}

func TestCreatePokemon_EmptyURL(t *testing.T) {
	repo := memory.NewPokemonRepository()
	uc := usecase.NewCreatePokemon(repo)

	_, err := uc.Execute(usecase.CreatePokemonInput{Name: "Squirtle", Type: "Water", URL: "   "})
	if !errors.Is(err, domain.ErrInvalidURL) {
		t.Fatalf("got %v want %v", err, domain.ErrInvalidURL)
	}
}

func TestCreatePokemon_PersistsInRepository(t *testing.T) {
	repo := memory.NewPokemonRepository()
	uc := usecase.NewCreatePokemon(repo)

	out, err := uc.Execute(usecase.CreatePokemonInput{Name: "Bulbasaur", Type: "Grass", URL: "https://example.com/bulbasaur"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	got, err := repo.GetByID(out.Pokemon.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "Bulbasaur" || got.Type != "Grass" || got.URL != "https://example.com/bulbasaur" {
		t.Fatalf("stored pokemon: %+v", got)
	}
}

func TestCreatePokemon_NameTooShortAfterTrim(t *testing.T) {
	repo := memory.NewPokemonRepository()
	uc := usecase.NewCreatePokemon(repo)

	_, err := uc.Execute(usecase.CreatePokemonInput{Name: " a ", Type: "Fire", URL: "https://example.com/x"})
	if !errors.Is(err, domain.ErrInvalidName) {
		t.Fatalf("got %v want %v", err, domain.ErrInvalidName)
	}
}
