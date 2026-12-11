package protocol

import (
	"bytes"
	"fmt"
	"strings"
)

const (
	MaxNicknameBytes = 22
	MaxSerialBytes   = 32
	RPCPlayerInGame  = 0
	RPCInitialData   = 1
)

type JoinData struct {
	NetVersion                 uint16
	MTAVersion                 uint16
	BitStreamVersion           uint16
	PlayerVersion              string
	OptionalUpdateInfoRequired bool
	GameVersion                byte
	Nickname                   string
	PasswordMD5                [16]byte
	SerialUser                 string
}

func DecodeJoinData(payload []byte) (JoinData, error) {
	r := NewReader(payload)
	var result JoinData
	var err error
	if result.NetVersion, err = r.Uint16(); err != nil {
		return result, fmt.Errorf("net version: %w", err)
	}
	if result.MTAVersion, err = r.Uint16(); err != nil {
		return result, fmt.Errorf("MTA version: %w", err)
	}
	if result.BitStreamVersion, err = r.Uint16(); err != nil {
		return result, fmt.Errorf("bitstream version: %w", err)
	}
	if result.PlayerVersion, err = r.String(128); err != nil {
		return result, fmt.Errorf("player version: %w", err)
	}
	if result.OptionalUpdateInfoRequired, err = r.Bit(); err != nil {
		return result, fmt.Errorf("optional update flag: %w", err)
	}
	if result.GameVersion, err = r.Byte(); err != nil {
		return result, fmt.Errorf("game version: %w", err)
	}
	nick, err := r.Raw(MaxNicknameBytes)
	if err != nil {
		return result, fmt.Errorf("nickname: %w", err)
	}
	result.Nickname = strings.TrimRight(string(nick), "\x00")
	password, err := r.Raw(len(result.PasswordMD5))
	if err != nil {
		return result, fmt.Errorf("password: %w", err)
	}
	copy(result.PasswordMD5[:], password)
	// MTA 1.6 sends a fixed 32-byte user serial field. The native net module is
	// still the authoritative source for the verified serial.
	if r.RemainingBits() >= MaxSerialBytes*8 {
		serial, readErr := r.Raw(MaxSerialBytes)
		if readErr != nil {
			return result, fmt.Errorf("serial: %w", readErr)
		}
		result.SerialUser = strings.TrimRight(string(serial), "\x00")
	}
	return result, nil
}

func EncodeModName(bitStreamVersion uint16, modName string) (OutboundPacket, error) {
	w := &Writer{}
	w.Uint16(bitStreamVersion)
	if err := w.String(modName); err != nil {
		return OutboundPacket{}, err
	}
	return HighPriorityPacket(PacketModName, w.Bytes()), nil
}

func EncodeJoinComplete(welcome, serverVersion string) (OutboundPacket, error) {
	if len(welcome) > 128 {
		welcome = welcome[:128]
	}
	w := &Writer{}
	if err := w.String(welcome); err != nil {
		return OutboundPacket{}, err
	}
	if err := w.String(serverVersion); err != nil {
		return OutboundPacket{}, err
	}
	return HighPriorityPacket(PacketServerJoinComplete, w.Bytes()), nil
}

type JoinedGame struct {
	PlayerID           ElementID
	RootID             ElementID
	EnableClientChecks int32
	VoiceEnabled       bool
	VoiceSampleRate    byte
	VoiceQuality       byte
	VoiceBitrate       uint32
	FakeLagEnabled     bool
	HTTPMaxConnections int32
	HTTPDownloadType   byte
	HTTPPort           uint16
	ExternalHTTPURL    string
	ServerName         string
	BitStreamVersion   uint16
}

func EncodeJoinedGame(value JoinedGame) (OutboundPacket, error) {
	return encodeJoinedGame(CodecMTA16, value)
}

func EncodeJoinedGameForProfile(profile Profile, value JoinedGame) (OutboundPacket, error) {
	return encodeJoinedGame(profile.Codec, value)
}

func encodeJoinedGame(codec CodecFamily, value JoinedGame) (OutboundPacket, error) {
	w := &Writer{}
	if err := w.ElementID(value.PlayerID); err != nil {
		return OutboundPacket{}, err
	}
	w.Byte(1) // legacy player count byte; current MTA requires a non-zero value
	if err := w.ElementID(value.RootID); err != nil {
		return OutboundPacket{}, err
	}
	w.Int32(value.EnableClientChecks)
	w.Bit(value.VoiceEnabled)
	w.CappedLE([]byte{value.VoiceSampleRate}, 2)
	w.CappedLE([]byte{value.VoiceQuality}, 4)
	w.CompressedUint32(value.VoiceBitrate)
	if codec == CodecNeon202608 || value.BitStreamVersion >= 0x6a {
		w.Bit(value.FakeLagEnabled)
	}
	w.Int32(value.HTTPMaxConnections)
	w.Byte(value.HTTPDownloadType)
	// The current client reads the internal HTTP port for every mode. We use
	// enabled-port mode in normal operation, but always write it defensively.
	w.Uint16(value.HTTPPort)
	if value.HTTPDownloadType == 2 {
		if err := w.String(value.ExternalHTTPURL); err != nil {
			return OutboundPacket{}, err
		}
	}
	if codec == CodecNeon202608 || value.BitStreamVersion >= 0x7a {
		if err := w.String(value.ServerName); err != nil {
			return OutboundPacket{}, err
		}
	}
	return HighPriorityPacket(PacketServerJoinedGame, w.Bytes()), nil
}

func DecodeRPCFunction(payload []byte) (byte, error) {
	return NewReader(payload).Byte()
}

type ResourceAck struct {
	NetID      uint16
	Generation *uint32
}

func DecodeResourceAck(payload []byte) (ResourceAck, error) {
	r := NewReader(payload)
	netID, err := r.Uint16()
	if err != nil {
		return ResourceAck{}, err
	}
	result := ResourceAck{NetID: netID}
	if r.RemainingBits() >= 32 {
		generation, readErr := r.Uint32()
		if readErr != nil {
			return ResourceAck{}, readErr
		}
		result.Generation = &generation
	}
	return result, nil
}

func IsZeroMD5(value [16]byte) bool { return bytes.Equal(value[:], make([]byte, 16)) }
