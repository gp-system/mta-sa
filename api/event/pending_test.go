package event

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/gp-system/mta-sa/server"
)

func checkPending(t *testing.T, ctx server.Context) {
	t.Helper()
	pending := map[string]any{
		"onResourcePreStart":                  OnResourcePreStart,
		"onResourceStart":                     OnResourceStart,
		"onResourceStop":                      OnResourceStop,
		"onResourceStateChange":               OnResourceStateChange,
		"onResourceLoadStateChange":           OnResourceLoadStateChange,
		"onMarkerHit":                         OnMarkerHit,
		"onMarkerLeave":                       OnMarkerLeave,
		"onPlayerVoiceStart":                  OnPlayerVoiceStart,
		"onPlayerVoiceStop":                   OnPlayerVoiceStop,
		"onPlayerConnect":                     OnPlayerConnect,
		"onPlayerDamage":                      OnPlayerDamage,
		"onPlayerVehicleEnter":                OnPlayerVehicleEnter,
		"onPlayerVehicleExit":                 OnPlayerVehicleExit,
		"onPlayerTarget":                      OnPlayerTarget,
		"onPlayerWeaponSwitch":                OnPlayerWeaponSwitch,
		"onPlayerWeaponReload":                OnPlayerWeaponReload,
		"onPlayerMarkerHit":                   OnPlayerMarkerHit,
		"onPlayerMarkerLeave":                 OnPlayerMarkerLeave,
		"onPlayerPickupHit":                   OnPlayerPickupHit,
		"onPlayerPickupLeave":                 OnPlayerPickupLeave,
		"onPlayerPickupUse":                   OnPlayerPickupUse,
		"onPlayerClick":                       OnPlayerClick,
		"onPlayerContact":                     OnPlayerContact,
		"onPlayerBan":                         OnPlayerBan,
		"onPlayerLogin":                       OnPlayerLogin,
		"onPlayerLogout":                      OnPlayerLogout,
		"onPlayerChangeNick":                  OnPlayerChangeNick,
		"onPlayerPrivateMessage":              OnPlayerPrivateMessage,
		"onPlayerStealthKill":                 OnPlayerStealthKill,
		"onPlayerMute":                        OnPlayerMute,
		"onPlayerUnmute":                      OnPlayerUnmute,
		"onPlayerModInfo":                     OnPlayerModInfo,
		"onPlayerACInfo":                      OnPlayerACInfo,
		"onPlayerNetworkStatus":               OnPlayerNetworkStatus,
		"onPlayerScreenShot":                  OnPlayerScreenShot,
		"onPlayerProjectileCreation":          OnPlayerProjectileCreation,
		"onPlayerDetonateSatchels":            OnPlayerDetonateSatchels,
		"onPlayerTriggerEventThreshold":       OnPlayerTriggerEventThreshold,
		"onPlayerTeamChange":                  OnPlayerTeamChange,
		"onPlayerTriggerInvalidEvent":         OnPlayerTriggerInvalidEvent,
		"onPlayerInvalidVehicleExplosion":     OnPlayerInvalidVehicleExplosion,
		"onPlayerInvalidVehicleSync":          OnPlayerInvalidVehicleSync,
		"onPlayerVehicleTeleport":             OnPlayerVehicleTeleport,
		"onPlayerVehicleHealthSyncIncrease":   OnPlayerVehicleHealthSyncIncrease,
		"onPlayerHealthSyncIncrease":          OnPlayerHealthSyncIncrease,
		"onPlayerArmorSyncIncrease":           OnPlayerArmorSyncIncrease,
		"onPlayerChangesProtectedData":        OnPlayerChangesProtectedData,
		"onPlayerChangesWorldSpecialProperty": OnPlayerChangesWorldSpecialProperty,
		"onPlayerTeleport":                    OnPlayerTeleport,
		"onPedVehicleEnter":                   OnPedVehicleEnter,
		"onPedVehicleExit":                    OnPedVehicleExit,
		"onPedWasted":                         OnPedWasted,
		"onPedWeaponSwitch":                   OnPedWeaponSwitch,
		"onPedWeaponReload":                   OnPedWeaponReload,
		"onPedDamage":                         OnPedDamage,
		"onElementColShapeHit":                OnElementColShapeHit,
		"onElementColShapeLeave":              OnElementColShapeLeave,
		"onElementClicked":                    OnElementClicked,
		"onElementDataChange":                 OnElementDataChange,
		"onElementDestroy":                    OnElementDestroy,
		"onElementStartSync":                  OnElementStartSync,
		"onElementStopSync":                   OnElementStopSync,
		"onElementModelChange":                OnElementModelChange,
		"onElementDimensionChange":            OnElementDimensionChange,
		"onElementInteriorChange":             OnElementInteriorChange,
		"onElementAttach":                     OnElementAttach,
		"onElementDetach":                     OnElementDetach,
		"onColShapeHit":                       OnColShapeHit,
		"onColShapeLeave":                     OnColShapeLeave,
		"onVehicleDamage":                     OnVehicleDamage,
		"onVehicleRespawn":                    OnVehicleRespawn,
		"onTrailerAttach":                     OnTrailerAttach,
		"onTrailerDetach":                     OnTrailerDetach,
		"onVehicleStartEnter":                 OnVehicleStartEnter,
		"onVehicleEnter":                      OnVehicleEnter,
		"onVehicleExit":                       OnVehicleExit,
		"onVehicleExplode":                    OnVehicleExplode,
		"onConsole":                           OnConsole,
		"onDebugMessage":                      OnDebugMessage,
		"onBan":                               OnBan,
		"onUnban":                             OnUnban,
		"onAccountDataChange":                 OnAccountDataChange,
		"onAccountNameChange":                 OnAccountNameChange,
		"onAccountCreate":                     OnAccountCreate,
		"onAccountRemove":                     OnAccountRemove,
		"onSettingChange":                     OnSettingChange,
		"onExplosion":                         OnExplosion,
		"onWeaponFire":                        OnWeaponFire,
	}
	for name, fn := range pending {
		v := reflect.ValueOf(fn)
		cb := reflect.MakeFunc(v.Type().In(1), func([]reflect.Value) []reflect.Value { panic("unexpected callback") })
		out := v.Call([]reflect.Value{reflect.ValueOf(ctx), cb})
		err, _ := out[1].Interface().(error)
		if out[0].Uint() != 0 || !errors.Is(err, ErrNotImplemented) || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
