// Package mtanet adapts the Slipe NetModuleWrapper C ABI to Go. The wrapper in
// turn loads MTA's closed-source net.so/net.dll transport implementation.
package mtanet

import (
	"errors"
	"fmt"
)

var ErrUnsupported = errors.New("MTA native transport requires Linux with cgo enabled")

func initError(code int) error {
	detail := map[int]string{
		-1001: "could not load net module",
		-1002: "net module has no CheckCompatibility export",
		-1003: "net module ABI/version mismatch",
		-1004: "net module has no InitNetServerInterface export",
		-1005: "could not read or create server-id.keys in the process working directory",
		-1006: "could not bind/start the MTA network",
		-1007: "net module bitstream self-test failed",
		-1008: "wrapper bitstream ABI is too old for this net module; install the Neon wrapper",
	}[code]
	if detail == "" {
		detail = "unknown native wrapper error"
	}
	return fmt.Errorf("initialize MTA native transport (%d): %s", code, detail)
}
