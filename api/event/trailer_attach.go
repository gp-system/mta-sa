package event

import "github.com/gp-system/mta-sa/server"

const trailerAttachName = "onTrailerAttach"

type TrailerAttachEvent struct{ TowedBy server.Vehicle }

// OnTrailerAttach returns ErrNotImplemented until the server emits this event.
func OnTrailerAttach(ctx server.Context, fn func(ctx server.Context, source server.Vehicle, e *TrailerAttachEvent) error) (HandlerToken, error) {
	return register(ctx, trailerAttachName, fn == nil, nil)
}
