// Package repo implements application outer layer logic. Each logic group in own file.
package repo

import (
	"context"

	"github.com/kshart/letsgo-28112026/internal/entity"
)

//go:generate mockgen -source=contracts.go -destination=../usecase/mocks_repo_test.go -package=usecase_test

type (
	// TranslationRepo -.
	TranslationRepo interface {
		Store(ctx context.Context, userID string, t entity.Translation) error
		GetHistory(ctx context.Context, userID string) ([]entity.Translation, error)
	}

	// TranslationWebAPI -.
	TranslationWebAPI interface {
		Translate(ctx context.Context, t entity.Translation) (entity.Translation, error)
	}

	// UserRepo -.
	UserRepo interface {
		Store(ctx context.Context, user *entity.User) error
		GetByID(ctx context.Context, id string) (entity.User, error)
		GetByEmail(ctx context.Context, email string) (entity.User, error)
	}

	// NoteRepo -.
	NoteRepo interface {
		Store(ctx context.Context, note *entity.Note) (entity.Note, error)
		GetByID(ctx context.Context, uuid string) (entity.Note, error)
		GetList(ctx context.Context, page, perPage uint, fts string) ([]entity.Note, error)
		Update(ctx context.Context, uuid, title string, todos []entity.NoteTodo) (entity.Note, error)
		Delete(ctx context.Context, uuid string) (entity.Note, error)
	}
)
