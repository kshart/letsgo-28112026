// Package usecase implements application business logic. Each logic group in own file.
package usecase

import (
	"context"

	"github.com/kshart/letsgo-28112026/internal/entity"
	"github.com/zishang520/socket.io/servers/socket/v3"
)

//go:generate mockgen -source=contracts.go -destination=./mocks_usecase_test.go -package=usecase_test

type (
	// Translation -.
	Translation interface {
		Translate(ctx context.Context, userID string, t entity.Translation) (entity.Translation, error)
		History(ctx context.Context, userID string) (entity.TranslationHistory, error)
	}

	// User -.
	User interface {
		Register(ctx context.Context, username, email, password string) (entity.User, error)
		Login(ctx context.Context, email, password string) (string, error)
		GetUser(ctx context.Context, userID string) (entity.User, error)
	}

	// Note -.
	Note interface {
		Search(ctx context.Context, page, perPage uint, fts string) ([]entity.Note, error)
		Create(ctx context.Context, createdBy, title string, todos []entity.NoteTodo) (entity.Note, error)
		Get(ctx context.Context, uuid string) (entity.Note, error)
		Update(ctx context.Context, uuid, title string, todos []entity.NoteTodo) (entity.Note, error)
		Delete(ctx context.Context, uuid string) (entity.Note, error)
	}

	// EventSender -.
	EventSender interface {
		SetIO(io *socket.Server)
		NoteCreated(ctx context.Context, note entity.Note) error
		NoteChanged(ctx context.Context, note entity.Note) error
	}
)
