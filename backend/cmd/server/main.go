package main

import (
	"context"
	nethttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gnosis/backend/internal/config"
	httpapi "gnosis/backend/internal/http"
	gn4j "gnosis/backend/internal/infrastructure/neo4j"
	"gnosis/backend/internal/knowledge"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	client, err := gn4j.NewClient(ctx, cfg.Neo4jURI, cfg.Neo4jUser, cfg.Neo4jPassword, cfg.Neo4jDatabase)
	if err != nil {
		panic(err)
	}
	defer client.Close(context.Background())

	if err := client.InitializeSchema(ctx); err != nil {
		panic(err)
	}
	repository := knowledge.NewNeo4jRepository(client)
	service := knowledge.NewService(repository)
	router := httpapi.NewRouter(cfg, service)

	server := &nethttp.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           router,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != nethttp.ErrServerClosed {
			panic(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownContext)
}
