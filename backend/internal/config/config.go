package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPPort            string
	Neo4jURI            string
	Neo4jUser           string
	Neo4jPassword       string
	Neo4jDatabase       string
	AllowedOrigins      []string
	Environment         string
	ReadHeaderTimeout   time.Duration
	ReadTimeout         time.Duration
	OperationTimeout    time.Duration
	WriteTimeout        time.Duration
	IdleTimeout         time.Duration
	MaxGraphQLBodyBytes int64
	MaxQueryDepth       int
	MaxQueryComplexity  int
}

func Load() Config {
	return Config{
		HTTPPort:            env("HTTP_PORT", "8080"),
		Neo4jURI:            env("NEO4J_URI", "bolt://localhost:7687"),
		Neo4jUser:           env("NEO4J_USER", "neo4j"),
		Neo4jPassword:       env("NEO4J_PASSWORD", "gnosis-local-password"),
		Neo4jDatabase:       env("NEO4J_DATABASE", "neo4j"),
		AllowedOrigins:      splitOrigins(env("CORS_ALLOWED_ORIGINS", "http://localhost:4200")),
		Environment:         env("APP_ENV", "development"),
		ReadHeaderTimeout:   duration("HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
		ReadTimeout:         duration("HTTP_READ_TIMEOUT", 30*time.Second),
		OperationTimeout:    duration("GRAPHQL_OPERATION_TIMEOUT", 30*time.Second),
		WriteTimeout:        duration("HTTP_WRITE_TIMEOUT", 35*time.Second),
		IdleTimeout:         duration("HTTP_IDLE_TIMEOUT", 60*time.Second),
		MaxGraphQLBodyBytes: int64(intValue("GRAPHQL_MAX_BODY_BYTES", 5*1024*1024)),
		MaxQueryDepth:       intValue("GRAPHQL_MAX_QUERY_DEPTH", 8),
		MaxQueryComplexity:  intValue("GRAPHQL_MAX_QUERY_COMPLEXITY", 1000),
	}
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func intValue(key string, fallback int) int {
	value, err := strconv.Atoi(env(key, ""))
	if err == nil && value > 0 {
		return value
	}
	return fallback
}

func duration(key string, fallback time.Duration) time.Duration {
	value, err := time.ParseDuration(env(key, ""))
	if err == nil && value > 0 {
		return value
	}
	return fallback
}

func splitOrigins(value string) []string {
	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if origin := strings.TrimSpace(part); origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
}
