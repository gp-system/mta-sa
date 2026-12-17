package event

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"

	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/server"
	"github.com/gp-system/mta-sa/transport"
)

type testDriver struct{ transport.Driver }

func (testDriver) Start(context.Context) error    { return nil }
func (testDriver) Stop() error                    { return nil }
func (testDriver) Events() <-chan transport.Event { return nil }

type startFunc func(server.Context) error

func (f startFunc) OnServerStart(c server.Context) error { return f(c) }

func TestSubscriptions(t *testing.T) {
	var logs bytes.Buffer
	s, err := server.New(server.WithTransport(testDriver{}), server.WithHTTPMode(server.HTTPExternal), server.WithLogger(slog.New(slog.NewTextHandler(&logs, nil))))
	if err != nil {
		t.Fatal(err)
	}
	var order []int
	start := startFunc(func(ctx server.Context) error {
		defer s.RequestShutdown()
		if tok, err := OnPlayerJoin(ctx, nil); tok != 0 || err == nil {
			t.Error("accepted nil callback")
		}
		if _, err := OnPlayerJoin(server.Context{}, func(server.Context, server.Player) error { return nil }); !errors.Is(err, server.ErrInvalidContext) {
			t.Error(err)
		}
		for i := range 3 {
			tok, err := OnShutdown(ctx, func(c server.Context, id protocol.ElementID) error {
				if id != server.RootElementID || c.Err() != nil {
					t.Error("bad shutdown source or context")
				}
				order = append(order, i)
				if i == 0 {
					return errors.New("test failure")
				}
				return nil
			})
			if err != nil {
				return err
			}
			if i == 1 && (!Unsubscribe(ctx, tok) || Unsubscribe(ctx, tok)) {
				t.Error("bad unsubscribe")
			}
		}
		checkPending(t, ctx)
		return nil
	})
	if err := s.RegisterHandler(start); err != nil {
		t.Fatal(err)
	}
	if err := s.Run(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(order, []int{0, 2}) || !strings.Contains(logs.String(), "onShutdown") || !strings.Contains(logs.String(), "test failure") {
		t.Fatalf("order %v logs %s", order, logs.String())
	}
}
