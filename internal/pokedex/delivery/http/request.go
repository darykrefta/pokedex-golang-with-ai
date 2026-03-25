package pokedexhttp

type createPokemonRequest struct {
	Name string `json:"name" binding:"required"`
	Type string `json:"type" binding:"required"`
	URL  string `json:"url" binding:"required"`
}

type updatePokemonRequest struct {
	Name *string `json:"name"`
	Type *string `json:"type"`
	URL  *string `json:"url"`
}

type searchPokemonQuery struct {
	ID   *int    `form:"id"`
	Name *string `form:"name"`
	Type *string `form:"type"`
}

type pokemonIDURI struct {
	ID int `uri:"id" binding:"required,gt=0"`
}
