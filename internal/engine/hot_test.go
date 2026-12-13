package engine

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type discardTransport struct{ transport.Driver }

func (discardTransport) Send(transport.ClientID, uint16, protocol.OutboundPacket) error { return nil }

func (p *restartProbe) OnServerStart(ctx Context) error {
	MustFromContext(ctx).Input().AddCommandHandler("spawn", func(e *CommandEvent) {
		p.commands.Add(1)
		e.Cancel()
	})
	return nil
}

func (p *restartProbe) OnPlayerCommand(e *CommandEvent) {
	if e.Cancelled && MustFromContext(e.Context).SpawnPlayer(e.Context, e.Player.ID, SpawnOptions{X: 123}) == nil {
		e.Handle()
	}
}
func (p *restartProbe) OnPlayerSpawn(ctx Context, v Player) {
	if MustFromContext(ctx).Players()[0].Position.X == 123 {
		p.spawns.Add(1)
	}
}

type restartProbe struct {
	NopHandler
	commands, spawns             atomic.Int32
	joins, restores              atomic.Int32
	suspends, stops, stopPlayers atomic.Int32
}

func (p *restartProbe) OnPlayerJoin(ctx Context, v Player) {
	if MustFromContext(ctx).GetPlayerCount() == 1 {
		p.joins.Add(1)
	}
}
func (p *restartProbe) OnServerSuspend(Context) ([]byte, error) {
	p.suspends.Add(1)
	return []byte("arena"), nil
}
func (p *restartProbe) OnServerStop(ctx Context) {
	p.stops.Add(1)
	if ctx.Err() == nil {
		p.stopPlayers.Store(int32(MustFromContext(ctx).GetPlayerCount()))
	}
}
func (p *restartProbe) OnServerResume(ctx Context, b []byte) error {
	if string(b) == "arena" && MustFromContext(ctx).Players()[0].ConnectionID == 42 {
		p.restores.Add(1)
	}
	return nil
}
func TestHotRestart(t *testing.T) {
	host, e := New(WithTransport(discardTransport{}))
	if e != nil {
		t.Fatal(e)
	}
	ctx := host.newContext(context.Background())
	g := &Gateway{Socket: filepath.Join(t.TempDir(), "gateway")}
	if e = host.RegisterHandler(g); e != nil {
		t.Fatal(e)
	}
	if e = g.OnServerStart(ctx); e != nil {
		t.Fatal(e)
	}
	defer g.OnServerStop(ctx)
	wait := func(active bool) {
		t.Helper()
		until := time.Now().Add(3 * time.Second)
		for time.Now().Before(until) {
			g.mu.Lock()
			ok := g.active == active && (active || g.current == nil)
			g.mu.Unlock()
			if ok {
				return
			}
			time.Sleep(time.Millisecond)
		}
		t.Fatal("gateway state timeout")
	}
	probe := new(restartProbe)
	// Ten worker restarts, one unexpected disconnect, then a gateway stop.
	for i := 0; i < 12; i++ {
		var logs bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&logs, nil))
		s, e := New(WithLogger(logger), WithHotRestart(HotRestartConfig{Enabled: true, Socket: g.Socket}))
		if e != nil {
			t.Fatal(e)
		}
		if e = s.RegisterHandler(probe); e != nil {
			t.Fatal(e)
		}
		done := make(chan error, 1)
		go func() { done <- s.Run() }()
		wait(true)
		if i == 0 {
			p := Player{ID: transport.ClientID(1), ConnectionID: 42, State: StateJoined}
			host.mu.Lock()
			host.players[p.ID] = &p
			host.mu.Unlock()
			g.OnPlayerJoin(ctx, p)
			cmd := &CommandEvent{Context: ctx, Player: p, Command: protocol.Command{Name: "spawn"}}
			g.OnPlayerCommand(cmd)
			if !cmd.Cancelled || !cmd.Handled || probe.commands.Load() != 1 || probe.spawns.Load() != 1 {
				t.Fatal("expected one registered command before the nested spawn callback")
			}
		}
		if i == 5 {
			g.mu.Lock()
			g.current.Close()
			g.mu.Unlock()
			if <-done == nil {
				t.Fatal("expected disconnect")
			}
			wait(false)
			continue
		}
		if i == 11 {
			if probe.stops.Load() != 0 || probe.suspends.Load() != 10 {
				t.Fatalf("before gateway stop: stops %d, suspends %d", probe.stops.Load(), probe.suspends.Load())
			}
			g.OnServerStop(ctx)
		} else if e = s.Shutdown(context.Background()); e != nil {
			t.Fatal(e)
		}
		if e = <-done; e != nil {
			t.Fatal(e)
		}
		if bytes.Count(logs.Bytes(), []byte(`level=WARN msg="Hot restart is enabled. For development use only.`)) != 1 {
			t.Fatalf("expected one hot restart warning, got %s", logs.String())
		}
		wait(false)
	}
	if host.Players()[0].Position.X != 123 {
		t.Fatal("position lost")
	}
	if probe.stops.Load() != 1 || probe.stopPlayers.Load() != 1 || probe.suspends.Load() != 10 {
		t.Fatalf("stops %d, players during stop %d, suspends %d", probe.stops.Load(), probe.stopPlayers.Load(), probe.suspends.Load())
	}
	if probe.joins.Load() != 1 || probe.restores.Load() != 11 {
		t.Fatalf("joins %d restores %d", probe.joins.Load(), probe.restores.Load())
	}
}

type testListener struct{ net.Listener }

func (testListener) Close() error { return nil }

func TestGatewayStopTakesPriorityOverWorkerRestart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		host, err := New(WithTransport(discardTransport{}))
		if err != nil {
			t.Fatal(err)
		}
		worker, err := New(WithHotRestart(HotRestartConfig{Enabled: true, Socket: "pipe", SnapshotInterval: time.Second}))
		if err != nil {
			t.Fatal(err)
		}
		probe := new(restartProbe)
		if err := worker.RegisterHandler(probe); err != nil {
			t.Fatal(err)
		}
		ctx := host.newContext(context.Background())
		parent, cancel := context.WithCancel(context.Background())
		defer cancel()
		a, b := net.Pipe()
		defer a.Close()
		g := &Gateway{listener: testListener{}, current: newLink(a)}
		go g.session(ctx, g.current)
		done := make(chan error, 1)
		go func() { done <- worker.runWorkerSession(parent, newLink(b)) }()
		synctest.Wait()
		if !g.active {
			t.Fatal("worker did not attach")
		}

		// Hold the gateway in the callback drain while the worker requests a pause.
		g.running.Add(1)
		go g.OnServerStop(ctx)
		synctest.Wait()
		cancel()
		synctest.Wait()
		if probe.stops.Load() != 0 {
			t.Fatal("worker stopped before draining callbacks")
		}
		g.running.Done()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		if probe.stops.Load() != 1 || probe.suspends.Load() != 0 {
			t.Fatalf("stops %d, suspends %d", probe.stops.Load(), probe.suspends.Load())
		}
	})
}

func TestGatewayStopTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var logs bytes.Buffer
		host := &Engine{logger: slog.New(slog.NewTextHandler(&logs, nil))}
		conn, worker := net.Pipe()
		defer worker.Close()
		// The worker reads the request but never acknowledges it.
		go io.Copy(io.Discard, worker)
		g := &Gateway{listener: testListener{}, current: newLink(conn), active: true}
		ctx := host.newContext(context.Background())
		go g.session(ctx, g.current)
		start := time.Now()
		g.OnServerStop(ctx)
		if elapsed := time.Since(start); elapsed != 5*time.Second {
			t.Fatalf("gateway shutdown took %v", elapsed)
		}
		if !bytes.Contains(logs.Bytes(), []byte("level=WARN")) {
			t.Fatalf("expected shutdown warning, got %s", logs.String())
		}
	})
}
