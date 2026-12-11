package engine

import (
	"fmt"
	"math"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

// SpawnOptions is the application-facing equivalent of MTA's spawnPlayer
// arguments. RotationDegrees is converted to the radians used on the wire.
type SpawnOptions struct {
	X               float32
	Y               float32
	Z               float32
	RotationDegrees float32
	Model           uint16
	Interior        byte
	Dimension       uint16
	TeamID          *protocol.ElementID
}

type FadeOptions struct {
	DurationSeconds float32
}

// SpawnPlayer spawns one joined player. Replicating that player to other
// clients will be handled by the player-list/entity subsystem; the local
// client already owns its player element after SERVER_JOINEDGAME.
func (s *Engine) SpawnPlayer(ctx Context, clientID transport.ClientID, options SpawnOptions) error {
	if err := validateFinite("spawn X", options.X); err != nil {
		return err
	}
	if err := validateFinite("spawn Y", options.Y); err != nil {
		return err
	}
	if err := validateFinite("spawn Z", options.Z); err != nil {
		return err
	}
	if err := validateFinite("spawn rotation", options.RotationDegrees); err != nil {
		return err
	}
	if options.Model > 312 || options.Model == 74 || options.Model == 149 || options.Model == 208 {
		return fmt.Errorf("server: invalid standard GTA player model %d", options.Model)
	}

	s.streamMu.Lock()
	streamLocked := true
	defer func() {
		if streamLocked {
			s.streamMu.Unlock()
		}
	}()
	s.mu.Lock()
	player := s.players[clientID]
	if player == nil {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown player %d", clientID)
	}
	if player.State != StateJoined {
		s.mu.Unlock()
		return fmt.Errorf("server: cannot spawn player %d in state %s", clientID, player.State)
	}
	teamID := protocol.InvalidElementID
	if options.TeamID != nil {
		teamID = *options.TeamID
	}
	timeContext := nextTimeContext(player.SyncTimeContext)
	packet, err := protocol.EncodePlayerSpawn(protocol.PlayerSpawn{
		PlayerID: player.ElementID,
		X:        options.X, Y: options.Y, Z: options.Z,
		RotationRadians: options.RotationDegrees * (math.Pi / 180),
		Model:           options.Model, Interior: options.Interior, Dimension: options.Dimension,
		TeamID: teamID, TimeContext: timeContext,
	})
	if err != nil {
		s.mu.Unlock()
		return err
	}
	playerID, wireVersion := player.ID, player.WireVersion
	player.SyncTimeContext = timeContext
	player.keysAwaitingPureSync = true
	player.Spawned = true
	player.Model = options.Model
	player.Health = 100
	player.Position = protocol.Vector3{X: options.X, Y: options.Y, Z: options.Z}
	player.Interior = options.Interior
	player.Dimension = options.Dimension
	player.Rotation = options.RotationDegrees * (math.Pi / 180)
	player.streamEpoch++
	player.OccupiedVehicle = protocol.InvalidElementID
	player.pureSyncCount = 0
	copy := clonePlayer(*player)
	s.mu.Unlock()
	if err := s.send(playerID, wireVersion, packet); err != nil {
		return err
	}
	if err := s.reconcileStreamsLocked(); err != nil {
		return err
	}
	s.mu.RLock()
	targets := s.spatialTargetsLocked(copy.ElementID, nil, true)
	s.mu.RUnlock()
	for _, target := range targets {
		if target.ID != copy.ID {
			if err := s.send(target.ID, target.WireVersion, packet); err != nil {
				return err
			}
		}
	}
	s.streamMu.Unlock()
	streamLocked = false
	s.handler.OnPlayerSpawn(ctx, copy)
	return nil
}

// SetCameraTarget makes a player's camera follow an existing element. The
// usual post-join target is the player's own ElementID.
func (s *Engine) SetCameraTarget(clientID transport.ClientID, targetID protocol.ElementID) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	player := s.players[clientID]
	if player == nil {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown player %d", clientID)
	}
	if player.State != StateJoined {
		s.mu.Unlock()
		return fmt.Errorf("server: cannot set camera for player %d in state %s", clientID, player.State)
	}
	if !s.validCameraTargetLocked(targetID) || !s.spatialVisibleLocked(targetID, player) || !s.knownLocked(clientID, targetID) {
		s.mu.Unlock()
		return fmt.Errorf("server: invalid camera target element %d", targetID)
	}
	timeContext := nextTimeContext(player.cameraTimeContext)
	packet, err := protocol.EncodeCameraTarget(protocol.CameraTarget{
		TimeContext: timeContext,
		TargetID:    targetID,
	})
	if err != nil {
		s.mu.Unlock()
		return err
	}
	playerID, wireVersion := player.ID, player.WireVersion
	player.cameraTimeContext = timeContext
	player.cameraTarget = targetID
	s.mu.Unlock()
	return s.send(playerID, wireVersion, packet)
}

func (s *Engine) validCameraTargetLocked(targetID protocol.ElementID) bool {
	if targetID == 0 || targetID == protocol.InvalidElementID {
		return false
	}
	if s.playerByElementLocked(targetID) != nil {
		return true
	}
	if _, found := s.peds[targetID]; found {
		return true
	}
	_, found := s.vehicles[targetID]
	return found
}

// FadeCameraIn reveals the game after the initial joined-game black screen.
func (s *Engine) FadeCameraIn(clientID transport.ClientID, options FadeOptions) error {
	if err := validateFinite("camera fade duration", options.DurationSeconds); err != nil {
		return err
	}
	if options.DurationSeconds < 0 {
		return fmt.Errorf("server: camera fade duration cannot be negative")
	}
	s.mu.RLock()
	player := s.players[clientID]
	if player == nil {
		s.mu.RUnlock()
		return fmt.Errorf("server: unknown player %d", clientID)
	}
	state := player.State
	s.mu.RUnlock()
	if state != StateJoined {
		return fmt.Errorf("server: cannot fade camera for player %d in state %s", clientID, state)
	}
	packet := protocol.EncodeFadeCamera(protocol.FadeCamera{
		FadeIn: true, DurationSeconds: options.DurationSeconds,
	})
	return s.SendRaw(clientID, packet)
}

func nextTimeContext(current byte) byte {
	current++
	if current == 0 {
		current++
	}
	return current
}

func validateFinite(name string, value float32) error {
	if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
		return fmt.Errorf("server: %s must be finite", name)
	}
	return nil
}
