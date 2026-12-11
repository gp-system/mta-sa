package engine

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type ElementType string

const (
	ElementRoot     ElementType = "root"
	ElementPlayer   ElementType = "player"
	ElementVehicle  ElementType = "vehicle"
	ElementObject   ElementType = "object"
	ElementColShape ElementType = "colshape"
	ElementMarker   ElementType = "marker"
	ElementPickup   ElementType = "pickup"
)

type ElementDataChange struct {
	Element protocol.ElementID
	Key     string
	Old     any
	New     any
}

type ElementDataRemove struct {
	Element protocol.ElementID
	Key     string
	Old     any
}

type WeaponState struct {
	Type       byte
	Ammo       uint16
	AmmoInClip uint16
}

type ColShapeType string

const ColCircle ColShapeType = "circle"

type Object struct {
	ID                protocol.ElementID
	Model             uint16
	Position          protocol.Vector3
	Rotation          protocol.Vector3
	Scale             protocol.Vector3
	Interior          byte
	Dimension         uint16
	Alpha             byte
	CollisionsEnabled bool
	DoubleSided       bool
	Breakable         bool
	Health            float32
}

type ColShape struct {
	ID        protocol.ElementID
	Type      ColShapeType
	Position  protocol.Vector3
	Radius    float32
	Interior  byte
	Dimension uint16
}

type MarkerType string

const (
	MarkerCheckpoint MarkerType = "checkpoint"
	MarkerRing       MarkerType = "ring"
	MarkerCylinder   MarkerType = "cylinder"
	MarkerArrow      MarkerType = "arrow"
	MarkerCorona     MarkerType = "corona"
)

type Marker struct {
	ID        protocol.ElementID
	Type      MarkerType
	Icon      string
	Position  protocol.Vector3
	Size      float32
	Red       byte
	Green     byte
	Blue      byte
	Alpha     byte
	Target    protocol.Vector3
	HasTarget bool
	Arrow     MarkerTargetArrowProperties
	Interior  byte
	Dimension uint16
}

type MarkerTargetArrowProperties struct {
	Size      float32
	Red       byte
	Green     byte
	Blue      byte
	Alpha     byte
	Red2      byte
	Green2    byte
	Blue2     byte
	Alpha2    byte
	Position  protocol.Vector3
	Rotation  protocol.Vector3
	Direction protocol.Vector3
}

type LatentEvent struct {
	Handle    uint64
	Player    transport.ClientID
	Name      string
	Cancelled bool
}

func (s *Engine) SetElementData(element protocol.ElementID, key string, value any) (ElementDataChange, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return ElementDataChange{}, errors.New("server: element data key is empty")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.elementExistsLocked(element) {
		return ElementDataChange{}, fmt.Errorf("server: unknown element %d", element)
	}
	if s.elementData[element] == nil {
		s.elementData[element] = make(map[string]any)
	}
	old := s.elementData[element][key]
	s.elementData[element][key] = value
	return ElementDataChange{Element: element, Key: key, Old: old, New: value}, nil
}

func (s *Engine) ElementData(element protocol.ElementID, key string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := s.elementData[element]
	if values == nil {
		return nil, false
	}
	value, found := values[key]
	return value, found
}

func (s *Engine) RemoveElementData(element protocol.ElementID, key string) (ElementDataRemove, bool, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return ElementDataRemove{}, false, errors.New("server: element data key is empty")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.elementExistsLocked(element) {
		return ElementDataRemove{}, false, fmt.Errorf("server: unknown element %d", element)
	}
	values := s.elementData[element]
	if values == nil {
		return ElementDataRemove{Element: element, Key: key}, false, nil
	}
	old, found := values[key]
	if !found {
		return ElementDataRemove{Element: element, Key: key}, false, nil
	}
	delete(values, key)
	if len(values) == 0 {
		delete(s.elementData, element)
	}
	return ElementDataRemove{Element: element, Key: key, Old: old}, true, nil
}

func (s *Engine) CreateColCircle(x, y, radius float32, scope ...GroupID) (ColShape, error) {
	if !finite2D(x) || !finite2D(y) || !finite2D(radius) || radius <= 0 {
		return ColShape{}, fmt.Errorf("server: invalid col circle")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	g := DefaultGroup
	if len(scope) > 1 {
		return ColShape{}, fmt.Errorf("server: expected at most one group")
	}
	if len(scope) == 1 {
		g = scope[0]
	}
	if _, ok := s.groups[g]; !ok {
		return ColShape{}, fmt.Errorf("server: unknown group %d", g)
	}
	id, err := s.allocateWorldElementIDLocked()
	if err != nil {
		return ColShape{}, err
	}
	shape := ColShape{ID: id, Type: ColCircle, Position: protocol.Vector3{X: x, Y: y}, Radius: radius}
	s.colShapes[id] = shape
	s.setEntityGroupLocked(id, g)
	return shape, nil
}

func (s *Engine) ColShapes() []ColShape {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]ColShape, 0, len(s.colShapes))
	for _, shape := range s.colShapes {
		result = append(result, shape)
	}
	return result
}

func (s *Engine) IsInsideColShape(element protocol.ElementID, shape ColShape) bool {
	position, ok := s.ElementPosition(element)
	if !ok {
		return false
	}
	dx := float64(position.X - shape.Position.X)
	dy := float64(position.Y - shape.Position.Y)
	return dx*dx+dy*dy <= float64(shape.Radius*shape.Radius)
}

func (s *Engine) CreateMarker(x, y, z float32, markerType MarkerType, icon string, size float32, scope ...GroupID) (Marker, error) {
	if markerType == "" {
		markerType = MarkerCheckpoint
	}
	if icon == "" {
		icon = "none"
	}
	if size <= 0 {
		size = 4
	}
	if !finite2D(x) || !finite2D(y) || !finite2D(z) {
		return Marker{}, fmt.Errorf("server: invalid marker position")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	g := DefaultGroup
	if len(scope) > 1 {
		return Marker{}, fmt.Errorf("server: expected at most one group")
	}
	if len(scope) == 1 {
		g = scope[0]
	}
	if _, ok := s.groups[g]; !ok {
		return Marker{}, fmt.Errorf("server: unknown group %d", g)
	}
	id, err := s.allocateWorldElementIDLocked()
	if err != nil {
		return Marker{}, err
	}
	marker := Marker{ID: id, Type: markerType, Icon: icon, Position: protocol.Vector3{X: x, Y: y, Z: z}, Size: size, Red: 255, Green: 0, Blue: 0, Alpha: 255}
	s.markers[id] = marker
	s.setEntityGroupLocked(id, g)
	return marker, nil
}

func (s *Engine) GetMarkerColor(marker protocol.ElementID) (red, green, blue, alpha byte, found bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, found := s.markers[marker]
	return value.Red, value.Green, value.Blue, value.Alpha, found
}

func (s *Engine) SetMarkerColor(marker protocol.ElementID, red, green, blue, alpha byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, found := s.markers[marker]
	if !found {
		return fmt.Errorf("server: unknown marker element %d", marker)
	}
	value.Red, value.Green, value.Blue, value.Alpha = red, green, blue, alpha
	s.markers[marker] = value
	return nil
}

func (s *Engine) GetMarkerCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.markers)
}

func (s *Engine) GetMarkerIcon(marker protocol.ElementID) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, found := s.markers[marker]
	return value.Icon, found
}

func (s *Engine) SetMarkerIcon(marker protocol.ElementID, icon string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, found := s.markers[marker]
	if !found {
		return fmt.Errorf("server: unknown marker element %d", marker)
	}
	value.Icon = icon
	s.markers[marker] = value
	return nil
}

func (s *Engine) GetMarkerSize(marker protocol.ElementID) (float32, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, found := s.markers[marker]
	return value.Size, found
}

func (s *Engine) SetMarkerSize(marker protocol.ElementID, size float32) error {
	if !finite2D(size) || size <= 0 {
		return fmt.Errorf("server: invalid marker size")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	value, found := s.markers[marker]
	if !found {
		return fmt.Errorf("server: unknown marker element %d", marker)
	}
	value.Size = size
	s.markers[marker] = value
	return nil
}

func (s *Engine) GetMarkerTarget(marker protocol.ElementID) (protocol.Vector3, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, found := s.markers[marker]
	return value.Target, found && value.HasTarget
}

func (s *Engine) SetMarkerTarget(marker protocol.ElementID, target protocol.Vector3) error {
	if !finite2D(target.X) || !finite2D(target.Y) || !finite2D(target.Z) {
		return fmt.Errorf("server: invalid marker target")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	value, found := s.markers[marker]
	if !found {
		return fmt.Errorf("server: unknown marker element %d", marker)
	}
	value.Target, value.HasTarget = target, true
	s.markers[marker] = value
	return nil
}

func (s *Engine) GetMarkerType(marker protocol.ElementID) (MarkerType, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, found := s.markers[marker]
	return value.Type, found
}

func (s *Engine) SetMarkerType(marker protocol.ElementID, markerType MarkerType) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, found := s.markers[marker]
	if !found {
		return fmt.Errorf("server: unknown marker element %d", marker)
	}
	value.Type = markerType
	s.markers[marker] = value
	return nil
}

func (s *Engine) GetMarkerTargetArrowProperties(marker protocol.ElementID) (MarkerTargetArrowProperties, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, found := s.markers[marker]
	return value.Arrow, found
}

func (s *Engine) SetMarkerTargetArrowProperties(marker protocol.ElementID, properties MarkerTargetArrowProperties) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, found := s.markers[marker]
	if !found {
		return fmt.Errorf("server: unknown marker element %d", marker)
	}
	value.Arrow = properties
	s.markers[marker] = value
	return nil
}

func (s *Engine) SetElementInWater(element protocol.ElementID, inWater bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.elementExistsLocked(element) {
		return fmt.Errorf("server: unknown element %d", element)
	}
	if inWater {
		s.inWater[element] = true
	} else {
		delete(s.inWater, element)
	}
	return nil
}

func (s *Engine) IsElementInWater(element protocol.ElementID) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.inWater[element]
}

func (s *Engine) OutputConsole(player transport.ClientID, message string) error {
	packet, err := protocol.EncodeConsoleEcho(message)
	if err != nil {
		return err
	}
	return s.SendRaw(player, packet)
}

type ExplosionOptions struct {
	GroupID                     GroupID
	Interior                    byte
	Dimension                   uint16
	X, Y, Z                     float32
	Type                        protocol.ExplosionType
	SourceElement               protocol.ElementID
	OriginElement               protocol.ElementID
	VehicleResponsible          bool
	BlowVehicleWithoutExplosion bool
}

func (s *Engine) CreateExplosionFor(recipients []transport.ClientID, options ExplosionOptions) error {
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.RLock()
	if _, ok := s.groups[options.GroupID]; !ok {
		s.mu.RUnlock()
		return fmt.Errorf("server: unknown group %d", options.GroupID)
	}
	targets := s.joinedPlayersLocked(recipients)
	filtered := targets[:0]
	for _, p := range targets {
		if p.GroupID == options.GroupID && p.Interior == options.Interior && p.Dimension == options.Dimension {
			filtered = append(filtered, p)
		}
	}
	targets = filtered
	s.mu.RUnlock()
	var failures []error
	for _, player := range targets {
		source, origin := options.SourceElement, options.OriginElement
		s.mu.RLock()
		if !s.knownLocked(player.ID, source) {
			source = protocol.InvalidElementID
		}
		if !s.knownLocked(player.ID, origin) {
			origin = protocol.InvalidElementID
		}
		s.mu.RUnlock()
		packet, err := protocol.EncodeExplosionSync(player.profile, protocol.Explosion{
			Position: protocol.Vector3{X: options.X, Y: options.Y, Z: options.Z},
			Type:     options.Type, SourceElement: source, OriginElement: origin,
			VehicleResponsible: options.VehicleResponsible, BlowVehicleWithoutExplosion: options.BlowVehicleWithoutExplosion,
		})
		if err == nil {
			err = s.send(player.ID, player.WireVersion, packet)
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("player %d: %w", player.ID, err))
		}
	}
	return errors.Join(failures...)
}

func (s *Engine) CreateExplosion(options ExplosionOptions) error {
	return s.CreateExplosionFor(nil, options)
}

func (s *Engine) RegisterLatentEvent(player transport.ClientID, name string) LatentEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextLatentHandle++
	event := LatentEvent{Handle: s.nextLatentHandle, Player: player, Name: name}
	s.latentEvents[event.Handle] = &event
	return event
}

func (s *Engine) CancelLatentEvent(handle uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	event := s.latentEvents[handle]
	if event == nil {
		return false
	}
	event.Cancelled = true
	return true
}

func (s *Engine) ElementPosition(element protocol.ElementID) (protocol.Vector3, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if element == RootElementID {
		return protocol.Vector3{}, true
	}
	for _, player := range s.players {
		if player.ElementID == element {
			return player.Position, true
		}
	}
	if vehicle, found := s.vehicles[element]; found {
		return vehicle.Position, true
	}
	if object, found := s.objects[element]; found {
		return object.Position, true
	}
	if shape, found := s.colShapes[element]; found {
		return shape.Position, true
	}
	if marker, found := s.markers[element]; found {
		return marker.Position, true
	}
	if pickup, found := s.pickups[element]; found {
		return pickup.Position, true
	}
	return protocol.Vector3{}, false
}

func (s *Engine) BodyPartName(id byte) (string, bool) { return protocol.BodyPartName(id) }

func (s *Engine) joinedPlayers(recipients []transport.ClientID) []Player {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if recipients == nil {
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

func (s *Engine) allocateWorldElementIDLocked() (protocol.ElementID, error) {
	if s.nextWorldElementID == 0 {
		s.nextWorldElementID = 65536
	}
	if s.nextWorldElementID > protocol.MaxElementID {
		return 0, fmt.Errorf("server: world element ID pool exhausted")
	}
	id := s.nextWorldElementID
	s.nextWorldElementID++
	return id, nil
}

func (s *Engine) elementExistsLocked(element protocol.ElementID) bool {
	if element == RootElementID {
		return true
	}
	for _, player := range s.players {
		if player.ElementID == element {
			return true
		}
	}
	if _, found := s.peds[element]; found {
		return true
	}
	if _, found := s.vehicles[element]; found {
		return true
	}
	if _, found := s.objects[element]; found {
		return true
	}
	if _, found := s.colShapes[element]; found {
		return true
	}
	if _, found := s.markers[element]; found {
		return true
	}
	if _, found := s.pickups[element]; found {
		return true
	}
	return false
}

func finite2D(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}
