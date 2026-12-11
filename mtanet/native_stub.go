//go:build !linux || !cgo

package mtanet

import (
	"context"
	"log/slog"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type Native struct{}

func New(Config, *slog.Logger) (*Native, error)                                { return nil, ErrUnsupported }
func (*Native) Start(context.Context) error                                    { return ErrUnsupported }
func (*Native) Stop() error                                                    { return nil }
func (*Native) Events() <-chan transport.Event                                 { return nil }
func (*Native) Send(transport.ClientID, uint16, protocol.OutboundPacket) error { return ErrUnsupported }
func (*Native) SetClientBitStreamVersion(transport.ClientID, uint16) error     { return ErrUnsupported }
func (*Native) ClientInfo(transport.ClientID) (transport.ClientInfo, error) {
	return transport.ClientInfo{}, ErrUnsupported
}
