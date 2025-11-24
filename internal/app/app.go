package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	cfgpkg "github.com/ratheeshkumar25/mt5-bridge-testt/internal/pkg/config"
	logpkg "github.com/ratheeshkumar25/mt5-bridge-testt/internal/pkg/log"
	metricspkg "github.com/ratheeshkumar25/mt5-bridge-testt/internal/pkg/metrics"

	httpapi "github.com/ratheeshkumar25/mt5-bridge-testt/internal/adapter/api"
	mtsocketadapter "github.com/ratheeshkumar25/mt5-bridge-testt/internal/adapter/mtsocket"
	mysqladapter "github.com/ratheeshkumar25/mt5-bridge-testt/internal/adapter/mysql"
	natsadapter "github.com/ratheeshkumar25/mt5-bridge-testt/internal/adapter/nats"

	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/domain"
	"github.com/ratheeshkumar25/mt5-bridge-testt/internal/app/usecase"
)

type App struct {
	cfg  *cfgpkg.Config
	repo *mysqladapter.MySQLRepo
	nats *natsadapter.NatsClient
	mt   *mtsocketadapter.TCPClient
	api  *httpapi.FiberServer
}

// Run is called from main()
func Run() error {
	a := &App{}
	return a.start()
}

func (a *App) start() error {
	// =============================
	// Load Config
	// =============================
	a.cfg = cfgpkg.Load()

	// =============================
	// Init Logger
	// =============================
	logpkg.Init(a.cfg.LogJSON, a.cfg.LogLevel)
	logpkg.Info("configuration loaded", "env", a.cfg.AppEnv)

	// =============================
	// Init Metrics
	// =============================
	metricspkg.Init()

	// =============================
	// Init MySQL
	// =============================
	mysqlCfg := mysqladapter.Config{
		DSN:             a.cfg.MySQLDSN,
		MaxOpenConns:    a.cfg.MySQLMaxOpen,
		MaxIdleConns:    a.cfg.MySQLMaxIdle,
		ConnMaxLifetime: a.cfg.MySQLConnLife,
		ConnMaxIdleTime: a.cfg.MySQLConnIdle,
	}
	repo, err := mysqladapter.New(mysqlCfg)
	if err != nil {
		return err
	}
	a.repo = repo
	logpkg.Info("connected to mysql")

	// =============================
	// Init NATS
	// =============================
	natsCfg := natsadapter.Config{
		URL:       a.cfg.NATSUrl,
		CredsFile: a.cfg.NATSCreds,
		EnableJet: a.cfg.NATSEnableJet,
	}
	a.nats = natsadapter.New(natsCfg)

	ctxN, cancelN := context.WithTimeout(context.Background(), 10*time.Second)
	if err := a.nats.Connect(ctxN); err != nil {
		cancelN()
		return err
	}
	cancelN()
	logpkg.Info("connected to nats")

	// =============================
	// Init MTsocket (TCP)
	// =============================
	a.mt = mtsocketadapter.New(a.cfg.MTSocketAddr)
	a.mt.OnMessage(func(msg domain.MTResponse) {
		logpkg.Info("unsolicited mt5 message", "msg", msg)
	})

	ctxM, cancelM := context.WithTimeout(context.Background(), 10*time.Second)
	if err := a.mt.Connect(ctxM); err != nil {
		cancelM()
		return err
	}
	cancelM()
	logpkg.Info("connected to mtsocket ea")

	// =============================
	// Init UseCases
	// =============================
	uc := usecase.NewOrderUseCase(a.repo, a.nats, a.mt)

	// =============================
	// Init HTTP API (Fiber)
	// =============================
	a.api = httpapi.NewFiberServer(a.cfg.HTTPAddr, uc)

	// Start HTTP server
	go func() {
		if err := a.api.Start(); err != nil {
			logpkg.Error("api server stopped", "err", err)
		}
	}()
	logpkg.Info("api server started", "addr", a.cfg.HTTPAddr)

	// =============================
	// Graceful shutdown
	// =============================
	return a.waitForShutdown()
}

func (a *App) waitForShutdown() error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	sig := <-quit
	logpkg.Info("shutdown signal received", "signal", sig.String())

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// stop HTTP API
	_ = a.api.Shutdown(ctx)

	// drain NATS connection
	_ = a.nats.Drain()

	// close MTsocket
	_ = a.mt.Close()

	// close MySQL
	_ = a.repo.Close()

	logpkg.Info("shutdown completed successfully")
	return nil
}
