package knowledge

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/neo4j/neo4j-go-driver/v6/neo4j"
	gn4j "gnosis/backend/internal/infrastructure/neo4j"
)

type Neo4jRepository struct {
	client *gn4j.Client
}

func NewNeo4jRepository(client *gn4j.Client) *Neo4jRepository {
	return &Neo4jRepository{client: client}
}

func (r *Neo4jRepository) Health(ctx context.Context) error {
	return r.client.VerifyConnectivity(ctx)
}

func (r *Neo4jRepository) Create(ctx context.Context, knowledge *Knowledge) (*Knowledge, error) {
	session := r.client.Session(ctx)
	defer session.Close(ctx)

	return neo4j.ExecuteWrite(ctx, session, func(tx neo4j.ManagedTransaction) (*Knowledge, error) {
		properties := map[string]any{
			"id": knowledge.ID, "title": knowledge.Title, "content": knowledge.Content,
			"createdAt": knowledge.CreatedAt, "updatedAt": knowledge.UpdatedAt,
		}
		if knowledge.Summary != nil {
			properties["summary"] = *knowledge.Summary
		}
		result, err := tx.Run(ctx,
			"CREATE (k:Knowledge) SET k = $properties RETURN k",
			map[string]any{"properties": properties},
		)
		if err != nil {
			return nil, err
		}
		record, err := result.Single(ctx)
		if err != nil {
			return nil, err
		}
		return knowledgeFromRecord(record)
	})
}

func (r *Neo4jRepository) GetByID(ctx context.Context, id string) (*Knowledge, error) {
	session := r.client.Session(ctx)
	defer session.Close(ctx)

	return neo4j.ExecuteRead(ctx, session, func(tx neo4j.ManagedTransaction) (*Knowledge, error) {
		result, err := tx.Run(ctx,
			"MATCH (k:Knowledge {id: $id}) RETURN k",
			map[string]any{"id": id},
		)
		if err != nil {
			return nil, err
		}
		records, err := result.Collect(ctx)
		if err != nil {
			return nil, err
		}
		if len(records) == 0 {
			return nil, nil
		}
		return knowledgeFromRecord(records[0])
	})
}

func (r *Neo4jRepository) List(ctx context.Context, options ListOptions) (*Page, error) {
	session := r.client.Session(ctx)
	defer session.Close(ctx)

	keyword := ""
	if options.Keyword != nil {
		keyword = *options.Keyword
	}
	skip := (options.Page - 1) * options.PageSize

	return neo4j.ExecuteRead(ctx, session, func(tx neo4j.ManagedTransaction) (*Page, error) {
		countResult, err := tx.Run(ctx, `
			MATCH (k:Knowledge)
			WHERE $keyword = '' OR
				toLower(k.title) CONTAINS toLower($keyword) OR
				toLower(coalesce(k.summary, '')) CONTAINS toLower($keyword) OR
				toLower(k.content) CONTAINS toLower($keyword)
			RETURN count(k) AS total`,
			map[string]any{"keyword": keyword},
		)
		if err != nil {
			return nil, err
		}
		countRecord, err := countResult.Single(ctx)
		if err != nil {
			return nil, err
		}
		total, found := countRecord.Get("total")
		if !found {
			return nil, fmt.Errorf("knowledge count missing")
		}

		order := "DESC"
		if options.SortOrder == "ASC" {
			order = "ASC"
		}
		query := fmt.Sprintf(`
			MATCH (k:Knowledge)
			WHERE $keyword = '' OR
				toLower(k.title) CONTAINS toLower($keyword) OR
				toLower(coalesce(k.summary, '')) CONTAINS toLower($keyword) OR
				toLower(k.content) CONTAINS toLower($keyword)
			RETURN k
			ORDER BY k.updatedAt %s, k.id ASC
			SKIP $skip LIMIT $pageSize`,
			order,
		)
		result, err := tx.Run(ctx, query, map[string]any{
			"keyword": keyword, "skip": skip, "pageSize": options.PageSize,
		})
		if err != nil {
			return nil, err
		}
		records, err := result.Collect(ctx)
		if err != nil {
			return nil, err
		}
		items := make([]*Knowledge, 0, len(records))
		for _, record := range records {
			knowledge, err := knowledgeFromRecord(record)
			if err != nil {
				return nil, err
			}
			items = append(items, knowledge)
		}

		totalItems := 0
		switch value := total.(type) {
		case int64:
			totalItems = int(value)
		case int:
			totalItems = value
		}
		totalPages := 0
		if totalItems > 0 {
			totalPages = int(math.Ceil(float64(totalItems) / float64(options.PageSize)))
		}
		return &Page{
			Items: items, TotalItems: totalItems, Page: options.Page,
			PageSize: options.PageSize, TotalPages: totalPages,
		}, nil
	})
}

func (r *Neo4jRepository) Update(ctx context.Context, knowledge *Knowledge) (*Knowledge, error) {
	session := r.client.Session(ctx)
	defer session.Close(ctx)

	return neo4j.ExecuteWrite(ctx, session, func(tx neo4j.ManagedTransaction) (*Knowledge, error) {
		result, err := tx.Run(ctx, `
			MATCH (k:Knowledge {id: $id})
			SET k.title = $title,
			    k.content = $content,
			    k.updatedAt = $updatedAt
			RETURN k`,
			map[string]any{
				"id": knowledge.ID, "title": knowledge.Title,
				"content": knowledge.Content, "updatedAt": knowledge.UpdatedAt,
			},
		)
		if err != nil {
			return nil, err
		}
		records, err := result.Collect(ctx)
		if err != nil {
			return nil, err
		}
		if len(records) == 0 {
			return nil, ErrNotFound
		}

		if knowledge.Summary == nil {
			_, err = tx.Run(ctx,
				"MATCH (k:Knowledge {id: $id}) REMOVE k.summary RETURN k",
				map[string]any{"id": knowledge.ID},
			)
		} else {
			_, err = tx.Run(ctx,
				"MATCH (k:Knowledge {id: $id}) SET k.summary = $summary RETURN k",
				map[string]any{"id": knowledge.ID, "summary": *knowledge.Summary},
			)
		}
		if err != nil {
			return nil, err
		}
		return knowledge, nil
	})
}

func (r *Neo4jRepository) Delete(ctx context.Context, id string) (bool, error) {
	session := r.client.Session(ctx)
	defer session.Close(ctx)

	return neo4j.ExecuteWrite(ctx, session, func(tx neo4j.ManagedTransaction) (bool, error) {
		result, err := tx.Run(ctx,
			"MATCH (k:Knowledge {id: $id}) DELETE k RETURN count(k) AS deleted",
			map[string]any{"id": id},
		)
		if err != nil {
			return false, err
		}
		record, err := result.Single(ctx)
		if err != nil {
			return false, err
		}
		deleted, found := record.Get("deleted")
		if !found {
			return false, fmt.Errorf("knowledge delete result missing")
		}
		return deleted.(int64) > 0, nil
	})
}

func knowledgeFromRecord(record *neo4j.Record) (*Knowledge, error) {
	value, found := record.Get("k")
	if !found {
		return nil, fmt.Errorf("knowledge record missing k")
	}
	node, ok := value.(neo4j.Node)
	if !ok {
		return nil, fmt.Errorf("knowledge record is not a node")
	}
	title, _ := node.Props["title"].(string)
	content, _ := node.Props["content"].(string)
	id, _ := node.Props["id"].(string)

	var summary *string
	if value, ok := node.Props["summary"].(string); ok && value != "" {
		summary = &value
	}
	createdAt, err := timeProperty(node.Props["createdAt"])
	if err != nil {
		return nil, err
	}
	updatedAt, err := timeProperty(node.Props["updatedAt"])
	if err != nil {
		return nil, err
	}
	return &Knowledge{
		ID: id, Title: title, Summary: summary, Content: content,
		CreatedAt: createdAt, UpdatedAt: updatedAt,
	}, nil
}

func timeProperty(value any) (time.Time, error) {
	switch typed := value.(type) {
	case time.Time:
		return typed, nil
	default:
		return time.Time{}, fmt.Errorf("unexpected timestamp type %T", value)
	}
}
