//go:build linux && cgo

package mtanet

/*
#cgo LDFLAGS: -ldl
#include <stdlib.h>
#include "native_shim.h"
*/
import "C"

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"unsafe"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/transport"
)

type Native struct {
	id               C.ushort
	events           chan transport.Event
	stopEvents       chan struct{}
	stopOnce         sync.Once
	mu               sync.Mutex
	started          bool
	closed           bool
	logger           *slog.Logger
	packetTrace      bool
	packetTraceBytes int
}

var active struct {
	sync.RWMutex
	driver *Native
}

func New(config Config, logger *slog.Logger) (*Native, error) {
	for label, path := range map[string]string{"wrapper": config.WrapperPath, "net module": config.NetModulePath} {
		if _, err := os.Stat(path); err != nil {
			return nil, fmt.Errorf("%s %q: %w", label, path, err)
		}
	}
	wrapperPath, err := filepath.Abs(config.WrapperPath)
	if err != nil {
		return nil, err
	}
	netPath, err := filepath.Abs(config.NetModulePath)
	if err != nil {
		return nil, err
	}
	idPath, err := filepath.Abs(config.ServerIDPath)
	if err != nil {
		return nil, err
	}
	if filepath.Base(idPath) != "server-id.keys" {
		return nil, fmt.Errorf("the current native wrapper hardcodes the filename server-id.keys; got %q", filepath.Base(idPath))
	}
	if err := os.MkdirAll(filepath.Dir(idPath), 0o700); err != nil {
		return nil, fmt.Errorf("create server ID directory: %w", err)
	}
	keyWasMissing := false
	if info, statErr := os.Stat(idPath); statErr == nil {
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("server id %q is not a regular file", idPath)
		}
	} else if errors.Is(statErr, os.ErrNotExist) {
		keyWasMissing = true
	} else {
		return nil, fmt.Errorf("server id %q: %w", idPath, statErr)
	}
	// Slipe's prebuilt 1.6 wrapper ignores the id_path argument and opens
	// "server-id.keys" from the process working directory. The Neon wrapper
	// honors it, but entering the directory keeps both wrapper ABIs supported.
	// Initialization is single-threaded.
	workingDirectory, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	if err := os.Chdir(filepath.Dir(idPath)); err != nil {
		return nil, fmt.Errorf("enter server ID directory: %w", err)
	}
	defer func() { _ = os.Chdir(workingDirectory) }()
	cWrapper := C.CString(wrapperPath)
	defer C.free(unsafe.Pointer(cWrapper))
	errorBuffer := make([]byte, 512)
	if result := C.load_wrapper(cWrapper, (*C.char)(unsafe.Pointer(&errorBuffer[0])), C.size_t(len(errorBuffer))); result != 0 {
		C.close_wrapper()
		return nil, fmt.Errorf("load native wrapper: %s", cString(errorBuffer))
	}

	traceBytes := config.PacketTraceBytes
	if traceBytes == 0 {
		traceBytes = 96
	}
	driver := &Native{
		stopEvents:       make(chan struct{}),
		events:           make(chan transport.Event, 8192),
		logger:           logger,
		packetTrace:      config.PacketTrace,
		packetTraceBytes: traceBytes,
	}
	active.Lock()
	if active.driver != nil {
		active.Unlock()
		C.close_wrapper()
		return nil, fmt.Errorf("only one native MTA transport is supported per process")
	}
	active.driver = driver
	active.Unlock()

	cNet := C.CString(netPath)
	cID := C.CString(idPath)
	cIP := C.CString(config.BindIP)
	cName := C.CString(config.ServerName)
	defer C.free(unsafe.Pointer(cNet))
	defer C.free(unsafe.Pointer(cID))
	defer C.free(unsafe.Pointer(cIP))
	defer C.free(unsafe.Pointer(cName))
	result := C.call_init(cNet, cID, cIP, C.ushort(config.Port), C.uint(config.MaxPlayers), cName, C.ulong(config.ExpectedVersion), C.ulong(config.VersionType))
	if keyWasMissing {
		if chmodErr := os.Chmod(idPath, 0o600); chmodErr != nil && result >= 0 {
			slog.Warn("could not restrict generated server ID permissions", "path", idPath, "error", chmodErr)
		}
	}
	if result < 0 {
		active.Lock()
		active.driver = nil
		active.Unlock()
		C.close_wrapper()
		return nil, initError(int(result))
	}
	driver.id = C.ushort(result)
	return driver, nil
}

func (n *Native) Events() <-chan transport.Event { return n.events }

func (n *Native) Start(ctx context.Context) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.closed {
		return fmt.Errorf("native transport is closed")
	}
	if !n.started {
		context.AfterFunc(ctx, n.stopReceiving)
		C.call_start(n.id)
		n.started = true
	}
	return nil
}

func (n *Native) stopReceiving() { n.stopOnce.Do(func() { close(n.stopEvents) }) }
func (n *Native) Stop() error {
	n.stopReceiving()
	n.mu.Lock()
	if n.closed {
		n.mu.Unlock()
		return nil
	}
	if n.started {
		C.call_stop(n.id)
	}
	// The current prebuilt Slipe wrapper starts an idle pulse thread from
	// stopNetWrapper. Destroying the wrapper or dlclosing it afterwards would
	// race that thread. Keep the native objects resident until process exit.
	n.closed = true
	n.mu.Unlock()
	return nil
}

func (n *Native) Send(client transport.ClientID, version uint16, packet protocol.OutboundPacket) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.closed {
		return fmt.Errorf("native transport is closed")
	}
	var data *C.uchar
	if len(packet.Payload) > 0 {
		data = (*C.uchar)(unsafe.Pointer(&packet.Payload[0]))
	}
	C.call_send(n.id, C.uint64_t(client), C.uchar(packet.ID), C.ushort(version), data, C.ulong(len(packet.Payload)), C.uchar(packet.Priority), C.uchar(packet.Reliability))
	n.tracePacket("out", client, packet.ID, packet.Payload,
		"wire_version", fmt.Sprintf("%#x", version),
		"priority", packet.Priority.String(),
		"reliability", packet.Reliability.String())
	return nil
}

func (n *Native) SetClientBitStreamVersion(client transport.ClientID, version uint16) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.closed {
		return fmt.Errorf("native transport is closed")
	}
	C.call_set_version(n.id, C.uint64_t(client), C.ushort(version))
	if n.packetTrace && n.logger != nil {
		n.logger.Debug("MTA client wire version selected", "client", uint64(client), "wire_version", fmt.Sprintf("%#x", version))
	}
	return nil
}

func (n *Native) ClientInfo(client transport.ClientID) (transport.ClientInfo, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.closed {
		return transport.ClientInfo{}, fmt.Errorf("native transport is closed")
	}
	serial := make([]byte, 64)
	extra := make([]byte, 80)
	version := make([]byte, 64)
	ip := make([]byte, 32)
	C.call_info(n.id, C.uint64_t(client), (*C.char)(unsafe.Pointer(&serial[0])), (*C.char)(unsafe.Pointer(&extra[0])), (*C.char)(unsafe.Pointer(&version[0])))
	C.call_ip(n.id, C.uint64_t(client), (*C.char)(unsafe.Pointer(&ip[0])))
	return transport.ClientInfo{Serial: cString(serial), Extra: cString(extra), Version: cString(version), IP: cString(ip)}, nil
}

func cString(data []byte) string {
	for index, value := range data {
		if value == 0 {
			return string(data[:index])
		}
	}
	return string(data)
}

func (n *Native) tracePacket(direction string, client transport.ClientID, packetID protocol.PacketID, payload []byte, extra ...any) {
	if !n.packetTrace || n.logger == nil {
		return
	}
	limit := n.packetTraceBytes
	if limit > len(payload) {
		limit = len(payload)
	}
	attributes := []any{
		"direction", direction,
		"client", uint64(client),
		"packet", packetID.String(),
		"packet_id", uint8(packetID),
		"bytes", len(payload),
		"payload_hex", hex.EncodeToString(payload[:limit]),
		"payload_truncated", limit < len(payload),
	}
	attributes = append(attributes, extra...)
	n.logger.Debug("MTA packet trace", attributes...)
}

//export goMTAPacketCallback
func goMTAPacketCallback(packetID C.uchar, address C.uint64_t, payload *C.char, size C.ulong, hasPing C.bool, ping C.uint) {
	active.RLock()
	driver := active.driver
	active.RUnlock()
	if driver == nil {
		return
	}
	var data []byte
	if payload != nil && size > 0 {
		data = C.GoBytes(unsafe.Pointer(payload), C.int(size))
	}
	event := transport.Event{ClientID: transport.ClientID(address), PacketID: protocol.PacketID(packetID), Payload: data}
	if hasPing {
		value := uint32(ping)
		event.Ping = &value
	}
	pingValue := any("unavailable")
	if event.Ping != nil {
		pingValue = *event.Ping
	}
	driver.tracePacket("in", event.ClientID, event.PacketID, event.Payload, "ping_ms", pingValue)
	select {
	case driver.events <- event:
	case <-driver.stopEvents:
	}
}
