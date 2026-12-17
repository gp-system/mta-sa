package engine

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"

	"github.com/gp-system/mta-sa/mtanet"
	"github.com/gp-system/mta-sa/protocol"
	"github.com/gp-system/mta-sa/resource"
	"github.com/gp-system/mta-sa/transport"
)

var (
	ErrServerRunning = errors.New("server is running")
	ErrServerStopped = errors.New("server has stopped")
)

type LifecycleError struct {
	Operation string
	State     string
	Err       error
}

func (err *LifecycleError) Error() string {
	return fmt.Sprintf("server: cannot %s while %s: %v", err.Operation, err.State, err.Err)
}
func (err *LifecycleError) Unwrap() error { return err.Err }

type lifecycleState uint8

const (
	lifecycleNew lifecycleState = iota
	lifecycleRunning
	lifecycleStopped
)

type HTTPMode uint8

const (
	HTTPManaged HTTPMode = iota
	HTTPExternal
)

type Option func(*construction) error
type construction struct {
	hot         HotRestartConfig
	config      ServerConfig
	native      mtanet.Config
	driver      transport.Driver
	catalog     *resource.Catalog
	logger      *slog.Logger
	httpServer  *http.Server
	httpBind    string
	httpEnabled bool
	resourceDir string
}

func defaults() construction {
	return construction{
		config: ServerConfig{
			Name:           "MTA Newgen",
			BindIP:         "0.0.0.0",
			GamePort:       22003,
			MaxPlayers:     32,
			WelcomeMessage: "MTA Newgen Go server",
			Protocol: ProtocolConfig{
				Profiles: []protocol.Profile{
					protocol.MTANeon202608,
				},
			},
			HTTP: HTTPConfig{
				Bind:           "0.0.0.0:22005",
				PublicPort:     22005,
				MaxConnections: 4,
			},
		},
		native: mtanet.Config{
			WrapperPath:     "runtime/NetModuleWrapper-neon.so",
			NetModulePath:   "runtime/net-neon.so",
			ServerIDPath:    "runtime/server-id.keys",
			BindIP:          "0.0.0.0",
			Port:            22003,
			MaxPlayers:      32,
			ServerName:      "MTA Newgen",
			ExpectedVersion: protocol.MTANeon202608.ServerNetVersion,
			VersionType:     protocol.MTANeon202608.VersionType,
		},
		logger:      slog.Default(),
		httpBind:    "0.0.0.0:22005",
		httpEnabled: true,
	}
}

func New(options ...Option) (*Engine, error) {
	c := defaults()
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("server: nil option")
		}
		if err := option(&c); err != nil {
			return nil, err
		}
	}
	if c.driver == nil {
		c.driver = &lazyNative{config: c.native, logger: c.logger}
	}
	handlers := &handlerSet{}
	core, err := newServer(c.config, c.driver, c.catalog, handlers, c.logger)
	if err != nil {
		return nil, err
	}
	core.hot = c.hot
	core.handlers, core.httpServer, core.httpBind, core.httpEnabled, core.resourceDir = handlers, c.httpServer, c.httpBind, c.httpEnabled, c.resourceDir
	return core, nil
}

// NewWithDependencies is the migration bridge for embedders which already
// construct the transport and catalog themselves.
func NewWithDependencies(config ServerConfig, driver transport.Driver, catalog *resource.Catalog, handler Handler, logger *slog.Logger) (*Engine, error) {
	if handler == nil {
		handler = NopHandler{}
	}
	core, err := newServer(config, driver, catalog, handler, logger)
	if err != nil {
		return nil, err
	}
	core.httpEnabled = false
	return core, nil
}

func WithTransport(driver transport.Driver) Option {
	return func(c *construction) error {
		if driver == nil {
			return fmt.Errorf("server: nil transport")
		}
		c.driver = driver
		return nil
	}
}
func WithResourceCatalog(catalog *resource.Catalog) Option {
	return func(c *construction) error { c.catalog = catalog; return nil }
}
func WithName(name string) Option {
	return func(c *construction) error {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("server: empty name")
		}
		c.config.Name = name
		c.native.ServerName = name
		return nil
	}
}
func WithBindIP(ip string) Option {
	return func(c *construction) error {
		if net.ParseIP(ip) == nil {
			return fmt.Errorf("server: invalid bind IP %q", ip)
		}
		c.native.BindIP = ip
		c.config.BindIP = ip
		return nil
	}
}
func WithGamePort(port uint16) Option {
	return func(c *construction) error {
		if port == 0 {
			return fmt.Errorf("server: game port must be non-zero")
		}
		c.native.Port = port
		c.config.GamePort = port
		return nil
	}
}
func WithMaxPlayers(max uint32) Option {
	return func(c *construction) error {
		if max == 0 {
			return fmt.Errorf("server: max players must be positive")
		}
		c.native.MaxPlayers = max
		c.config.MaxPlayers = max
		return nil
	}
}
func WithWelcomeMessage(message string) Option {
	return func(c *construction) error { c.config.WelcomeMessage = message; return nil }
}
func WithPassword(password string) Option {
	return func(c *construction) error { c.config.Password = password; return nil }
}
func WithVoice(voice VoiceConfig) Option {
	return func(c *construction) error { c.config.Voice = voice; return nil }
}
func WithLogger(logger *slog.Logger) Option {
	return func(c *construction) error {
		if logger == nil {
			return fmt.Errorf("server: nil logger")
		}
		c.logger = logger
		return nil
	}
}
func WithHTTPBind(address string) Option {
	return func(c *construction) error {
		if _, _, err := net.SplitHostPort(address); err != nil {
			return fmt.Errorf("server: invalid HTTP bind: %w", err)
		}
		c.httpBind = address
		c.config.HTTP.Bind = address
		return nil
	}
}
func WithHTTPPublicPort(port uint16) Option {
	return func(c *construction) error {
		if port == 0 {
			return fmt.Errorf("server: HTTP public port must be non-zero")
		}
		c.config.HTTP.PublicPort = port
		return nil
	}
}
func WithHTTPMode(mode HTTPMode) Option {
	return func(c *construction) error {
		switch mode {
		case HTTPManaged:
			c.httpEnabled = true
		case HTTPExternal:
			c.httpEnabled = false
		default:
			return fmt.Errorf("server: invalid HTTP mode")
		}
		return nil
	}
}
func WithHTTPServer(server *http.Server) Option {
	return func(c *construction) error {
		if server == nil {
			return fmt.Errorf("server: nil HTTP server")
		}
		c.httpServer = server
		c.httpEnabled = true
		if server.Addr != "" {
			c.httpBind = server.Addr
			c.config.HTTP.Bind = server.Addr
		}
		return nil
	}
}
func WithResourceDirectory(directory string) Option {
	return func(c *construction) error {
		if strings.TrimSpace(directory) == "" {
			return fmt.Errorf("server: empty resource directory")
		}
		c.resourceDir = directory
		return nil
	}
}
func WithBootstrapResources(names ...string) Option {
	return func(c *construction) error {
		c.config.BootstrapResources = append([]string(nil), names...)
		return nil
	}
}

func (s *Engine) mutable(operation string) error {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	switch s.lifecycle {
	case lifecycleRunning:
		return &LifecycleError{operation, "running", ErrServerRunning}
	case lifecycleStopped:
		return &LifecycleError{operation, "stopped", ErrServerStopped}
	default:
		return nil
	}
}
func (s *Engine) SetName(v string) error {
	if err := s.mutable("set name"); err != nil {
		return err
	}
	if strings.TrimSpace(v) == "" {
		return fmt.Errorf("server: empty name")
	}
	s.config.Name = v
	if d, ok := s.driver.(*lazyNative); ok {
		d.config.ServerName = v
	}
	return nil
}
func (s *Engine) SetWelcomeMessage(v string) error {
	if err := s.mutable("set welcome message"); err != nil {
		return err
	}
	s.config.WelcomeMessage = v
	return nil
}
func (s *Engine) SetPassword(v string) error {
	if err := s.mutable("set password"); err != nil {
		return err
	}
	s.config.Password = v
	return nil
}
func (s *Engine) SetVoice(v VoiceConfig) error {
	if err := s.mutable("set voice"); err != nil {
		return err
	}
	if v.SampleRate > 3 || v.Quality > 15 {
		return fmt.Errorf("server: voice sample rate or quality exceeds its protocol bit width")
	}
	s.config.Voice = v
	return nil
}
func (s *Engine) SetResourceDirectory(v string) error {
	if err := s.mutable("set resource directory"); err != nil {
		return err
	}
	if strings.TrimSpace(v) == "" {
		return fmt.Errorf("server: empty resource directory")
	}
	s.resourceDir = v
	return nil
}
func (s *Engine) SetGamePort(v uint16) error {
	if err := s.mutable("set game port"); err != nil {
		return err
	}
	if v == 0 {
		return fmt.Errorf("server: game port must be non-zero")
	}
	s.config.GamePort = v
	if d, ok := s.driver.(*lazyNative); ok {
		d.config.Port = v
	}
	return nil
}
func (s *Engine) SetMaxPlayers(v uint32) error {
	if err := s.mutable("set max players"); err != nil {
		return err
	}
	if v == 0 {
		return fmt.Errorf("server: max players must be positive")
	}
	s.config.MaxPlayers = v
	if d, ok := s.driver.(*lazyNative); ok {
		d.config.MaxPlayers = v
	}
	return nil
}
func (s *Engine) SetLogger(v *slog.Logger) error {
	if err := s.mutable("set logger"); err != nil {
		return err
	}
	if v == nil {
		return fmt.Errorf("server: nil logger")
	}
	s.logger = v
	if d, ok := s.driver.(*lazyNative); ok {
		d.logger = v
	}
	return nil
}
func (s *Engine) SetHTTPServer(v *http.Server) error {
	if err := s.mutable("set HTTP server"); err != nil {
		return err
	}
	if v == nil {
		return fmt.Errorf("server: nil HTTP server")
	}
	s.httpServer = v
	s.httpEnabled = true
	if v.Addr != "" {
		s.httpBind = v.Addr
		s.config.HTTP.Bind = v.Addr
	}
	return nil
}
func (s *Engine) SetBindIP(v string) error {
	if err := s.mutable("set bind IP"); err != nil {
		return err
	}
	if net.ParseIP(v) == nil {
		return fmt.Errorf("server: invalid bind IP %q", v)
	}
	s.config.BindIP = v
	if d, ok := s.driver.(*lazyNative); ok {
		d.config.BindIP = v
	}
	return nil
}
func (s *Engine) SetHTTPBind(v string) error {
	if err := s.mutable("set HTTP bind"); err != nil {
		return err
	}
	if _, _, e := net.SplitHostPort(v); e != nil {
		return e
	}
	s.httpBind = v
	s.config.HTTP.Bind = v
	return nil
}
func (s *Engine) SetHTTPPublicPort(v uint16) error {
	if err := s.mutable("set HTTP public port"); err != nil {
		return err
	}
	if v == 0 {
		return fmt.Errorf("server: HTTP public port must be non-zero")
	}
	s.config.HTTP.PublicPort = v
	return nil
}
func (s *Engine) SetHTTPMode(v HTTPMode) error {
	if err := s.mutable("set HTTP mode"); err != nil {
		return err
	}
	if v > HTTPExternal {
		return fmt.Errorf("server: invalid HTTP mode")
	}
	s.httpEnabled = v == HTTPManaged
	return nil
}

func (s *Engine) RegisterHandler(handler any) error {
	if err := s.mutable("register handler"); err != nil {
		return err
	}
	if s.handlers == nil {
		return fmt.Errorf("server: handler registry unavailable for legacy construction")
	}
	return s.handlers.add(handler)
}
func (s *Engine) AddCommandHandler(handler CommandHandler) (HandlerToken, error) {
	if handler == nil {
		return 0, fmt.Errorf("server: nil command handler")
	}
	command := strings.TrimSpace(handler.Command())
	if command == "" {
		return 0, fmt.Errorf("server: empty command")
	}
	return s.input.AddCommandHandler(command, CommandHandlerFunc(handler.HandleCommand)), nil
}
func (s *Engine) RemoveCommandHandler(token HandlerToken) bool { return s.input.Remove(token) }

func (s *Engine) HTTPHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		catalog := s.resources
		s.mu.RUnlock()
		if catalog == nil {
			http.NotFound(w, r)
			return
		}
		catalog.HTTPHandler().ServeHTTP(w, r)
	})
}

func (s *Engine) Run() error {
	s.lifecycleMu.Lock()
	if s.lifecycle == lifecycleRunning {
		s.lifecycleMu.Unlock()
		return &LifecycleError{"run", "running", ErrServerRunning}
	}
	if s.lifecycle == lifecycleStopped {
		s.lifecycleMu.Unlock()
		return &LifecycleError{"run", "stopped", ErrServerStopped}
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.lifecycle = lifecycleRunning
	s.runCancel = cancel
	s.runParent = ctx
	s.runDone = make(chan struct{})
	done := s.runDone
	s.lifecycleMu.Unlock()
	defer func() {
		s.lifecycleMu.Lock()
		s.lifecycle = lifecycleStopped
		s.runCancel = nil
		close(done)
		s.lifecycleMu.Unlock()
	}()
	if s.hot.Enabled {
		s.logger.Warn("Hot restart is enabled. For development use only. Game state and events may be lost during restarts.")
		err := s.runWorker(ctx)
		cancel()
		s.dispatcher.close()
		s.lifecycleMu.Lock()
		s.shutdownErr = err
		s.lifecycleMu.Unlock()
		return err
	}
	type result struct {
		name string
		err  error
	}
	results := make(chan result, 2)
	components := 1
	go func() { results <- result{"game server", s.runCore(ctx)} }()
	var httpServer *http.Server
	if s.httpEnabled {
		components++
		httpServer = s.httpServer
		if httpServer == nil {
			httpServer = &http.Server{Addr: s.httpBind}
		}
		if httpServer.Addr == "" {
			httpServer.Addr = s.httpBind
		}
		if httpServer.Handler == nil {
			httpServer.Handler = s.HTTPHandler()
		}
		s.httpServer = httpServer
		listener, err := net.Listen("tcp", httpServer.Addr)
		if err != nil {
			cancel()
			<-results
			return fmt.Errorf("HTTP server: %w", err)
		}
		s.logger.Info("resource HTTP server listening", "address", listener.Addr().String(), "public_port", s.config.HTTP.PublicPort)
		go func() {
			err := httpServer.Serve(listener)
			if errors.Is(err, http.ErrServerClosed) {
				err = nil
			}
			results <- result{"HTTP server", err}
		}()
	}
	first := <-results
	cancel()
	if httpServer != nil {
		_ = httpServer.Shutdown(context.Background())
	}
	for i := 1; i < components; i++ {
		other := <-results
		if first.err == nil {
			first = other
		}
	}
	if first.err != nil {
		return fmt.Errorf("%s: %w", first.name, first.err)
	}
	return nil
}

// RunContext is retained for low-level embedders during migration. New code
// should use Run together with Shutdown.
func (s *Engine) RunContext(ctx context.Context) error { return s.runCore(ctx) }

func (s *Engine) RequestShutdown() error {
	s.lifecycleMu.Lock()
	defer s.lifecycleMu.Unlock()
	if s.lifecycle == lifecycleNew {
		return &LifecycleError{"request shutdown", "not started", ErrServerStopped}
	}
	if s.lifecycle == lifecycleStopped {
		return nil
	}
	s.runCancel()
	return nil
}
func (s *Engine) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("server: nil shutdown context")
	}
	s.lifecycleMu.Lock()
	if s.lifecycle == lifecycleNew {
		s.lifecycle = lifecycleStopped
		s.lifecycleMu.Unlock()
		err := s.driver.Stop()
		s.dispatcher.close()
		return err
	}
	if s.lifecycle == lifecycleStopped && s.runDone == nil {
		err := s.shutdownErr
		s.lifecycleMu.Unlock()
		return err
	}
	s.lifecycleMu.Unlock()
	if err := s.RequestShutdown(); err != nil {
		return err
	}
	s.lifecycleMu.Lock()
	done := s.runDone
	s.lifecycleMu.Unlock()
	select {
	case <-done:
		s.lifecycleMu.Lock()
		err := s.shutdownErr
		s.lifecycleMu.Unlock()
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

type lazyNative struct {
	mu     sync.Mutex
	config mtanet.Config
	logger *slog.Logger
	driver transport.Driver
}

func (d *lazyNative) Start(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.driver != nil {
		return fmt.Errorf("server: native transport already started")
	}
	driver, err := mtanet.New(d.config, d.logger)
	if err != nil {
		return err
	}
	d.driver = driver
	return driver.Start(ctx)
}
func (d *lazyNative) Stop() error {
	d.mu.Lock()
	driver := d.driver
	d.mu.Unlock()
	if driver == nil {
		return nil
	}
	return driver.Stop()
}
func (d *lazyNative) Events() <-chan transport.Event {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.driver == nil {
		ch := make(chan transport.Event)
		close(ch)
		return ch
	}
	return d.driver.Events()
}
func (d *lazyNative) Send(id transport.ClientID, v uint16, p protocol.OutboundPacket) error {
	d.mu.Lock()
	x := d.driver
	d.mu.Unlock()
	if x == nil {
		return errors.New("transport not started")
	}
	return x.Send(id, v, p)
}
func (d *lazyNative) SetClientBitStreamVersion(id transport.ClientID, v uint16) error {
	d.mu.Lock()
	x := d.driver
	d.mu.Unlock()
	if x == nil {
		return errors.New("transport not started")
	}
	return x.SetClientBitStreamVersion(id, v)
}
func (d *lazyNative) ClientInfo(id transport.ClientID) (transport.ClientInfo, error) {
	d.mu.Lock()
	x := d.driver
	d.mu.Unlock()
	if x == nil {
		return transport.ClientInfo{}, errors.New("transport not started")
	}
	return x.ClientInfo(id)
}
