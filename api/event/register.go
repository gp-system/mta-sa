package event

import (
	"errors"
	"fmt"

	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/server"
)

// ErrCancel suppresses the default action of a cancellable event.
var ErrCancel = errors.New("event: cancel default action")

// ErrNotImplemented means the server cannot yet emit this event.
var ErrNotImplemented = errors.New("event: not implemented")

func register(ctx server.Context, name string, missing bool, h any) (HandlerToken, error) {
	core, err := engine.FromContext(ctx)
	if err != nil {
		return 0, err
	}
	if missing {
		return 0, fmt.Errorf("event: nil callback for %s", name)
	}
	if h == nil {
		return 0, fmt.Errorf("%s: %w", name, ErrNotImplemented)
	}
	return core.SubscribeHandler(h, nil)
}

func finish(ctx server.Context, name string, err error, cancel func()) {
	if err == nil {
		return
	}
	if errors.Is(err, ErrCancel) && cancel != nil {
		cancel()
		return
	}
	engine.LogEventError(ctx, name, err)
}
