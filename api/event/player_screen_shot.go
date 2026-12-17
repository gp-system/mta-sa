package event

import (
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/server"
)

const playerScreenShotName = "onPlayerScreenShot"

type PlayerScreenShotEvent struct {
	Resource  resource.Resource
	Status    string
	FileData  []byte
	Timestamp uint32
	Tag       string
}

// OnPlayerScreenShot returns ErrNotImplemented until the server emits this event.
func OnPlayerScreenShot(ctx server.Context, fn func(ctx server.Context, source server.Player, e *PlayerScreenShotEvent) error) (HandlerToken, error) {
	return register(ctx, playerScreenShotName, fn == nil, nil)
}
