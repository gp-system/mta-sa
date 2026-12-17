package engine

import (
	"errors"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type PlayerWeaponFireHandler interface {
	OnPlayerWeaponFire(Context, Player, protocol.BulletSync)
}

func (set *handlerSet) OnPlayerWeaponFire(c Context, p Player, b protocol.BulletSync) {
	for _, v := range set.matching("weapon-fire", p.GroupID) {
		v.(PlayerWeaponFireHandler).OnPlayerWeaponFire(c, p, b)
	}
}
func (g *Gateway) OnPlayerWeaponFire(_ Context, p Player, b protocol.BulletSync) {
	g.forward("OnPlayerWeaponFire", []any{p, b}, nil)
}

func (s *Engine) combat(p Player, e transport.Event, send bool) (protocol.BulletSync, error) {
	var b protocol.BulletSync
	var task protocol.PedTask
	var err error
	bullet := e.PacketID == protocol.PacketPlayerBulletSync
	ref := protocol.InvalidElementID
	if bullet {
		b, err = protocol.DecodeBulletSync(p.profile, e.Payload)
		ref = b.HitElement
	} else {
		task, err = protocol.DecodePedTask(e.Payload)
		ref = task.Attacker
	}
	if err != nil {
		return b, err
	}
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.RLock()
	current := s.players[p.ID]
	valid := sameSource(current, p)
	if valid && bullet {
		slot, ok := WeaponSlot(b.Weapon)
		w := current.Weapons[slot]
		limit := 50.0
		if validElementRef(current.OccupiedVehicle) {
			limit = 100
		}
		valid = ok && w.Type == b.Weapon && w.Ammo > 0 && distance3(current.Position, b.Start) <= limit
	}
	if valid && validElementRef(ref) {
		_, ped := s.peds[ref]
		valid = (s.playerByElementLocked(ref) != nil || !bullet && ped) && s.elementExistsLocked(ref) && s.spatialVisibleLocked(ref, current) && s.knownLocked(p.ID, ref)
	}
	if !valid {
		s.mu.RUnlock()
		return b, errors.New("unauthorized combat sync")
	}
	if !send {
		s.mu.RUnlock()
		return b, nil
	}
	targets := s.spatialTargetsLocked(p.ElementID, nil, true)
	filtered := targets[:0]
	for _, t := range targets {
		if !validElementRef(ref) || s.spatialVisibleLocked(ref, &t) && s.knownLocked(t.ID, ref) {
			filtered = append(filtered, t)
		}
	}
	s.mu.RUnlock()
	return b, s.encodeMovementTargets(filtered, p.ID, func(t Player) (protocol.OutboundPacket, error) {
		if bullet {
			return protocol.EncodeBulletSync(t.profile, p.ElementID, b)
		}
		return protocol.EncodePedTask(p.ElementID, task)
	})
}
