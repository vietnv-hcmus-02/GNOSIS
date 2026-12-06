package knowledge

import "time"

type Knowledge struct {
	ID        string
	Title     string
	Summary   *string
	Content   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CreateInput struct {
	Title   string
	Summary *string
	Content string
}

type UpdateInput struct {
	Title   string
	Summary *string
	Content string
}

type Page struct {
	Items      []*Knowledge
	TotalItems int
	Page       int
	PageSize   int
	TotalPages int
}

type ListOptions struct {
	Keyword   *string
	Page      int
	PageSize  int
	SortOrder string
}
