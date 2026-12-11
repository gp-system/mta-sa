package text

import "github.com/gp-system/mta-sa/server"

type DisplayOptions struct {
	Text string
}

func Display(ctx server.Context, opts DisplayOptions) error {
	return server.ErrClientCodecNotImplemented{Function: "textDisplayAddObserver", Detail: "text display state and client codec are not implemented yet"}
}
