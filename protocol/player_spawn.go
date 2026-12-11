package protocol

// PlayerSpawn is the public wire representation of CPlayerSpawnPacket. TeamID
// must be InvalidElementID when the player has no team.
type PlayerSpawn struct {
	PlayerID        ElementID
	X               float32
	Y               float32
	Z               float32
	RotationRadians float32
	Model           uint16
	Interior        byte
	Dimension       uint16
	TeamID          ElementID
	TimeContext     byte
}

// EncodePlayerSpawn writes the common MTA 1.6/MTANeon player-spawn layout.
// Standard GTA model IDs have the same representation in both profiles.
func EncodePlayerSpawn(value PlayerSpawn) (OutboundPacket, error) {
	w := &Writer{}
	if err := w.ElementID(value.PlayerID); err != nil {
		return OutboundPacket{}, err
	}
	w.Byte(0) // reserved flags
	w.Float32(value.X)
	w.Float32(value.Y)
	w.Float32(value.Z)
	w.Float32(value.RotationRadians)
	w.Uint16(value.Model)
	w.Byte(value.Interior)
	w.Uint16(value.Dimension)
	if err := w.ElementID(value.TeamID); err != nil {
		return OutboundPacket{}, err
	}
	w.Byte(value.TimeContext)
	return OutboundPacket{
		ID:          PacketPlayerSpawn,
		Payload:     w.Bytes(),
		Priority:    PriorityHigh,
		Reliability: ReliableOrdered,
	}, nil
}
