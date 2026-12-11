package protocol

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// LuaValue is the set of values accepted by EncodeClientEvent. Ordinary Go
// nil, bool, strings and numbers remain source compatible; LuaElement and
// LuaTable provide the values Go has no native syntax for.
type LuaValue = any

type LuaNil struct{}
type LuaBool bool
type LuaNumber float64
type LuaString string

// LuaElement is an element userdata value in a client event.
type LuaElement struct{ ID ElementID }
type ElementValue = LuaElement

func Element(id ElementID) LuaElement { return LuaElement{ID: id} }

// LuaTableEntry is one ordered key/value pair in a LuaTable.
type LuaTableEntry struct{ Key, Value LuaValue }

// LuaTable models a Lua table. Use a pointer when a table is shared or cyclic.
type LuaTable struct {
	Entries []LuaTableEntry
	Pairs   []LuaTableEntry
}

// Pairs is an accepted spelling for Entries for callers that prefer the
// terminology used by the wire format.
// (Entries remains the canonical field for backwards-compatible literals.)

func NewLuaTable(entries ...LuaTableEntry) *LuaTable {
	return &LuaTable{Entries: append([]LuaTableEntry(nil), entries...)}
}
func LuaPair(key, value LuaValue) LuaTableEntry { return LuaTableEntry{Key: key, Value: value} }

const (
	luaNil        = 0
	luaBoolean    = 1
	luaNumber     = 3
	luaString     = 4
	luaTable      = 5
	luaUserdata   = 7
	luaTableRef   = 9
	luaStringLong = 10
	maxEventName  = 511
	maxEventArgs  = 256
	maxEventBytes = 1 << 20
	maxTableDepth = 64
)

// EncodeClientEvent encodes CLuaEventPacket/CLuaArguments using the pinned
// stock MTA and MTANeon wire layout.
func EncodeClientEvent(name string, source ElementID, args []LuaValue) (OutboundPacket, error) {
	if name == "" || len(name) >= maxEventName || !utf8.ValidString(name) || strings.IndexByte(name, 0) >= 0 {
		return OutboundPacket{}, fmt.Errorf("client event: invalid name")
	}
	if source > MaxElementID && source != InvalidElementID {
		return OutboundPacket{}, fmt.Errorf("client event: invalid source element id %d", source)
	}
	if len(args) > maxEventArgs {
		return OutboundPacket{}, fmt.Errorf("client event: too many arguments")
	}
	w := &Writer{}
	w.CompressedUint16(uint16(len(name)))
	w.Raw([]byte(name))
	if err := w.ElementID(source); err != nil {
		return OutboundPacket{}, err
	}
	if err := writeLuaArguments(w, args, nil, 0); err != nil {
		return OutboundPacket{}, err
	}
	if w.LenBits() > maxEventBytes*8 {
		return OutboundPacket{}, fmt.Errorf("client event: payload exceeds 1 MiB")
	}
	return OutboundPacket{ID: PacketLuaEvent, Payload: w.Bytes(), Priority: PriorityHigh, Reliability: ReliableOrdered}, nil
}

type tableRefs map[*LuaTable]uint32

func writeLuaArguments(w *Writer, args []LuaValue, refs tableRefs, depth int) error {
	if len(args) > maxEventArgs {
		return fmt.Errorf("client event: too many table arguments")
	}
	if refs == nil {
		refs = make(tableRefs)
	}
	w.CompressedUint32(uint32(len(args)))
	for _, arg := range args {
		if err := writeLuaValue(w, arg, refs, depth); err != nil {
			return err
		}
		if w.LenBits() > maxEventBytes*8 {
			return fmt.Errorf("client event: payload exceeds 1 MiB")
		}
	}
	return nil
}

func writeLuaValue(w *Writer, value LuaValue, refs tableRefs, depth int) error {
	switch v := value.(type) {
	case nil:
		w.Uint32Capped(luaNil, 4)
	case LuaNil:
		w.Uint32Capped(luaNil, 4)
	case bool:
		w.Uint32Capped(luaBoolean, 4)
		w.Bit(v)
	case LuaBool:
		w.Uint32Capped(luaBoolean, 4)
		w.Bit(bool(v))
	case LuaElement:
		return writeElement(w, v.ID)
	case *LuaElement:
		if v == nil {
			w.Uint32Capped(luaNil, 4)
			return nil
		}
		return writeElement(w, v.ID)
	case *LuaTable:
		if v == nil {
			w.Uint32Capped(luaNil, 4)
			return nil
		}
		if ref, ok := refs[v]; ok {
			w.Uint32Capped(luaTableRef, 4)
			w.CompressedUint32(ref)
			return nil
		}
		if depth >= maxTableDepth {
			return fmt.Errorf("client event: table depth exceeds %d", maxTableDepth)
		}
		entries := v.Entries
		if entries == nil {
			entries = v.Pairs
		}
		if len(entries)*2 > maxEventArgs {
			return fmt.Errorf("client event: too many table entries")
		}
		refs[v] = uint32(len(refs))
		w.Uint32Capped(luaTable, 4)
		args := make([]LuaValue, 0, len(entries)*2)
		for _, entry := range entries {
			args = append(args, entry.Key, entry.Value)
		}
		return writeLuaArguments(w, args, refs, depth+1)
	case LuaTable:
		copy := v
		return writeLuaValue(w, &copy, refs, depth)
	case string:
		return writeLuaString(w, v)
	case LuaString:
		return writeLuaString(w, string(v))
	case LuaNumber:
		return writeLuaNumber(w, float64(v))
	case float32:
		return writeLuaNumber(w, float64(v))
	case float64:
		return writeLuaNumber(w, v)
	case int:
		return writeLuaNumber(w, float64(v))
	case int8:
		return writeLuaNumber(w, float64(v))
	case int16:
		return writeLuaNumber(w, float64(v))
	case int32:
		return writeLuaNumber(w, float64(v))
	case int64:
		return writeLuaNumber(w, float64(v))
	case uint:
		return writeLuaNumber(w, float64(v))
	case uint8:
		return writeLuaNumber(w, float64(v))
	case uint16:
		return writeLuaNumber(w, float64(v))
	case uint32:
		return writeLuaNumber(w, float64(v))
	case uint64:
		return writeLuaNumber(w, float64(v))
	default:
		return fmt.Errorf("client event: unsupported argument %T", value)
	}
	return nil
}

func writeElement(w *Writer, id ElementID) error {
	if id > MaxElementID && id != InvalidElementID {
		return fmt.Errorf("client event: invalid element id %d", id)
	}
	w.Uint32Capped(luaUserdata, 4)
	return w.ElementID(id)
}

func writeLuaString(w *Writer, value string) error {
	if !utf8.ValidString(value) {
		return fmt.Errorf("client event: invalid UTF-8 string")
	}
	if len(value) <= math.MaxUint16 {
		w.Uint32Capped(luaString, 4)
		w.CompressedUint16(uint16(len(value)))
		w.Raw([]byte(value))
		return nil
	}
	w.Uint32Capped(luaStringLong, 4)
	w.CompressedUint32(uint32(len(value)))
	for w.LenBits()%8 != 0 {
		w.Bit(false)
	}
	w.Raw([]byte(value))
	return nil
}

func writeLuaNumber(w *Writer, value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fmt.Errorf("client event: non-finite number")
	}
	w.Uint32Capped(luaNumber, 4)
	if value > -0x1000000 && value < 0x1000000 && value == float64(int(value)) {
		w.Bit(false)
		w.CompressedUint32(uint32(int32(value)))
		return nil
	}
	if value > -0x1000000 && value < 0x1000000 {
		w.Bit(true)
		w.Bit(false)
		w.Float32(float32(value))
		return nil
	}
	if value >= -0x7fffffff && value <= 0x7fffffff {
		w.Bit(false)
		w.CompressedUint32(uint32(int32(math.Floor(value + 0.5))))
		return nil
	}
	w.Bit(true)
	w.Bit(true)
	w.Float64(math.Floor(value + 0.5))
	return nil
}
