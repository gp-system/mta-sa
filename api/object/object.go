package object

import "github.com/gp-system/mta-sa/server"

type CreateOptions struct {
	Model                           uint16
	X, Y, Z                         float32
	RotationX, RotationY, RotationZ float32
}

func Create(ctx server.Context, opts CreateOptions) error {
	return server.ErrClientCodecNotImplemented{Function: "createObject", Detail: "object state and entity-add codec are not implemented yet"}
}
