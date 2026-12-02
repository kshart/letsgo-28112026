package note

import (
	"context"

	"github.com/kshart/letsgo-28112026/internal/entity"
	"github.com/kshart/letsgo-28112026/internal/repo"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const _tracerName = "github.com/kshart/letsgo-28112026/internal/repo/persistent/note"

// tracedRepo wraps a NoteRepo with OpenTelemetry spans.
type tracedRepo struct {
	next repo.NoteRepo
}

func newTraced(next repo.NoteRepo) repo.NoteRepo {
	return &tracedRepo{next: next}
}

func startSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return otel.Tracer(_tracerName).Start(ctx, name, trace.WithAttributes(attrs...))
}

func endSpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	span.End()
}

func (r *tracedRepo) Store(ctx context.Context, note *entity.Note) (entity.Note, error) {
	ctx, span := startSpan(ctx, "NoteRepo.Store", attribute.String("note.uuid", note.Uuid))

	newNote, err := r.next.Store(ctx, note)
	endSpan(span, err)

	return newNote, err
}

func (r *tracedRepo) GetByID(ctx context.Context, uuid string) (entity.Note, error) {
	ctx, span := startSpan(ctx, "NoteRepo.GetByID", attribute.String("note.uuid", uuid))

	result, err := r.next.GetByID(ctx, uuid)
	endSpan(span, err)

	return result, err
}

func (r *tracedRepo) GetList(ctx context.Context, page, perPage uint, fts string) ([]entity.Note, error) {
	ctx, span := startSpan(ctx, "NoteRepo.GetList", attribute.String("fts", fts))

	result, err := r.next.GetList(ctx, page, perPage, fts)
	endSpan(span, err)

	return result, err
}

func (r *tracedRepo) Update(ctx context.Context, uuid, title string, todos []entity.NoteTodo) (entity.Note, error) {
	ctx, span := startSpan(ctx, "NoteRepo.Update", attribute.String("note.uuid", uuid))

	result, err := r.next.Update(ctx, uuid, title, todos)
	endSpan(span, err)

	return result, err
}

func (r *tracedRepo) Delete(ctx context.Context, uuid string) (entity.Note, error) {
	ctx, span := startSpan(ctx, "NoteRepo.Delete", attribute.String("note.uuid", uuid))

	result, err := r.next.Delete(ctx, uuid)
	endSpan(span, err)

	return result, err
}
