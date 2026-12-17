package event

import "github.com/gp-system/mta-sa/server"

const markerLeaveName = "onMarkerLeave"

type MarkerLeaveEvent struct {
	Player            server.Player
	MatchingDimension bool
}

// OnMarkerLeave returns ErrNotImplemented until the server emits this event.
func OnMarkerLeave(ctx server.Context, fn func(ctx server.Context, source server.Marker, e *MarkerLeaveEvent) error) (HandlerToken, error) {
	return register(ctx, markerLeaveName, fn == nil, nil)
}
