// Package note implements the Postgres-backed Note repository.
package note

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/kshart/letsgo-28112026/internal/entity"
	"github.com/kshart/letsgo-28112026/internal/repo"
	"github.com/kshart/letsgo-28112026/pkg/postgres"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func checkCompleteTodos(todos []entity.NoteTodo) bool {
	if len(todos) <= 0 {
		return false
	}

	for _, todo := range todos {
		if !todo.Checked {
			return false
		}
	}

	return true
}

// Repo -.
type Repo struct {
	*postgres.Postgres
}

// New returns a User repository instrumented with OpenTelemetry tracing spans.
func New(pg *postgres.Postgres) repo.NoteRepo {
	return newTraced(&Repo{pg})
}

// Store -.
func (r *Repo) Store(ctx context.Context, note *entity.Note) (entity.Note, error) {
	todosCompleted := checkCompleteTodos(note.Todos)
	todosJSON, err := json.Marshal(note.Todos)
	if err != nil {
		return entity.Note{}, err
	}

	sql, args, err := r.Builder.
		Insert("notes").
		Columns("uuid, title, todos, todos_completed, created_by, created_at, updated_at, updated_uuid, deleted_at").
		Values(
			note.Uuid,
			note.Title,
			todosJSON,
			todosCompleted,
			note.CreatedBy,
			sq.Expr("NOW()"),
			sq.Expr("NOW()"),
			note.UpdatedUuid,
			note.DeletedAt,
		).
		Suffix("RETURNING uuid, title, todos, todos_completed, created_by, created_at, updated_at, updated_uuid, deleted_at").
		ToSql()

	if err != nil {
		return entity.Note{}, fmt.Errorf("NoteRepo - Store - r.Builder: %w", err)
	}

	var newNote entity.Note
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&newNote.Uuid,
		&newNote.Title,
		&newNote.Todos,
		&newNote.TodosCompleted,
		&newNote.CreatedBy,
		&newNote.CreatedAt,
		&newNote.UpdatedAt,
		&newNote.UpdatedUuid,
		&newNote.DeletedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return entity.Note{}, entity.ErrNoteAlreadyExists
		}

		return entity.Note{}, err
	}

	return newNote, nil
}

// GetByID -.
func (r *Repo) GetByID(ctx context.Context, uuid string) (entity.Note, error) {
	return r.getNote(ctx, "uuid", uuid)
}

// GetList -.
func (r *Repo) GetList(ctx context.Context, page, perPage uint, fts string) ([]entity.Note, error) {
	return r.search(ctx, page, perPage, fts)
}

// Update -.
func (r *Repo) Update(ctx context.Context, uuid, title string, todos []entity.NoteTodo) (entity.Note, error) {
	todosCompleted := checkCompleteTodos(todos)
	todosJSON, err := json.Marshal(todos)
	if err != nil {
		return entity.Note{}, err
	}

	sql, args, err := r.Builder.
		Update("notes").
		Where(sq.Eq{"uuid": uuid}).
		Set("title", title).
		Set("todos", todosJSON).
		Set("todos_completed", todosCompleted).
		Set("updated_uuid", sq.Expr("gen_random_uuid()")).
		Set("updated_at", sq.Expr("NOW()")).
		Suffix("RETURNING uuid, title, todos, todos_completed, created_by, created_at, updated_at, updated_uuid, deleted_at").
		ToSql()

	if err != nil {
		return entity.Note{}, fmt.Errorf("NoteRepo - Update - r.Builder: %w", err)
	}

	var newNote entity.Note
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&newNote.Uuid,
		&newNote.Title,
		&newNote.Todos,
		&newNote.TodosCompleted,
		&newNote.CreatedBy,
		&newNote.CreatedAt,
		&newNote.UpdatedAt,
		&newNote.UpdatedUuid,
		&newNote.DeletedAt,
	)
	if err != nil {
		return entity.Note{}, err
	}

	return newNote, nil
}

// Delete -.
func (r *Repo) Delete(ctx context.Context, uuid string) (entity.Note, error) {
	sql, args, err := r.Builder.
		Update("notes").
		Where(sq.Eq{"uuid": uuid}).
		Set("deleted_at", sq.Expr("NOW()")).
		Suffix("RETURNING uuid, title, todos, todos_completed, created_by, created_at, updated_at, updated_uuid, deleted_at").
		ToSql()

	if err != nil {
		return entity.Note{}, fmt.Errorf("NoteRepo - Delete - r.Builder: %w", err)
	}

	var newNote entity.Note
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&newNote.Uuid,
		&newNote.Title,
		&newNote.Todos,
		&newNote.TodosCompleted,
		&newNote.CreatedBy,
		&newNote.CreatedAt,
		&newNote.UpdatedAt,
		&newNote.UpdatedUuid,
		&newNote.DeletedAt,
	)
	if err != nil {
		return entity.Note{}, err
	}

	return newNote, nil
}

func (r *Repo) search(ctx context.Context, page, perPage uint, fts string) ([]entity.Note, error) {
	builder := r.Builder.
		Select("uuid, title, todos, todos_completed, created_by, created_at, updated_at, updated_uuid, deleted_at").
		From("notes")

	if utf8.RuneCountInString(fts) > 0 {
		builder = builder.
			CrossJoin("to_tsquery(regexp_replace(websearch_to_tsquery('russian', ?)::text, '''([^'']+)''', '''\\1'':*', 'g')) as tsquery", fts).
			Where("notes.fts_vector @@ tsquery").
			OrderBy("ts_rank(notes.fts_vector, tsquery) desc")
	} else {
		builder = builder.
			OrderBy("created_at")
	}

	sql, args, err := builder.
		Limit(uint64(perPage)).
		Offset(uint64(page * perPage)).
		ToSql()

	if err != nil {
		return []entity.Note{}, fmt.Errorf("NoteRepo - search - r.Builder: %w", err)
	}

	rows, err := r.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}

	notes, err := pgx.CollectRows(rows, pgx.RowToStructByName[entity.Note])
	if err != nil {
		return nil, err
	}

	return notes, nil
}

func (r *Repo) getNote(ctx context.Context, column, value string) (entity.Note, error) {
	sql, args, err := r.Builder.
		Select("uuid, title, todos, todos_completed, created_by, created_at, updated_at, updated_uuid, deleted_at").
		From("notes").
		Where(sq.Eq{column: value}).
		Limit(1).
		ToSql()
	if err != nil {
		return entity.Note{}, fmt.Errorf("NoteRepo - getUser - r.Builder: %w", err)
	}

	rows, err := r.Pool.Query(ctx, sql, args...)
	if err != nil {
		return entity.Note{}, err
	}

	note, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[entity.Note])
	if err != nil {
		return entity.Note{}, err
	}

	return note, nil
}
