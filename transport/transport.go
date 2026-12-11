// Package transport separates the proprietary MTA network module from the
// open Go application protocol and server state machine.
package transport

import (
	"context"

	"github.com/gp-system/mta-sa/protocol"
)

type ClientID uint64

type Event struct {
	ClientID ClientID
	PacketID protocol.PacketID
	Payload  []byte
	Ping     *uint32
}

type ClientInfo struct {
	Serial  string
	Extra   string
	Version string
	IP      string
}

type Driver interface {
	Start(context.Context) error
	Stop() error
	Events() <-chan Event
	Send(ClientID, uint16, protocol.OutboundPacket) error
	SetClientBitStreamVersion(ClientID, uint16) error
	ClientInfo(ClientID) (ClientInfo, error)
}
