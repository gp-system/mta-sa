package engine

import (
	"sync"
	"sync/atomic"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type PacketDirection uint8

const (
	PacketInboundReceived PacketDirection = iota
	PacketInboundProcessed
	PacketOutboundAttempt
	PacketOutboundResult
)

type PacketObservation struct {
	Direction    PacketDirection
	ClientID     transport.ClientID
	ConnectionID uint64
	PacketID     protocol.PacketID
	Payload      []byte
	WireVersion  uint16
	Priority     protocol.Priority
	Reliability  protocol.Reliability
	Handled      bool
	Err          error
}

type AcceptedSync struct {
	PreviousPlayer  Player
	Player          Player
	PreviousVehicle *Vehicle
	Vehicle         *Vehicle
	Keys            *protocol.PlayerKeySync
	OnFoot          *protocol.PlayerPureSync
	InVehicle       *protocol.PlayerVehiclePureSync
}

type PacketSubscription struct {
	channel chan PacketObservation
	dropped atomic.Uint64
	once    sync.Once
	owner   *dispatcher
}

func (subscription *PacketSubscription) C() <-chan PacketObservation { return subscription.channel }
func (subscription *PacketSubscription) Events() <-chan PacketObservation {
	return subscription.channel
}
func (subscription *PacketSubscription) Dropped() uint64 { return subscription.dropped.Load() }
func (subscription *PacketSubscription) Close() {
	subscription.once.Do(func() { subscription.owner.removePacket(subscription) })
}

type SyncSubscription struct {
	channel chan AcceptedSync
	dropped atomic.Uint64
	once    sync.Once
	owner   *dispatcher
}

func (subscription *SyncSubscription) C() <-chan AcceptedSync      { return subscription.channel }
func (subscription *SyncSubscription) Events() <-chan AcceptedSync { return subscription.channel }
func (subscription *SyncSubscription) Dropped() uint64             { return subscription.dropped.Load() }
func (subscription *SyncSubscription) Close() {
	subscription.once.Do(func() { subscription.owner.removeSync(subscription) })
}

type dispatcher struct {
	mu      sync.Mutex
	packets map[*PacketSubscription]struct{}
	syncs   map[*SyncSubscription]struct{}
	closed  bool
}

func newDispatcher() *dispatcher {
	return &dispatcher{packets: make(map[*PacketSubscription]struct{}), syncs: make(map[*SyncSubscription]struct{})}
}
func (d *dispatcher) subscribePackets(size int) *PacketSubscription {
	if size < 0 {
		size = 0
	}
	s := &PacketSubscription{channel: make(chan PacketObservation, size), owner: d}
	d.mu.Lock()
	if d.closed {
		close(s.channel)
	} else {
		d.packets[s] = struct{}{}
	}
	d.mu.Unlock()
	return s
}
func (d *dispatcher) subscribeSync(size int) *SyncSubscription {
	if size < 0 {
		size = 0
	}
	s := &SyncSubscription{channel: make(chan AcceptedSync, size), owner: d}
	d.mu.Lock()
	if d.closed {
		close(s.channel)
	} else {
		d.syncs[s] = struct{}{}
	}
	d.mu.Unlock()
	return s
}
func (d *dispatcher) publishPacket(event PacketObservation) {
	event.Payload = append([]byte(nil), event.Payload...)
	d.mu.Lock()
	defer d.mu.Unlock()
	for s := range d.packets {
		copy := event
		copy.Payload = append([]byte(nil), event.Payload...)
		select {
		case s.channel <- copy:
		default:
			s.dropped.Add(1)
		}
	}
}
func (d *dispatcher) publishSync(event AcceptedSync) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for s := range d.syncs {
		event = cloneAcceptedSync(event)
		select {
		case s.channel <- event:
		default:
			s.dropped.Add(1)
		}
	}
}

func cloneAcceptedSync(event AcceptedSync) AcceptedSync {
	event.PreviousPlayer = clonePlayer(event.PreviousPlayer)
	event.Player = clonePlayer(event.Player)
	if event.PreviousVehicle != nil {
		value := *event.PreviousVehicle
		event.PreviousVehicle = &value
	}
	if event.Vehicle != nil {
		value := *event.Vehicle
		event.Vehicle = &value
	}
	if event.Keys != nil {
		value := *event.Keys
		event.Keys = &value
	}
	if event.OnFoot != nil {
		value := *event.OnFoot
		event.OnFoot = &value
	}
	if event.InVehicle != nil {
		value := *event.InVehicle
		event.InVehicle = &value
	}
	return event
}
func (d *dispatcher) removePacket(s *PacketSubscription) {
	d.mu.Lock()
	if _, ok := d.packets[s]; ok {
		delete(d.packets, s)
		close(s.channel)
	}
	d.mu.Unlock()
}
func (d *dispatcher) removeSync(s *SyncSubscription) {
	d.mu.Lock()
	if _, ok := d.syncs[s]; ok {
		delete(d.syncs, s)
		close(s.channel)
	}
	d.mu.Unlock()
}
func (d *dispatcher) close() {
	d.mu.Lock()
	if !d.closed {
		d.closed = true
		for s := range d.packets {
			close(s.channel)
			delete(d.packets, s)
		}
		for s := range d.syncs {
			close(s.channel)
			delete(d.syncs, s)
		}
	}
	d.mu.Unlock()
}
