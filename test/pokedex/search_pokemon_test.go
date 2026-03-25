package pokedex_test

import (
	"testing"

	"pokedex.com.br/internal/pokedex/repository/memory"
	"pokedex.com.br/internal/pokedex/usecase"
)

func TestSearchPokemon_ByID(t *testing.T) {
	repo := memory.NewPokemonRepository()
	create := usecase.NewCreatePokemon(repo)
	search := usecase.NewSearchPokemon(repo)

	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Articuno", Type: "Ice", URL: "https://example.com/a"})
	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Zapdos", Type: "Electric", URL: "https://example.com/z"})

	id := 2
	out, err := search.Execute(usecase.SearchPokemonInput{ID: &id})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(out.Pokemons) != 1 || out.Pokemons[0].Name != "Zapdos" {
		t.Fatalf("got %+v", out.Pokemons)
	}
}

func TestSearchPokemon_ByNameContainsCaseInsensitive(t *testing.T) {
	repo := memory.NewPokemonRepository()
	create := usecase.NewCreatePokemon(repo)
	search := usecase.NewSearchPokemon(repo)

	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Charizard", Type: "Fire", URL: "https://example.com/c1"})
	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Charmeleon", Type: "Fire", URL: "https://example.com/c2"})

	q := "char"
	out, err := search.Execute(usecase.SearchPokemonInput{Name: &q})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(out.Pokemons) != 2 {
		t.Fatalf("want 2 matches, got %d", len(out.Pokemons))
	}
}

func TestSearchPokemon_ByTypeNormalized(t *testing.T) {
	repo := memory.NewPokemonRepository()
	create := usecase.NewCreatePokemon(repo)
	search := usecase.NewSearchPokemon(repo)

	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Vaporeon", Type: "Water", URL: "https://example.com/v"})
	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Jolteon", Type: "Electric", URL: "https://example.com/j"})

	ty := "  WATER "
	out, err := search.Execute(usecase.SearchPokemonInput{Type: &ty})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(out.Pokemons) != 1 || out.Pokemons[0].Name != "Vaporeon" {
		t.Fatalf("got %+v", out.Pokemons)
	}
}

func TestSearchPokemon_CombinedFilters(t *testing.T) {
	repo := memory.NewPokemonRepository()
	create := usecase.NewCreatePokemon(repo)
	search := usecase.NewSearchPokemon(repo)

	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Dragonite", Type: "Dragon", URL: "https://example.com/d1"})
	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Dragonair", Type: "Dragon", URL: "https://example.com/d2"})
	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Magikarp", Type: "Water", URL: "https://example.com/m"})

	id := 2
	name := "dragon"
	ty := "dragon"
	out, err := search.Execute(usecase.SearchPokemonInput{ID: &id, Name: &name, Type: &ty})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(out.Pokemons) != 1 || out.Pokemons[0].Name != "Dragonair" {
		t.Fatalf("got %+v", out.Pokemons)
	}
}

func TestSearchPokemon_EmptyWhenNoMatch(t *testing.T) {
	repo := memory.NewPokemonRepository()
	create := usecase.NewCreatePokemon(repo)
	search := usecase.NewSearchPokemon(repo)

	_, _ = create.Execute(usecase.CreatePokemonInput{Name: "Psyduck", Type: "Water", URL: "https://example.com/p"})

	q := "missing"
	out, err := search.Execute(usecase.SearchPokemonInput{Name: &q})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(out.Pokemons) != 0 {
		t.Fatalf("want empty, got %+v", out.Pokemons)
	}
}
