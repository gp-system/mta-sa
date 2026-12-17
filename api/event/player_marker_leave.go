package event

import "github.com/gp-system/mta-sa/server"

const playerMarkerLeaveName = "onPlayerMarkerLeave"

type PlayerMarkerLeaveEvent struct {
	Marker            server.Marker
	MatchingDimension bool
}

// OnPlayerMarkerLeave returns ErrNotImplemented until the server emits this event.
func OnPlayerMarkerLeave(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerMarkerLeaveEvent) error) (HandlerToken, error) {
	return register(ctx, playerMarkerLeaveName, fn == nil, nil)
}
