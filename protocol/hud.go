package protocol

import "fmt"

// RPCShowPlayerHudComponent is the stable MTA Lua RPC used to change one
// client's HUD component visibility.
const RPCShowPlayerHudComponent byte = 19

var hudComponentOrdinals = map[string]byte{
	"ammo":            0,
	"weapon":          1,
	"health":          2,
	"breath":          3,
	"armour":          4,
	"money":           5,
	"vehicle_name":    6,
	"area_name":       7,
	"radar":           8,
	"clock":           9,
	"radio":           10,
	"wanted":          11,
	"crosshair":       12,
	"all":             13,
	"radar_map":       16,
	"radar_blips":     17,
	"radar_altimeter": 18,
}

// EncodeShowPlayerHudComponent encodes the SHOW_PLAYER_HUD_COMPONENT Lua RPC.
// Component names intentionally follow MTA's case-sensitive server API.
func EncodeShowPlayerHudComponent(component string, visible bool) (OutboundPacket, error) {
	ordinal, ok := hudComponentOrdinals[component]
	if !ok {
		return OutboundPacket{}, fmt.Errorf("mta protocol: invalid HUD component %q", component)
	}

	w := &Writer{}
	w.Byte(RPCShowPlayerHudComponent)
	w.Byte(ordinal)
	if visible {
		w.Byte(1)
	} else {
		w.Byte(0)
	}
	return luaRPCPacket(w.Bytes()), nil
}
