# GNOSIS

GNOSIS is a personal knowledge management application based on Knowledge Nodes.
Phase 1 provides CRUD, Markdown editing and reading, keyword search, and pagination.

## Development

Copy the example environment:

```bash
cp .env.example .env
docker compose up --build
```

Services:

- Frontend: http://localhost:4200
- GraphQL: http://localhost:8080/graphql
- Development Playground: http://localhost:8080/playground
- Neo4j Browser: http://localhost:7474

## Local Commands

```bash
cd backend
GOTOOLCHAIN=go1.27.4 go test ./...
GOTOOLCHAIN=go1.27.4 go vet ./...
GOTOOLCHAIN=go1.27.4 go build ./...

cd frontend
npm test
npm run build
npm run e2e
```

Run the backend and Neo4j containers before the frontend Cypress tests.

## GraphQL

The schema is schema-first in `backend/internal/graphql/schema/knowledge.graphqls`.
Generate code with:

```bash
cd backend
GOTOOLCHAIN=go1.27.4 go run github.com/99designs/gqlgen generate
```

Development introspection and `/playground` are enabled. Production disables both
the Playground route and introspection.

## Phase 1 Search

Search uses parameterized, case-insensitive Neo4j `CONTAINS` predicates over title,
summary, and content. This is a predictable substring search and does not provide
stemming, fuzzy matching, semantic search, or full-text ranking.
