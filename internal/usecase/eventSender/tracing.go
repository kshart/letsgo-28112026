package eventSender

import (
	"context"

	"github.com/kshart/letsgo-28112026/internal/entity"
	"github.com/kshart/letsgo-28112026/internal/usecase"
	"github.com/zishang520/socket.io/servers/socket/v3"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const _tracerName = "github.com/kshart/letsgo-28112026/internal/usecase/user"

// tracedUseCase wraps a EventSender usecase with OpenTelemetry spans, closing the
// gap between transport spans (HTTP/gRPC/AMQP/NATS) and repository spans.
type tracedUseCase struct {
	next usecase.EventSender
}

// newTraced wraps a User usecase with tracing spans.
func newTraced(next usecase.EventSender) usecase.EventSender {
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

// SetIO -.
func (uc *tracedUseCase) SetIO(io *socket.Server) {
	uc.next.SetIO(io)
}

func (es *tracedUseCase) NoteCreated(ctx context.Context, note entity.Note) error {
	ctx, span := startSpan(ctx, "EventSenderUseCase.NoteCreated", attribute.String("note.uuid", note.Uuid))

	err := es.next.NoteCreated(ctx, note)
	endSpan(span, err)

	return err
}

func (es *tracedUseCase) NoteChanged(ctx context.Context, note entity.Note) error {
	return nil
}
