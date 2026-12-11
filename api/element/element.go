package element

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type DataChange = server.ElementDataChange
type DataRemove = server.ElementDataRemove
type Type = server.ElementType

func SetData(ctx server.Context, id protocol.ElementID, key string, value any) (server.ElementDataChange, error) {
	return engine.MustFromContext(ctx).SetElementData(id, key, value)
}

func Data(ctx server.Context, id protocol.ElementID, key string) (any, bool) {
	return engine.MustFromContext(ctx).ElementData(id, key)
}

func RemoveData(ctx server.Context, id protocol.ElementID, key string) (server.ElementDataRemove, bool, error) {
	return engine.MustFromContext(ctx).RemoveElementData(id, key)
}

func AddDataSubscriber(ctx server.Context, id protocol.ElementID, key string, player transport.ClientID) error {
	return engine.MustFromContext(ctx).AddElementDataSubscriber(id, key, player)
}

func RemoveDataSubscriber(ctx server.Context, id protocol.ElementID, key string, player transport.ClientID) bool {
	return engine.MustFromContext(ctx).RemoveElementDataSubscriber(id, key, player)
}

func HasDataSubscriber(ctx server.Context, id protocol.ElementID, key string, player transport.ClientID) bool {
	return engine.MustFromContext(ctx).HasElementDataSubscriber(id, key, player)
}

func SetVisibleTo(ctx server.Context, id protocol.ElementID, player transport.ClientID, visible bool) error {
	return engine.MustFromContext(ctx).SetElementVisibleTo(id, player, visible)
}

func ClearVisibleTo(ctx server.Context, id protocol.ElementID) {
	engine.MustFromContext(ctx).ClearElementVisibleTo(id)
}

func IsVisibleTo(ctx server.Context, id protocol.ElementID, player transport.ClientID) bool {
	return engine.MustFromContext(ctx).IsElementVisibleTo(id, player)
}

func SetSyncer(ctx server.Context, id protocol.ElementID, player transport.ClientID) error {
	return engine.MustFromContext(ctx).SetElementSyncer(id, player)
}

func Syncer(ctx server.Context, id protocol.ElementID) (transport.ClientID, bool) {
	return engine.MustFromContext(ctx).GetElementSyncer(id)
}

func ZoneName(ctx server.Context, id protocol.ElementID) (string, bool) {
	return engine.MustFromContext(ctx).GetElementZoneName(id)
}

func Clone(ctx server.Context, id protocol.ElementID) (protocol.ElementID, error) {
	return engine.MustFromContext(ctx).CloneElement(id)
}

func Position(ctx server.Context, id protocol.ElementID) (protocol.Vector3, bool) {
	return engine.MustFromContext(ctx).ElementPosition(id)
}

func Destroy(ctx server.Context, id protocol.ElementID) error {
	return engine.MustFromContext(ctx).DestroyElement(id)
}
