package pokedex_test

import (
	"errors"
	"testing"

	"pokedex.com.br/internal/pokedex/domain"
	"pokedex.com.br/internal/pokedex/repository/memory"
	"pokedex.com.br/internal/pokedex/usecase"
)

func seedPokemon(t *testing.T, create *usecase.CreatePokemon) domain.Pokemon {
	t.Helper()
	out, err := create.Execute(usecase.CreatePokemonInput{Name: "Gengar", Type: "Ghost", URL: "https://example.com/gengar"})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	return out.Pokemon
}

func TestUpdatePokemon_OnlyName(t *testing.T) {
	repo := memory.NewPokemonRepository()
	create := usecase.NewCreatePokemon(repo)
	update := usecase.NewUpdatePokemon(repo)
	p := seedPokemon(t, create)

	newName := "Mega Gengar"
	out, err := update.Execute(usecase.UpdatePokemonInput{ID: p.ID, Name: &newName})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.Pokemon.Name != "Mega Gengar" || out.Pokemon.Type != "Ghost" {
		t.Fatalf("got %+v", out.Pokemon)
	}
}

func TestUpdatePokemon_OnlyType(t *testing.T) {
	repo := memory.NewPokemonRepository()
	create := usecase.NewCreatePokemon(repo)
	update := usecase.NewUpdatePokemon(repo)
	p := seedPokemon(t, create)

	newType := "Poison"
	out, err := update.Execute(usecase.UpdatePokemonInput{ID: p.ID, Type: &newType})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.Pokemon.Type != "Poison" || out.Pokemon.Name != "Gengar" {
		t.Fatalf("got %+v", out.Pokemon)
	}
}

func TestUpdatePokemon_OnlyURL(t *testing.T) {
	repo := memory.NewPokemonRepository()
	create := usecase.NewCreatePokemon(repo)
	update := usecase.NewUpdatePokemon(repo)
	p := seedPokemon(t, create)

	newURL := "https://example.com/gengar-v2"
	out, err := update.Execute(usecase.UpdatePokemonInput{ID: p.ID, URL: &newURL})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.Pokemon.URL != newURL {
		t.Fatalf("got %+v", out.Pokemon)
	}
}

func TestUpdatePokemon_MultipleFields(t *testing.T) {
	repo := memory.NewPokemonRepository()
	create := usecase.NewCreatePokemon(repo)
	update := usecase.NewUpdatePokemon(repo)
	p := seedPokemon(t, create)

	n := "Haunter"
	ty := "Ghost"
	u := "https://example.com/haunter"
	out, err := update.Execute(usecase.UpdatePokemonInput{ID: p.ID, Name: &n, Type: &ty, URL: &u})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.Pokemon.Name != n || out.Pokemon.Type != ty || out.Pokemon.URL != u {
		t.Fatalf("got %+v", out.Pokemon)
	}
}

func TestUpdatePokemon_NoFields(t *testing.T) {
	repo := memory.NewPokemonRepository()
	create := usecase.NewCreatePokemon(repo)
	update := usecase.NewUpdatePokemon(repo)
	p := seedPokemon(t, create)

	_, err := update.Execute(usecase.UpdatePokemonInput{ID: p.ID})
	if !errors.Is(err, domain.ErrNoFieldsToUpdate) {
		t.Fatalf("got %v want %v", err, domain.ErrNoFieldsToUpdate)
	}
}

func TestUpdatePokemon_NotFound(t *testing.T) {
	repo := memory.NewPokemonRepository()
	update := usecase.NewUpdatePokemon(repo)

	n := "Kadabra"
	_, err := update.Execute(usecase.UpdatePokemonInput{ID: 404, Name: &n})
	if !errors.Is(err, domain.ErrPokemonNotFound) {
		t.Fatalf("got %v want %v", err, domain.ErrPokemonNotFound)
	}
}
