package engine

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

func (s *Engine) GetAlivePlayers() []Player {
	players := s.Players()
	result := make([]Player, 0, len(players))
	for _, player := range players {
		if player.State == StateJoined && player.Spawned && player.Health > 0 {
			result = append(result, player)
		}
	}
	return result
}

func (s *Engine) GetDeadPlayers() []Player {
	players := s.Players()
	result := make([]Player, 0, len(players))
	for _, player := range players {
		if player.State == StateJoined && (!player.Spawned || player.Health <= 0) {
			result = append(result, player)
		}
	}
	return result
}

func (s *Engine) GetPlayerCount() int { return len(s.Players()) }

func (s *Engine) GetPlayerIP(id transport.ClientID) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	player := s.players[id]
	if player == nil {
		return "", false
	}
	return player.IP, true
}

func (s *Engine) GetPlayerVersion(id transport.ClientID) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	player := s.players[id]
	if player == nil {
		return "", false
	}
	return player.ClientVersion, true
}

func (s *Engine) GetPlayerIdleTime(id transport.ClientID) (time.Duration, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	player := s.players[id]
	if player == nil {
		return 0, false
	}
	return 0, true
}

func (s *Engine) GetRandomPlayer() (Player, bool) {
	players := s.Players()
	if len(players) == 0 {
		return Player{}, false
	}
	return players[rand.Intn(len(players))], true
}

func (s *Engine) GetPlayerAnnounceValue(id transport.ClientID, key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	player := s.players[id]
	if player == nil || player.AnnounceValues == nil {
		return "", false
	}
	value, found := player.AnnounceValues[key]
	return value, found
}

func (s *Engine) SetPlayerAnnounceValue(id transport.ClientID, key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.players[id]
	if player == nil {
		return unknownPlayer(id)
	}
	if player.AnnounceValues == nil {
		player.AnnounceValues = make(map[string]string)
	}
	player.AnnounceValues[key] = value
	return nil
}

func (s *Engine) IsPlayerMuted(id transport.ClientID) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	player := s.players[id]
	return player != nil && player.Muted
}

func (s *Engine) SetPlayerMuted(id transport.ClientID, muted bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.players[id]
	if player == nil {
		return unknownPlayer(id)
	}
	player.Muted = muted
	return nil
}

func (s *Engine) SetPlayerScriptDebugLevel(id transport.ClientID, level int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.players[id]
	if player == nil {
		return unknownPlayer(id)
	}
	player.ScriptDebugLevel = level
	return nil
}

func (s *Engine) SetPlayerTeam(id transport.ClientID, team protocol.ElementID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.players[id]
	if player == nil {
		return unknownPlayer(id)
	}
	player.TeamID = team
	return nil
}

func (s *Engine) SetPlayerName(id transport.ClientID, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.players[id]
	if player == nil {
		return unknownPlayer(id)
	}
	player.Nickname = name
	return nil
}

func (s *Engine) SetPlayerWantedLevel(id transport.ClientID, level byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	player := s.players[id]
	if player == nil {
		return unknownPlayer(id)
	}
	player.WantedLevel = level
	return nil
}

// SetPlayerBlurLevel updates the post-processing blur level for one joined
// player's client. The value matches MTA's unsigned-byte wire field.
func (s *Engine) SetPlayerBlurLevel(id transport.ClientID, level byte) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()

	s.mu.Lock()
	player := s.players[id]
	if player == nil {
		s.mu.Unlock()
		return unknownPlayer(id)
	}
	if player.State != StateJoined {
		state := player.State
		s.mu.Unlock()
		return fmt.Errorf("server: cannot set blur level for player %d in state %s", id, state)
	}
	packet := protocol.EncodeSetBlurLevel(level)
	player.BlurLevel = level
	playerID, wireVersion := player.ID, player.WireVersion
	s.mu.Unlock()
	return s.send(playerID, wireVersion, packet)
}

// SetPlayerHudComponentVisible updates one joined player's HUD component on
// the client. The setting is intentionally wire-only, matching MTA's server
// implementation; the core does not retain a separate HUD visibility state.
func (s *Engine) SetPlayerHudComponentVisible(id transport.ClientID, component string, visible bool) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()

	packet, err := protocol.EncodeShowPlayerHudComponent(component, visible)
	if err != nil {
		return err
	}

	s.mu.Lock()
	player := s.players[id]
	if player == nil {
		s.mu.Unlock()
		return unknownPlayer(id)
	}
	if player.State != StateJoined {
		state := player.State
		s.mu.Unlock()
		return fmt.Errorf("server: cannot set HUD component for player %d in state %s", id, state)
	}
	playerID, wireVersion := player.ID, player.WireVersion
	s.mu.Unlock()
	return s.send(playerID, wireVersion, packet)
}

func (s *Engine) RedirectPlayer(id transport.ClientID, host string, port uint16, password string) error {
	return ErrClientCodecNotImplemented{Function: "redirectPlayer", Detail: "SERVER_DISCONNECTED redirect payload is not implemented yet"}
}

func (s *Engine) ResendPlayerACInfo(id transport.ClientID) error {
	return ErrClientCodecNotImplemented{Function: "resendPlayerACInfo", Detail: "AC info request packet is not implemented yet"}
}

func (s *Engine) ResendPlayerModInfo(id transport.ClientID) error {
	return ErrClientCodecNotImplemented{Function: "resendPlayerModInfo", Detail: "mod info request packet is not implemented yet"}
}

func (s *Engine) SetPlayerVoiceBroadcastTo(id transport.ClientID, targets []transport.ClientID) error {
	_, err := s.SetElementData(s.clientElementID(id), "voice.broadcastTo", append([]transport.ClientID(nil), targets...))
	return err
}

func (s *Engine) SetPlayerVoiceIgnoreFrom(id transport.ClientID, sources []transport.ClientID) error {
	_, err := s.SetElementData(s.clientElementID(id), "voice.ignoreFrom", append([]transport.ClientID(nil), sources...))
	return err
}

func (s *Engine) TakePlayerScreenShot(id transport.ClientID, width, height int, tag string) error {
	return ErrClientCodecNotImplemented{Function: "takePlayerScreenShot", Detail: "screenshot request packet is not implemented yet"}
}

func unknownPlayer(id transport.ClientID) error { return ErrUnknownPlayer{ID: id} }

func (s *Engine) clientElementID(id transport.ClientID) protocol.ElementID {
	s.mu.RLock()
	defer s.mu.RUnlock()
	player := s.players[id]
	if player == nil {
		return protocol.InvalidElementID
	}
	return player.ElementID
}

type ErrUnknownPlayer struct{ ID transport.ClientID }

func (err ErrUnknownPlayer) Error() string { return "server: unknown player" }

type ErrClientCodecNotImplemented struct {
	Function string
	Detail   string
}

func (err ErrClientCodecNotImplemented) Error() string {
	if err.Detail == "" {
		return "server: " + err.Function + " client codec is not implemented"
	}
	return "server: " + err.Function + ": " + err.Detail
}
