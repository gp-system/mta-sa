package protocol

import "fmt"

// Shared/sdk/net/rpc_enums.h, both pinned stock MTA and Neon source trees.
const (
	RPCRemovePedFromVehicle byte = 35
	RPCSetElementModel      byte = 16
	RPCFixVehicle           byte = 44
	RPCAddVehicleUpgrade    byte = 54
)

func EncodeRemovePedFromVehicle(source ElementID, timeContext byte) (OutboundPacket, error) {
	if source == 0 || source == InvalidElementID {
		return OutboundPacket{}, fmt.Errorf("remove ped: invalid element")
	}
	return EncodeElementRPC(RPCRemovePedFromVehicle, source, []byte{timeContext})
}

// EncodeVehicleModel uses the vehicle branch of SET_ELEMENT_MODEL: model
// uint16 followed by two variant bytes. 255/255 requests native defaults.
func EncodeVehicleModel(source ElementID, model uint16) (OutboundPacket, error) {
	if source == 0 || source == InvalidElementID {
		return OutboundPacket{}, fmt.Errorf("vehicle model: invalid element")
	}
	if !IsSupportedVehicleModel(model) {
		return OutboundPacket{}, fmt.Errorf("vehicle model: unsupported model %d", model)
	}
	w := &Writer{}
	w.Uint16(model)
	w.Byte(255)
	w.Byte(255)
	return EncodeElementRPC(RPCSetElementModel, source, w.Bytes())
}

// EncodeVehicleRepair follows CStaticFunctionDefinitions::FixVehicle and
// CVehicleRPCs::FixVehicle. The engine must advance the authoritative vehicle
// sync context before using this packet; this codec does not manage state.
func EncodeVehicleRepair(source ElementID, timeContext byte) (OutboundPacket, error) {
	if source == 0 || source == InvalidElementID {
		return OutboundPacket{}, fmt.Errorf("vehicle repair: invalid vehicle element")
	}
	return EncodeElementRPC(RPCFixVehicle, source, []byte{timeContext})
}

// EncodeVehicleUpgrade follows the upstream AddVehicleUpgrade writer/reader.
// Compatibility of an upgrade with a particular vehicle belongs to the engine.
func EncodeVehicleUpgrade(source ElementID, upgrade uint16) (OutboundPacket, error) {
	if source == 0 || source == InvalidElementID {
		return OutboundPacket{}, fmt.Errorf("vehicle upgrade: invalid vehicle element")
	}
	if upgrade < 1000 || upgrade > 1193 {
		return OutboundPacket{}, fmt.Errorf("vehicle upgrade: invalid upgrade %d", upgrade)
	}
	w := &Writer{}
	w.Uint16(upgrade)
	return EncodeElementRPC(RPCAddVehicleUpgrade, source, w.Bytes())
}
