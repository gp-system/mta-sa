// Package resource exposes player-specific immutable client resource operations.
package resource

import (
	"github.com/gp-system/mta-sa/internal/engine"
	catalog "github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type Operation = engine.ResourceOperation

func Register(ctx server.Context, r catalog.Resource) error {
	return engine.MustFromContext(ctx).RegisterResource(r)
}
func StartFor(ctx server.Context, id transport.ClientID, name string) (*Operation, error) {
	return engine.MustFromContext(ctx).StartResourceFor(id, name)
}
func StopFor(ctx server.Context, id transport.ClientID, name string) (*Operation, error) {
	return engine.MustFromContext(ctx).StopResourceFor(id, name)
}
