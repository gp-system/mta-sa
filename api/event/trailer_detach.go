package event

import "github.com/gp-system/mta-sa/server"

const trailerDetachName = "onTrailerDetach"

type TrailerDetachEvent struct{ TowedBy server.Vehicle }

// OnTrailerDetach returns ErrNotImplemented until the server emits this event.
func OnTrailerDetach(ctx server.Context, fn func(ctx server.Context, source server.Vehicle, e *TrailerDetachEvent) error) (HandlerToken, error) {
	return register(ctx, trailerDetachName, fn == nil, nil)
}
