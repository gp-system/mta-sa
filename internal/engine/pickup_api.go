package engine

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type PickupType byte

const (
	PickupHealth PickupType = iota
	PickupArmor
	PickupWeapon
	PickupCustom
	maxPickupRespawn = time.Duration(math.MaxUint32) * time.Millisecond
)

type Pickup struct {
	GroupID         GroupID
	ID              protocol.ElementID
	Type            PickupType
	Position        protocol.Vector3
	Amount          float32
	Weapon          byte
	Ammo            uint16
	Model           uint16
	Interior        byte
	Dimension       uint16
	Spawned         bool
	RespawnInterval time.Duration
	respawnAt       time.Time
}
type PickupOptions struct {
	GroupID         GroupID
	X, Y, Z         float32
	Type            PickupType
	Amount          float32
	Weapon          byte
	Ammo            uint16
	Model           uint16
	Interior        byte
	Dimension       uint16
	RespawnInterval time.Duration
}
type PickupEvent struct {
	Context   Context
	Pickup    Pickup
	Player    Player
	Cancelled bool
}

func (e *PickupEvent) Cancel() { e.Cancelled = true }

type PickupHandler interface {
	OnPickupHit(*PickupEvent)
	OnPickupLeave(*PickupEvent)
	OnPickupUse(*PickupEvent)
	OnPickupSpawn(*PickupEvent)
}

func (s *Engine) pickupHandler() PickupHandler { h, _ := s.handler.(PickupHandler); return h }

var pickupWeaponModels = [...]uint16{0, 331, 333, 334, 335, 336, 337, 338, 339, 341, 321, 322, 323, 0, 325, 326, 342, 343, 344, 0, 0, 0, 346, 347, 348, 349, 350, 351, 352, 353, 355, 356, 372, 357, 358, 359, 360, 361, 362, 363, 364, 365, 366, 367, 368, 369, 371}

func validPickupWeapon(id byte) bool {
	return id > 0 && id <= 46 && id != 13 && id != 19 && id != 20 && id != 21
}

func validatePickupOptions(o PickupOptions) error {
	if err := validateFinite("pickup X", o.X); err != nil {
		return err
	}
	if err := validateFinite("pickup Y", o.Y); err != nil {
		return err
	}
	if err := validateFinite("pickup Z", o.Z); err != nil {
		return err
	}
	if o.Type > PickupCustom {
		return fmt.Errorf("server: invalid pickup type %d", o.Type)
	}
	if o.RespawnInterval < 0 || o.RespawnInterval > maxPickupRespawn {
		return fmt.Errorf("server: pickup respawn interval outside uint32 milliseconds")
	}
	switch o.Type {
	case PickupHealth, PickupArmor:
		if math.IsNaN(float64(o.Amount)) || math.IsInf(float64(o.Amount), 0) || o.Amount < 0 || o.Amount > 100 {
			return fmt.Errorf("server: pickup amount must be between 0 and 100")
		}
	case PickupWeapon:
		if !validPickupWeapon(o.Weapon) {
			return fmt.Errorf("server: invalid pickup weapon %d", o.Weapon)
		}
	case PickupCustom:
		if !protocol.IsSupportedObjectModel(o.Model) {
			return fmt.Errorf("server: invalid pickup model %d", o.Model)
		}
	}
	return nil
}
func pickupFromOptions(o PickupOptions) Pickup {
	if o.Ammo > 9999 {
		o.Ammo = 9999
	}
	p := Pickup{Type: o.Type, Position: protocol.Vector3{X: o.X, Y: o.Y, Z: o.Z}, Amount: o.Amount, Weapon: o.Weapon, Ammo: o.Ammo, Model: o.Model, Interior: o.Interior, Dimension: o.Dimension, Spawned: true, RespawnInterval: o.RespawnInterval}
	switch p.Type {
	case PickupHealth:
		p.Model = 1240
	case PickupArmor:
		p.Model = 1242
	case PickupWeapon:
		p.Model = pickupWeaponModels[p.Weapon]
	}
	return p
}
func pickupProtocolEntity(p Pickup) protocol.PickupEntity {
	return protocol.PickupEntity{ID: p.ID, ParentID: RootElementID, Position: p.Position, Model: p.Model, Interior: p.Interior, Dimension: p.Dimension, Visible: p.Spawned, Type: byte(p.Type), Amount: p.Amount, Weapon: p.Weapon, Ammo: p.Ammo}
}

func (s *Engine) CreatePickup(o PickupOptions) (Pickup, error) {
	if err := validatePickupOptions(o); err != nil {
		return Pickup{}, err
	}
	p := pickupFromOptions(o)
	p.GroupID = o.GroupID
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	if _, ok := s.groups[o.GroupID]; !ok {
		s.mu.Unlock()
		return Pickup{}, fmt.Errorf("server: unknown group %d", o.GroupID)
	}
	id, err := s.allocateWorldElementIDLocked()
	if err != nil {
		s.mu.Unlock()
		return Pickup{}, err
	}
	p.ID = id
	s.pickups[id] = p
	s.elementGroups[id] = o.GroupID
	s.pickupOrder = append(s.pickupOrder, id)
	s.mu.Unlock()
	return p, s.reconcileStreamsLocked()
}
func (s *Engine) sendPickupEntity(targets []Player, p Pickup) error {
	var failures []error
	for _, target := range targets {
		packet, err := protocol.EncodePickupEntityAdd(target.profile, target.WireVersion, pickupProtocolEntity(p))
		if err == nil {
			err = s.sendSpatial(p.ID, []transport.ClientID{target.ID}, packet)
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("player %d: %w", target.ID, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Engine) GetPickupRespawnInterval(id protocol.ElementID) (time.Duration, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pickups[id]
	return p.RespawnInterval, ok
}
func (s *Engine) SetPickupRespawnInterval(id protocol.ElementID, v time.Duration) error {
	if v < 0 || v > maxPickupRespawn {
		return fmt.Errorf("server: pickup respawn interval outside uint32 milliseconds")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.pickups[id]
	if !ok {
		return fmt.Errorf("server: unknown pickup element %d", id)
	}
	p.RespawnInterval = v
	s.pickups[id] = p
	return nil
}
func (s *Engine) IsPickupSpawned(id protocol.ElementID) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.pickups[id].Spawned
}
func (s *Engine) GetPickupAmmo(id protocol.ElementID) (uint16, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pickups[id]
	return p.Ammo, ok
}
func (s *Engine) GetPickupAmount(id protocol.ElementID) (float32, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pickups[id]
	return p.Amount, ok
}
func (s *Engine) GetPickupType(id protocol.ElementID) (PickupType, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pickups[id]
	return p.Type, ok
}
func (s *Engine) GetPickupWeapon(id protocol.ElementID) (byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.pickups[id]
	return p.Weapon, ok
}

func (s *Engine) SetPickupType(id protocol.ElementID, t PickupType, amount float32, weapon byte, ammo uint16) error {
	o := PickupOptions{Type: t, Amount: amount, Weapon: weapon, Ammo: ammo}
	if t == PickupCustom {
		if amount < 0 || amount > math.MaxUint16 || float32(uint16(amount)) != amount {
			return fmt.Errorf("server: invalid pickup model %v", amount)
		}
		o.Model = uint16(amount)
	}
	if err := validatePickupOptions(o); err != nil {
		return err
	}
	u := pickupFromOptions(o)
	s.mu.Lock()
	p, ok := s.pickups[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown pickup element %d", id)
	}
	p.Type, p.Amount, p.Weapon, p.Ammo, p.Model = u.Type, u.Amount, u.Weapon, u.Ammo, u.Model
	s.pickups[id] = p
	s.mu.Unlock()
	packet, err := protocol.EncodeSetPickupType(id, byte(p.Type), p.Amount, p.Weapon, p.Ammo, p.Model)
	if err != nil {
		return err
	}
	return s.sendSpatial(id, nil, packet)
}

func (s *Engine) UsePickup(ctx Context, id, ped protocol.ElementID) error {
	return s.usePickup(ctx, id, ped)
}
func (s *Engine) usePickup(ctx Context, id, ped protocol.ElementID) error {
	s.mu.RLock()
	p, ok := s.pickups[id]
	playerPtr := s.playerByElementLocked(ped)
	var player Player
	playerOK := playerPtr != nil
	if playerOK {
		player = clonePlayer(*playerPtr)
	}
	s.mu.RUnlock()
	if !ok {
		return fmt.Errorf("server: unknown pickup element %d", id)
	}
	if !playerOK {
		return fmt.Errorf("server: pickup user %d is not a player", ped)
	}
	if !p.Spawned {
		return nil
	}
	event := &PickupEvent{Context: s.newContext(ctx), Pickup: p, Player: player}
	if h := s.pickupHandler(); h != nil {
		h.OnPickupUse(event)
	}
	if event.Cancelled {
		return nil
	}
	s.mu.Lock()
	p, ok = s.pickups[id]
	current := s.players[player.ID]
	if !ok || !p.Spawned || current == nil || current.ElementID != ped || !s.spatialVisibleLocked(id, current) {
		s.mu.Unlock()
		return nil
	}
	if p.RespawnInterval > 0 {
		p.Spawned = false
		p.respawnAt = time.Now().Add(p.RespawnInterval)
		s.pickups[id] = p
	}
	applyPickupToPlayer(current, p)
	user := clonePlayer(*current)
	targets := s.spatialTargetsLocked(id, nil, true)
	s.mu.Unlock()
	return s.sendPickupUse(targets, user, p)
}
func applyPickupToPlayer(player *Player, p Pickup) {
	switch p.Type {
	case PickupHealth:
		player.Health = min(200, player.Health+p.Amount)
	case PickupArmor:
		player.Armor = min(100, player.Armor+p.Amount)
	case PickupWeapon:
		slot, _ := WeaponSlot(p.Weapon)
		old := player.Weapons[slot]
		ammo := uint32(p.Ammo)
		if slot <= 1 || slot >= 10 {
			ammo = min(uint32(1), uint32(old.Ammo)+ammo)
		} else if slot >= 3 && slot <= 5 || old.Type == p.Weapon {
			ammo += uint32(old.Ammo)
		}
		ammo = min(ammo, uint32(math.MaxUint16))
		player.Weapons[slot] = WeaponState{Type: p.Weapon, Ammo: uint16(ammo)}
		player.CurrentWeaponSlot = slot
	}
}
func (s *Engine) sendPickupUse(targets []Player, user Player, p Pickup) error {
	var failures []error
	for _, target := range targets {
		packet, err := protocol.EncodePickupHitConfirm(p.ID, p.Spawned, target.ID == user.ID)
		if err == nil {
			err = s.sendSpatial(p.ID, []transport.ClientID{target.ID}, packet)
		}
		if err != nil {
			failures = append(failures, err)
		}
	}
	var effect protocol.OutboundPacket
	var err error
	switch p.Type {
	case PickupHealth:
		effect, err = protocol.EncodeSetElementHealth(user.ElementID, user.Health, user.SyncTimeContext)
	case PickupArmor:
		effect, err = protocol.EncodeSetPedArmor(user.ElementID, user.Armor, user.SyncTimeContext)
	case PickupWeapon:
		effect, err = protocol.EncodeGiveWeapon(user.ElementID, p.Weapon, p.Ammo, true)
	default:
		return errors.Join(failures...)
	}
	if err != nil {
		failures = append(failures, err)
	} else {
		for _, target := range targets {
			if e := s.sendSpatial(user.ElementID, []transport.ClientID{target.ID}, effect); e != nil {
				failures = append(failures, e)
			}
		}
	}
	return errors.Join(failures...)
}

func (s *Engine) checkPickupContacts(ctx Context, clientID transport.ClientID) {
	s.mu.Lock()
	player := s.players[clientID]
	if player == nil {
		s.mu.Unlock()
		return
	}
	current := s.pickupContacts[clientID]
	if current == nil {
		current = make(map[protocol.ElementID]bool)
	}
	type transition struct {
		p   Pickup
		hit bool
	}
	var events []transition
	for _, id := range s.pickupOrder {
		p := s.pickups[id]
		inside := s.spatialVisibleLocked(id, player) && player.Spawned && player.Health > 0 && !validElementRef(player.OccupiedVehicle) && p.Spawned && p.Interior == player.Interior && p.Dimension == player.Dimension && distance3(player.Position, p.Position) <= 1
		if inside != current[id] {
			current[id] = inside
			events = append(events, transition{p, inside})
		}
	}
	s.pickupContacts[clientID] = current
	copy := clonePlayer(*player)
	s.mu.Unlock()
	for _, tr := range events {
		// Only automatic contact transitions join this lane. Direct API calls
		// from callbacks revalidate the pickup under the world lock instead.
		lane, _ := s.pickupLanes.LoadOrStore(tr.p.ID, new(sync.Mutex))
		lane.(*sync.Mutex).Lock()
		e := &PickupEvent{Context: s.newContext(ctx), Pickup: tr.p, Player: copy}
		if h := s.pickupHandler(); h != nil {
			if tr.hit {
				h.OnPickupHit(e)
			} else {
				h.OnPickupLeave(e)
			}
		}
		if tr.hit && !e.Cancelled {
			_ = s.usePickup(ctx, tr.p.ID, copy.ElementID)
		}
		lane.(*sync.Mutex).Unlock()
	}
}
func (s *Engine) pulsePickups(ctx Context, now time.Time) {
	s.mu.Lock()
	var spawned []Pickup
	for _, id := range s.pickupOrder {
		p := s.pickups[id]
		if !p.Spawned && !p.respawnAt.IsZero() && !now.Before(p.respawnAt) {
			p.Spawned = true
			p.respawnAt = time.Time{}
			s.pickups[id] = p
			spawned = append(spawned, p)
		}
	}
	s.mu.Unlock()
	for _, p := range spawned {
		packet, _ := protocol.EncodePickupHideShow(true, p.ID, p.Model)
		_ = s.sendSpatial(p.ID, nil, packet)
		if h := s.pickupHandler(); h != nil {
			h.OnPickupSpawn(&PickupEvent{Context: s.newContext(ctx), Pickup: p})
		}
	}
}
