package event

import (
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
)

const settingChangeName = "onSettingChange"

type SettingChangeEvent struct {
	Key                string
	OldValue, NewValue protocol.LuaValue
}

// OnSettingChange returns ErrNotImplemented until the server emits this event.
func OnSettingChange(ctx server.Context, fn func(ctx server.Context, source protocol.ElementID, e *SettingChangeEvent) error) (HandlerToken, error) {
	return register(ctx, settingChangeName, fn == nil, nil)
}
