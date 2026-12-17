// Package server owns the MTA connection state machine. Application/game logic
// belongs in internal/ and is connected through Handler.
package engine

import (
	"context"
	"crypto/md5"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/transport"
)

const RootElementID protocol.ElementID = 1

type ConnectionState uint8

const (
	StateWaitingJoinData ConnectionState = iota
	StateWaitingGameLoaded
	StateWaitingInitialData
	StateJoined
)

func (state ConnectionState) String() string {
	switch state {
	case StateWaitingJoinData:
		return "waiting-join-data"
	case StateWaitingGameLoaded:
		return "waiting-game-loaded"
	case StateWaitingInitialData:
		return "waiting-initial-data"
	case StateJoined:
		return "joined"
	default:
		return "unknown"
	}
}

type Player struct {
	GroupID              GroupID
	HideOtherPlayers     bool
	streamEpoch          uint64
	lastOnFoot           protocol.PlayerPureSync
	lastKeys             protocol.PlayerKeySync
	keysAwaitingPureSync bool
	CameraRotation       float32
	ID                   transport.ClientID
	ConnectionID         uint64
	ElementID            protocol.ElementID
	ProtocolProfile      string
	Nickname             string
	Serial               string
	IP                   string
	ClientVersion        string
	BitStreamVersion     uint16
	WireVersion          uint16
	Ping                 uint32
	State                ConnectionState
	Spawned              bool
	Model                uint16
	Position             protocol.Vector3
	Interior             byte
	Dimension            uint16
	Rotation             float32
	SyncTimeContext      byte
	Gravity              float32
	Armor                float32
	Health               float32
	FightingStyle        byte
	WalkingStyle         uint16
	Ducked               bool
	Choking              bool
	Headless             bool
	OnGround             bool
	ReloadingWeapon      bool
	WearingJetpack       bool
	DoingGangDriveby     bool
	OccupiedVehicle      protocol.ElementID
	OccupiedSeat         byte
	ContactElement       protocol.ElementID
	TargetElement        protocol.ElementID
	Stats                [256]float32
	Clothes              map[byte]PedClothes
	Muted                bool
	AnnounceValues       map[string]string
	ScriptDebugLevel     int
	TeamID               protocol.ElementID
	WantedLevel          byte
	BlurLevel            byte
	CurrentWeaponSlot    byte
	Weapons              [13]WeaponState
	profile              protocol.Profile
	cameraTarget         protocol.ElementID
	cameraTimeContext    byte
	pureSyncCount        uint32
}

type ServerConfig struct {
	Streaming       StreamConfig
	EventProcessing EventProcessingConfig
	Name            string
	BindIP          string
	GamePort        uint16
	MaxPlayers      uint32
	WelcomeMessage  string
	Password        string
	Protocol        ProtocolConfig
	HTTP            HTTPConfig
	Voice           VoiceConfig
	// BootstrapResources is the exact ordered resource set started during the
	// initial-data handshake. An empty slice starts no resources.
	BootstrapResources []string
}

type ProtocolConfig struct {
	ProfileName        string
	Profiles           []protocol.Profile
	ServerVersion      string
	EnableClientChecks int32
}

func (c ProtocolConfig) ResolveProfiles() ([]protocol.Profile, error) {
	if len(c.Profiles) != 0 {
		return append([]protocol.Profile(nil), c.Profiles...), nil
	}
	if c.ProfileName == "" {
		return []protocol.Profile{protocol.MTA16}, nil
	}
	profiles, err := protocol.ProfilesByName(c.ProfileName)
	return append([]protocol.Profile(nil), profiles...), err
}

type HTTPConfig struct {
	Bind           string
	PublicPort     uint16
	MaxConnections int32
}

type VoiceConfig struct {
	Enabled    bool
	SampleRate byte
	Quality    byte
	Bitrate    uint32
}

type Handler interface {
	OnServerStart(Context) error
	OnServerStop(Context)
	OnPlayerJoin(Context, Player)
	OnPlayerSpawn(Context, Player)
	OnPlayerWasted(Context, Player, protocol.PlayerWasted)
	OnPlayerSync(Context, AcceptedSync)
	OnResourceReady(Context, Player, resource.Resource)
	OnPlayerCommand(*CommandEvent)
	OnUnhandledPacket(Context, Player, transport.Event)
	OnPlayerDisconnect(Context, Player, protocol.PacketID)
}

type NopHandler struct{}

func (NopHandler) OnServerStart(Context) error                           { return nil }
func (NopHandler) OnServerStop(Context)                                  {}
func (NopHandler) OnPlayerJoin(Context, Player)                          {}
func (NopHandler) OnPlayerSpawn(Context, Player)                         {}
func (NopHandler) OnPlayerWasted(Context, Player, protocol.PlayerWasted) {}
func (NopHandler) OnPlayerSync(Context, AcceptedSync)                    {}
func (NopHandler) OnResourceReady(Context, Player, resource.Resource)    {}
func (NopHandler) OnPlayerCommand(*CommandEvent)                         {}
func (NopHandler) OnUnhandledPacket(Context, Player, transport.Event)    {}
func (NopHandler) OnPlayerDisconnect(Context, Player, protocol.PacketID) {}

type connectionResourceStarts struct {
	ConnectionID uint64
	Pending      map[uint16]uint32
}

type Engine struct {
	debug                     debugState
	hot                       HotRestartConfig
	remote                    atomic.Pointer[remoteBackend]
	config                    ServerConfig
	driver                    transport.Driver
	resources                 *resource.Catalog
	handler                   Handler
	logger                    *slog.Logger
	profiles                  []protocol.Profile
	handshakeBitStreamVersion uint16

	streamMu           sync.Mutex
	pickupLanes        sync.Map
	encoders           chan func()
	streamRetry        bool
	streamStats        StreamStats
	groups             map[GroupID]Group
	nextGroup          GroupID
	elementGroups      map[protocol.ElementID]GroupID
	groupShares        map[protocol.ElementID]map[GroupID]bool
	known              map[transport.ClientID]map[protocol.ElementID]streamEntity
	recipientLimits    map[protocol.ElementID]map[transport.ClientID]uint64
	mu                 sync.RWMutex
	players            map[transport.ClientID]*Player
	nextElementID      protocol.ElementID
	nextConnectionID   uint64
	vehicles           map[protocol.ElementID]Vehicle
	objects            map[protocol.ElementID]Object
	peds               map[protocol.ElementID]Ped
	pickups            map[protocol.ElementID]Pickup
	pickupOrder        []protocol.ElementID
	pickupContacts     map[transport.ClientID]map[protocol.ElementID]bool
	colShapes          map[protocol.ElementID]ColShape
	markers            map[protocol.ElementID]Marker
	startedResources   map[transport.ClientID]connectionResourceStarts
	elementData        map[protocol.ElementID]map[string]any
	elementVisibleTo   map[protocol.ElementID]map[transport.ClientID]bool
	elementSyncers     map[protocol.ElementID]transport.ClientID
	vehicleActions     map[transport.ClientID]vehicleAction
	dataSubscribers    map[protocol.ElementID]map[string]map[transport.ClientID]struct{}
	inWater            map[protocol.ElementID]bool
	latentEvents       map[uint64]*LatentEvent
	nextLatentHandle   uint64
	nextWorldElementID protocol.ElementID
	events             *EventRegistry
	input              *InputRegistry
	dispatcher         *dispatcher

	lifecycleMu            sync.Mutex
	lifecycle              lifecycleState
	runParent              context.Context
	runCancel              context.CancelFunc
	runDone                chan struct{}
	shutdownErr            error
	httpServer             *http.Server
	httpBind               string
	httpEnabled            bool
	handlers               *handlerSet
	resourceDir            string
	resourceStates         map[transport.ClientID]map[string]*resourceInstance
	desiredResources       map[string]bool
	resourceOverrides      map[transport.ClientID]map[string]bool
	resourceNextID         map[transport.ClientID]uint16
	nextResourceGeneration uint32
}

// newServer builds the protocol core after the public configuration and
// dependency options have been resolved.
func newServer(config ServerConfig, driver transport.Driver, resources *resource.Catalog, handler Handler, logger *slog.Logger) (*Engine, error) {
	if c := config.EventProcessing; c.Workers < 0 || c.Workers > 4096 || c.QueueCapacity < 0 || c.QueueCapacity > 1048576 {
		return nil, errors.New("invalid event processing limits")
	}
	config.processingDefaults()
	if config.Streaming.Workers < 0 || config.Streaming.Workers > 256 || config.Streaming.QueueCapacity < 0 || config.Streaming.QueueCapacity > 4096 {
		return nil, errors.New("server: invalid stream worker or queue limit")
	}
	if driver == nil {
		return nil, errors.New("server: transport driver is required")
	}
	profiles, err := config.Protocol.ResolveProfiles()
	if err != nil {
		return nil, err
	}
	config.Protocol.Profiles = append([]protocol.Profile(nil), profiles...)
	handshakeVersion, err := protocol.HandshakeBitStreamVersion(profiles)
	if err != nil {
		return nil, err
	}
	seenNetCodes := make(map[uint16]string, len(profiles))
	for _, profile := range profiles {
		if profile.Name == "" || profile.MinBitStreamVersion > profile.MaxBitStreamVersion {
			return nil, fmt.Errorf("server: invalid protocol profile %#v", profile)
		}
		if previous, duplicate := seenNetCodes[profile.NetCodeVersion]; duplicate {
			return nil, fmt.Errorf("server: profiles %q and %q use the same netcode %#x", previous, profile.Name, profile.NetCodeVersion)
		}
		seenNetCodes[profile.NetCodeVersion] = profile.Name
	}
	if config.Name == "" {
		config.Name = "MTA Newgen"
	}
	if config.HTTP.MaxConnections <= 0 {
		config.HTTP.MaxConnections = 4
	}
	if config.Voice.SampleRate > 3 || config.Voice.Quality > 15 {
		return nil, errors.New("server: voice sample rate or quality exceeds its protocol bit width")
	}
	if handler == nil {
		handler = NopHandler{}
	}
	if logger == nil {
		logger = slog.Default()
	}
	seenResources := make(map[string]struct{}, len(config.BootstrapResources))
	normalizedResources := make([]string, 0, len(config.BootstrapResources))
	for _, name := range config.BootstrapResources {
		name = strings.TrimSpace(name)
		if name == "" {
			return nil, errors.New("server: bootstrap resource name cannot be empty")
		}
		if _, duplicate := seenResources[name]; duplicate {
			return nil, fmt.Errorf("server: duplicate bootstrap resource %q", name)
		}
		seenResources[name] = struct{}{}
		if resources == nil {
			return nil, fmt.Errorf("server: bootstrap resource %q requested without a catalog", name)
		}
		if _, found := resources.ResourceByName(name); !found {
			return nil, fmt.Errorf("server: unknown bootstrap resource %q", name)
		}
		normalizedResources = append(normalizedResources, name)
	}
	config.BootstrapResources = normalizedResources
	server := &Engine{
		config: config, driver: driver, resources: resources, handler: handler, logger: logger,
		profiles: profiles, handshakeBitStreamVersion: handshakeVersion,
		players: make(map[transport.ClientID]*Player), nextElementID: 2,
		vehicles: make(map[protocol.ElementID]Vehicle), objects: make(map[protocol.ElementID]Object), peds: make(map[protocol.ElementID]Ped),
		pickups: make(map[protocol.ElementID]Pickup), colShapes: make(map[protocol.ElementID]ColShape),
		pickupContacts: make(map[transport.ClientID]map[protocol.ElementID]bool),
		markers:        make(map[protocol.ElementID]Marker), startedResources: make(map[transport.ClientID]connectionResourceStarts), elementData: make(map[protocol.ElementID]map[string]any),
		elementVisibleTo: make(map[protocol.ElementID]map[transport.ClientID]bool), elementSyncers: make(map[protocol.ElementID]transport.ClientID),
		vehicleActions:  make(map[transport.ClientID]vehicleAction),
		dataSubscribers: make(map[protocol.ElementID]map[string]map[transport.ClientID]struct{}),
		inWater:         make(map[protocol.ElementID]bool), latentEvents: make(map[uint64]*LatentEvent),
		nextWorldElementID: 65536, events: newEventRegistry(), input: newInputRegistry(), dispatcher: newDispatcher(),
	}
	server.groups = map[GroupID]Group{DefaultGroup: {ID: DefaultGroup, Name: "default"}}
	server.elementGroups = make(map[protocol.ElementID]GroupID)
	server.groupShares = make(map[protocol.ElementID]map[GroupID]bool)
	server.known = make(map[transport.ClientID]map[protocol.ElementID]streamEntity)
	server.recipientLimits = make(map[protocol.ElementID]map[transport.ClientID]uint64)
	server.events.server = server
	server.input.server = server
	if h, ok := handler.(*handlerSet); ok {
		server.handlers = h
	} else {
		server.handlers = &handlerSet{}
		_ = server.handlers.add(handler)
		server.handler = server.handlers
	}
	server.handlers.server = server
	server.resourceStates = make(map[transport.ClientID]map[string]*resourceInstance)
	server.desiredResources = make(map[string]bool)
	server.resourceOverrides = make(map[transport.ClientID]map[string]bool)
	server.resourceNextID = make(map[transport.ClientID]uint16)
	for _, name := range config.BootstrapResources {
		server.desiredResources[name] = true
	}
	return server, nil
}

func (s *Engine) runCore(ctx context.Context) error {
	if err := s.driver.Start(ctx); err != nil {
		return err
	}
	scope := s.newContext(ctx)
	if err := s.handler.OnServerStart(scope); err != nil {
		_ = s.driver.Stop()
		s.dispatcher.close()
		return err
	}
	s.logger.Info("MTA game server started", "address", fmt.Sprintf("%s:%d", s.config.BindIP, s.config.GamePort), "max_players", s.config.MaxPlayers)
	defer func() {
		s.handler.OnServerStop(WithoutCancel(scope))
		_ = s.driver.Stop()
		s.dispatcher.close()
	}()
	stopEncoding := s.startEncoders()
	defer stopEncoding()
	game, network := s.pools()
	defer s.flushDebug(time.Time{})
	defer game.stop()
	defer network.stop()
	stop := make(chan struct{})
	var timers sync.WaitGroup
	defer func() { close(stop); timers.Wait() }()
	periodic := func(fn func(time.Time)) {
		timers.Go(func() {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-stop:
					return
				case now := <-ticker.C:
					fn(now)
				}
			}
		})
	}
	periodic(s.flushDebug)
	periodic(func(now time.Time) { s.pulsePickups(scope, now) })
	periodic(func(time.Time) {
		s.streamMu.Lock()
		if s.streamRetry {
			if err := s.reconcileStreamsLocked(); err != nil {
				s.logger.Warn("stream retry failed", "error", err)
			}
		}
		s.streamMu.Unlock()
	})
	for {
		select {
		case <-ctx.Done():
			return nil
		case event, ok := <-s.driver.Events():
			if !ok {
				return errors.New("server: transport event stream closed")
			}
			s.publishInbound(event, PacketInboundReceived, false, nil)
			s.dispatch(scope, event, game, network)
		}
	}
}

func (s *Engine) Players() []Player {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Player, 0, len(s.players))
	for _, player := range s.players {
		result = append(result, clonePlayer(*player))
	}
	return result
}

func clonePlayer(player Player) Player {
	if player.Clothes != nil {
		player.Clothes = cloneMap(player.Clothes)
	}
	if player.AnnounceValues != nil {
		player.AnnounceValues = cloneMap(player.AnnounceValues)
	}
	return player
}

func cloneMap[K comparable, V any](source map[K]V) map[K]V {
	result := make(map[K]V, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func (s *Engine) Config() ServerConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := s.config
	result.Protocol.Profiles = append([]protocol.Profile(nil), result.Protocol.Profiles...)
	result.BootstrapResources = append([]string(nil), result.BootstrapResources...)
	return result
}

func (s *Engine) Profiles() []protocol.Profile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]protocol.Profile(nil), s.profiles...)
}

func (s *Engine) Events() *EventRegistry { return s.events }
func (s *Engine) Input() *InputRegistry  { return s.input }
func (s *Engine) SubscribePackets(buffer int) *PacketSubscription {
	return s.dispatcher.subscribePackets(buffer)
}
func (s *Engine) SubscribeSync(buffer int) *SyncSubscription {
	return s.dispatcher.subscribeSync(buffer)
}

func (s *Engine) SendRaw(player transport.ClientID, packet protocol.OutboundPacket) error {
	s.mu.RLock()
	connected := s.players[player]
	var wireVersion uint16
	if connected != nil {
		wireVersion = connected.WireVersion
	}
	s.mu.RUnlock()
	if connected == nil {
		return fmt.Errorf("server: unknown player %d", player)
	}
	return s.send(player, wireVersion, packet)
}

func (s *Engine) send(clientID transport.ClientID, wireVersion uint16, packet protocol.OutboundPacket) error {
	connectionID := uint64(0)
	s.mu.RLock()
	if player := s.players[clientID]; player != nil {
		connectionID = player.ConnectionID
	}
	s.mu.RUnlock()
	s.dispatcher.publishPacket(PacketObservation{Direction: PacketOutboundAttempt, ClientID: clientID, ConnectionID: connectionID, PacketID: packet.ID, Payload: packet.Payload, WireVersion: wireVersion, Priority: packet.Priority, Reliability: packet.Reliability})
	err := s.driver.Send(clientID, wireVersion, packet)
	s.dispatcher.publishPacket(PacketObservation{Direction: PacketOutboundResult, ClientID: clientID, ConnectionID: connectionID, PacketID: packet.ID, Payload: packet.Payload, WireVersion: wireVersion, Priority: packet.Priority, Reliability: packet.Reliability, Err: err})
	return err
}

func (s *Engine) publishInbound(event transport.Event, direction PacketDirection, handled bool, err error) {
	connectionID := uint64(0)
	s.mu.RLock()
	if player := s.players[event.ClientID]; player != nil {
		connectionID = player.ConnectionID
	}
	s.mu.RUnlock()
	s.dispatcher.publishPacket(PacketObservation{Direction: direction, ClientID: event.ClientID, ConnectionID: connectionID, PacketID: event.PacketID, Payload: event.Payload, Handled: handled, Err: err})
}

func cloneTransportEvent(event transport.Event) transport.Event {
	event.Payload = append([]byte(nil), event.Payload...)
	if event.Ping != nil {
		ping := *event.Ping
		event.Ping = &ping
	}
	return event
}

func (s *Engine) handle(ctx Context, event transport.Event) (bool, error) {
	if event.PacketID == protocol.PacketPlayerJoin {
		return true, s.handlePlayerJoin(event)
	}
	s.mu.RLock()
	player := s.players[event.ClientID]
	s.mu.RUnlock()
	if player == nil {
		return false, fmt.Errorf("packet arrived before PLAYER_JOIN")
	}
	if event.Ping != nil {
		s.mu.Lock()
		player.Ping = *event.Ping
		s.mu.Unlock()
	}
	switch event.PacketID {
	case protocol.PacketPlayerJoinData:
		return true, s.handleJoinData(player, event.Payload)
	case protocol.PacketRPC:
		return s.handleRPC(ctx, player, event)
	case protocol.PacketPlayerResourceStart:
		return true, s.handleResourceAck(ctx, player, event.Payload)
	case protocol.PacketPlayerBulletSync, protocol.PacketPedTask:
		s.mu.RLock()
		snapshot := clonePlayer(*player)
		s.mu.RUnlock()
		b, err := s.combat(snapshot, event, !ctx.relayed)
		if err == nil && event.PacketID == protocol.PacketPlayerBulletSync {
			if h, ok := s.handler.(PlayerWeaponFireHandler); ok {
				h.OnPlayerWeaponFire(ctx, snapshot, b)
			}
		}
		return true, err
	case protocol.PacketPlayerKeySync:
		return true, s.handlePlayerKeySync(ctx, player, event.Payload)
	case protocol.PacketPlayerPureSync:
		return true, s.handlePlayerPureSyncContext(ctx, player, event.Payload)
	case protocol.PacketPlayerVehiclePureSync:
		return true, s.handlePlayerVehiclePureSyncContext(ctx, player, event.Payload)
	case protocol.PacketVehicleInOut:
		return true, s.handleVehicleInOut(ctx, player, event.Payload)
	case protocol.PacketVehicleDamageSync:
		return true, s.handleVehicleDamageSync(player, event.Payload)
	case protocol.PacketPlayerWasted:
		return true, s.handlePlayerWasted(ctx, player, event.Payload)
	case protocol.PacketCommand:
		return true, s.handleCommand(ctx, player, event.Payload)
	case protocol.PacketPlayerQuit, protocol.PacketPlayerTimeout:
		return true, s.disconnectPlayer(ctx, event.ClientID, player, event.PacketID, nil)
	default:
		s.mu.RLock()
		copy := clonePlayer(*player)
		s.mu.RUnlock()
		s.handler.OnUnhandledPacket(ctx, copy, cloneTransportEvent(event))
		return false, nil
	}
}

func (s *Engine) handlePlayerWasted(ctx Context, player *Player, payload []byte) error {
	s.mu.RLock()
	state := player.State
	spawned := player.Spawned
	profile := player.profile
	s.mu.RUnlock()
	if state != StateJoined || !spawned {
		return fmt.Errorf("PLAYER_WASTED in state %s (spawned=%t)", state, spawned)
	}
	wasted, err := protocol.DecodePlayerWasted(profile, payload)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if player.State != StateJoined || !player.Spawned {
		s.mu.Unlock()
		return nil
	}
	player.Spawned = false
	player.Health = 0
	player.SyncTimeContext = nextTimeContext(player.SyncTimeContext)
	player.Position = wasted.Position
	player.pureSyncCount = 0
	copy := clonePlayer(*player)
	s.mu.Unlock()
	s.streamMu.Lock()
	s.mu.RLock()
	targets := s.spatialTargetsLocked(copy.ElementID, nil, true)
	killers := make(map[transport.ClientID]protocol.ElementID, len(targets))
	for _, target := range targets {
		killers[target.ID] = protocol.InvalidElementID
		if s.knownLocked(target.ID, wasted.Killer) {
			killers[target.ID] = wasted.Killer
		}
	}
	s.mu.RUnlock()
	var failures []error
	for _, target := range targets {
		outgoing := wasted
		outgoing.Killer = killers[target.ID]
		packet, encodeErr := protocol.EncodePlayerWasted(copy.ElementID, copy.SyncTimeContext, outgoing)
		if encodeErr == nil {
			encodeErr = s.send(target.ID, target.WireVersion, packet)
		}
		if encodeErr != nil {
			failures = append(failures, encodeErr)
		}
	}
	s.streamMu.Unlock()
	err = errors.Join(failures...)
	s.handler.OnPlayerWasted(ctx, copy, wasted)
	return err
}

func (s *Engine) handleCommand(ctx Context, player *Player, payload []byte) error {
	s.mu.RLock()
	copy := clonePlayer(*player)
	s.mu.RUnlock()
	if copy.State != StateJoined {
		return fmt.Errorf("COMMAND in state %s", copy.State)
	}
	command, err := protocol.DecodeCommand(payload)
	if err != nil {
		return err
	}
	event := &CommandEvent{Context: ctx, Player: copy, Command: command}
	s.input.Execute(ctx, event)
	s.handler.OnPlayerCommand(event)
	if event.Cancelled || event.Handled || !strings.EqualFold(command.Name, "say") {
		return nil
	}
	if command.Arguments == "" {
		return fmt.Errorf("server: chat message is empty")
	}
	options := ChatOptions{
		Text: fmt.Sprintf("%s: #EBDDB2%s", copy.Nickname, command.Arguments),
		Red:  255, Green: 255, Blue: 255, ColorCoded: true,
		SourceElement: &copy.ElementID, MessageType: protocol.ChatMessageGroup,
		Scope: ChatScopeGroup, GroupID: copy.GroupID,
	}
	chat := &PlayerChatEvent{Context: ctx, Player: copy, Options: options}
	if h, ok := s.handler.(PlayerChatHandler); ok {
		h.OnPlayerChat(chat)
	}
	if chat.Cancelled {
		return nil
	}
	chat.Options.Scope = ChatScopeGroup
	chat.Options.GroupID = copy.GroupID
	chat.Options.SourceElement = &copy.ElementID
	s.mu.RLock()
	recipients := make([]Player, 0)
	for _, p := range s.players {
		if p.State == StateJoined && p.GroupID == copy.GroupID {
			recipients = append(recipients, *p)
		}
	}
	s.mu.RUnlock()
	sent, sendErr := s.deliverChat(chat.Options, recipients)
	if h, ok := s.handler.(ChatMessageHandler); ok {
		h.OnChatMessage(&ChatMessageEvent{Context: ctx, Player: copy, Options: chat.Options, Recipients: sent, Err: sendErr, Error: sendErr})
	}
	return sendErr
}

func (s *Engine) handlePlayerPureSyncContext(ctx Context, player *Player, payload []byte) error {
	s.mu.RLock()
	state := player.State
	spawned := player.Spawned
	profile := player.profile
	wireVersion := player.WireVersion
	expectedContext := player.SyncTimeContext
	inVehicle := validElementRef(player.OccupiedVehicle)
	s.mu.RUnlock()
	if state != StateJoined || !spawned || inVehicle {
		// Sequenced movement can arrive during loading and after death. It
		// cannot update authoritative state until the player is spawned.
		return nil
	}
	if len(payload) > 0 && payload[0] != expectedContext {
		return nil
	}

	sync, err := protocol.DecodePlayerMovement(profile, wireVersion, payload)
	if err != nil {
		return err
	}
	// This is how CPlayer::CanUpdateSync rejects delayed packets from before a
	// spawn/time-context change. They are expected on a sequenced channel.
	if sync.TimeContext != expectedContext {
		return nil
	}

	s.mu.Lock()
	// Recheck under the write lock in case game logic respawned the player while
	// this packet was being decoded.
	if (ctx.source != nil && !sameSource(player, *ctx.source)) || s.players[player.ID] != player || player.State != StateJoined || !player.Spawned || validElementRef(player.OccupiedVehicle) || player.SyncTimeContext != sync.TimeContext {
		s.mu.Unlock()
		return nil
	}
	previous := clonePlayer(*player)
	player.keysAwaitingPureSync = false
	s.normalizeMovementLocked(player, &sync)
	player.Position = sync.Position
	player.Rotation = sync.Rotation
	player.Health = sync.Health
	player.Armor = sync.Armor
	player.OnGround = sync.Flags&2 != 0
	player.Ducked = sync.Flags&8 != 0
	player.Choking = sync.Flags&64 != 0
	player.WearingJetpack = sync.Flags&4 != 0
	player.lastOnFoot = sync
	player.pureSyncCount++
	sendReturn := player.pureSyncCount%4 == 0
	clientID := player.ID
	current := clonePlayer(*player)
	s.mu.Unlock()
	accepted := cloneAcceptedSync(AcceptedSync{PreviousPlayer: previous, Player: current, OnFoot: &sync})
	s.dispatcher.publishSync(accepted)
	s.handler.OnPlayerSync(ctx, accepted)
	s.checkPickupContacts(ctx, clientID)
	var relayErr error
	if !ctx.relayed {
		relayErr = s.replicateMovement(current, sync)
	}

	if !sendReturn {
		return relayErr
	}
	packet, err := protocol.EncodeReturnSyncOnFoot(profile, sync.Position)
	if err != nil {
		return errors.Join(relayErr, err)
	}
	return errors.Join(relayErr, s.send(clientID, wireVersion, packet))
}

func (s *Engine) handlePlayerJoin(event transport.Event) error {
	s.mu.Lock()
	if _, exists := s.players[event.ClientID]; exists {
		s.mu.Unlock()
		return fmt.Errorf("duplicate PLAYER_JOIN")
	}
	if s.nextElementID >= 4096 {
		s.mu.Unlock()
		return fmt.Errorf("player element ID pool exhausted")
	}
	if s.nextConnectionID == ^uint64(0) {
		s.mu.Unlock()
		return fmt.Errorf("connection lifetime ID pool exhausted")
	}
	player := &Player{
		ID: event.ClientID, ElementID: s.nextElementID,
		State: StateWaitingJoinData, WireVersion: s.handshakeBitStreamVersion,
		SyncTimeContext: 1, Gravity: 0.008, Health: 100, FightingStyle: 15, OnGround: true,
		OccupiedVehicle: protocol.InvalidElementID, ContactElement: protocol.InvalidElementID, TargetElement: protocol.InvalidElementID,
		TeamID: protocol.InvalidElementID, BlurLevel: 36,
	}
	s.nextConnectionID++
	player.ConnectionID = s.nextConnectionID
	s.nextElementID++
	s.players[event.ClientID] = player
	s.mu.Unlock()
	s.logger.Info("client transport connected", "client", uint64(event.ClientID), "handshake_bitstream", fmt.Sprintf("%#x", s.handshakeBitStreamVersion))
	packet, err := protocol.EncodeModName(s.handshakeBitStreamVersion, "deathmatch")
	if err != nil {
		return err
	}
	return s.send(event.ClientID, 0, packet)
}

func (s *Engine) handleJoinData(player *Player, payload []byte) error {
	s.mu.RLock()
	state := player.State
	s.mu.RUnlock()
	if state != StateWaitingJoinData {
		return fmt.Errorf("JOINDATA in state %s", state)
	}
	join, err := protocol.DecodeJoinData(payload)
	if err != nil {
		return err
	}
	profile, supported := protocol.MatchProfile(s.profiles, join.NetVersion)
	if !supported {
		return fmt.Errorf("unsupported client netcode %#x", join.NetVersion)
	}
	if join.BitStreamVersion < profile.MinBitStreamVersion {
		return fmt.Errorf("client bitstream version %#x is below %s minimum %#x", join.BitStreamVersion, profile.Name, profile.MinBitStreamVersion)
	}
	if strings.TrimSpace(join.Nickname) == "" {
		return errors.New("empty nickname")
	}
	if s.config.Password != "" {
		expected := md5.Sum([]byte(s.config.Password))
		if subtle.ConstantTimeCompare(expected[:], join.PasswordMD5[:]) != 1 {
			return errors.New("invalid server password")
		}
	}
	info, infoErr := s.driver.ClientInfo(player.ID)
	if infoErr != nil {
		s.logger.Warn("native client metadata unavailable", "client", uint64(player.ID), "error", infoErr)
	}
	serial := info.Serial
	if serial == "" {
		serial = join.SerialUser
	}
	clientVersion := info.Version
	if clientVersion == "" || profile.Codec == protocol.CodecNeon202608 {
		clientVersion = join.PlayerVersion
	}
	wireVersion := profile.Negotiate(join.BitStreamVersion, s.handshakeBitStreamVersion)
	if err := s.driver.SetClientBitStreamVersion(player.ID, join.BitStreamVersion); err != nil {
		return err
	}
	serverVersion := s.config.Protocol.ServerVersion
	if serverVersion == "" {
		serverVersion = profile.ServerVersion
	}
	packet, err := protocol.EncodeJoinComplete(s.config.WelcomeMessage, serverVersion)
	if err != nil {
		return err
	}
	if err := s.send(player.ID, wireVersion, packet); err != nil {
		return err
	}
	s.mu.Lock()
	player.Nickname = join.Nickname
	player.ProtocolProfile = profile.Name
	player.profile = profile
	player.Serial = serial
	player.IP = info.IP
	player.ClientVersion = clientVersion
	player.BitStreamVersion = join.BitStreamVersion
	player.WireVersion = wireVersion
	player.State = StateWaitingGameLoaded
	s.mu.Unlock()
	s.logger.Info("client protocol selected", "client", uint64(player.ID), "profile", profile.Name, "netcode", fmt.Sprintf("%#x", join.NetVersion), "client_bitstream", fmt.Sprintf("%#x", join.BitStreamVersion), "wire_bitstream", fmt.Sprintf("%#x", wireVersion))
	return nil
}

func (s *Engine) handleRPC(ctx Context, player *Player, event transport.Event) (bool, error) {
	function, err := protocol.DecodeRPCFunction(event.Payload)
	if err != nil {
		return true, err
	}
	switch function {
	case protocol.RPCPlayerInGame:
		s.mu.RLock()
		copy := clonePlayer(*player)
		s.mu.RUnlock()
		if copy.State != StateWaitingGameLoaded {
			return true, fmt.Errorf("PLAYER_INGAME_NOTICE in state %s", copy.State)
		}
		packet, encodeErr := protocol.EncodeJoinedGameForProfile(copy.profile, protocol.JoinedGame{
			PlayerID: copy.ElementID, RootID: RootElementID,
			EnableClientChecks: s.config.Protocol.EnableClientChecks,
			VoiceEnabled:       s.config.Voice.Enabled, VoiceSampleRate: s.config.Voice.SampleRate,
			VoiceQuality: s.config.Voice.Quality, VoiceBitrate: s.config.Voice.Bitrate,
			HTTPMaxConnections: s.config.HTTP.MaxConnections, HTTPDownloadType: 1,
			HTTPPort: s.config.HTTP.PublicPort, ServerName: s.config.Name, BitStreamVersion: copy.WireVersion,
		})
		if encodeErr != nil {
			return true, encodeErr
		}
		if err := s.send(copy.ID, copy.WireVersion, packet); err != nil {
			return true, err
		}
		s.mu.Lock()
		player.State = StateWaitingInitialData
		s.mu.Unlock()
		return true, nil
	case protocol.RPCInitialData:
		s.mu.RLock()
		copy := clonePlayer(*player)
		s.mu.RUnlock()
		if copy.State != StateWaitingInitialData {
			return true, fmt.Errorf("INITIAL_DATA_STREAM in state %s", copy.State)
		}
		if err := s.sendInitialResources(copy); err != nil {
			return true, err
		}

		s.mu.Lock()
		player.State = StateJoined
		copy = *player
		s.mu.Unlock()
		s.handler.OnPlayerJoin(ctx, copy)
		if err := s.reconcileStreams(); err != nil {
			return true, err
		}
		return true, nil
	default:
		s.mu.RLock()
		copy := clonePlayer(*player)
		s.mu.RUnlock()
		s.handler.OnUnhandledPacket(ctx, copy, cloneTransportEvent(event))
		return false, nil
	}
}

// Retained for bootstrap tests; all initial entities use the same reconciler.
func (s *Engine) sendInitialPickups(player Player) error { return s.reconcileStreams() }

func (s *Engine) sendInitialResources(player Player) error {
	s.mu.RLock()
	names := make([]string, 0, len(s.desiredResources))
	for name, wanted := range s.desiredResources {
		if override, ok := s.resourceOverrides[player.ID][name]; ok {
			wanted = override
		}
		if wanted {
			names = append(names, name)
		}
	}
	s.mu.RUnlock()
	sort.Strings(names)
	for _, name := range names {
		s.startResourceInstance(player.ID, name, newResourceOperation([]transport.ClientID{player.ID}))
	}
	return nil
}

func (s *Engine) handleResourceAck(ctx Context, player *Player, payload []byte) error {
	s.mu.RLock()
	copy := clonePlayer(*player)
	s.mu.RUnlock()
	if copy.State != StateJoined {
		return fmt.Errorf("resource acknowledgement in state %s", copy.State)
	}
	ack, err := protocol.DecodeResourceAck(payload)
	if err != nil {
		return err
	}

	s.mu.Lock()
	var instance *resourceInstance
	for _, candidate := range s.resourceStates[player.ID] {
		if candidate.item.NetID == ack.NetID {
			instance = candidate
			break
		}
	}
	requested := instance != nil && !instance.ready
	generation := uint32(0)
	if instance != nil {
		generation = instance.generation
	}
	if requested && (copy.profile.Codec != protocol.CodecNeon202608 || (ack.Generation != nil && *ack.Generation == generation)) {
		instance.ready = true
	}
	s.mu.Unlock()
	if !requested {
		return fmt.Errorf("resource %d acknowledgement was not requested for connection %d", ack.NetID, copy.ConnectionID)
	}
	if copy.profile.Codec == protocol.CodecNeon202608 {
		if ack.Generation == nil {
			return fmt.Errorf("Neon resource %d acknowledgement has no start counter", ack.NetID)
		}
		if *ack.Generation != generation {
			return fmt.Errorf("Neon resource %d acknowledgement counter %d does not match %d", ack.NetID, *ack.Generation, generation)
		}
	}
	instance.operation.finish(player.ID, true, nil)
	s.handler.OnResourceReady(ctx, copy, instance.item)
	return nil
}

func (s *Engine) KickPlayer(ctx Context, id transport.ClientID, args ...string) error {
	responsible, reason := "Console", ""
	switch len(args) {
	case 0:
	case 1:
		reason = args[0]
	case 2:
		responsible, reason = args[0], args[1]
	default:
		return fmt.Errorf("kick expects at most two strings")
	}
	packet, err := protocol.EncodePlayerKick(responsible, reason)
	if err != nil {
		return err
	}
	return s.disconnectPlayer(ctx, id, nil, protocol.PacketServerDisconnected, &packet)
}

func (s *Engine) disconnectPlayer(ctx Context, id transport.ClientID, expected *Player, cause protocol.PacketID, packet *protocol.OutboundPacket) error {
	s.streamMu.Lock()
	s.mu.Lock()
	player := s.players[id]
	if player == nil || (expected != nil && player != expected) {
		s.mu.Unlock()
		s.streamMu.Unlock()
		return fmt.Errorf("player %d is no longer connected", id)
	}
	var kicked protocol.ElementID
	if packet != nil {
		kicked = player.ElementID
		version := player.WireVersion
		s.mu.Unlock()
		if err := s.send(id, version, *packet); err != nil {
			s.streamMu.Unlock()
			return err
		}
		s.mu.Lock()
		if s.players[id] != player {
			s.mu.Unlock()
			s.streamMu.Unlock()
			return fmt.Errorf("player %d connection changed", id)
		}
	}
	copy := clonePlayer(*player)
	delete(s.players, id)
	delete(s.known, id)
	delete(s.elementGroups, copy.ElementID)
	delete(s.groupShares, copy.ElementID)
	delete(s.elementVisibleTo, copy.ElementID)
	for _, visibility := range s.elementVisibleTo {
		delete(visibility, id)
	}
	for _, limits := range s.recipientLimits {
		delete(limits, id)
	}
	delete(s.vehicleActions, id)
	delete(s.startedResources, id)
	delete(s.resourceStates, id)
	delete(s.resourceOverrides, id)
	delete(s.resourceNextID, id)
	delete(s.pickupContacts, id)
	s.mu.Unlock()
	streamErr := s.reconcileRemovalLocked(kicked)
	s.streamMu.Unlock()
	s.input.cleanup(id)
	s.handler.OnPlayerDisconnect(ctx, copy, cause)
	return streamErr
}

func (s *Engine) normalizeMovementLocked(player *Player, sync *protocol.PlayerPureSync) {
	if sync.Flags&(1<<5) != 0 {
		if s.spatialVisibleLocked(sync.Contact, player) && s.knownLocked(player.ID, sync.Contact) {
			if v, ok := s.vehicles[sync.Contact]; ok {
				sync.Position.X += v.Position.X
				sync.Position.Y += v.Position.Y
				sync.Position.Z += v.Position.Z
			} else {
				sync.Position = player.Position
			}
		} else {
			sync.Position = player.Position
		}
		// Relay absolute coordinates, avoiding a cross-group contact reference.
		sync.Flags &^= 1 << 5
		sync.Contact = protocol.InvalidElementID
	}
	if sync.WeaponSlot > 0 && player.Weapons[sync.WeaponSlot].Type != sync.WeaponType {
		sync.Flags &^= 1 << 9
		sync.WeaponSlot = 0
	}
}
