package event

import "github.com/gp-system/mta-sa/server"

const playerMarkerHitName = "onPlayerMarkerHit"

type PlayerMarkerHitEvent struct {
	Marker            server.Marker
	MatchingDimension bool
}

// OnPlayerMarkerHit returns ErrNotImplemented until the server emits this event.
func OnPlayerMarkerHit(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerMarkerHitEvent) error) (HandlerToken, error) {
	return register(ctx, playerMarkerHitName, fn == nil, nil)
}
