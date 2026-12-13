//go:generate go run ../genbackend

package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"reflect"
	"sync"
	"time"
)

// Both endpoints can initiate a request. In particular SpawnPlayer can
// synchronously trigger OnPlayerSpawn while a command is still executing.
type frame struct {
	ID      uint64
	Method  string
	Data    []json.RawMessage
	Failure string
}
type link struct {
	net.Conn
	write   sync.Mutex
	mu      sync.Mutex
	next    uint64
	pending map[uint64]chan frame
	done    chan struct{}
}

func newLink(c net.Conn) *link {
	return &link{Conn: c, pending: make(map[uint64]chan frame), done: make(chan struct{})}
}
func (l *link) send(f frame) error {
	l.write.Lock()
	defer l.write.Unlock()
	l.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return json.NewEncoder(l.Conn).Encode(f)
}
func (l *link) serve(handle func(string, []json.RawMessage) ([]any, error)) {
	var requests sync.WaitGroup
	defer requests.Wait()
	defer close(l.done)
	defer l.Close()
	dec := json.NewDecoder(l.Conn)
	for {
		var f frame
		if dec.Decode(&f) != nil {
			return
		}
		if f.Method == "" {
			l.mu.Lock()
			ch := l.pending[f.ID]
			l.mu.Unlock()
			if ch != nil {
				ch <- f
			}
			continue
		}
		requests.Add(1)
		go func() {
			defer requests.Done()
			reply := frame{ID: f.ID}
			values, err := handle(f.Method, f.Data)
			if err == nil {
				reply.Data, err = pack(values)
			}
			if err != nil {
				reply.Failure = err.Error()
			}
			if l.send(reply) != nil {
				l.Close()
			}
		}()
	}
}
func pack(args []any) ([]json.RawMessage, error) {
	var data []json.RawMessage
	for _, a := range args {
		b, e := json.Marshal(a)
		if e != nil {
			return nil, e
		}
		data = append(data, b)
	}
	return data, nil
}
func (l *link) call(method string, args, out []any) error {
	data, err := pack(args)
	if err != nil {
		return err
	}
	l.mu.Lock()
	l.next++
	id := l.next
	ch := make(chan frame, 1)
	l.pending[id] = ch
	l.mu.Unlock()
	defer func() { l.mu.Lock(); delete(l.pending, id); l.mu.Unlock() }()
	if err = l.send(frame{ID: id, Method: method, Data: data}); err != nil {
		return err
	}
	select {
	case <-l.done:
		return net.ErrClosed
	case <-time.After(15 * time.Second):
		l.Close()
		return errors.New("gateway timeout")
	case r := <-ch:
		if r.Failure != "" {
			return errors.New(r.Failure)
		}
		if len(out) != len(r.Data) {
			return errors.New("gateway result mismatch")
		}
		for i, v := range out {
			if err = json.Unmarshal(r.Data[i], v); err != nil {
				return err
			}
		}
		return nil
	}
}

type remoteBackend struct {
	*Engine
	*link
}

// Only expose methods used by the public gameplay facades.
func invoke(target any, allowed reflect.Type, ctx Context, name string, data []json.RawMessage) (out []any, err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("%s: %v", name, v)
		}
	}()
	if _, ok := allowed.MethodByName(name); !ok {
		return nil, errors.New("unsupported method")
	}
	fn := reflect.ValueOf(target).MethodByName(name)
	t := fn.Type()
	var in []reflect.Value
	for i := 0; i < t.NumIn(); i++ {
		typ := t.In(i)
		if typ == reflect.TypeOf(ctx) {
			in = append(in, reflect.ValueOf(ctx))
			continue
		}
		if len(data) == 0 {
			return nil, errors.New("missing argument")
		}
		v := reflect.New(typ)
		if err = json.Unmarshal(data[0], v.Interface()); err != nil {
			return nil, err
		}
		data = data[1:]
		if typ.Kind() == reflect.Pointer && !v.Elem().IsNil() {
			event := v.Elem().Elem()
			if event.Kind() == reflect.Struct && event.FieldByName("Context").CanSet() {
				event.FieldByName("Context").Set(reflect.ValueOf(ctx))
				out = append(out, v.Elem().Interface())
			}
		}
		in = append(in, v.Elem())
	}
	if len(data) != 0 {
		return nil, errors.New("extra arguments")
	}
	call := fn.Call
	if t.IsVariadic() {
		call = fn.CallSlice
	}
	for _, v := range call(in) {
		if v.Type() == reflect.TypeFor[error]() {
			if !v.IsNil() {
				err = v.Interface().(error)
			}
		} else {
			out = append(out, v.Interface())
		}
	}
	return
}
