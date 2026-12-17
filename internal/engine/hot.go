package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"reflect"
	"sync"
	"time"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/transport"
)

// HotRestartConfig selects a local gateway instead of starting another transport.
type HotRestartConfig struct {
	Enabled          bool
	Socket           string
	SnapshotInterval time.Duration
}

// HotRestartHandler stores application state. Suspend must be safe to call
// repeatedly during gameplay if periodic checkpoints are enabled.
type HotRestartHandler interface {
	OnServerSuspend(Context) ([]byte, error)
	OnServerResume(Context, []byte) error
}

func WithHotRestart(cfg HotRestartConfig) Option {
	return func(c *construction) error {
		if cfg.Enabled && cfg.Socket == "" {
			return errors.New("hot restart requires a socket")
		}
		c.hot = cfg
		return nil
	}
}

type snapshot struct {
	States  [][]byte
	Members map[uint64]bool
}

// Gateway forwards gameplay callbacks to one worker at a time.
// Register it on the long-lived, transport-owning server.
type Gateway struct {
	NopHandler
	Socket   string
	mu       sync.Mutex
	listener net.Listener
	current  *link
	active   bool
	saved    snapshot
	joined   map[uint64]Player
	changes  []change
	running  sync.WaitGroup
}
type change struct {
	name string
	args []any
}

func (g *Gateway) OnServerStart(ctx Context) error {
	ln, err := net.Listen("unix", g.Socket)
	if err != nil {
		return err
	}
	if err = os.Chmod(g.Socket, 0600); err != nil {
		ln.Close()
		return err
	}
	g.listener = ln
	g.joined = make(map[uint64]Player)
	go func() {
		for {
			conn, e := ln.Accept()
			if e != nil {
				return
			}
			l := newLink(conn)
			g.mu.Lock()
			if g.current != nil || g.listener == nil {
				g.mu.Unlock()
				conn.Close()
				continue
			}
			g.current = l
			g.mu.Unlock()
			go g.session(ctx, l)
		}
	}()
	return nil
}
func (g *Gateway) OnServerStop(ctx Context) {
	g.mu.Lock()
	if g.listener == nil {
		g.mu.Unlock()
		return
	}
	ln, l, active := g.listener, g.current, g.active
	g.listener = nil
	g.active = false
	g.mu.Unlock()

	ln.Close()
	if l == nil {
		return
	}
	defer l.Close()
	if !active {
		return
	}

	// Closing the link also releases outstanding callbacks and blocked writes.
	timeout := time.AfterFunc(5*time.Second, func() { l.Close() })
	defer timeout.Stop()
	g.running.Wait()
	if err := l.call("gateway-stop", nil, nil); err != nil {
		ctx.engine.logger.Warn("gateway worker shutdown failed", "error", err)
	}
}
func (g *Gateway) session(ctx Context, l *link) {
	var attached bool
	var gate sync.RWMutex
	l.serve(func(name string, data []json.RawMessage) ([]any, error) {
		if name == "attach-v1" {
			gate.Lock()
			defer gate.Unlock()
			if attached {
				return nil, errors.New("already attached")
			}
			attached = true
			g.mu.Lock()
			defer g.mu.Unlock()
			g.changes = nil
			var roster []Player
			for _, p := range ctx.engine.Players() {
				if _, ok := g.joined[p.ConnectionID]; ok {
					roster = append(roster, p)
				}
			}
			return []any{g.saved, roster}, nil
		}
		gate.RLock()
		defer gate.RUnlock()
		if !attached {
			return nil, errors.New("gateway version mismatch")
		}
		switch name {
		case "ready":
			g.mu.Lock()
			if g.listener == nil {
				g.mu.Unlock()
				return nil, errors.New("gateway stopping")
			}
			pending := g.changes
			g.changes = nil
			g.active = true
			g.mu.Unlock()
			for _, ev := range pending {
				g.forward(ev.name, ev.args, nil)
			}
			return nil, nil
		case "pause":
			g.mu.Lock()
			if g.listener == nil {
				// Gateway shutdown won the race. Do not acknowledge a pause
				// that would let the worker exit before gateway-stop.
				g.mu.Unlock()
				<-l.done
				return nil, net.ErrClosed
			}
			g.active = false
			g.mu.Unlock()
			g.running.Wait()
			return nil, nil
		case "save":
			var state snapshot
			if len(data) != 1 || json.Unmarshal(data[0], &state) != nil {
				return nil, errors.New("invalid snapshot")
			}
			g.mu.Lock()
			g.saved = state
			g.mu.Unlock()
			return nil, nil
		case "Input", "Events", "SubscribeHandler", "UnsubscribeHandler":
			return nil, errors.New("local registry")
		}
		return invoke(ctx.engine, reflect.TypeFor[gameplayBackend](), ctx, name, data)
	})
	gate.Lock()
	defer gate.Unlock()
	g.mu.Lock()
	g.active = false
	g.mu.Unlock()
	g.running.Wait()
	g.mu.Lock()
	g.current = nil
	g.changes = nil
	g.mu.Unlock()
}
func (g *Gateway) forward(name string, args, out []any) {
	g.mu.Lock()
	membership := name == "OnPlayerJoin" || name == "OnPlayerDisconnect"
	if membership {
		p := args[0].(Player)
		if name == "OnPlayerJoin" {
			g.joined[p.ConnectionID] = p
		} else {
			delete(g.joined, p.ConnectionID)
		}
	}
	if !g.active {
		if membership && g.current != nil {
			g.changes = append(g.changes, change{name, args})
		}
		g.mu.Unlock()
		return
	}
	l := g.current
	g.running.Add(1)
	g.mu.Unlock()
	defer g.running.Done()
	if err := l.call(name, args, out); err != nil {
		slog.Warn("gateway callback", "method", name, "error", err)
	}
}
func (g *Gateway) OnPlayerJoin(_ Context, p Player) { g.forward("OnPlayerJoin", []any{p}, nil) }
func (g *Gateway) OnPlayerDisconnect(_ Context, p Player, id protocol.PacketID) {
	g.forward("OnPlayerDisconnect", []any{p, id}, nil)
}
func (g *Gateway) OnPlayerSpawn(_ Context, p Player) { g.forward("OnPlayerSpawn", []any{p}, nil) }
func (g *Gateway) OnPlayerWasted(_ Context, p Player, w protocol.PlayerWasted) {
	g.forward("OnPlayerWasted", []any{p, w}, nil)
}
func (g *Gateway) OnPlayerSync(_ Context, e AcceptedSync) { g.forward("OnPlayerSync", []any{e}, nil) }
func (g *Gateway) OnResourceReady(_ Context, p Player, r resource.Resource) {
	g.forward("OnResourceReady", []any{p, r}, nil)
}
func (g *Gateway) OnUnhandledPacket(_ Context, p Player, e transport.Event) {
	g.forward("OnUnhandledPacket", []any{p, e}, nil)
}
func (g *Gateway) OnPlayerCommand(e *CommandEvent)   { g.forward("OnPlayerCommand", []any{e}, []any{e}) }
func (g *Gateway) OnPlayerChat(e *PlayerChatEvent)   { g.forward("OnPlayerChat", []any{e}, []any{e}) }
func (g *Gateway) OnChatMessage(e *ChatMessageEvent) { g.forward("OnChatMessage", []any{e}, []any{e}) }
func (g *Gateway) OnPickupHit(e *PickupEvent)        { g.forward("OnPickupHit", []any{e}, []any{e}) }
func (g *Gateway) OnPickupLeave(e *PickupEvent)      { g.forward("OnPickupLeave", []any{e}, []any{e}) }
func (g *Gateway) OnPickupUse(e *PickupEvent)        { g.forward("OnPickupUse", []any{e}, []any{e}) }
func (g *Gateway) OnPickupSpawn(e *PickupEvent)      { g.forward("OnPickupSpawn", []any{e}, []any{e}) }

func (g *Gateway) OnVehicleStartExit(e *VehicleStartExitEvent) {
	g.forward("OnVehicleStartExit", []any{e}, []any{e})
}

type callbacks interface {
	PlayerWeaponFireHandler
	VehicleStartExitHandler
	Handler
	PlayerChatHandler
	ChatMessageHandler
	PickupHandler
}

type workerCallbacks struct {
	*handlerSet
}

func (w workerCallbacks) OnPlayerCommand(e *CommandEvent) {
	w.server.input.Execute(e.Context, e)
	w.handlerSet.OnPlayerCommand(e)
}

func (s *Engine) runWorker(parent context.Context) error {
	conn, err := net.Dial("unix", s.hot.Socket)
	if err != nil {
		return err
	}
	return s.runWorkerSession(parent, newLink(conn))
}

func (s *Engine) runWorkerSession(parent context.Context, l *link) error {
	defer l.Close()
	s.remote.Store(&remoteBackend{s, l})
	scope, cancel := context.WithCancel(context.WithoutCancel(parent))
	defer cancel()
	ctx := s.newContext(scope)
	var members sync.Map
	// Reject overlapping periodic snapshots without holding a lock across
	// application code or nested gateway calls. A paused final save is quiescent.
	var checkpoint sync.Mutex
	var running int
	var generation uint64
	worker := workerCallbacks{s.handlers}
	stop := make(chan struct{})
	requestStop := sync.OnceFunc(func() { close(stop) })
	stopped := make(chan struct{})
	go l.serve(func(name string, data []json.RawMessage) ([]any, error) {
		if name == "gateway-stop" {
			requestStop()
			select {
			case <-stopped:
				return nil, nil
			case <-l.done:
				return nil, net.ErrClosed
			}
		}
		if name == "OnServerStop" || name == "OnServerStart" {
			return nil, errors.New("reserved callback")
		}
		checkpoint.Lock()
		running++
		generation++
		checkpoint.Unlock()
		defer func() { checkpoint.Lock(); running--; checkpoint.Unlock() }()
		if (name == "OnPlayerJoin" || name == "OnPlayerDisconnect") && len(data) > 0 {
			var p Player
			if err := json.Unmarshal(data[0], &p); err != nil {
				return nil, err
			}
			if name == "OnPlayerJoin" {
				members.Store(p.ConnectionID, true)
			} else {
				members.Delete(p.ConnectionID)
			}
		}
		return invoke(worker, reflect.TypeFor[callbacks](), ctx, name, data)
	})
	var saved snapshot
	var roster []Player
	if err := l.call("attach-v1", nil, []any{&saved, &roster}); err != nil {
		return fmt.Errorf("gateway attach: %w", err)
	}
	if err := s.handlers.OnServerStart(ctx); err != nil {
		return err
	}
	var hooks []HotRestartHandler
	for _, h := range s.handlers.snapshot() {
		if hook, ok := h.(HotRestartHandler); ok {
			hooks = append(hooks, hook)
		}
	}
	if len(saved.States) > 0 {
		if len(hooks) != len(saved.States) {
			return errors.New("incompatible restart handlers")
		}
		for i, h := range hooks {
			if err := h.OnServerResume(ctx, saved.States[i]); err != nil {
				return err
			}
		}
	}
	for _, p := range roster {
		members.Store(p.ConnectionID, true)
		if len(saved.States) == 0 || !saved.Members[p.ConnectionID] {
			s.handlers.OnPlayerJoin(ctx, p)
		}
	}
	if err := l.call("ready", nil, nil); err != nil {
		return err
	}
	save := func() error {
		checkpoint.Lock()
		before, busy := generation, running > 0
		checkpoint.Unlock()
		if busy {
			return nil
		}
		snap := snapshot{Members: make(map[uint64]bool)}
		members.Range(func(k, v any) bool { snap.Members[k.(uint64)] = true; return true })
		for _, h := range hooks {
			b, e := h.OnServerSuspend(ctx)
			if e != nil {
				return e
			}
			snap.States = append(snap.States, b)
		}
		checkpoint.Lock()
		changed := generation != before
		checkpoint.Unlock()
		if changed {
			return nil
		}
		return l.call("save", []any{snap}, nil)
	}
	var tick <-chan time.Time
	if d := s.hot.SnapshotInterval; d > 0 {
		t := time.NewTicker(d)
		defer t.Stop()
		tick = t.C
	}
	shutdown := parent.Done()
	paused := make(chan error, 1)
	for {
		select {
		case <-l.done:
			return errors.New("gateway disconnected")
		case <-stop:
			// Serialize cleanup with checkpoints and let the gateway close
			// the link only after it has received our acknowledgement.
			s.handlers.OnServerStop(WithoutCancel(ctx))
			close(stopped)
			<-l.done
			return nil
		case <-tick:
			select {
			case <-stop:
				tick = nil
				continue
			default:
			}
			if err := save(); err != nil {
				slog.Warn("checkpoint failed", "error", err)
			}
		case <-shutdown:
			// Keep handling gateway-stop while waiting for permission to save.
			shutdown, tick = nil, nil
			go func() { paused <- l.call("pause", nil, nil) }()
		case err := <-paused:
			if err != nil {
				return err
			}
			return save()
		}
	}
}
