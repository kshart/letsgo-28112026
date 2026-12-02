package entity

import (
	"time"

	"github.com/guregu/null/v6"
)

// NoteTodo -.
type NoteTodo struct {
	Description string `json:"description"  example:"Some Todo"`
	Checked     bool   `json:"checked"      example:"false"`
} // @name entity.NoteTodo

// Note -.
type Note struct {
	Uuid           string     `json:"uuid"                   example:"550e8400-e29b-41d4-a716-446655440000"`
	Title          string     `json:"title"                  example:"Some note"`
	Todos          []NoteTodo `json:"todos"`
	TodosCompleted bool       `json:"todos_completed"        example:"false"`
	CreatedBy      string     `json:"created_by"             example:"550e8400-e29b-41d4-a716-446655440000"`
	CreatedAt      time.Time  `json:"created_at"             example:"2026-01-01T00:00:00Z"`
	UpdatedAt      time.Time  `json:"updated_at"             example:"2026-01-01T00:00:00Z"`
	UpdatedUuid    string     `json:"updated_uuid"           example:"550e8400-e29b-41d4-a716-446655440000"`
	DeletedAt      null.Time  `json:"deleted_at,omitempty"   example:"2026-01-01T00:00:00Z"`
	// FtsVector      string     `json:"-"`
} // @name entity.Note
