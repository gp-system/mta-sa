package engine

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

// DebugOptions describes a script diagnostic. Levels 0 (debug) and 4
// (custom) accept RGB, defaulting to white. Levels 1-3 use fixed colors.
type DebugOptions struct {
	Level                                  int
	RGB                                    *[3]byte
	Resource, File, Context, CorrelationID string
	Line                                   uint32
}

type debugState struct {
	mu              sync.Mutex
	sequence        uint32
	history         []protocol.DebugEvent // oldest first
	period, matched int
	lastOutput      time.Time
}

func (s *Engine) GetPlayerScriptDebugLevel(id transport.ClientID) (int, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p := s.players[id]
	if p == nil || p.State != StateJoined {
		return 0, false
	}
	return p.ScriptDebugLevel, true
}

func (s *Engine) SetPlayerScriptDebugLevel(id transport.ClientID, level int) error {
	return s.setDebug(id, level, false)
}

func (s *Engine) SetPlayerDebugMode(id transport.ClientID, mode int) error {
	return s.setDebug(id, mode, true)
}

func (s *Engine) setDebug(id transport.ClientID, mode int, command bool) error {
	if mode < 0 || mode > 4 || (!command && mode == 4) {
		return fmt.Errorf("server: invalid script debug mode %d", mode)
	}
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.RLock()
	p := s.players[id]
	if p == nil {
		s.mu.RUnlock()
		return unknownPlayer(id)
	}
	if p.State != StateJoined {
		s.mu.RUnlock()
		return fmt.Errorf("server: player %d has not joined", id)
	}
	version := p.WireVersion
	s.mu.RUnlock()
	level := min(mode, 3)
	packets := []protocol.OutboundPacket{protocol.EncodeSetPlayerScriptDebugLevel(byte(level)), protocol.EncodeToggleDebugger(mode != 0 && mode != 4)}
	if command {
		packets = append(packets, protocol.EncodeToggleDevTools(mode == 4))
	}
	for _, packet := range packets {
		if err := s.send(id, version, packet); err != nil {
			return err
		}
	}
	s.mu.Lock()
	p.ScriptDebugLevel = level
	s.mu.Unlock()
	return nil
}

var debugEpoch = time.Now()

func (s *Engine) OutputDebugString(message string, opts DebugOptions) error {
	colors := [5][3]byte{{255, 255, 255}, {255, 0, 0}, {255, 128, 0}, {0, 255, 0}, {255, 255, 255}}
	if opts.Level < 0 || opts.Level >= len(colors) {
		return fmt.Errorf("invalid debug message level %d", opts.Level)
	}
	rgb := colors[opts.Level]
	if opts.RGB != nil && (opts.Level == 0 || opts.Level == 4) {
		rgb = *opts.RGB
	}
	d := &s.debug
	d.mu.Lock()
	defer d.mu.Unlock()
	d.sequence++
	now := time.Now()
	e := protocol.DebugEvent{Sequence: d.sequence, Timestamp: uint32(now.Sub(debugEpoch).Milliseconds()), Severity: byte(opts.Level), RGB: rgb, Category: "script", Resource: opts.Resource, File: opts.File, Line: opts.Line, Context: opts.Context, Message: message, CorrelationID: opts.CorrelationID, RepeatCount: 1}
	return s.emitDebug(d.add(e), now)
}

func sameDiagnostic(a, b protocol.DebugEvent) bool {
	a.Sequence, a.Timestamp, a.CorrelationID = b.Sequence, b.Timestamp, b.CorrelationID
	return a == b
}

// Match repeated runs of up to four lines, as in CDuplicateLineFilter.
func (d *debugState) add(e protocol.DebugEvent) []protocol.DebugEvent {
	var out []protocol.DebugEvent
	n := len(d.history)
	if d.period > 0 {
		if sameDiagnostic(e, d.history[n-d.period+d.matched%d.period]) {
			d.matched++
			return nil
		}
		out = d.flush()
	} else {
		for i := n - 1; i >= 0; i-- {
			if sameDiagnostic(e, d.history[i]) {
				d.period = n - i
				d.matched = 1
				return nil
			}
		}
	}
	if len(d.history) == 4 {
		d.history = d.history[1:]
	}
	d.history = append(d.history, e)
	return append(out, e)
}

func (d *debugState) flush() []protocol.DebugEvent {
	if d.period == 0 {
		return nil
	}
	pattern := d.history[len(d.history)-d.period:]
	var out []protocol.DebugEvent
	if count := d.matched / d.period; count > 0 {
		for _, e := range pattern {
			e.RepeatCount = uint32(count)
			out = append(out, e)
		}
	}
	out = append(out, pattern[:d.matched%d.period]...)
	d.history = nil
	d.period, d.matched = 0, 0
	return out
}

func (s *Engine) flushDebug(now time.Time) {
	d := &s.debug
	d.mu.Lock()
	defer d.mu.Unlock()
	if now.IsZero() || now.Sub(d.lastOutput) > 5*time.Second {
		if err := s.emitDebug(d.flush(), now); err != nil {
			s.logger.Warn("debug forwarding failed", "error", err)
		}
	}
}

func (s *Engine) emitDebug(events []protocol.DebugEvent, now time.Time) error {
	var result error
	for _, e := range events {
		s.debug.lastOutput = now
		s.logger.Info(e.Message, "category", e.Category, "severity", e.Severity, "resource", e.Resource, "file", e.File, "line", e.Line, "repeat", e.RepeatCount)
		if err := s.broadcastDebug(e); err != nil {
			result = errors.Join(result, err)
		}
	}
	return result
}

func (s *Engine) broadcastDebug(e protocol.DebugEvent) error {
	minimum := 3
	if e.Severity == 1 || e.Severity == 2 {
		minimum = int(e.Severity)
	}
	s.streamMu.Lock()
	defer s.streamMu.Unlock()
	s.mu.RLock()
	recipients := make(map[transport.ClientID]uint16)
	for id, p := range s.players {
		if p.State == StateJoined && p.ScriptDebugLevel >= minimum {
			recipients[id] = p.WireVersion
		}
	}
	s.mu.RUnlock()
	if len(recipients) == 0 {
		return nil
	}
	packet := protocol.EncodeDebugEvent(e)
	var result error
	for id, version := range recipients {
		if err := s.send(id, version, packet); err != nil {
			result = errors.Join(result, fmt.Errorf("debug player %d: %w", id, err))
		}
	}
	return result
}
