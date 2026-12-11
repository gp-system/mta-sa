package protocol

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const MaxConsoleEchoBytes = 1000

// EncodeConsoleEcho implements CConsoleEchoPacket::Write. The client consumes
// the remaining packet bytes as the console message, without a length prefix.
func EncodeConsoleEcho(message string) (OutboundPacket, error) {
	if message == "" {
		return OutboundPacket{}, fmt.Errorf("mta protocol: console message is empty")
	}
	if len(message) > MaxConsoleEchoBytes {
		message = message[:MaxConsoleEchoBytes]
	}
	if !utf8.ValidString(message) {
		return OutboundPacket{}, fmt.Errorf("mta protocol: console message is not valid UTF-8")
	}
	if strings.IndexByte(message, 0) >= 0 {
		return OutboundPacket{}, fmt.Errorf("mta protocol: console message contains a NUL byte")
	}
	return OutboundPacket{ID: PacketConsoleEcho, Payload: []byte(message), Priority: PriorityMedium, Reliability: ReliableSequenced}, nil
}
