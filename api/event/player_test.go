package event

import (
	"fmt"
	"testing"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/server"
)

func TestPlayerChatCancellation(t *testing.T) {
	p := server.Player{ID: 42}
	chat := &server.PlayerChatEvent{Player: p, Options: server.ChatOptions{Text: "test"}}
	playerChatHandler(func(_ server.Context, source server.Player, e *server.PlayerChatEvent) error {
		if source.ID != 42 || e != chat || e.Options.Text != "test" {
			t.Error("bad chat")
		}
		return fmt.Errorf("blocked: %w", ErrCancel)
	}).OnPlayerChat(chat)
	if !chat.Cancelled {
		t.Error("chat not cancelled")
	}
}

func TestPlayerAdapters(t *testing.T) {
	var ctx server.Context
	p := server.Player{ID: 5}
	calls := 0
	check := func(_ server.Context, source server.Player) error {
		calls++
		if source.ID != 5 {
			t.Error("wrong player")
		}
		return nil
	}
	playerJoinHandler(check).OnPlayerJoin(ctx, p)
	playerSpawnHandler(check).OnPlayerSpawn(ctx, p)
	playerQuitHandler(func(c server.Context, s server.Player, e *PlayerQuitEvent) error {
		if e.Cause != protocol.PacketPlayerQuit {
			t.Error(e)
		}
		return check(c, s)
	}).OnPlayerDisconnect(ctx, p, protocol.PacketPlayerQuit)
	playerResourceStartHandler(func(c server.Context, s server.Player, e *PlayerResourceStartEvent) error {
		if e.Resource.Name != "test" {
			t.Error(e)
		}
		return check(c, s)
	}).OnResourceReady(ctx, p, resource.Resource{Name: "test"})
	playerWastedHandler(func(c server.Context, s server.Player, e *PlayerWastedEvent) error {
		if e.Weapon != 24 {
			t.Error(e)
		}
		return check(c, s)
	}).OnPlayerWasted(ctx, p, protocol.PlayerWasted{Weapon: 24})
	cmd := &server.CommandEvent{Player: p}
	playerCommandHandler(func(c server.Context, s server.Player, e *server.CommandEvent) error {
		check(c, s)
		return ErrCancel
	}).OnPlayerCommand(cmd)
	msg := &server.ChatMessageEvent{Player: p}
	chatMessageHandler(func(c server.Context, s server.Player, e *server.ChatMessageEvent) error {
		if e != msg {
			t.Error("wrong message")
		}
		return check(c, s)
	}).OnChatMessage(msg)
	if calls != 7 || !cmd.Cancelled {
		t.Errorf("calls %d cancelled %v", calls, cmd.Cancelled)
	}
}
