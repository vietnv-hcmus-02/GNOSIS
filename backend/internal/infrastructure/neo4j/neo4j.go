package neo4j

import (
	"context"
	"fmt"

	"github.com/neo4j/neo4j-go-driver/v6/neo4j"
)

type Client struct {
	Driver   neo4j.Driver
	Database string
}

func NewClient(ctx context.Context, uri, username, password, database string) (*Client, error) {
	driver, err := neo4j.NewDriverWithContext(uri, neo4j.BasicAuth(username, password, ""), nil)
	if err != nil {
		return nil, err
	}
	client := &Client{Driver: driver, Database: database}
	if err := client.VerifyConnectivity(ctx); err != nil {
		_ = driver.Close(ctx)
		return nil, err
	}
	return client, nil
}

func (c *Client) Close(ctx context.Context) error {
	return c.Driver.Close(ctx)
}

func (c *Client) VerifyConnectivity(ctx context.Context) error {
	return c.Driver.VerifyConnectivity(ctx)
}

func (c *Client) Session(ctx context.Context) neo4j.Session {
	return c.Driver.NewSession(ctx, neo4j.SessionConfig{DatabaseName: c.Database})
}

func (c *Client) InitializeSchema(ctx context.Context) error {
	session := c.Session(ctx)
	defer session.Close(ctx)

	_, err := neo4j.ExecuteWrite(ctx, session, func(tx neo4j.ManagedTransaction) (bool, error) {
		for _, cypher := range []string{
			"CREATE CONSTRAINT knowledge_id_unique IF NOT EXISTS FOR (k:Knowledge) REQUIRE k.id IS UNIQUE",
		} {
			result, err := tx.Run(ctx, cypher, nil)
			if err != nil {
				return false, err
			}
			if err := result.Err(); err != nil {
				return false, err
			}
		}
		return true, nil
	})
	if err != nil {
		return fmt.Errorf("initialize Neo4j schema: %w", err)
	}
	return nil
}
