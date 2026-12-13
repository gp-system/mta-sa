package player

import (
	"time"

	"github.com/gp-system/mta-sa/internal/engine"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type SpawnOptions = server.SpawnOptions
type FadeOptions = server.FadeOptions

// MTA HUD component names accepted by SetHudComponentVisible.
const (
	HUDAmmo           = "ammo"
	HUDWeapon         = "weapon"
	HUDHealth         = "health"
	HUDBreath         = "breath"
	HUDArmour         = "armour"
	HUDMoney          = "money"
	HUDVehicleName    = "vehicle_name"
	HUDAreaName       = "area_name"
	HUDRadar          = "radar"
	HUDRadarMap       = "radar_map"
	HUDRadarBlips     = "radar_blips"
	HUDRadarAltimeter = "radar_altimeter"
	HUDClock          = "clock"
	HUDRadio          = "radio"
	HUDWanted         = "wanted"
	HUDCrosshair      = "crosshair"
	HUDAll            = "all"
)

func All(ctx server.Context) []server.Player   { return engine.MustFromContext(ctx).Players() }
func Alive(ctx server.Context) []server.Player { return engine.MustFromContext(ctx).GetAlivePlayers() }
func Dead(ctx server.Context) []server.Player  { return engine.MustFromContext(ctx).GetDeadPlayers() }
func Count(ctx server.Context) int             { return engine.MustFromContext(ctx).GetPlayerCount() }
func IP(ctx server.Context, id transport.ClientID) (string, bool) {
	return engine.MustFromContext(ctx).GetPlayerIP(id)
}
func Version(ctx server.Context, id transport.ClientID) (string, bool) {
	return engine.MustFromContext(ctx).GetPlayerVersion(id)
}
func IdleTime(ctx server.Context, id transport.ClientID) (time.Duration, bool) {
	return engine.MustFromContext(ctx).GetPlayerIdleTime(id)
}
func Random(ctx server.Context) (server.Player, bool) {
	return engine.MustFromContext(ctx).GetRandomPlayer()
}
func AnnounceValue(ctx server.Context, id transport.ClientID, key string) (string, bool) {
	return engine.MustFromContext(ctx).GetPlayerAnnounceValue(id, key)
}
func SetAnnounceValue(ctx server.Context, id transport.ClientID, key, value string) error {
	return engine.MustFromContext(ctx).SetPlayerAnnounceValue(id, key, value)
}
func IsMuted(ctx server.Context, id transport.ClientID) bool {
	return engine.MustFromContext(ctx).IsPlayerMuted(id)
}
func SetMuted(ctx server.Context, id transport.ClientID, muted bool) error {
	return engine.MustFromContext(ctx).SetPlayerMuted(id, muted)
}
func SetScriptDebugLevel(ctx server.Context, id transport.ClientID, level int) error {
	return engine.MustFromContext(ctx).SetPlayerScriptDebugLevel(id, level)
}
func SetTeam(ctx server.Context, id transport.ClientID, team protocol.ElementID) error {
	return engine.MustFromContext(ctx).SetPlayerTeam(id, team)
}
func SetName(ctx server.Context, id transport.ClientID, name string) error {
	return engine.MustFromContext(ctx).SetPlayerName(id, name)
}
func SetWantedLevel(ctx server.Context, id transport.ClientID, level byte) error {
	return engine.MustFromContext(ctx).SetPlayerWantedLevel(id, level)
}
func SetBlurLevel(ctx server.Context, id transport.ClientID, level byte) error {
	return engine.MustFromContext(ctx).SetPlayerBlurLevel(id, level)
}
func SetHudComponentVisible(ctx server.Context, id transport.ClientID, component string, visible bool) error {
	return engine.MustFromContext(ctx).SetPlayerHudComponentVisible(id, component, visible)
}
func Redirect(ctx server.Context, id transport.ClientID, host string, port uint16, password string) error {
	return engine.MustFromContext(ctx).RedirectPlayer(id, host, port, password)
}
func ResendACInfo(ctx server.Context, id transport.ClientID) error {
	return engine.MustFromContext(ctx).ResendPlayerACInfo(id)
}
func ResendModInfo(ctx server.Context, id transport.ClientID) error {
	return engine.MustFromContext(ctx).ResendPlayerModInfo(id)
}
func SetVoiceBroadcastTo(ctx server.Context, id transport.ClientID, targets []transport.ClientID) error {
	return engine.MustFromContext(ctx).SetPlayerVoiceBroadcastTo(id, targets)
}
func SetVoiceIgnoreFrom(ctx server.Context, id transport.ClientID, sources []transport.ClientID) error {
	return engine.MustFromContext(ctx).SetPlayerVoiceIgnoreFrom(id, sources)
}
func TakeScreenShot(ctx server.Context, id transport.ClientID, width, height int, tag string) error {
	return engine.MustFromContext(ctx).TakePlayerScreenShot(id, width, height, tag)
}
func Spawn(ctx server.Context, id transport.ClientID, opts SpawnOptions) error {
	return engine.MustFromContext(ctx).SpawnPlayer(ctx, id, opts)
}

// Public lists joined players globally, without private or spatial fields.
func Public(ctx server.Context) []server.PublicPlayer {
	return engine.MustFromContext(ctx).PublicPlayers()
}

// Kick removes a player. Pass no arguments, a reason, or a responsible name and reason.
// The default responsible name is Console.
func Kick(ctx server.Context, id transport.ClientID, args ...string) error {
	return engine.MustFromContext(ctx).KickPlayer(ctx, id, args...)
}

func ScriptDebugLevel(ctx server.Context, id transport.ClientID) (int, bool) {
	return engine.MustFromContext(ctx).GetPlayerScriptDebugLevel(id)
}
