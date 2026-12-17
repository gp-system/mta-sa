package engine

import (
	"context"
	"errors"
	"time"
)

var ErrInvalidContext = errors.New("server: invalid gameplay context")

// Context is the gameplay scope for one Server lifecycle. It implements
// context.Context while retaining the authoritative server instance.
// Its zero value is invalid.
type Context struct {
	parent  context.Context
	relayed bool
	source  *Player
	engine  *Engine
}

func (s *Engine) newContext(parent context.Context) Context {
	if parent == nil {
		panic("cannot create context from nil parent")
	}
	return Context{parent: parent, engine: s}
}

func (ctx Context) Deadline() (time.Time, bool) {
	if ctx.parent == nil {
		return time.Time{}, false
	}
	return ctx.parent.Deadline()
}
func (ctx Context) Done() <-chan struct{} {
	if ctx.parent == nil {
		return nil
	}
	return ctx.parent.Done()
}
func (ctx Context) Err() error {
	if ctx.parent == nil {
		return ErrInvalidContext
	}
	return ctx.parent.Err()
}
func (ctx Context) Value(key any) any {
	if ctx.parent == nil {
		return nil
	}
	return ctx.parent.Value(key)
}

func requireContext(ctx Context) *Engine {
	if ctx.parent == nil || ctx.engine == nil {
		panic(ErrInvalidContext)
	}
	return ctx.engine
}

func WithCancel(parent Context) (Context, context.CancelFunc) {
	engine := requireContext(parent)
	ctx, cancel := context.WithCancel(parent)
	return engine.newContext(ctx), cancel
}

func WithDeadline(parent Context, deadline time.Time) (Context, context.CancelFunc) {
	engine := requireContext(parent)
	ctx, cancel := context.WithDeadline(parent, deadline)
	return engine.newContext(ctx), cancel
}

func WithTimeout(parent Context, timeout time.Duration) (Context, context.CancelFunc) {
	engine := requireContext(parent)
	ctx, cancel := context.WithTimeout(parent, timeout)
	return engine.newContext(ctx), cancel
}

func WithoutCancel(parent Context) Context {
	return requireContext(parent).newContext(context.WithoutCancel(parent))
}

// FromContext resolves the authoritative engine for the public API facades.
func FromContext(ctx Context) (*Engine, error) {
	if ctx.parent == nil || ctx.engine == nil {
		return nil, ErrInvalidContext
	}
	return ctx.engine, nil
}

func MustFromContext(ctx Context) gameplayBackend {
	engine, err := FromContext(ctx)
	if err != nil {
		panic(err)
	}
	if remote := engine.remote.Load(); remote != nil {
		return remote
	}
	return engine
}
