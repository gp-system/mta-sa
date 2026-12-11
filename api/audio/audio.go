package audio

import "github.com/gp-system/mta-sa/server"

type PlayOptions struct {
	Sound string
}

func Play(ctx server.Context, opts PlayOptions) error {
	return server.ErrClientCodecNotImplemented{Function: "playSoundFrontEnd", Detail: "audio RPC codec is not implemented yet"}
}
