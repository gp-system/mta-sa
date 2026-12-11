package marker

import (
	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

type CreateOptions struct {
	GroupID server.GroupID
	X, Y, Z float32
	Type    server.MarkerType
	Icon    string
	Size    float32
}

type ArrowProperties = server.MarkerTargetArrowProperties

func Create(ctx server.Context, opts CreateOptions) (server.Marker, error) {
	return engine.MustFromContext(ctx).CreateMarker(opts.X, opts.Y, opts.Z, opts.Type, opts.Icon, opts.Size, opts.GroupID)
}

func Count(ctx server.Context) int { return engine.MustFromContext(ctx).GetMarkerCount() }

func Color(ctx server.Context, id protocol.ElementID) (red, green, blue, alpha byte, found bool) {
	return engine.MustFromContext(ctx).GetMarkerColor(id)
}

func SetColor(ctx server.Context, id protocol.ElementID, red, green, blue, alpha byte) error {
	return engine.MustFromContext(ctx).SetMarkerColor(id, red, green, blue, alpha)
}

func Icon(ctx server.Context, id protocol.ElementID) (string, bool) {
	return engine.MustFromContext(ctx).GetMarkerIcon(id)
}

func SetIcon(ctx server.Context, id protocol.ElementID, icon string) error {
	return engine.MustFromContext(ctx).SetMarkerIcon(id, icon)
}

func Size(ctx server.Context, id protocol.ElementID) (float32, bool) {
	return engine.MustFromContext(ctx).GetMarkerSize(id)
}

func SetSize(ctx server.Context, id protocol.ElementID, size float32) error {
	return engine.MustFromContext(ctx).SetMarkerSize(id, size)
}

func Target(ctx server.Context, id protocol.ElementID) (protocol.Vector3, bool) {
	return engine.MustFromContext(ctx).GetMarkerTarget(id)
}

func SetTarget(ctx server.Context, id protocol.ElementID, target protocol.Vector3) error {
	return engine.MustFromContext(ctx).SetMarkerTarget(id, target)
}

func Type(ctx server.Context, id protocol.ElementID) (server.MarkerType, bool) {
	return engine.MustFromContext(ctx).GetMarkerType(id)
}

func SetType(ctx server.Context, id protocol.ElementID, markerType server.MarkerType) error {
	return engine.MustFromContext(ctx).SetMarkerType(id, markerType)
}

func TargetArrowProperties(ctx server.Context, id protocol.ElementID) (server.MarkerTargetArrowProperties, bool) {
	return engine.MustFromContext(ctx).GetMarkerTargetArrowProperties(id)
}

func SetTargetArrowProperties(ctx server.Context, id protocol.ElementID, properties server.MarkerTargetArrowProperties) error {
	return engine.MustFromContext(ctx).SetMarkerTargetArrowProperties(id, properties)
}
