package note

import (
	"context"

	"github.com/kshart/letsgo-28112026/internal/entity"
	"github.com/kshart/letsgo-28112026/internal/usecase"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const _tracerName = "github.com/kshart/letsgo-28112026/internal/usecase/note"

// tracedUseCase wraps a Note usecase with OpenTelemetry spans, closing the
// gap between transport spans (HTTP/gRPC/AMQP/NATS) and repository spans.
type tracedUseCase struct {
	next usecase.Note
}

// newTraced wraps a Note usecase with tracing spans.
func newTraced(next usecase.Note) usecase.Note {
	return &tracedUseCase{next: next}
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

func (u *tracedUseCase) Search(ctx context.Context, page, perPage uint, fts string) ([]entity.Note, error) {
	ctx, span := startSpan(
		ctx,
		"UserUseCase.Search",
		attribute.String("query.fts", fts),
		attribute.Int64("query.page", int64(page)),
		attribute.Int64("query.perPage", int64(perPage)),
	)

	result, err := u.next.Search(ctx, page, perPage, fts)
	endSpan(span, err)

	return result, err
}

func (u *tracedUseCase) Create(ctx context.Context, createdBy, title string, todos []entity.NoteTodo) (entity.Note, error) {
	ctx, span := startSpan(ctx, "UserUseCase.Create", attribute.String("note.title", title))

	result, err := u.next.Create(ctx, createdBy, title, todos)
	endSpan(span, err)

	return result, err
}

func (u *tracedUseCase) Get(ctx context.Context, uuid string) (entity.Note, error) {
	ctx, span := startSpan(ctx, "UserUseCase.Get", attribute.String("note.uuid", uuid))

	result, err := u.next.Get(ctx, uuid)
	endSpan(span, err)

	return result, err
}

func (u *tracedUseCase) Update(ctx context.Context, uuid, title string, todos []entity.NoteTodo) (entity.Note, error) {
	ctx, span := startSpan(ctx, "UserUseCase.Update", attribute.String("note.uuid", uuid))

	result, err := u.next.Update(ctx, uuid, title, todos)
	endSpan(span, err)

	return result, err
}

func (u *tracedUseCase) Delete(ctx context.Context, uuid string) (entity.Note, error) {
	ctx, span := startSpan(ctx, "UserUseCase.Delete", attribute.String("note.uuid", uuid))

	result, err := u.next.Delete(ctx, uuid)
	endSpan(span, err)

	return result, err
}
