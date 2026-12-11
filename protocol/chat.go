package protocol

import (
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	MaxCommandUTF16Units  = 255
	MaxCommandBytes       = MaxCommandUTF16Units * 4
	MaxChatEchoUTF16Units = 285

	chatPlayerSourceVersion = 0x6b
	chatMessageTypeVersion  = 0x74
)

type Command struct {
	Raw       string
	Name      string
	Arguments string
}

// DecodeCommand decodes the raw, length-less UTF-8 payload sent by MTA for
// PACKET_ID_COMMAND. Chatbox input arrives as the command "say <message>".
func DecodeCommand(payload []byte) (Command, error) {
	if len(payload) == 0 {
		return Command{}, fmt.Errorf("mta protocol: empty command")
	}
	if len(payload) > MaxCommandBytes {
		return Command{}, fmt.Errorf("mta protocol: command is %d bytes, maximum is %d", len(payload), MaxCommandBytes)
	}
	if !utf8.Valid(payload) {
		return Command{}, fmt.Errorf("mta protocol: command is not valid UTF-8")
	}
	if strings.IndexByte(string(payload), 0) >= 0 {
		return Command{}, fmt.Errorf("mta protocol: command contains a NUL byte")
	}
	raw := string(payload)
	if utf16Units(raw) > MaxCommandUTF16Units {
		return Command{}, fmt.Errorf("mta protocol: command exceeds %d UTF-16 code units", MaxCommandUTF16Units)
	}

	name := raw
	arguments := ""
	if separator := strings.IndexByte(raw, ' '); separator >= 0 {
		name = raw[:separator]
		arguments = strings.TrimLeft(raw[separator+1:], " ")
	}
	if name == "" {
		return Command{}, fmt.Errorf("mta protocol: command name is empty")
	}
	return Command{Raw: raw, Name: name, Arguments: arguments}, nil
}

type ChatMessageType byte

const (
	ChatMessagePlayer ChatMessageType = iota
	ChatMessageAction
	ChatMessageTeam
	ChatMessagePrivate
	ChatMessageInternal
	ChatMessageGlobal
	ChatMessageGroup
)

type ChatEcho struct {
	Text          string
	Red           byte
	Green         byte
	Blue          byte
	ColorCoded    bool
	SourceElement ElementID
	MessageType   ChatMessageType
}

// EncodeChatEcho implements CChatEchoPacket::Write. The packet deliberately
// has no string length: the MTA client derives it from the packet bitstream.
func EncodeChatEcho(profile Profile, wireVersion uint16, message ChatEcho) (OutboundPacket, error) {
	if message.Text == "" {
		return OutboundPacket{}, fmt.Errorf("mta protocol: chat message is empty")
	}
	if !utf8.ValidString(message.Text) {
		return OutboundPacket{}, fmt.Errorf("mta protocol: chat message is not valid UTF-8")
	}
	if strings.IndexByte(message.Text, 0) >= 0 {
		return OutboundPacket{}, fmt.Errorf("mta protocol: chat message contains a NUL byte")
	}
	if utf16Units(message.Text) > MaxChatEchoUTF16Units {
		return OutboundPacket{}, fmt.Errorf("mta protocol: chat message exceeds %d UTF-16 code units", MaxChatEchoUTF16Units)
	}

	w := &Writer{}
	w.Byte(message.Red)
	w.Byte(message.Green)
	w.Byte(message.Blue)
	w.Bit(message.ColorCoded)
	if profile.Codec == CodecNeon202608 || wireVersion >= chatPlayerSourceVersion {
		if err := w.ElementID(message.SourceElement); err != nil {
			return OutboundPacket{}, err
		}
	}
	if profile.Codec == CodecNeon202608 || wireVersion >= chatMessageTypeVersion {
		w.Byte(byte(message.MessageType))
	}
	w.Raw([]byte(message.Text))
	return OutboundPacket{
		ID:          PacketChatEcho,
		Payload:     w.Bytes(),
		Priority:    PriorityMedium,
		Reliability: ReliableOrdered,
	}, nil
}

func utf16Units(value string) int { return len(utf16.Encode([]rune(value))) }
