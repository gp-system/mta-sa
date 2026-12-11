package protocol

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// StringServerEvent is the bounded triggerServerEvent subset used by srload.
// Both pinned profiles share this layout. It intentionally rejects tables,
// numbers and long strings instead of decoding the entire Lua value system.
// Layout evidence is recorded in docs/roadmap/speedrace-backend.md.
type StringServerEvent struct {
	Name      string
	Source    ElementID
	Arguments []string
}

func DecodeStringServerEvent(data []byte) (StringServerEvent, error) {
	var result StringServerEvent
	if len(data) > 4096 {
		return result, fmt.Errorf("server event: oversized packet")
	}
	r := NewReader(data)
	n, err := r.CompressedUint16()
	if err != nil || n == 0 || n >= maxEventName {
		return result, fmt.Errorf("server event: invalid name length")
	}
	b, err := r.Raw(int(n))
	if err != nil || !utf8.Valid(b) || strings.ContainsRune(string(b), 0) {
		return result, fmt.Errorf("server event: invalid name")
	}
	result.Name = string(b)
	result.Source, err = r.ElementID()
	if err != nil {
		return result, err
	}
	count, err := r.CompressedUint32()
	if err != nil || count > 4 {
		return result, fmt.Errorf("server event: invalid argument count")
	}
	for range count {
		typ, err := r.CappedLE(4)
		if err != nil || typ[0] != luaString {
			return result, fmt.Errorf("server event: expected string")
		}
		n, err := r.CompressedUint16()
		if err != nil || n > 1024 {
			return result, fmt.Errorf("server event: invalid string length")
		}
		b, err := r.Raw(int(n))
		if err != nil || !utf8.Valid(b) || strings.ContainsRune(string(b), 0) {
			return result, fmt.Errorf("server event: invalid string")
		}
		result.Arguments = append(result.Arguments, string(b))
	}
	if r.RemainingBits() >= 8 {
		return result, fmt.Errorf("server event: trailing data")
	}
	for r.RemainingBits() > 0 {
		bit, err := r.Bit()
		if err != nil || bit {
			return result, fmt.Errorf("server event: invalid padding")
		}
	}
	return result, nil
}
