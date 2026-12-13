package protocol

import "fmt"

// PacketID values are kept in the exact order of Shared/sdk/net/Packets.h on
// MTA's release/1.6.0 branch (c4207a71dec07cd18a24d7cd3f09b3c42b50dfc9a).
type PacketID uint8

const (
	PacketServerJoin PacketID = iota
	PacketServerJoinData
	PacketServerJoinComplete
	PacketPlayerJoin
	PacketPlayerJoinData
	PacketPlayerQuit
	PacketPlayerTimeout
	PacketModName
	PacketProgress
	PacketReserved03
	PacketReserved04
	PacketReserved05
	PacketReserved06
	PacketReserved07
	PacketReserved08
	PacketReserved09
	PacketReserved10
	PacketReserved11
	PacketReserved12
	PacketReserved13
	PacketReserved14
	PacketReserved15
	PacketServerJoinedGame
	PacketServerDisconnected
	PacketRPC
	PacketPlayerList
	PacketPlayerSpawn
	PacketPlayerWasted
	PacketPlayerChangeNick
	PacketPlayerStats
	PacketPlayerClothes
	PacketPlayerKeySync
	PacketPlayerPureSync
	PacketPlayerVehiclePureSync
	PacketLightSync
	PacketVehicleResync
	PacketReturnSync
	PacketExplosion
	PacketFire
	PacketProjectile
	PacketDetonateSatchels
	PacketDestroySatchels
	PacketCommand
	PacketChatEcho
	PacketConsoleEcho
	PacketDebugEcho
	PacketMapInfo
	PacketMapStart
	PacketMapRestart
	PacketMapStop
	PacketEntityAdd
	PacketEntityRemove
	PacketPickupHideShow
	PacketPickupHitConfirm
	PacketUnoccupiedVehicleStartSync
	PacketUnoccupiedVehicleStopSync
	PacketUnoccupiedVehicleSync
	PacketVehicleSpawn
	PacketVehicleInOut
	PacketVehicleDamageSync
	PacketVehicleTrailer
	PacketPedStartSync
	PacketPedStopSync
	PacketPedSync
	PacketPedWasted
	PacketPlayerRCON
	PacketPlayerRCONLogin
	PacketPlayerRCONKick
	PacketPlayerRCONBan
	PacketPlayerRCONMute
	PacketPlayerRCONFreeze
	PacketVoiceData
	PacketVoiceEnd
	PacketCheatChallengeMemory
	PacketCheatReturn
	PacketMapList
	PacketLua
	PacketLuaElementRPC
	PacketTextItem
	PacketScoreboard
	PacketTeams
	PacketLuaEvent
	PacketResourceStart
	PacketResourceStop
	PacketCustomData
	PacketCameraSync
	PacketObjectStartSync
	PacketObjectStopSync
	PacketObjectSync
	PacketUpdateInfo
	PacketDisconnectMessage
	PacketPlayerTransgression
	PacketPlayerDiagnostic
	PacketPlayerModInfo
	PacketPlayerScreenshot
	PacketResourceClientScripts
	PacketLatentTransfer
	PacketVehiclePushSync
	PacketPlayerBulletSync
	PacketSyncSettings
	PacketWeaponBulletSync
	PacketPedTask
	PacketPlayerNoSocket
	PacketPlayerNetworkStatus
	PacketPlayerACInfo
	PacketChatClear
	PacketServerInfoSync
	PacketDiscordJoin
	PacketPlayerResourceStart
	PacketPlayerWorldSpecialProperty
	PacketDebugEvent // mta-newgen extension
	PacketCount
)

func (id PacketID) String() string {
	switch id {
	case PacketPlayerJoin:
		return "PLAYER_JOIN"
	case PacketPlayerJoinData:
		return "PLAYER_JOINDATA"
	case PacketPlayerQuit:
		return "PLAYER_QUIT"
	case PacketPlayerTimeout:
		return "PLAYER_TIMEOUT"
	case PacketModName:
		return "MOD_NAME"
	case PacketServerJoinComplete:
		return "SERVER_JOIN_COMPLETE"
	case PacketServerJoinedGame:
		return "SERVER_JOINEDGAME"
	case PacketRPC:
		return "RPC"
	case PacketPlayerSpawn:
		return "PLAYER_SPAWN"
	case PacketPlayerWasted:
		return "PLAYER_WASTED"
	case PacketPlayerStats:
		return "PLAYER_STATS"
	case PacketPlayerKeySync:
		return "PLAYER_KEY_SYNC"
	case PacketPlayerPureSync:
		return "PLAYER_PURE_SYNC"
	case PacketPlayerVehiclePureSync:
		return "PLAYER_VEHICLE_PURE_SYNC"
	case PacketVehicleInOut:
		return "VEHICLE_INOUT"
	case PacketVehicleDamageSync:
		return "VEHICLE_DAMAGE_SYNC"
	case PacketReturnSync:
		return "RETURN_SYNC"
	case PacketCommand:
		return "COMMAND"
	case PacketDebugEvent:
		return "DEBUG_EVENT"
	case PacketChatEcho:
		return "CHAT_ECHO"
	case PacketEntityAdd:
		return "ENTITY_ADD"
	case PacketResourceStart:
		return "RESOURCE_START"
	case PacketCameraSync:
		return "CAMERA_SYNC"
	case PacketPlayerModInfo:
		return "PLAYER_MOD_INFO"
	case PacketPlayerNetworkStatus:
		return "PLAYER_NETWORK_STATUS"
	case PacketPlayerACInfo:
		return "PLAYER_AC_INFO"
	case PacketPlayerResourceStart:
		return "PLAYER_RESOURCE_START"
	default:
		return fmt.Sprintf("PACKET_%d", uint8(id))
	}
}

type ElementID uint32

const (
	InvalidElementID ElementID = (1 << 17) - 1
	MaxElementID     ElementID = InvalidElementID - 1
)

type Priority uint8

const (
	PriorityHigh Priority = iota
	PriorityMedium
	PriorityLow
)

func (priority Priority) String() string {
	switch priority {
	case PriorityHigh:
		return "high"
	case PriorityMedium:
		return "medium"
	case PriorityLow:
		return "low"
	default:
		return fmt.Sprintf("priority-%d", uint8(priority))
	}
}

type Reliability uint8

const (
	Unreliable Reliability = iota
	UnreliableSequenced
	Reliable
	ReliableOrdered
	ReliableSequenced // may drop older packets; not used for ordered control packets
)

func (reliability Reliability) String() string {
	switch reliability {
	case Unreliable:
		return "unreliable"
	case UnreliableSequenced:
		return "unreliable-sequenced"
	case Reliable:
		return "reliable"
	case ReliableOrdered:
		return "reliable-ordered"
	case ReliableSequenced:
		return "reliable-sequenced"
	default:
		return fmt.Sprintf("reliability-%d", uint8(reliability))
	}
}

type OutboundPacket struct {
	ID          PacketID
	Payload     []byte
	Priority    Priority
	Reliability Reliability
}

func HighPriorityPacket(id PacketID, payload []byte) OutboundPacket {
	return OutboundPacket{ID: id, Payload: payload, Priority: PriorityHigh, Reliability: ReliableOrdered}
}
