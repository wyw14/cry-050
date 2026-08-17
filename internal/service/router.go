package service

import (
	"context"
	"net/http"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/cry050/community-kitchen/internal/config"
	"github.com/cry050/community-kitchen/internal/platform/logger"
	httptransport "github.com/cry050/community-kitchen/internal/transport/http"
	"go.uber.org/zap"
)

// Server is the top-level application shell. It owns the HTTP server, the
// service dependencies, and the graceful shutdown logic.
type Server struct {
	cfg      *config.Config
	logger   *zap.Logger
	services *application.Services
	deps     *application.Deps
	srv      *http.Server
}

// New constructs a Server backed by in-memory repositories. The dev / demo
// build uses this; production deployments wire a PostgreSQL pool instead.
func New(cfg *config.Config) (*Server, error) {
	lg, err := logger.New(cfg.Logging.Level, cfg.Logging.Format, cfg.Logging.Output)
	if err != nil {
		return nil, err
	}
	deps := application.NewInMemoryDeps(lg)
	services := application.NewServices(deps)

	root := httptransport.NewRouter(cfg, services, deps, lg)

	srv := &http.Server{
		Addr:         cfg.Server.Host + ":" + itoa(cfg.Server.Port),
		Handler:      root,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	return &Server{
		cfg:      cfg,
		logger:   lg,
		services: services,
		deps:     deps,
		srv:      srv,
	}, nil
}

// Run starts the HTTP server. It blocks until the context is cancelled or
// an unrecoverable error occurs.
func (s *Server) Run(ctx context.Context) error {
	s.logger.Info("server starting", zap.String("addr", s.srv.Addr))
	go func() {
		<-ctx.Done()
		s.Shutdown()
	}()
	if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Shutdown performs a graceful shutdown.
func (s *Server) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.Server.ShutdownTimeout)
	defer cancel()
	if err := s.srv.Shutdown(ctx); err != nil {
		s.logger.Error("shutdown error", zap.Error(err))
	}
}

// used internally to convert port to string without importing strconv in many places.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
