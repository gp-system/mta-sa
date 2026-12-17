package engine

import (
	"errors"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
	"runtime"
	"sync"
)

// EventProcessingConfig controls gameplay callbacks. One worker serializes
// packet handling. Zero QueueCapacity uses the default of 4096.
type EventProcessingConfig struct{ Workers, QueueCapacity int }

func WithEventProcessing(c EventProcessingConfig) Option {
	return func(o *construction) error {
		if c.Workers < 1 || c.Workers > 4096 || c.QueueCapacity < 0 || c.QueueCapacity > 1048576 {
			return errors.New("invalid event processing limits")
		}
		o.config.EventProcessing = c
		return nil
	}
}

var ErrServerNotRunning = errors.New("server is not running")

func (s *Engine) Context() (Context, error) {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	switch s.lifecycle {
	case lifecycleNew:
		return Context{}, ErrServerNotRunning
	case lifecycleStopped:
		return Context{}, ErrServerStopped
	}
	return s.newContext(s.runParent), nil
}

type lane struct {
	client  transport.ClientID
	vehicle protocol.ElementID
}
type task struct {
	run     func()
	keys    []lane
	pending int
	next    []*task
}
type pool struct {
	mu            sync.Mutex
	tails         map[lane]*task
	slots         chan struct{}
	ready         chan *task
	workers, jobs sync.WaitGroup
}

func newPool(n, capacity int) *pool {
	p := &pool{tails: make(map[lane]*task), slots: make(chan struct{}, capacity+n), ready: make(chan *task, capacity+n)}
	for range n {
		p.workers.Go(func() {
			for t := range p.ready {
				t.run()
				p.mu.Lock()
				for _, k := range t.keys {
					if p.tails[k] == t {
						delete(p.tails, k)
					}
				}
				for _, next := range t.next {
					next.pending--
					if next.pending == 0 {
						p.ready <- next
					}
				}
				p.mu.Unlock()
				<-p.slots
				p.jobs.Done()
			}
		})
	}
	return p
}

// Only ready jobs occupy workers. Dependencies always point in arrival order.
func (p *pool) submit(run func(), keys ...lane) {
	p.slots <- struct{}{}
	p.jobs.Add(1)
	t := &task{keys: keys, run: run}
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, k := range keys {
		if last := p.tails[k]; last != nil {
			last.next = append(last.next, t)
			t.pending++
		}
		p.tails[k] = t
	}
	if t.pending == 0 {
		p.ready <- t
	}
}
func (p *pool) stop() { p.jobs.Wait(); close(p.ready); p.workers.Wait() }
func (config *ServerConfig) processingDefaults() {
	c, d := &config.EventProcessing, &config.Streaming
	if c.Workers == 0 {
		c.Workers = max(2, runtime.GOMAXPROCS(0))
	}
	if c.QueueCapacity == 0 {
		c.QueueCapacity = 4096
	}
	if d.Workers == 0 {
		d.Workers = min(4, runtime.GOMAXPROCS(0))
	}
	if d.QueueCapacity == 0 {
		d.QueueCapacity = 256
	}
}
func (s *Engine) pools() (*pool, *pool) {
	c, d := s.config.EventProcessing, s.config.Streaming
	return newPool(c.Workers, c.QueueCapacity), newPool(d.Workers, d.QueueCapacity)
}
func (s *Engine) dispatch(scope Context, e transport.Event, game, network *pool) {
	keys := []lane{{client: e.ClientID}}
	var done chan struct{}
	var source Player
	var relayErr error
	switch e.PacketID {
	case protocol.PacketVehicleDamageSync:
		if m, err := protocol.DecodeVehicleDamageSync(e.Payload); err == nil && validElementRef(m.VehicleID) {
			keys = append(keys, lane{vehicle: m.VehicleID})
		}
	case protocol.PacketVehicleInOut:
		if m, err := protocol.DecodeVehicleInOut(e.Payload); err == nil && validElementRef(m.VehicleID) {
			keys = append(keys, lane{vehicle: m.VehicleID})
		}
	case protocol.PacketPlayerPureSync, protocol.PacketPlayerVehiclePureSync, protocol.PacketPlayerKeySync, protocol.PacketPlayerBulletSync, protocol.PacketPedTask:
		s.mu.RLock()
		if p := s.players[e.ClientID]; p != nil && p.State == StateJoined && p.Spawned {
			source = clonePlayer(*p)
			done = make(chan struct{})
		}
		s.mu.RUnlock()
		if done != nil {
			if validElementRef(source.OccupiedVehicle) {
				keys = append(keys, lane{vehicle: source.OccupiedVehicle})
			}
			network.submit(func() { defer close(done); scope.relayed, relayErr = s.fastRelay(source, e) }, keys...)
		}
	}
	game.submit(func() {
		if done != nil {
			<-done
			s.mu.RLock()
			valid := sameSource(s.players[e.ClientID], source)
			s.mu.RUnlock()
			if !valid {
				s.publishInbound(e, PacketInboundProcessed, true, nil)
				return
			}
			scope.source = &source
		}
		handled, err := s.handle(scope, e)
		err = errors.Join(err, relayErr)
		s.publishInbound(e, PacketInboundProcessed, handled, err)
		if err != nil {
			s.logger.Warn("MTA packet rejected", "client", uint64(e.ClientID), "packet", e.PacketID.String(), "error", err)
		}
	}, keys...)
}
func sameSource(p *Player, v Player) bool {
	return p != nil && p.State == StateJoined && p.Spawned && p.ConnectionID == v.ConnectionID && p.streamEpoch == v.streamEpoch && p.SyncTimeContext == v.SyncTimeContext && p.WireVersion == v.WireVersion && p.OccupiedVehicle == v.OccupiedVehicle && p.OccupiedSeat == v.OccupiedSeat
}
func (s *Engine) fastRelay(p Player, e transport.Event) (bool, error) {
	switch e.PacketID {
	case protocol.PacketPlayerBulletSync, protocol.PacketPedTask:
		_, err := s.combat(p, e, true)
		return true, err
	case protocol.PacketPlayerKeySync:
		if p.keysAwaitingPureSync {
			return false, nil
		}
		s.mu.RLock()
		v, inVehicle := s.vehicles[p.OccupiedVehicle]
		s.mu.RUnlock()
		var layout protocol.KeySyncVehicle
		if inVehicle && p.OccupiedSeat == 0 {
			layout = protocol.KeySyncVehicle{Model: v.Model, HasHydraulics: v.HasHydraulics}
		}
		m, err := protocol.DecodePlayerKeySyncWithVehicle(p.profile, p.WireVersion, e.Payload, layout)
		if err != nil || m.HasWeapon && p.Weapons[m.WeaponSlot].Type != m.WeaponType {
			return false, nil
		}
		if inVehicle && p.OccupiedSeat == 0 {
			if m.Flags&8 == 0 {
				m.Vehicle = v.keySync
			}
			m.Flags |= 8
			m.Vehicle.Model = v.Model
			m.Vehicle.HasHydraulics = v.HasHydraulics
		}
		return true, s.replicateKeys(p, m, v, inVehicle)
	case protocol.PacketPlayerPureSync:
		m, err := protocol.DecodePlayerMovement(p.profile, p.WireVersion, e.Payload)
		if err == nil && !validElementRef(p.OccupiedVehicle) && m.TimeContext == p.SyncTimeContext {
			s.mu.RLock()
			s.normalizeMovementLocked(&p, &m)
			s.mu.RUnlock()
			return true, s.replicateMovement(p, m)
		}
	case protocol.PacketPlayerVehiclePureSync:
		s.mu.RLock()
		v, ok := s.vehicles[p.OccupiedVehicle]
		ok = ok && s.spatialVisibleLocked(v.ID, &p)
		s.mu.RUnlock()
		if ok {
			m, err := protocol.DecodePlayerVehicleMovement(p.profile, p.WireVersion, v.Model, e.Payload)
			if err == nil && m.Seat == p.OccupiedSeat && m.RemoteModel == int32(v.Model) && m.TimeContext == p.SyncTimeContext {
				return true, s.replicateVehicleMovement(p, m)
			}
		}
	}
	return false, nil
}
