package protocol

// EncodeSetBlurLevel encodes the SET_BLUR_LEVEL Lua RPC used by the MTA
// server to update one client's post-processing blur level.
func EncodeSetBlurLevel(level byte) OutboundPacket {
	w := &Writer{}
	w.Byte(RPCSetBlurLevel)
	w.Byte(level)
	return luaRPCPacket(w.Bytes())
}
