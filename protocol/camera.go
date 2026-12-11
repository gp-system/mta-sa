package protocol

const (
	// Stable eElementRPCFunctions values. MTA only appends to rpc_enums.h.
	RPCSetCameraTarget byte = 115
	RPCFadeCamera      byte = 117
	RPCSetBlurLevel    byte = 127
)

type CameraTarget struct {
	TimeContext byte
	TargetID    ElementID
}

func EncodeCameraTarget(value CameraTarget) (OutboundPacket, error) {
	w := &Writer{}
	w.Byte(RPCSetCameraTarget)
	w.Byte(value.TimeContext)
	if err := w.ElementID(value.TargetID); err != nil {
		return OutboundPacket{}, err
	}
	return luaRPCPacket(w.Bytes()), nil
}

type FadeCamera struct {
	FadeIn          bool
	DurationSeconds float32
	Red             byte
	Green           byte
	Blue            byte
}

func EncodeFadeCamera(value FadeCamera) OutboundPacket {
	w := &Writer{}
	w.Byte(RPCFadeCamera)
	if value.FadeIn {
		w.Byte(1)
	} else {
		w.Byte(0)
	}
	w.Float32(value.DurationSeconds)
	if !value.FadeIn {
		w.Byte(value.Red)
		w.Byte(value.Green)
		w.Byte(value.Blue)
	}
	return luaRPCPacket(w.Bytes())
}

func luaRPCPacket(payload []byte) OutboundPacket {
	return OutboundPacket{
		ID:          PacketLua,
		Payload:     payload,
		Priority:    PriorityHigh,
		Reliability: ReliableOrdered,
	}
}
