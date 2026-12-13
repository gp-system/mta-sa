package protocol

import (
	"encoding/binary"
)

const (
	RPCToggleDebugger            byte = 138
	RPCSetPlayerScriptDebugLevel byte = 212
)

func EncodeSetPlayerScriptDebugLevel(level byte) OutboundPacket {
	return luaRPCPacket([]byte{RPCSetPlayerScriptDebugLevel, level})
}

func EncodeToggleDebugger(visible bool) OutboundPacket {
	var enabled byte
	if visible {
		enabled = 1
	}
	return luaRPCPacket([]byte{RPCToggleDebugger, enabled})
}

const RPCToggleDevTools byte = 224

func EncodeToggleDevTools(visible bool) OutboundPacket {
	var b byte
	if visible {
		b = 1
	}
	return luaRPCPacket([]byte{RPCToggleDevTools, b})
}

// DebugEvent mirrors the upstream SDebugEvent v2 wire contract.
type DebugEvent struct {
	Sequence, Timestamp                                       uint32
	Severity                                                  byte
	Line, RepeatCount                                         uint32
	RGB                                                       [3]byte
	Category, Context, Resource, File, Message, CorrelationID string
}

func EncodeDebugEvent(e DebugEvent) OutboundPacket {
	p := []byte{2}
	add := func(n uint32) { p = binary.LittleEndian.AppendUint32(p, n) }
	add(e.Sequence)
	add(e.Timestamp)
	p = append(p, 1, e.Severity) // SERVER
	add(e.Line)
	add(max(1, e.RepeatCount))
	p = append(p, e.RGB[:]...)
	write := func(v string, limit int) {
		n := min(len(v), limit)
		for n > 0 && n < len(v) && v[n]&0xc0 == 0x80 {
			n--
		}
		p = binary.LittleEndian.AppendUint16(p, uint16(n))
		p = append(p, v[:n]...)
	}
	write(e.Category, 64)
	write(e.Context, 192)
	write(e.Resource, 128)
	write(e.File, 512)
	write(e.Message, 2048)
	write(e.CorrelationID, 96)
	return HighPriorityPacket(PacketDebugEvent, p)
}
