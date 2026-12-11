package engine

import (
	"errors"
	"fmt"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type PedClothes struct {
	Texture string
	Model   string
}

type Ped struct {
	ID                protocol.ElementID
	Model             uint16
	Position          protocol.Vector3
	RotationDegrees   float32
	Interior          byte
	Dimension         uint16
	Gravity           float32
	Armor             float32
	Health            float32
	FightingStyle     byte
	WalkingStyle      uint16
	Ducked            bool
	Choking           bool
	Headless          bool
	OnGround          bool
	ReloadingWeapon   bool
	WearingJetpack    bool
	DoingGangDriveby  bool
	OccupiedVehicle   protocol.ElementID
	OccupiedSeat      byte
	ContactElement    protocol.ElementID
	TargetElement     protocol.ElementID
	CurrentWeaponSlot byte
	Weapons           [13]WeaponState
	Stats             [256]float32
	Clothes           map[byte]PedClothes
	Animation         PedAnimation
}

type PedAnimation struct {
	Block       string
	Name        string
	TimeMS      int
	Loop        bool
	UpdatePos   bool
	Interrupt   bool
	FreezeLast  bool
	BlendTimeMS int
	Progress    float32
	Speed       float32
}

func (s *Engine) CreatePed(model uint16, x, y, z, rotationDegrees float32, scope ...GroupID) (Ped, error) {
	if !IsValidPedModel(model) {
		return Ped{}, fmt.Errorf("server: invalid ped model %d", model)
	}
	if err := validateFinite("ped X", x); err != nil {
		return Ped{}, err
	}
	if err := validateFinite("ped Y", y); err != nil {
		return Ped{}, err
	}
	if err := validateFinite("ped Z", z); err != nil {
		return Ped{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	g := DefaultGroup
	if len(scope) > 1 {
		return Ped{}, fmt.Errorf("server: expected at most one group")
	}
	if len(scope) == 1 {
		g = scope[0]
	}
	if _, ok := s.groups[g]; !ok {
		return Ped{}, fmt.Errorf("server: unknown group %d", g)
	}
	id, err := s.allocateWorldElementIDLocked()
	if err != nil {
		return Ped{}, err
	}
	ped := Ped{
		ID: id, Model: model, Position: protocol.Vector3{X: x, Y: y, Z: z}, RotationDegrees: rotationDegrees,
		Gravity: 0.008, Health: 100, FightingStyle: 15, OnGround: true, Clothes: make(map[byte]PedClothes),
		OccupiedVehicle: protocol.InvalidElementID, ContactElement: protocol.InvalidElementID, TargetElement: protocol.InvalidElementID,
	}
	s.peds[id] = ped
	s.setEntityGroupLocked(id, g)
	return ped, nil
}

func (s *Engine) GetPedGravity(element protocol.ElementID) (float32, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	return ped.Gravity, ok
}

func (s *Engine) SetPedGravity(element protocol.ElementID, gravity float32) error {
	if err := validateFinite("ped gravity", gravity); err != nil {
		return err
	}
	return s.updatePedState(element, func(ped *Ped) { ped.Gravity = gravity })
}

func (s *Engine) ReloadPedWeapon(element protocol.ElementID) error {
	return s.updatePedState(element, func(ped *Ped) { ped.ReloadingWeapon = true })
}

func (s *Engine) SetPedChoking(element protocol.ElementID, choking bool) error {
	return s.updatePedState(element, func(ped *Ped) { ped.Choking = choking })
}

func (s *Engine) SetPedWearingJetpack(element protocol.ElementID, wearing bool) error {
	return s.updatePedState(element, func(ped *Ped) { ped.WearingJetpack = wearing })
}

func (s *Engine) AddPedClothes(element protocol.ElementID, texture, model string, clothesType byte) error {
	return s.updatePedState(element, func(ped *Ped) {
		if ped.Clothes == nil {
			ped.Clothes = make(map[byte]PedClothes)
		}
		ped.Clothes[clothesType] = PedClothes{Texture: texture, Model: model}
	})
}

func (s *Engine) GetPedClothes(element protocol.ElementID, clothesType byte) (PedClothes, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	if !ok || ped.Clothes == nil {
		return PedClothes{}, false
	}
	clothes, found := ped.Clothes[clothesType]
	return clothes, found
}

func (s *Engine) RemovePedClothes(element protocol.ElementID, clothesType byte) error {
	return s.updatePedState(element, func(ped *Ped) {
		delete(ped.Clothes, clothesType)
	})
}

func (s *Engine) GetPedAmmoInClip(element protocol.ElementID, slot byte) (uint16, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	if !ok || slot >= byte(len(ped.Weapons)) {
		return 0, false
	}
	return ped.Weapons[slot].AmmoInClip, true
}

func (s *Engine) GetPedArmor(element protocol.ElementID) (float32, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	return ped.Armor, ok
}

func (s *Engine) SetPedArmor(element protocol.ElementID, armor float32) error {
	if err := validateFinite("ped armor", armor); err != nil {
		return err
	}
	return s.updatePedState(element, func(ped *Ped) { ped.Armor = armor })
}

func (s *Engine) GetPedFightingStyle(element protocol.ElementID) (byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	return ped.FightingStyle, ok
}

func (s *Engine) SetPedFightingStyle(element protocol.ElementID, style byte) error {
	return s.updatePedState(element, func(ped *Ped) { ped.FightingStyle = style })
}

func (s *Engine) GetPedOccupiedVehicle(element protocol.ElementID) (protocol.ElementID, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	return ped.OccupiedVehicle, ok && validElementRef(ped.OccupiedVehicle)
}

func (s *Engine) GetPedOccupiedVehicleSeat(element protocol.ElementID) (byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	return ped.OccupiedSeat, ok && validElementRef(ped.OccupiedVehicle)
}

func (s *Engine) GetPedStat(element protocol.ElementID, stat byte) (float32, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	return ped.Stats[stat], ok
}

func (s *Engine) SetPedStat(element protocol.ElementID, stat byte, value float32) error {
	if err := validateFinite("ped stat", value); err != nil {
		return err
	}
	return s.updatePedState(element, func(ped *Ped) { ped.Stats[stat] = value })
}

func (s *Engine) GetPedTarget(element protocol.ElementID) (protocol.ElementID, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	return ped.TargetElement, ok && validElementRef(ped.TargetElement)
}

func (s *Engine) GetPedTotalAmmo(element protocol.ElementID, slot byte) (uint16, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	if !ok || slot >= byte(len(ped.Weapons)) {
		return 0, false
	}
	return ped.Weapons[slot].Ammo, true
}

func (s *Engine) GetPedWalkingStyle(element protocol.ElementID) (uint16, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	return ped.WalkingStyle, ok
}

func (s *Engine) SetPedWalkingStyle(element protocol.ElementID, style uint16) error {
	return s.updatePedState(element, func(ped *Ped) { ped.WalkingStyle = style })
}

func (s *Engine) GetPedWeapon(element protocol.ElementID, slot byte) (byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	if !ok || slot >= byte(len(ped.Weapons)) {
		return 0, false
	}
	return ped.Weapons[slot].Type, true
}

func (s *Engine) GetPedWeaponSlot(element protocol.ElementID) (byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	return ped.CurrentWeaponSlot, ok
}

func (s *Engine) SetPedWeaponSlot(element protocol.ElementID, slot byte) error {
	if slot >= 13 {
		return fmt.Errorf("server: invalid ped weapon slot %d", slot)
	}
	return s.updatePedState(element, func(ped *Ped) { ped.CurrentWeaponSlot = slot })
}

func (s *Engine) GetPedContactElement(element protocol.ElementID) (protocol.ElementID, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	return ped.ContactElement, ok && validElementRef(ped.ContactElement)
}

func (s *Engine) IsPedChoking(element protocol.ElementID) bool {
	return s.pedFlag(element, func(p Ped) bool { return p.Choking })
}
func (s *Engine) IsPedDead(element protocol.ElementID) bool {
	return s.pedFlag(element, func(p Ped) bool { return p.Health <= 0 })
}
func (s *Engine) IsPedDoingGangDriveby(element protocol.ElementID) bool {
	return s.pedFlag(element, func(p Ped) bool { return p.DoingGangDriveby })
}
func (s *Engine) IsPedDucked(element protocol.ElementID) bool {
	return s.pedFlag(element, func(p Ped) bool { return p.Ducked })
}
func (s *Engine) IsPedHeadless(element protocol.ElementID) bool {
	return s.pedFlag(element, func(p Ped) bool { return p.Headless })
}
func (s *Engine) IsPedInVehicle(element protocol.ElementID) bool {
	return s.pedFlag(element, func(p Ped) bool { return validElementRef(p.OccupiedVehicle) })
}
func (s *Engine) IsPedOnGround(element protocol.ElementID) bool {
	return s.pedFlag(element, func(p Ped) bool { return p.OnGround })
}
func (s *Engine) IsPedReloadingWeapon(element protocol.ElementID) bool {
	return s.pedFlag(element, func(p Ped) bool { return p.ReloadingWeapon })
}
func (s *Engine) IsPedWearingJetpack(element protocol.ElementID) bool {
	return s.pedFlag(element, func(p Ped) bool { return p.WearingJetpack })
}

func (s *Engine) KillPed(element protocol.ElementID) error {
	return s.updatePedState(element, func(ped *Ped) {
		ped.Health = 0
		ped.OccupiedVehicle = protocol.InvalidElementID
	})
}

func (s *Engine) RemovePedFromVehicle(element protocol.ElementID) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	ped, ok := s.pedStateLocked(element)
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown ped element %d", element)
	}
	if !validElementRef(ped.OccupiedVehicle) {
		s.mu.Unlock()
		return nil
	}
	owner := s.playerByElementLocked(element)
	context := byte(1)
	if owner != nil {
		if s.vehicleActions[owner.ID].Kind == vehicleActionEntering {
			s.mu.Unlock()
			return fmt.Errorf("server: vehicle entry handshake is pending")
		}
		context = nextTimeContext(owner.SyncTimeContext)
		owner.SyncTimeContext = context
		owner.keysAwaitingPureSync = true
		owner.streamEpoch++
		delete(s.vehicleActions, owner.ID)
	}
	ped.OccupiedVehicle = protocol.InvalidElementID
	ped.OccupiedSeat = 0
	s.setPedStateLocked(element, ped)
	targets := s.spatialTargetsLocked(element, nil, true)
	if owner != nil {
		found := false
		for _, p := range targets {
			if p.ID == owner.ID {
				found = true
			}
		}
		if !found {
			targets = append(targets, clonePlayer(*owner))
		}
	}
	s.mu.Unlock()
	packet, err := protocol.EncodeRemovePedFromVehicle(element, context)
	if err != nil {
		return err
	}
	// Deliver detach before reconciliation replaces the remote player record.
	sendErr := s.sendPacketToPlayers(targets, packet)
	return errors.Join(sendErr, s.reconcileStreamsLocked())
}

func (s *Engine) SetPedAnimation(element protocol.ElementID, animation PedAnimation) error {
	return s.updatePedState(element, func(ped *Ped) { ped.Animation = animation })
}

func (s *Engine) SetPedAnimationProgress(element protocol.ElementID, progress float32) error {
	if err := validateFinite("ped animation progress", progress); err != nil {
		return err
	}
	return s.updatePedState(element, func(ped *Ped) { ped.Animation.Progress = progress })
}

func (s *Engine) SetPedAnimationSpeed(element protocol.ElementID, speed float32) error {
	if err := validateFinite("ped animation speed", speed); err != nil {
		return err
	}
	return s.updatePedState(element, func(ped *Ped) { ped.Animation.Speed = speed })
}

func (s *Engine) SetPedDoingGangDriveby(element protocol.ElementID, doing bool) error {
	return s.updatePedState(element, func(ped *Ped) { ped.DoingGangDriveby = doing })
}

func (s *Engine) SetPedHeadless(element protocol.ElementID, headless bool) error {
	return s.updatePedState(element, func(ped *Ped) { ped.Headless = headless })
}

func (s *Engine) WarpPedIntoVehicle(element, vehicle protocol.ElementID, seat byte) error {
	return s.WarpPedIntoVehicleFor(nil, element, vehicle, seat)
}

func (s *Engine) WarpPedIntoVehicleFor(recipients []transport.ClientID, element, vehicle protocol.ElementID, seat byte) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.Lock()
	ped, ok := s.pedStateLocked(element)
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown ped element %d", element)
	}
	if v, ok := s.vehicles[vehicle]; !ok || seat > 3 || (v.Model == 425 && seat != 0) {
		s.mu.Unlock()
		return fmt.Errorf("server: invalid vehicle or seat")
	}
	owner := s.playerByElementLocked(element)
	if owner != nil && (!s.spatialVisibleLocked(vehicle, owner) || !s.knownLocked(owner.ID, vehicle)) {
		s.mu.Unlock()
		return fmt.Errorf("server: vehicle is not visible to occupant")
	}
	if vehicleSeatOccupiedLocked(s, vehicle, seat) {
		s.mu.Unlock()
		return fmt.Errorf("server: vehicle seat is occupied")
	}
	timeContext := byte(1)
	if owner != nil {
		timeContext = nextTimeContext(owner.SyncTimeContext)
		owner.SyncTimeContext = timeContext
		owner.keysAwaitingPureSync = true
		owner.streamEpoch++
	}
	ped.OccupiedVehicle = vehicle
	ped.OccupiedSeat = seat
	s.setPedStateLocked(element, ped)
	s.mu.Unlock()
	relayErr := s.reconcileStreamsLocked()
	s.mu.RLock()
	targets := s.spatialTargetsLocked(element, recipients, true)
	if owner != nil {
		found := false
		for _, target := range targets {
			if target.ID == owner.ID {
				found = true
			}
		}
		if !found {
			targets = append(targets, clonePlayer(*owner))
		}
	}
	s.mu.RUnlock()
	packet, err := protocol.EncodeWarpPedIntoVehicle(element, vehicle, seat, timeContext)
	if err != nil {
		return err
	}
	return errors.Join(relayErr, s.sendPacketToPlayers(targets, packet))
}

func (s *Engine) SetPedWeapon(element protocol.ElementID, slot byte, weapon WeaponState) error {
	if slot >= 13 {
		return fmt.Errorf("server: invalid ped weapon slot %d", slot)
	}
	return s.updatePedState(element, func(ped *Ped) {
		ped.Weapons[slot] = weapon
		ped.CurrentWeaponSlot = slot
	})
}

func GetValidPedModels() []uint16 {
	result := make([]uint16, 0, 309)
	for model := uint16(0); model <= 312; model++ {
		if IsValidPedModel(model) {
			result = append(result, model)
		}
	}
	return result
}

func IsValidPedModel(model uint16) bool {
	return model <= 312 && model != 74 && model != 149 && model != 208
}

func (s *Engine) pedFlag(element protocol.ElementID, getter func(Ped) bool) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ped, ok := s.pedStateLocked(element)
	return ok && getter(ped)
}

func (s *Engine) updatePedState(element protocol.ElementID, update func(*Ped)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ped, ok := s.pedStateLocked(element)
	if !ok {
		return fmt.Errorf("server: unknown ped element %d", element)
	}
	update(&ped)
	s.setPedStateLocked(element, ped)
	return nil
}

func (s *Engine) pedStateLocked(element protocol.ElementID) (Ped, bool) {
	for _, player := range s.players {
		if player.ElementID == element {
			return pedFromPlayer(*player), true
		}
	}
	ped, found := s.peds[element]
	return ped, found
}

func (s *Engine) setPedStateLocked(element protocol.ElementID, ped Ped) {
	for _, player := range s.players {
		if player.ElementID != element {
			continue
		}
		player.Gravity = ped.Gravity
		player.Armor = ped.Armor
		player.Health = ped.Health
		player.Model = ped.Model
		player.Rotation = ped.RotationDegrees * (3.141592653589793 / 180)
		player.FightingStyle = ped.FightingStyle
		player.WalkingStyle = ped.WalkingStyle
		player.Ducked = ped.Ducked
		player.Choking = ped.Choking
		player.Headless = ped.Headless
		player.OnGround = ped.OnGround
		player.ReloadingWeapon = ped.ReloadingWeapon
		player.WearingJetpack = ped.WearingJetpack
		player.DoingGangDriveby = ped.DoingGangDriveby
		player.OccupiedVehicle = ped.OccupiedVehicle
		player.OccupiedSeat = ped.OccupiedSeat
		player.ContactElement = ped.ContactElement
		player.TargetElement = ped.TargetElement
		player.CurrentWeaponSlot = ped.CurrentWeaponSlot
		player.Weapons = ped.Weapons
		player.Stats = ped.Stats
		player.Clothes = ped.Clothes
		return
	}
	s.peds[element] = ped
}

func (s *Engine) playerByElementLocked(element protocol.ElementID) *Player {
	for _, player := range s.players {
		if player.ElementID == element {
			return player
		}
	}
	return nil
}

func (s *Engine) joinedPlayersLocked(recipients []transport.ClientID) []Player {
	if len(recipients) == 0 {
		result := make([]Player, 0, len(s.players))
		for _, player := range s.players {
			if player.State == StateJoined {
				result = append(result, *player)
			}
		}
		return result
	}
	result := make([]Player, 0, len(recipients))
	for _, id := range recipients {
		if player := s.players[id]; player != nil && player.State == StateJoined {
			result = append(result, *player)
		}
	}
	return result
}

func pedFromPlayer(player Player) Ped {
	return Ped{
		ID: player.ElementID, Model: player.Model, Position: player.Position, RotationDegrees: player.Rotation * (180 / 3.141592653589793), Gravity: player.Gravity, Armor: player.Armor,
		Health: player.Health, FightingStyle: player.FightingStyle, WalkingStyle: player.WalkingStyle,
		Ducked: player.Ducked, Choking: player.Choking, Headless: player.Headless, OnGround: player.OnGround,
		ReloadingWeapon: player.ReloadingWeapon, WearingJetpack: player.WearingJetpack, DoingGangDriveby: player.DoingGangDriveby,
		OccupiedVehicle: player.OccupiedVehicle, OccupiedSeat: player.OccupiedSeat, ContactElement: player.ContactElement,
		TargetElement: player.TargetElement, CurrentWeaponSlot: player.CurrentWeaponSlot, Weapons: player.Weapons,
		Stats: player.Stats, Clothes: player.Clothes,
	}
}

func validElementRef(id protocol.ElementID) bool {
	return id != 0 && id != protocol.InvalidElementID
}

type GiveWeaponOptions struct {
	WeaponType   byte
	Ammo         uint16
	SetAsCurrent bool
}

func (s *Engine) GivePedWeaponFor(recipients []transport.ClientID, ped protocol.ElementID, opts GiveWeaponOptions) error {
	slot, ok := WeaponSlot(opts.WeaponType)
	if !ok {
		return fmt.Errorf("server: invalid weapon type %d", opts.WeaponType)
	}
	s.mu.Lock()
	state, found := s.pedStateLocked(ped)
	if !found {
		s.mu.Unlock()
		return fmt.Errorf("server: unknown ped element %d", ped)
	}
	state.Weapons[slot] = WeaponState{Type: opts.WeaponType, Ammo: opts.Ammo}
	if opts.SetAsCurrent {
		state.CurrentWeaponSlot = slot
	}
	s.setPedStateLocked(ped, state)
	s.mu.Unlock()

	packet, err := protocol.EncodeGiveWeapon(ped, opts.WeaponType, opts.Ammo, opts.SetAsCurrent)
	if err != nil {
		return err
	}
	return s.sendSpatial(ped, recipients, packet)
}

func WeaponSlot(weaponType byte) (byte, bool) {
	switch {
	case weaponType <= 1:
		return 0, true
	case weaponType >= 2 && weaponType <= 9:
		return 1, true
	case weaponType >= 22 && weaponType <= 24:
		return 2, true
	case weaponType >= 25 && weaponType <= 27:
		return 3, true
	case weaponType == 28 || weaponType == 29 || weaponType == 32:
		return 4, true
	case weaponType == 30 || weaponType == 31:
		return 5, true
	case weaponType == 33 || weaponType == 34:
		return 6, true
	case weaponType >= 35 && weaponType <= 38:
		return 7, true
	case weaponType >= 16 && weaponType <= 18 || weaponType == 39:
		return 8, true
	case weaponType >= 41 && weaponType <= 43:
		return 9, true
	case weaponType >= 10 && weaponType <= 15:
		return 10, true
	case weaponType >= 44 && weaponType <= 46:
		return 11, true
	case weaponType == 40:
		return 12, true
	default:
		return 0, false
	}
}
