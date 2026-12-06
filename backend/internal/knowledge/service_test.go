package knowledge

import (
	"context"
	"strings"
	"testing"
	"time"
)

type fakeRepository struct{}

func (fakeRepository) Create(context.Context, *Knowledge) (*Knowledge, error) { return nil, nil }
func (fakeRepository) GetByID(context.Context, string) (*Knowledge, error)    { return nil, nil }
func (fakeRepository) List(context.Context, ListOptions) (*Page, error)       { return nil, nil }
func (fakeRepository) Update(context.Context, *Knowledge) (*Knowledge, error) { return nil, nil }
func (fakeRepository) Delete(context.Context, string) (bool, error)           { return false, nil }
func (fakeRepository) Health(context.Context) error                           { return nil }

func TestNormalizeInput(t *testing.T) {
	summary := "  "
	title, normalized, err := NormalizeInput("  Java Overview  ", &summary)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if title != "Java Overview" {
		t.Fatalf("title = %q", title)
	}
	if normalized != nil {
		t.Fatal("blank summary was not normalized to null")
	}
}

func TestNormalizeInputRejectsEmptyAndLongTitles(t *testing.T) {
	if _, _, err := NormalizeInput("   ", nil); err != ErrBadUserInput {
		t.Fatalf("expected bad input for whitespace title, got %v", err)
	}
	title := strings.Repeat("x", 256)
	if _, _, err := NormalizeInput(title, nil); err != ErrBadUserInput {
		t.Fatalf("expected bad input for long title, got %v", err)
	}
}

func TestServiceCreateUsesBackendTimeAndID(t *testing.T) {
	repository := &capturingRepository{}
	service := NewService(repository)
	fixed := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	service.now = func() time.Time { return fixed }

	created, err := service.Create(context.Background(), CreateInput{
		Title: "  Java  ", Content: "# Java",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created.ID == "" {
		t.Fatal("backend did not generate ID")
	}
	if !created.CreatedAt.Equal(fixed) || !created.UpdatedAt.Equal(fixed) {
		t.Fatal("timestamps were not generated consistently")
	}
}

type capturingRepository struct {
	Knowledge *Knowledge
}

func (r *capturingRepository) Create(_ context.Context, knowledge *Knowledge) (*Knowledge, error) {
	r.Knowledge = knowledge
	return knowledge, nil
}
func (r *capturingRepository) GetByID(context.Context, string) (*Knowledge, error) {
	return r.Knowledge, nil
}
func (r *capturingRepository) List(context.Context, ListOptions) (*Page, error) {
	return nil, nil
}
func (r *capturingRepository) Update(_ context.Context, knowledge *Knowledge) (*Knowledge, error) {
	r.Knowledge = knowledge
	return knowledge, nil
}
func (r *capturingRepository) Delete(context.Context, string) (bool, error) {
	return false, nil
}
func (r *capturingRepository) Health(context.Context) error { return nil }
