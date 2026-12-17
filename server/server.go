// Package server exposes the control plane for an MTA server instance.
// Gameplay state and operations are available through pkg/api facades only.
package server

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/transport"
)

type Server struct {
	engine *engine.Engine
}

func New(options ...Option) (*Server, error) {
	core, err := engine.New(options...)
	if err != nil {
		return nil, err
	}
	return &Server{engine: core}, nil
}

// NewWithDependencies is the migration bridge for embedders which construct
// transport and resource dependencies themselves.
func NewWithDependencies(config ServerConfig, driver transport.Driver, catalog *resource.Catalog, handler Handler, logger *slog.Logger) (*Server, error) {
	core, err := engine.NewWithDependencies(config, driver, catalog, handler, logger)
	if err != nil {
		return nil, err
	}
	return &Server{engine: core}, nil
}

func (s *Server) Config() ServerConfig                { return s.engine.Config() }
func (s *Server) Profiles() []protocol.Profile        { return s.engine.Profiles() }
func (s *Server) RegisterHandler(handler any) error   { return s.engine.RegisterHandler(handler) }
func (s *Server) HTTPHandler() http.Handler           { return s.engine.HTTPHandler() }
func (s *Server) Run() error                          { return s.engine.Run() }
func (s *Server) RequestShutdown() error              { return s.engine.RequestShutdown() }
func (s *Server) Shutdown(ctx context.Context) error  { return s.engine.Shutdown(ctx) }
func (s *Server) SetName(v string) error              { return s.engine.SetName(v) }
func (s *Server) SetWelcomeMessage(v string) error    { return s.engine.SetWelcomeMessage(v) }
func (s *Server) SetPassword(v string) error          { return s.engine.SetPassword(v) }
func (s *Server) SetVoice(v VoiceConfig) error        { return s.engine.SetVoice(v) }
func (s *Server) SetResourceDirectory(v string) error { return s.engine.SetResourceDirectory(v) }
func (s *Server) SetGamePort(v uint16) error          { return s.engine.SetGamePort(v) }
func (s *Server) SetMaxPlayers(v uint32) error        { return s.engine.SetMaxPlayers(v) }
func (s *Server) SetLogger(v *slog.Logger) error      { return s.engine.SetLogger(v) }
func (s *Server) SetHTTPServer(v *http.Server) error  { return s.engine.SetHTTPServer(v) }
func (s *Server) SetBindIP(v string) error            { return s.engine.SetBindIP(v) }
func (s *Server) SetHTTPBind(v string) error          { return s.engine.SetHTTPBind(v) }
func (s *Server) SetHTTPPublicPort(v uint16) error    { return s.engine.SetHTTPPublicPort(v) }
func (s *Server) SetHTTPMode(v HTTPMode) error        { return s.engine.SetHTTPMode(v) }

type Context = engine.Context
type Option = engine.Option
type ServerConfig = engine.ServerConfig
type ProtocolConfig = engine.ProtocolConfig
type HTTPConfig = engine.HTTPConfig
type VoiceConfig = engine.VoiceConfig
type HTTPMode = engine.HTTPMode
type LifecycleError = engine.LifecycleError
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
type NopHandler = engine.NopHandler
type ServerStartHandler = engine.ServerStartHandler
type ServerStopHandler = engine.ServerStopHandler
type PlayerJoinHandler = engine.PlayerJoinHandler
type PlayerSpawnHandler = engine.PlayerSpawnHandler
type PlayerWastedHandler = engine.PlayerWastedHandler
type PlayerSyncHandler = engine.PlayerSyncHandler
type ResourceReadyHandler = engine.ResourceReadyHandler
type PlayerCommandHandler = engine.PlayerCommandHandler
type PlayerChatHandler = engine.PlayerChatHandler
type ChatMessageHandler = engine.ChatMessageHandler
type UnhandledPacketHandler = engine.UnhandledPacketHandler
type PlayerDisconnectHandler = engine.PlayerDisconnectHandler

type ConnectionState = engine.ConnectionState
type Player = engine.Player
type SpawnOptions = engine.SpawnOptions
type FadeOptions = engine.FadeOptions
type ChatOptions = engine.ChatOptions
type ChatScope = engine.ChatScope
type PlayerChatEvent = engine.PlayerChatEvent
type ChatMessageEvent = engine.ChatMessageEvent
type Ped = engine.Ped
type PedAnimation = engine.PedAnimation
type PedClothes = engine.PedClothes
type GiveWeaponOptions = engine.GiveWeaponOptions
type PickupType = engine.PickupType
type Pickup = engine.Pickup
type PickupOptions = engine.PickupOptions
type PickupEvent = engine.PickupEvent
type PickupHandler = engine.PickupHandler
type Vehicle = engine.Vehicle
type VehicleOptions = engine.VehicleOptions
type WeaponState = engine.WeaponState
type Object = engine.Object
type ColShape = engine.ColShape
type ColShapeType = engine.ColShapeType
type Marker = engine.Marker
type MarkerType = engine.MarkerType
type MarkerTargetArrowProperties = engine.MarkerTargetArrowProperties
type ExplosionOptions = engine.ExplosionOptions
type ElementType = engine.ElementType
type ElementDataChange = engine.ElementDataChange
type ElementDataRemove = engine.ElementDataRemove
type LatentEvent = engine.LatentEvent
type CustomEvent = engine.CustomEvent
type CustomEventHandler = engine.CustomEventHandler
type HandlerToken = engine.HandlerToken
type CommandEvent = engine.CommandEvent
type CommandHandler = engine.CommandHandler
type CommandHandlerFunc = engine.CommandHandlerFunc
type KeyEvent = engine.KeyEvent
type KeyHandler = engine.KeyHandler
type PacketDirection = engine.PacketDirection
type PacketObservation = engine.PacketObservation
type AcceptedSync = engine.AcceptedSync
type PacketSubscription = engine.PacketSubscription
type SyncSubscription = engine.SyncSubscription
type ResourceSnapshot = engine.ResourceSnapshot
type ResourceRefreshResult = engine.ResourceRefreshResult
type ResourceTargetResult = engine.ResourceTargetResult
type ResourceOperation = engine.ResourceOperation
type ErrUnknownPlayer = engine.ErrUnknownPlayer
type ErrClientCodecNotImplemented = engine.ErrClientCodecNotImplemented

const (
	HTTPManaged             = engine.HTTPManaged
	HTTPExternal            = engine.HTTPExternal
	StateWaitingJoinData    = engine.StateWaitingJoinData
	StateWaitingGameLoaded  = engine.StateWaitingGameLoaded
	StateWaitingInitialData = engine.StateWaitingInitialData
	StateJoined             = engine.StateJoined
	PickupHealth            = engine.PickupHealth
	PickupArmor             = engine.PickupArmor
	PickupWeapon            = engine.PickupWeapon
	PickupCustom            = engine.PickupCustom
	ElementRoot             = engine.ElementRoot
	ElementPlayer           = engine.ElementPlayer
	ElementVehicle          = engine.ElementVehicle
	ElementObject           = engine.ElementObject
	ElementColShape         = engine.ElementColShape
	ElementMarker           = engine.ElementMarker
	ElementPickup           = engine.ElementPickup
	MarkerCheckpoint        = engine.MarkerCheckpoint
	MarkerRing              = engine.MarkerRing
	MarkerCylinder          = engine.MarkerCylinder
	MarkerArrow             = engine.MarkerArrow
	MarkerCorona            = engine.MarkerCorona
	PacketInboundReceived   = engine.PacketInboundReceived
	PacketInboundProcessed  = engine.PacketInboundProcessed
	PacketOutboundAttempt   = engine.PacketOutboundAttempt
	PacketOutboundResult    = engine.PacketOutboundResult
	RootElementID           = engine.RootElementID
)

var (
	ErrServerRunning       = engine.ErrServerRunning
	ErrServerStopped       = engine.ErrServerStopped
	ErrInvalidContext      = engine.ErrInvalidContext
	WithTransport          = engine.WithTransport
	WithResourceCatalog    = engine.WithResourceCatalog
	WithName               = engine.WithName
	WithBindIP             = engine.WithBindIP
	WithGamePort           = engine.WithGamePort
	WithMaxPlayers         = engine.WithMaxPlayers
	WithWelcomeMessage     = engine.WithWelcomeMessage
	WithPassword           = engine.WithPassword
	WithVoice              = engine.WithVoice
	WithLogger             = engine.WithLogger
	WithHTTPBind           = engine.WithHTTPBind
	WithHTTPPublicPort     = engine.WithHTTPPublicPort
	WithHTTPMode           = engine.WithHTTPMode
	WithHTTPServer         = engine.WithHTTPServer
	WithResourceDirectory  = engine.WithResourceDirectory
	WithBootstrapResources = engine.WithBootstrapResources
	WithCancel             = engine.WithCancel
	WithDeadline           = engine.WithDeadline
	WithTimeout            = engine.WithTimeout
	WithoutCancel          = engine.WithoutCancel
	GetValidPedModels      = engine.GetValidPedModels
	IsValidPedModel        = engine.IsValidPedModel
	WeaponSlot             = engine.WeaponSlot
	ZoneName               = engine.ZoneName
)

var _ context.Context = Context{}

type GroupID = engine.GroupID
type Group = engine.Group
type GroupOptions = engine.GroupOptions
type PublicPlayer = engine.PublicPlayer

const DefaultGroup = engine.DefaultGroup
const (
	ChatScopeGlobal = engine.ChatScopeGlobal
	ChatScopeGroup  = engine.ChatScopeGroup
)

var ErrGroupNotEmpty = engine.ErrGroupNotEmpty

type StreamConfig = engine.StreamConfig
type StreamStats = engine.StreamStats

var WithStreaming = engine.WithStreaming

// HotRestartConfig enables hot restarts for development only.
// Game state and events may be lost during restarts.
// An active worker receives OnServerStop on graceful gateway shutdown.
// Restarting the worker calls OnServerSuspend instead.
type HotRestartConfig = engine.HotRestartConfig
type HotRestartHandler = engine.HotRestartHandler
type Gateway = engine.Gateway

var WithHotRestart = engine.WithHotRestart

type VehicleStartExitEvent = engine.VehicleStartExitEvent

type EventProcessingConfig = engine.EventProcessingConfig

var WithEventProcessing = engine.WithEventProcessing
var ErrServerNotRunning = engine.ErrServerNotRunning

func (s *Server) Context() (Context, error) { return s.engine.Context() }
