package note

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/kshart/letsgo-28112026/internal/entity"
	"github.com/kshart/letsgo-28112026/internal/repo"
	"github.com/kshart/letsgo-28112026/internal/usecase"
	"github.com/kshart/letsgo-28112026/pkg/jwt"
)

// UseCase -.
type UseCase struct {
	repo        repo.NoteRepo
	eventSender usecase.EventSender
	jwt         *jwt.Manager
}

// New returns a Note usecase instrumented with OpenTelemetry tracing spans.
func New(r repo.NoteRepo, es usecase.EventSender, j *jwt.Manager) usecase.Note {
	return newTraced(&UseCase{
		repo:        r,
		eventSender: es,
		jwt:         j,
	})
}

// Search -.
func (uc *UseCase) Search(ctx context.Context, page, perPage uint, fts string) ([]entity.Note, error) {
	notes, err := uc.repo.GetList(ctx, page, perPage, fts)
	if err != nil {
		return []entity.Note{}, fmt.Errorf("NoteUseCase - List - n.repo.List: %w", err)
	}

	return notes, nil
}

// Create -.
func (uc *UseCase) Create(ctx context.Context, createdBy, title string, todos []entity.NoteTodo) (entity.Note, error) {
	now := time.Now().UTC()

	note := entity.Note{
		Uuid:        uuid.New().String(),
		Title:       title,
		Todos:       todos,
		CreatedBy:   createdBy,
		CreatedAt:   now,
		UpdatedAt:   now,
		UpdatedUuid: uuid.New().String(),
	}

	fmt.Println(note)

	note, err := uc.repo.Store(ctx, &note)
	if err != nil {
		return entity.Note{}, fmt.Errorf("NoteUseCase - Create - n.repo.Store: %w", err)
	}

	defer uc.eventSender.NoteCreated(ctx, note)

	return note, nil
}

// Get -.
func (uc *UseCase) Get(ctx context.Context, uuid string) (entity.Note, error) {
	note, err := uc.repo.GetByID(ctx, uuid)
	if err != nil {
		return entity.Note{}, fmt.Errorf("NoteUseCase - Get - n.repo.GetByID: %w", err)
	}

	return note, nil
}

// Update -.
func (uc *UseCase) Update(ctx context.Context, uuid, title string, todos []entity.NoteTodo) (entity.Note, error) {
	note, err := uc.repo.Update(ctx, uuid, title, todos)
	if err != nil {
		return entity.Note{}, fmt.Errorf("NoteUseCase - Get - n.repo.GetByID: %w", err)
	}

	defer uc.eventSender.NoteChanged(ctx, note)

	return note, nil
}

// Delete -.
func (uc *UseCase) Delete(ctx context.Context, uuid string) (entity.Note, error) {
	note, err := uc.repo.Delete(ctx, uuid)
	if err != nil {
		return entity.Note{}, fmt.Errorf("NoteUseCase - Get - n.repo.GetByID: %w", err)
	}

	defer uc.eventSender.NoteChanged(ctx, note)

	return note, nil
}
