package knowledge

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const MaxTitleLength = 255

var (
	ErrBadUserInput = errors.New("bad user input")
	ErrNotFound     = errors.New("knowledge not found")
)

type Repository interface {
	Create(ctx context.Context, knowledge *Knowledge) (*Knowledge, error)
	GetByID(ctx context.Context, id string) (*Knowledge, error)
	List(ctx context.Context, options ListOptions) (*Page, error)
	Update(ctx context.Context, knowledge *Knowledge) (*Knowledge, error)
	Delete(ctx context.Context, id string) (bool, error)
	Health(ctx context.Context) error
}

type Service struct {
	repository Repository
	now        func() time.Time
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository, now: time.Now}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*Knowledge, error) {
	title, summary, err := NormalizeInput(input.Title, input.Summary)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	knowledge := &Knowledge{
		ID: uuid.NewString(), Title: title, Summary: summary, Content: input.Content,
		CreatedAt: now, UpdatedAt: now,
	}
	return s.repository.Create(ctx, knowledge)
}

func (s *Service) GetByID(ctx context.Context, id string) (*Knowledge, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, options ListOptions) (*Page, error) {
	if options.Page < 1 {
		return nil, ErrBadUserInput
	}
	if options.PageSize < 1 || options.PageSize > 100 {
		return nil, ErrBadUserInput
	}
	if options.SortOrder != "ASC" && options.SortOrder != "DESC" {
		return nil, ErrBadUserInput
	}
	return s.repository.List(ctx, options)
}

func (s *Service) Update(ctx context.Context, id string, input UpdateInput) (*Knowledge, error) {
	title, summary, err := NormalizeInput(input.Title, input.Summary)
	if err != nil {
		return nil, err
	}
	current, err := s.repository.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, ErrNotFound
	}
	current.Title = title
	current.Summary = summary
	current.Content = input.Content
	current.UpdatedAt = s.now().UTC()
	return s.repository.Update(ctx, current)
}

func (s *Service) Delete(ctx context.Context, id string) (bool, error) {
	return s.repository.Delete(ctx, id)
}

func (s *Service) Health(ctx context.Context) error {
	return s.repository.Health(ctx)
}

func NormalizeInput(title string, summary *string) (string, *string, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return "", nil, ErrBadUserInput
	}
	if utf8.RuneCountInString(title) > MaxTitleLength {
		return "", nil, ErrBadUserInput
	}
	normalizedSummary := (*string)(nil)
	if summary != nil {
		value := strings.TrimSpace(*summary)
		if value != "" {
			normalizedSummary = &value
		}
	}
	return title, normalizedSummary, nil
}
