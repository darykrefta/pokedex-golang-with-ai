package pokedex_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	pokedexhttp "pokedex.com.br/internal/pokedex/delivery/http"
	"pokedex.com.br/internal/pokedex/repository/memory"
	"pokedex.com.br/internal/pokedex/usecase"
)

func newTestRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repo := memory.NewPokemonRepository()
	h := pokedexhttp.NewHandler(
		usecase.NewCreatePokemon(repo),
		usecase.NewDeletePokemon(repo),
		usecase.NewUpdatePokemon(repo),
		usecase.NewSearchPokemon(repo),
		usecase.NewGetPokemonByID(repo),
	)
	r := gin.New()
	pokedexhttp.RegisterRoutes(r, h)
	return r
}

func TestHandler_InvalidJSON(t *testing.T) {
	r := newTestRouter(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pokemons", bytes.NewBufferString("{not-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestHandler_ValidationOrDomainError400(t *testing.T) {
	r := newTestRouter(t)
	body := map[string]string{"name": "x", "type": "Fire", "url": "https://example.com/p"}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pokemons", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status: got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestHandler_NotFound404(t *testing.T) {
	r := newTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/pokemons/42", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status: got %d want %d", w.Code, http.StatusNotFound)
	}
}

func TestHandler_Create201(t *testing.T) {
	r := newTestRouter(t)
	body := map[string]string{"name": "Pikachu", "type": "Electric", "url": "https://example.com/pikachu"}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pokemons", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("status: got %d want %d", w.Code, http.StatusCreated)
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("json: %v", err)
	}
	if int(got["id"].(float64)) != 1 {
		t.Fatalf("id: got %v", got["id"])
	}
	if got["name"] != "Pikachu" {
		t.Fatalf("name: got %v", got["name"])
	}
}

func TestHandler_Search200(t *testing.T) {
	r := newTestRouter(t)
	seed := map[string]string{"name": "Charizard", "type": "Fire", "url": "https://example.com/c"}
	b, _ := json.Marshal(seed)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pokemons", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("seed status: %d", w.Code)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/pokemons", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("search status: got %d want %d", w2.Code, http.StatusOK)
	}
	var list []map[string]any
	if err := json.Unmarshal(w2.Body.Bytes(), &list); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("len: got %d", len(list))
	}
}

func TestHandler_GetByID200(t *testing.T) {
	r := newTestRouter(t)
	body := map[string]string{"name": "Eevee", "type": "Normal", "url": "https://example.com/e"}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pokemons", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/pokemons/1", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("status: got %d want %d", w2.Code, http.StatusOK)
	}
	var got map[string]any
	if err := json.Unmarshal(w2.Body.Bytes(), &got); err != nil {
		t.Fatalf("json: %v", err)
	}
	if got["name"] != "Eevee" {
		t.Fatalf("name: %v", got["name"])
	}
}

func TestHandler_Update200(t *testing.T) {
	r := newTestRouter(t)
	body := map[string]string{"name": "Squirtle", "type": "Water", "url": "https://example.com/s"}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pokemons", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	up := map[string]string{"name": "Wartortle"}
	ub, _ := json.Marshal(up)
	req2 := httptest.NewRequest(http.MethodPut, "/api/v1/pokemons/1", bytes.NewReader(ub))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("status: got %d want %d", w2.Code, http.StatusOK)
	}
	var got map[string]any
	if err := json.Unmarshal(w2.Body.Bytes(), &got); err != nil {
		t.Fatalf("json: %v", err)
	}
	if got["name"] != "Wartortle" || got["type"] != "Water" {
		t.Fatalf("got %+v", got)
	}
}

func TestHandler_Delete200WithPayload(t *testing.T) {
	r := newTestRouter(t)
	for _, name := range []string{"Alpha", "Bravo"} {
		body := map[string]string{"name": name, "type": "Normal", "url": "https://example.com/" + name}
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/pokemons", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusCreated {
			t.Fatalf("seed %s: %d", name, w.Code)
		}
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/pokemons/1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status: got %d want %d", w.Code, http.StatusOK)
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("json: %v", err)
	}
	if got["deleted_name"] != "Alpha" {
		t.Fatalf("deleted_name: %v", got["deleted_name"])
	}
	rem, ok := got["remaining"].([]any)
	if !ok || len(rem) != 1 {
		t.Fatalf("remaining: %+v", got["remaining"])
	}
}
