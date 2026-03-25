package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"

	pokedexhttp "pokedex.com.br/internal/pokedex/delivery/http"
	"pokedex.com.br/internal/pokedex/repository/memory"
	"pokedex.com.br/internal/pokedex/usecase"
)

func main() {
	repo := memory.NewPokemonRepository()
	h := pokedexhttp.NewHandler(
		usecase.NewCreatePokemon(repo),
		usecase.NewDeletePokemon(repo),
		usecase.NewUpdatePokemon(repo),
		usecase.NewSearchPokemon(repo),
		usecase.NewGetPokemonByID(repo),
	)
	r := gin.Default()
	pokedexhttp.RegisterRoutes(r, h)

	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	if err := r.Run(addr); err != nil {
		log.Fatal(err)
	}
}
