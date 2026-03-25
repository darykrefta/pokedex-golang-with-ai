# Pokedex API (Go)

REST API for registering, listing, updating, and deleting **Pokémon** records in JSON. The service uses **Clean Architecture** (domain, use cases, in-memory repository, HTTP delivery) and **[Gin](https://github.com/gin-gonic/gin)** for routing and request binding. Data is stored **in memory** only (lost when the process exits).

## Requirements

- [Go](https://go.dev/dl/) 1.21+ (module declares `go 1.25.6`; adjust if your toolchain differs)

## Run

```bash
go run ./cmd/api
```

Default listen address is `:8080`. Override with the `PORT` environment variable (only the port number, e.g. `8081` → server binds to `:8081`).

## Tests

```bash
go test ./...
```

Use-case tests and HTTP handler tests live under `test/pokedex/`.

## Architecture

Layers stay decoupled: **domain** and **use cases** do not import Gin or JSON codecs; **HTTP** translates requests/responses and maps domain errors to HTTP status codes.

```text
HTTP (Gin)          delivery/http   →  bind JSON / query / URI, call use cases, JSON responses
Use cases           usecase/        →  validation rules, orchestrate repository
Domain              domain/         →  Pokemon entity, repository interface, sentinel errors
Persistence         repository/memory/ →  slice-backed repository, incremental IDs
Composition root    cmd/api/        →  wire dependencies, gin.Engine, routes
```

```mermaid
flowchart TB
  subgraph delivery [delivery/http - Gin]
    Routes[routes.go]
    Handlers[handler.go]
  end
  subgraph app [usecase]
    UC[Create Delete Update Search GetByID]
  end
  subgraph core [domain]
    Ent[Pokemon]
    RepoIf[PokemonRepository]
  end
  subgraph infra [repository/memory]
    Mem[PokemonRepository slice]
  end
  Routes --> Handlers
  Handlers --> UC
  UC --> RepoIf
  Mem --> RepoIf
```

## Project structure

```text
.
├── cmd/api/main.go                 # Entrypoint: Gin, DI, Listen
├── internal/pokedex/
│   ├── domain/                     # Entity, errors, repository interface
│   ├── usecase/                    # Application services + DTOs
│   ├── repository/memory/          # In-memory implementation
│   └── delivery/http/              # Handlers, request/response DTOs, routes (package pokedexhttp)
├── test/pokedex/                   # *_test.go (use cases + HTTP)
├── go.mod
├── PROJECT-DEFINITIONS.md          # Product and technical definitions (Portuguese)
└── README.md
```

## API overview

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/pokemons` | Create a Pokémon (`id` is assigned by the server) |
| `GET` | `/api/v1/pokemons` | List Pokémon; optional filters `id`, `name`, `type` (query) |
| `GET` | `/api/v1/pokemons/:id` | Get one Pokémon by id |
| `PUT` | `/api/v1/pokemons/:id` | Partial update (`name`, `type`, `url` optional in JSON; at least one required) |
| `DELETE` | `/api/v1/pokemons/:id` | Delete by id; returns deleted name and remaining list |

### JSON shapes

- **Pokémon (response / create body fields):** `{ "id": 1, "name": "...", "type": "...", "url": "..." }`  
  On create, omit `id` in the request; the response includes it.
- **Delete response:** `{ "deleted_name": "...", "remaining": [ ... Pokémon ... ] }`
- **Errors:** `{ "error": "message" }` with `400` (validation / bad request), `404` (not found), or `500` (unexpected).

### Search behavior (query parameters)

- `id` — exact match.
- `name` — case-insensitive substring match.
- `type` — exact match after trim and case normalization.
- Multiple parameters combine as **AND**. Omit all to return every Pokémon.

---

## cURL examples

Set a base URL (default assumes `go run ./cmd/api` on port 8080):

```bash
export BASE_URL=http://localhost:8080
```

### Create Pokémon

`201 Created` — body includes generated `id`.

```bash
curl -sS -X POST "$BASE_URL/api/v1/pokemons" \
  -H "Content-Type: application/json" \
  -d '{"name":"Pikachu","type":"Electric","url":"https://example.com/pikachu"}'
```

### List all Pokémon

`200 OK` — JSON array.

```bash
curl -sS "$BASE_URL/api/v1/pokemons"
```

### Search with filters

```bash
# By id
curl -sS "$BASE_URL/api/v1/pokemons?id=1"

# By name (contains, case-insensitive)
curl -sS "$BASE_URL/api/v1/pokemons?name=chu"

# By type (normalized)
curl -sS "$BASE_URL/api/v1/pokemons?type=electric"

# Combined (AND)
curl -sS "$BASE_URL/api/v1/pokemons?id=1&type=Electric"
```

### Get Pokémon by id

`200 OK` or `404` if missing.

```bash
curl -sS "$BASE_URL/api/v1/pokemons/1"
```

### Partial update

`200 OK` — send any subset of `name`, `type`, `url` (at least one). Empty body or all omitted fields → `400`.

```bash
curl -sS -X PUT "$BASE_URL/api/v1/pokemons/1" \
  -H "Content-Type: application/json" \
  -d '{"name":"Raichu"}'
```

### Delete Pokémon

`200 OK` — `deleted_name` and `remaining` list.

```bash
curl -sS -X DELETE "$BASE_URL/api/v1/pokemons/1"
```

### Invalid JSON (example)

`400 Bad Request`

```bash
curl -sS -X POST "$BASE_URL/api/v1/pokemons" \
  -H "Content-Type: application/json" \
  -d '{not valid json}'
```

## Module

```text
module pokedex.com.br
```

Import paths use `pokedex.com.br/...` for internal packages.
