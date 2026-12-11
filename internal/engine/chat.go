package engine

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type ChatOptions struct {
	Text       string
	Red        byte
	Green      byte
	Blue       byte
	ColorCoded bool
	// SourceElement is nil for server/root messages and points to a player
	// element for player-authored messages.
	SourceElement *protocol.ElementID
	MessageType   protocol.ChatMessageType
	Scope         ChatScope
	GroupID       GroupID
}

type ChatScope uint8

const (
	ChatScopeGlobal ChatScope = iota
	ChatScopeGroup
)

type PlayerChatEvent struct {
	Context   Context
	Player    Player
	Options   ChatOptions
	Cancelled bool
}

func (event *PlayerChatEvent) Cancel() { event.Cancelled = true }

type ChatMessageEvent struct {
	Context    Context
	Player     Player
	Options    ChatOptions
	Recipients []Player
	Err        error
	Error      error
}

// SendChat writes one message to one joined client.
func (s *Engine) SendChat(clientID transport.ClientID, options ChatOptions) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.RLock()
	player := s.players[clientID]
	if player == nil {
		s.mu.RUnlock()
		return fmt.Errorf("server: unknown player %d", clientID)
	}
	copy := *player
	if options.SourceElement != nil && !s.knownLocked(clientID, *options.SourceElement) {
		options.SourceElement = nil
	}
	s.mu.RUnlock()
	if copy.State != StateJoined {
		return fmt.Errorf("server: cannot send chat to player %d in state %s", clientID, copy.State)
	}
	packet, err := encodeChatForPlayer(copy, options)
	if err != nil {
		return err
	}
	return s.send(copy.ID, copy.WireVersion, packet)
}

// BroadcastChat sends a profile/version-correct packet to every joined
// player. Encoding per recipient keeps mixed MTA/Neon servers safe.
func (s *Engine) BroadcastChat(options ChatOptions) error {
	s.mu.RLock()
	recipients := make([]Player, 0, len(s.players))
	for _, player := range s.players {
		if player.State == StateJoined && (options.Scope == ChatScopeGlobal || player.GroupID == options.GroupID) {
			recipients = append(recipients, *player)
		}
	}
	s.mu.RUnlock()

	_, err := s.deliverChat(options, recipients)
	return err
}

func (s *Engine) deliverChat(options ChatOptions, recipients []Player) ([]Player, error) {
	if err := validateChatText(options.Text); err != nil {
		return nil, err
	}
	if options.Scope != ChatScopeGlobal && options.Scope != ChatScopeGroup {
		return nil, fmt.Errorf("server: invalid chat scope %d", options.Scope)
	}
	if options.Scope == ChatScopeGroup {
		s.mu.RLock()
		_, ok := s.groups[options.GroupID]
		s.mu.RUnlock()
		if !ok {
			return nil, fmt.Errorf("server: unknown group %d", options.GroupID)
		}
	}
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	var failures []error
	sent := make([]Player, 0, len(recipients))
	for _, player := range recipients {
		packet, err := encodeChatForPlayer(player, options)
		if err == nil {
			err = s.send(player.ID, player.WireVersion, packet)
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("player %d: %w", player.ID, err))
			continue
		}
		sent = append(sent, player)
	}
	return sent, errors.Join(failures...)
}

func validateChatText(text string) error {
	if text == "" {
		return fmt.Errorf("server: chat message is empty")
	}
	if !utf8.ValidString(text) || strings.IndexByte(text, 0) >= 0 {
		return fmt.Errorf("server: chat message is not valid UTF-8")
	}
	if len(utf16.Encode([]rune(text))) > protocol.MaxChatEchoUTF16Units {
		return fmt.Errorf("server: chat message exceeds %d UTF-16 code units", protocol.MaxChatEchoUTF16Units)
	}
	return nil
}

func encodeChatForPlayer(player Player, options ChatOptions) (protocol.OutboundPacket, error) {
	sourceElement := protocol.InvalidElementID
	if options.SourceElement != nil {
		sourceElement = *options.SourceElement
	}
	return protocol.EncodeChatEcho(player.profile, player.WireVersion, protocol.ChatEcho{
		Text: options.Text, Red: options.Red, Green: options.Green, Blue: options.Blue,
		ColorCoded: options.ColorCoded, SourceElement: sourceElement,
		MessageType: options.MessageType,
	})
}
