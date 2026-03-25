package pokedexhttp

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"pokedex.com.br/internal/pokedex/domain"
	"pokedex.com.br/internal/pokedex/usecase"
)

type Handler struct {
	create   *usecase.CreatePokemon
	deleteUC *usecase.DeletePokemon
	update   *usecase.UpdatePokemon
	search   *usecase.SearchPokemon
	getByID  *usecase.GetPokemonByID
}

func NewHandler(
	create *usecase.CreatePokemon,
	deleteUC *usecase.DeletePokemon,
	update *usecase.UpdatePokemon,
	search *usecase.SearchPokemon,
	getByID *usecase.GetPokemonByID,
) *Handler {
	return &Handler{
		create:   create,
		deleteUC: deleteUC,
		update:   update,
		search:   search,
		getByID:  getByID,
	}
}

func (h *Handler) CreatePokemon(c *gin.Context) {
	var req createPokemonRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorBody{Error: err.Error()})
		return
	}
	out, err := h.create.Execute(usecase.CreatePokemonInput{Name: req.Name, Type: req.Type, URL: req.URL})
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, pokemonToResponse(out.Pokemon))
}

func (h *Handler) SearchPokemon(c *gin.Context) {
	var q searchPokemonQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, ErrorBody{Error: err.Error()})
		return
	}
	out, err := h.search.Execute(usecase.SearchPokemonInput{ID: q.ID, Name: q.Name, Type: q.Type})
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, pokemonsToResponse(out.Pokemons))
}

func (h *Handler) GetPokemonByID(c *gin.Context) {
	var uri pokemonIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, ErrorBody{Error: err.Error()})
		return
	}
	p, err := h.getByID.Execute(uri.ID)
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, pokemonToResponse(p))
}

func (h *Handler) UpdatePokemon(c *gin.Context) {
	var uri pokemonIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, ErrorBody{Error: err.Error()})
		return
	}
	var body updatePokemonRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, ErrorBody{Error: err.Error()})
		return
	}
	out, err := h.update.Execute(usecase.UpdatePokemonInput{
		ID:   uri.ID,
		Name: body.Name,
		Type: body.Type,
		URL:  body.URL,
	})
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, pokemonToResponse(out.Pokemon))
}

func (h *Handler) DeletePokemon(c *gin.Context) {
	var uri pokemonIDURI
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, ErrorBody{Error: err.Error()})
		return
	}
	out, err := h.deleteUC.Execute(usecase.DeletePokemonInput{ID: uri.ID})
	if err != nil {
		writeErr(c, err)
		return
	}
	c.JSON(http.StatusOK, DeleteResponse{
		DeletedName: out.DeletedName,
		Remaining:   pokemonsToResponse(out.Remaining),
	})
}

func writeErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrPokemonNotFound):
		c.JSON(http.StatusNotFound, ErrorBody{Error: err.Error()})
	case errors.Is(err, domain.ErrInvalidName),
		errors.Is(err, domain.ErrInvalidType),
		errors.Is(err, domain.ErrInvalidURL),
		errors.Is(err, domain.ErrNoFieldsToUpdate):
		c.JSON(http.StatusBadRequest, ErrorBody{Error: err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, ErrorBody{Error: "internal error"})
	}
}
