// Package group manages optional server-side routing scopes. Group hierarchy
// controls event subscriptions; spatial sharing is always explicit.
package group

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type ID = server.GroupID
type Snapshot = server.Group
type Options = server.GroupOptions

const Default = server.DefaultGroup

func Create(ctx server.Context, options Options) (Snapshot, error) {
	return engine.MustFromContext(ctx).CreateGroup(options)
}
func Get(ctx server.Context, id ID) (Snapshot, bool) { return engine.MustFromContext(ctx).Group(id) }
func All(ctx server.Context) []Snapshot              { return engine.MustFromContext(ctx).Groups() }
func Destroy(ctx server.Context, id ID) error        { return engine.MustFromContext(ctx).DestroyGroup(id) }
func Of(ctx server.Context, id protocol.ElementID) (ID, bool) {
	return engine.MustFromContext(ctx).ElementGroup(id)
}
func Move(ctx server.Context, id protocol.ElementID, group ID) error {
	return engine.MustFromContext(ctx).SetElementGroup(id, group)
}
func Share(ctx server.Context, id protocol.ElementID, group ID) error {
	return engine.MustFromContext(ctx).ShareElement(id, group, true)
}
func Revoke(ctx server.Context, id protocol.ElementID, group ID) error {
	return engine.MustFromContext(ctx).ShareElement(id, group, false)
}
func ShowOtherPlayers(ctx server.Context, id transport.ClientID, visible bool) error {
	return engine.MustFromContext(ctx).SetOtherPlayersVisible(id, visible)
}

func StreamingStats(ctx server.Context) server.StreamStats {
	return engine.MustFromContext(ctx).StreamingStats()
}

func MoveMany(ctx server.Context, ids []protocol.ElementID, group ID) error {
	return engine.MustFromContext(ctx).MoveElements(ids, group)
}
