package http

import (
	"bytes"
	"context"
	"io"
	nethttp "net/http"
	"strings"
	"time"

	"gnosis/backend/internal/config"
	"gnosis/backend/internal/graphql/generated"
	"gnosis/backend/internal/graphql/resolver"
	"gnosis/backend/internal/knowledge"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

func NewRouter(cfg config.Config, service *knowledge.Service) nethttp.Handler {
	router := chi.NewRouter()
	router.Use(middleware.Recoverer)
	router.Use(requestBodyLimit(cfg.MaxGraphQLBodyBytes))

	router.Get("/health", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		w.WriteHeader(nethttp.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	router.Get("/ready", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if err := service.Health(ctx); err != nil {
			nethttp.Error(w, `{"status":"unavailable"}`, nethttp.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(nethttp.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})

	resolverRoot := &resolver.Resolver{KnowledgeService: service}
	schemaServer := handler.New(generated.NewExecutableSchema(generated.Config{Resolvers: resolverRoot}))
	schemaServer.AddTransport(transport.POST{})
	schemaServer.AddTransport(transport.Options{})
	schemaServer.Use(extension.FixedComplexityLimit(cfg.MaxQueryComplexity))
	schemaServer.AroundOperations(func(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
		if cfg.Environment == "production" {
			opCtx := graphql.GetOperationContext(ctx)
			opCtx.DisableIntrospection = true
		}
		opCtx := graphql.GetOperationContext(ctx)
		if opCtx.Operation != nil && queryDepth(opCtx.Operation.SelectionSet) > cfg.MaxQueryDepth {
			return func(ctx context.Context) *graphql.Response {
				return &graphql.Response{Errors: []*gqlerror.Error{{
					Message:    "Query exceeds maximum depth",
					Extensions: map[string]any{"code": "QUERY_TOO_DEEP"},
				}}}
			}
		}
		timeoutCtx, cancel := context.WithTimeout(ctx, cfg.OperationTimeout)
		defer cancel()
		return next(timeoutCtx)
	})

	router.Handle("/graphql", cors(cfg, schemaServer))
	if cfg.Environment != "production" {
		router.Handle("/playground", playground.Handler("GNOSIS GraphQL", "/graphql"))
	}
	return router
}

func cors(cfg config.Config, next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		origin := r.Header.Get("Origin")
		allowed := false
		for _, configured := range cfg.AllowedOrigins {
			if origin == configured {
				allowed = true
				break
			}
		}
		if r.Method == nethttp.MethodOptions && allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept")
			w.Header().Set("Access-Control-Allow-Credentials", "false")
			w.WriteHeader(nethttp.StatusNoContent)
			return
		}
		if allowed {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "false")
		}
		next.ServeHTTP(w, r)
	})
}

func requestBodyLimit(maxBytes int64) func(nethttp.Handler) nethttp.Handler {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			if r.URL.Path != "/graphql" {
				next.ServeHTTP(w, r)
				return
			}
			body, err := io.ReadAll(io.LimitReader(r.Body, maxBytes+1))
			if err != nil {
				nethttp.Error(w, "Unable to read request body", nethttp.StatusBadRequest)
				return
			}
			if int64(len(body)) > maxBytes {
				nethttp.Error(w, "GraphQL request body too large", nethttp.StatusRequestEntityTooLarge)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			next.ServeHTTP(w, r)
		})
	}
}

func queryDepth(selectionSet ast.SelectionSet) int {
	if len(selectionSet) == 0 {
		return 0
	}
	maximum := 0
	for _, selection := range selectionSet {
		switch typed := selection.(type) {
		case *ast.Field:
			depth := 1
			if typed.SelectionSet != nil {
				depth += queryDepth(typed.SelectionSet)
			}
			if depth > maximum {
				maximum = depth
			}
		case *ast.InlineFragment:
			if typed.SelectionSet != nil {
				if depth := queryDepth(typed.SelectionSet); depth > maximum {
					maximum = depth
				}
			}
		case *ast.FragmentSpread:
			if typed.Definition != nil && typed.Definition.SelectionSet != nil {
				if depth := queryDepth(typed.Definition.SelectionSet); depth > maximum {
					maximum = depth
				}
			}
		}
	}
	return maximum
}

var _ = strings.TrimSpace
