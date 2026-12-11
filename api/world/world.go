package world

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type ExplosionOptions = server.ExplosionOptions

func ZoneName(position protocol.Vector3) string { return server.ZoneName(position) }
func CreateExplosion(ctx server.Context, opts ExplosionOptions) error {
	return engine.MustFromContext(ctx).CreateExplosion(opts)
}
func CreateExplosionFor(ctx server.Context, recipients []transport.ClientID, opts ExplosionOptions) error {
	return engine.MustFromContext(ctx).CreateExplosionFor(recipients, opts)
}
func BodyPartName(id byte) (string, bool) { return protocol.BodyPartName(id) }
