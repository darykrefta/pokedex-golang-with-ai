package pokedexhttp

import "github.com/gin-gonic/gin"

// RegisterRoutes attaches Pokedex REST routes under r (typically a *gin.Engine).
func RegisterRoutes(r gin.IRouter, h *Handler) {
	v1 := r.Group("/api/v1")
	pok := v1.Group("/pokemons")
	pok.POST("", h.CreatePokemon)
	pok.GET("", h.SearchPokemon)
	pok.GET("/:id", h.GetPokemonByID)
	pok.PUT("/:id", h.UpdatePokemon)
	pok.DELETE("/:id", h.DeletePokemon)
}
