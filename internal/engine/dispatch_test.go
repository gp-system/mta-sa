package engine

import (
	"context"
	"fmt"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func BenchmarkMovementFanout(b *testing.B) {
	for _, n := range []int{1, 32, 128, 512, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			s := new(Engine)
			targets := make([]Player, n)
			for i := range targets {
				targets[i].ID = transport.ClientID(i + 1)
				targets[i].profile = protocol.MTA16
				targets[i].WireVersion = 0x8f
			}
			b.ReportAllocs()
			for b.Loop() {
				_ = s.encodeMovementTargets(targets, 0, func(p Player) (protocol.OutboundPacket, error) {
					return protocol.OutboundPacket{}, fmt.Errorf("synthetic encode failure")
				})
			}
		})
	}
}

type commandProbe struct{ entered, release, other, later chan struct{} }

func (p commandProbe) OnPlayerCommand(e *CommandEvent) {
	switch e.Command.Name {
	case "block":
		close(p.entered)
		<-p.release
	case "other":
		close(p.other)
	case "later":
		close(p.later)
	}
}
func TestDispatchDuringCommand(t *testing.T) {
	d := &kickDriver{}
	s, err := New(WithTransport(d), WithEventProcessing(EventProcessingConfig{Workers: 2, QueueCapacity: 8}))
	if err != nil {
		t.Fatal(err)
	}
	probe := commandProbe{make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})}
	if err := s.RegisterHandler(probe); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		id := transport.ClientID(i)
		s.players[id] = &Player{ID: id, ElementID: protocol.ElementID(i + 1), ConnectionID: uint64(i), State: StateJoined, Spawned: true, profile: protocol.MTA16, WireVersion: 0x8f, OccupiedVehicle: protocol.InvalidElementID}
	}
	s.known[2] = map[protocol.ElementID]streamEntity{2: {Player: *s.players[1]}}
	game, network := s.pools()
	defer game.stop()
	defer close(probe.release)
	ctx := s.newContext(context.Background())
	send := func(id transport.ClientID, packet protocol.PacketID, data string) {
		s.dispatch(ctx, transport.Event{ClientID: id, PacketID: packet, Payload: []byte(data)}, game, network)
	}
	wait := func(ch chan struct{}) {
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatal("callback timed out")
		}
	}
	send(1, protocol.PacketCommand, "block")
	wait(probe.entered)
	send(1, protocol.PacketCommand, "later")
	send(2, protocol.PacketCommand, "other")
	send(1, protocol.PacketPlayerPureSync, string(make([]byte, 25)))
	network.stop()
	wait(probe.other)
	select {
	case <-probe.later:
		t.Fatal("command overtook predecessor")
	default:
	}
	if len(d.sent) != 1 || d.sent[0].ID != protocol.PacketPlayerPureSync {
		t.Fatalf("expected movement during command, got %v", d.sent)
	}
	t.Cleanup(func() {
		if len(d.sent) != 1 {
			t.Error("duplicate movement")
		}
		wait(probe.later)
	})
}

func BenchmarkCommandDispatch(b *testing.B) {
	for _, n := range []int{1, 32, 128, 512, 1000} {
		for _, workers := range []int{1, 0} {
			b.Run(fmt.Sprintf("clients=%d/workers=%d", n, workers), func(b *testing.B) {
				s, err := New(WithTransport(discardTransport{}))
				if err != nil {
					b.Fatal(err)
				}
				if workers != 0 {
					s.config.EventProcessing.Workers = workers
				}
				for i := 1; i <= n; i++ {
					id := transport.ClientID(i)
					s.players[id] = &Player{ID: id, State: StateJoined}
				}
				game, network := s.pools()
				defer game.stop()
				defer network.stop()
				ctx := s.newContext(context.Background())
				payload := []byte("test")
				var latencies [4096]time.Duration
				i := 0
				b.ReportAllocs()
				b.ResetTimer()
				for ; i < b.N; i++ {
					id := transport.ClientID(i%n + 1)
					start := time.Now()
					slot := i % len(latencies)
					game.submit(func() { _ = s.handleCommand(ctx, s.players[id], payload); latencies[slot] = time.Since(start) }, lane{client: id})
					if slot == len(latencies)-1 {
						game.jobs.Wait()
					}
				}
				game.jobs.Wait()
				b.StopTimer()
				sample := latencies[:min(i, len(latencies))]
				slices.Sort(sample)
				for _, percent := range []int{50, 95, 99} {
					b.ReportMetric(float64(sample[(len(sample)-1)*percent/100]), fmt.Sprintf("p%d-ns", percent))
				}
				b.ReportMetric(float64(i)/b.Elapsed().Seconds(), "packets/s")
			})
		}
	}
}

func TestFastRelays(t *testing.T) {
	d := &kickDriver{}
	s, err := New(WithTransport(d))
	if err != nil {
		t.Fatal(err)
	}
	p := Player{ID: 1, ElementID: 2, ConnectionID: 1, State: StateJoined, Spawned: true, profile: protocol.MTA16, WireVersion: 0x8f, OccupiedVehicle: protocol.InvalidElementID}
	slot, _ := WeaponSlot(22)
	p.Weapons[slot] = WeaponState{Type: 22, Ammo: 1}
	s.players[1] = &p
	viewer := p
	viewer.ID = 2
	viewer.ElementID = 3
	viewer.ConnectionID = 2
	s.players[2] = &viewer
	hidden := viewer
	hidden.ID = 3
	hidden.ElementID = 4
	hidden.Dimension = 1
	s.players[3] = &hidden
	s.known[1] = map[protocol.ElementID]streamEntity{3: {Player: viewer}}
	s.known[2] = map[protocol.ElementID]streamEntity{2: {Player: p}, 5: {}}
	s.known[3] = s.known[2]
	check := func(id protocol.PacketID, data []byte) {
		t.Helper()
		d.sent = nil
		sent, err := s.fastRelay(p, transport.Event{ClientID: 1, PacketID: id, Payload: data})
		if !sent || err != nil || len(d.sent) != 1 || d.sent[0].ID != id {
			t.Fatalf("relay %v sent=%v packets=%d err=%v", id, sent, len(d.sent), err)
		}
	}
	check(protocol.PacketPlayerPureSync, make([]byte, 25))
	check(protocol.PacketPlayerKeySync, make([]byte, 7))
	w := &protocol.Writer{}
	w.Byte(22)
	for _, z := range []float32{0, 10} {
		w.Uint32Capped(0, 24)
		w.Uint32Capped(0, 24)
		w.Float32(z)
	}
	w.Bit(false)
	check(protocol.PacketPlayerBulletSync, w.Bytes())
	w = &protocol.Writer{}
	w.Uint16(protocol.TaskSimpleBeHit)
	w.ElementID(3)
	w.Byte(3)
	w.Byte(1)
	w.Byte(22)
	check(protocol.PacketPedTask, w.Bytes())
	p.OccupiedVehicle = 5
	p.OccupiedSeat = 1
	s.vehicles[5] = Vehicle{ID: 5, Model: 411}
	check(protocol.PacketPlayerVehiclePureSync, passengerPayload())
}
func passengerPayload() []byte {
	w := &protocol.Writer{}
	w.Byte(0)
	w.Uint32Capped(0, 26)
	w.Int32(411)
	for range 3 {
		w.Uint32(0)
	}
	w.Uint32Capped(0, 12)
	w.Uint32Capped(1, 4)
	w.Uint32Capped(0, 29)
	return w.Bytes()
}

type lifecycleDriver struct{ discardTransport }

func (lifecycleDriver) Start(context.Context) error    { return nil }
func (lifecycleDriver) Stop() error                    { return nil }
func (lifecycleDriver) Events() <-chan transport.Event { return nil }

type startProbe struct{ s *Engine }

func (h startProbe) OnServerStart(c Context) error {
	got, err := h.s.Context()
	if err != nil || got.engine != c.engine || got.Done() != c.Done() {
		return fmt.Errorf("incorrect running context: %v", err)
	}
	return h.s.RequestShutdown()
}
func TestServerContextLifecycle(t *testing.T) {
	s, err := New(WithTransport(lifecycleDriver{}), WithHTTPMode(HTTPExternal))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Context(); err != ErrServerNotRunning {
		t.Fatal(err)
	}
	if err = s.RegisterHandler(startProbe{s}); err != nil {
		t.Fatal(err)
	}
	if err = s.Run(); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Context(); err != ErrServerStopped {
		t.Fatal(err)
	}
}

// Each source has one observer. Match each relay with the oldest outstanding movement for its source.
type timedSink struct {
	discardTransport
	started      []chan time.Time
	count, total atomic.Int64
}

func (d *timedSink) Send(_ transport.ClientID, _ uint16, p protocol.OutboundPacket) error {
	if p.ID == protocol.PacketPlayerPureSync || p.ID == protocol.PacketPlayerVehiclePureSync {
		id, err := protocol.NewReader(p.Payload).ElementID()
		if err != nil {
			return err
		}
		select {
		case start := <-d.started[id]:
			d.count.Add(1)
			d.total.Add(time.Since(start).Nanoseconds())
		default:
			panic("unexpected relay")
		}
	}
	return nil
}
func BenchmarkMixedDispatch(b *testing.B) {
	for _, n := range []int{1, 32, 128, 512, 1000} {
		for _, workers := range []int{1, runtime.GOMAXPROCS(0)} {
			b.Run(fmt.Sprintf("sources=%d/workers=%d", n, workers), func(b *testing.B) {
				sink := &timedSink{started: make([]chan time.Time, n+2)}
				s, err := New(WithTransport(sink), WithEventProcessing(EventProcessingConfig{Workers: workers}))
				if err != nil {
					b.Fatal(err)
				}
				viewer := transport.ClientID(n + 1)
				s.players[viewer] = &Player{ID: viewer, ElementID: protocol.ElementID(n + 2), State: StateJoined, profile: protocol.MTA16, WireVersion: 0x8f, OccupiedVehicle: protocol.InvalidElementID}
				s.known[viewer] = map[protocol.ElementID]streamEntity{}
				for i := 1; i <= n; i++ {
					id := transport.ClientID(i)
					sink.started[id+1] = make(chan time.Time, min(b.N/n+1, 512))
					p := &Player{ID: id, ElementID: protocol.ElementID(i + 1), ConnectionID: uint64(i), State: StateJoined, Spawned: true, profile: protocol.MTA16, WireVersion: 0x8f, OccupiedVehicle: protocol.InvalidElementID}
					if i%2 == 0 {
						v := protocol.ElementID(i + n + 2)
						s.vehicles[v] = Vehicle{ID: v, Model: 411}
						p.OccupiedVehicle = v
						p.OccupiedSeat = 1
						s.known[viewer][v] = streamEntity{}
					}
					s.players[id] = p
					s.known[viewer][p.ElementID] = streamEntity{Player: *p}
				}
				game, network := s.pools()
				defer game.stop()
				defer network.stop()
				ctx := s.newContext(context.Background())
				foot := make([]byte, 25)
				car := passengerPayload()
				cmd := []byte("test")
				var maxGame, maxNet int
				var start, end runtime.MemStats
				runtime.ReadMemStats(&start)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					id := transport.ClientID(i%n + 1)
					e := transport.Event{ClientID: id, PacketID: protocol.PacketPlayerPureSync, Payload: foot}
					if (i/n+int(id))%3 == 0 {
						e.PacketID = protocol.PacketCommand
						e.Payload = cmd
					} else {
						if id%2 == 0 {
							e.PacketID = protocol.PacketPlayerVehiclePureSync
							e.Payload = car
						}
						sink.started[id+1] <- time.Now()
					}
					s.dispatch(ctx, e, game, network)
					maxGame = max(maxGame, len(game.slots))
					maxNet = max(maxNet, len(network.slots))
				}
				network.jobs.Wait()
				game.jobs.Wait()
				b.StopTimer()
				runtime.ReadMemStats(&end)
				b.ReportMetric(float64(end.NumGC-start.NumGC), "GCs")
				b.ReportMetric(float64(maxGame), "game-inflight")
				b.ReportMetric(float64(maxNet), "sync-inflight")
				b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "packets/s")
				if sink.count.Load() > 0 {
					b.ReportMetric(float64(sink.total.Load())/float64(sink.count.Load()), "ns/relay")
				}
			})
		}
	}
}

func TestQueuedMovementInvalidation(t *testing.T) {
	for name, change := range map[string]func(*Player){
		"reconnect": func(p *Player) { p.ConnectionID++ },
		"respawn":   func(p *Player) { p.SyncTimeContext++ },
		"teleport":  func(p *Player) { p.streamEpoch++ },
		"vehicle":   func(p *Player) { p.OccupiedVehicle = 9 },
		"seat":      func(p *Player) { p.OccupiedSeat++ },
		"wire":      func(p *Player) { p.WireVersion-- },
	} {
		t.Run(name, func(t *testing.T) {
			s, err := New(WithTransport(discardTransport{}))
			if err != nil {
				t.Fatal(err)
			}
			p := &Player{ID: 1, ElementID: 2, ConnectionID: 1, State: StateJoined, Spawned: true, profile: protocol.MTA16, WireVersion: 0x8f, OccupiedVehicle: protocol.InvalidElementID}
			s.players[1] = p
			game, net := s.pools()
			release := make(chan struct{})
			game.submit(func() { <-release }, lane{client: 1})
			s.dispatch(s.newContext(context.Background()), transport.Event{ClientID: 1, PacketID: protocol.PacketPlayerPureSync, Payload: make([]byte, 25)}, game, net)
			net.stop()
			s.mu.Lock()
			change(p)
			p.Position.X = 100
			s.mu.Unlock()
			close(release)
			game.stop()
			if p.Position.X != 100 || p.pureSyncCount != 0 {
				t.Fatal("obsolete movement committed")
			}
		})
	}
}
func TestConcurrentSeatRequests(t *testing.T) {
	s, err := New(WithTransport(discardTransport{}))
	if err != nil {
		t.Fatal(err)
	}
	s.vehicles[9] = Vehicle{ID: 9, Model: 411}
	for i := 1; i <= 2; i++ {
		id := transport.ClientID(i)
		s.players[id] = &Player{ID: id, ElementID: protocol.ElementID(i + 1), State: StateJoined, Spawned: true, OccupiedVehicle: protocol.InvalidElementID}
	}
	pool := newPool(2, 2)
	for _, p := range s.players {
		pool.submit(func() {
			s.mu.Lock()
			defer s.mu.Unlock()
			s.applyVehicleRequestInLocked(p, protocol.VehicleInOut{VehicleID: 9, PedID: p.ElementID}, s.vehicles[9])
		}, lane{client: p.ID}, lane{vehicle: 9})
	}
	pool.stop()
	if (s.players[1].OccupiedVehicle == 9) == (s.players[2].OccupiedVehicle == 9) {
		t.Fatal("seat must be held by exactly one player")
	}
}
