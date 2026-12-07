package eventSender

import (
	"context"
	"errors"

	"github.com/kshart/letsgo-28112026/internal/entity"
	"github.com/kshart/letsgo-28112026/internal/usecase"
	"github.com/zishang520/socket.io/servers/socket/v3"
)

// UseCase -.
type UseCase struct {
	io *socket.Server
}

// New returns a EventSender usecase instrumented with OpenTelemetry tracing spans.
func New() usecase.EventSender {
	return newTraced(&UseCase{})
}

func (uc *UseCase) SetIO(io *socket.Server) {
	uc.io = io
}

func (uc *UseCase) NoteCreated(ctx context.Context, note entity.Note) error {
	if uc.io == nil {
		return errors.New("EventSenderUseCase - NoteCreated - io not initialised")
	}

	uc.io.Emit("NoteCreated", note)

	return nil
}

func (uc *UseCase) NoteChanged(ctx context.Context, note entity.Note) error {
	if uc.io == nil {
		return errors.New("EventSenderUseCase - NoteChanged - io not initialised")
	}

	uc.io.Emit("NoteChanged", note)

	return nil
}
