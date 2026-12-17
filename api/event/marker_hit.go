package event

import "github.com/gp-system/mta-sa/server"

const markerHitName = "onMarkerHit"

type MarkerHitEvent struct {
	Player            server.Player
	MatchingDimension bool
}

// OnMarkerHit returns ErrNotImplemented until the server emits this event.
func OnMarkerHit(ctx server.Context, fn func(ctx server.Context, source server.Marker, e *MarkerHitEvent) error) (HandlerToken, error) {
	return register(ctx, markerHitName, fn == nil, nil)
}
