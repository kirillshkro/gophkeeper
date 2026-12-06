package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kirillshkro/gophkeeper/internal/api"
	"github.com/kirillshkro/gophkeeper/internal/config"
	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/storage"
)

// storageProbeOwner is the owner ID of the storage created while validating
// the storage configuration; it is not bound to any user account.
const storageProbeOwner = "gophkeeper-server"

// run starts the GophKeeper server with the given configuration and manages
// its lifecycle: the HTTP API serves requests until SIGTERM or SIGINT is
// received, after which the server shuts down gracefully, waiting for
// in-flight requests to complete.
//
// It returns nil on a clean shutdown and an error otherwise.
func run(cfg *config.ServerConfig) error {
	return runWithSignals(cfg, signalChan())
}

// runWithSignals runs the server as run, but receives shutdown signals on
// the given channel instead of the process signal channel. It is used by
// the tests to inject signals.
func runWithSignals(cfg *config.ServerConfig, sigCh <-chan os.Signal) error {
	if err := initStorage(cfg); err != nil {
		return err
	}

	srv, err := setupServer(cfg)
	if err != nil {
		return err
	}

	return serveWithSignals(srv, sigCh)
}

// serveWithSignals starts the given server and waits for a shutdown signal.
//
// On the signal the server is stopped gracefully: it waits for in-flight
// requests to complete, stops the HTTP server and logs the result. It
// returns nil on a clean shutdown and an error otherwise.
func serveWithSignals(srv *http.Server, sigCh <-chan os.Signal) error {
	start := time.Now()
	log := slog.Default()
	log.Info("server started", "addr", srv.Addr, "tls", srv.TLSConfig != nil)

	errCh := make(chan error, 1)
	go func() {
		if srv.TLSConfig != nil {
			errCh <- srv.ListenAndServeTLS("", "")
		} else {
			errCh <- srv.ListenAndServe()
		}
	}()

	select {
	case sig := <-sigCh:
		log.Info("shutting down", "signal", sig.String())
		if err := shutdownServer(srv); err != nil {
			return err
		}
		if err := waitForServerStop(errCh); err != nil {
			return err
		}
		log.Info("server stopped", "uptime", time.Since(start), "signal", sig.String())
		return nil
	case err := <-errCh:
		return fmt.Errorf("%w: %w", ErrServerStartFailed, err)
	}
}

// setupServer assembles the HTTP server for the given configuration.
//
// It validates the configuration, creates the API server with the handlers
// of the api package and configures TLS (minimum TLS 1.2) when the
// certificate and key paths are set. It returns an error when the
// configuration is nil or invalid, or the TLS certificate cannot be loaded.
func setupServer(cfg *config.ServerConfig) (*http.Server, error) {
	if cfg == nil {
		return nil, fmt.Errorf("%w: configuration is nil", ErrServerStartFailed)
	}
	if err := config.ValidateServer(*cfg); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrServerStartFailed, err)
	}

	srv := api.NewServer(cfg, api.WithLogger(slog.Default())).HTTP()

	if cfg.TLSCert != "" {
		if err := configureTLS(srv, cfg); err != nil {
			return nil, err
		}
	}
	return srv, nil
}

// configureTLS loads the TLS certificate and key and applies the server TLS
// configuration (minimum TLS 1.2) to the given server.
func configureTLS(srv *http.Server, cfg *config.ServerConfig) error {
	cert, err := tls.LoadX509KeyPair(cfg.TLSCert, cfg.TLSKey)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrServerStartFailed, err)
	}
	tlsCfg, err := security.NewServerTLSConfig(cert)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrServerStartFailed, err)
	}
	srv.TLSConfig = tlsCfg
	return nil
}

// initStorage initializes the storage described by cfg, validating the
// chosen type, path and format and (for the sql storage) the database
// connection.
//
// It returns an error wrapped with ErrServerStartFailed when the storage
// cannot be created.
func initStorage(cfg *config.ServerConfig) error {
	if cfg == nil {
		return fmt.Errorf("%w: configuration is nil", ErrServerStartFailed)
	}
	key, err := security.GenerateMasterKey()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrServerStartFailed, err)
	}
	_, err = storage.NewStorage(&storage.Config{
		Type:    string(cfg.StorageType),
		OwnerID: storageProbeOwner,
		Key:     key,
		Path:    cfg.StoragePath,
		Format:  cfg.Format,
	})
	if err != nil {
		return fmt.Errorf("%w: %w", ErrServerStartFailed, err)
	}
	return nil
}

// signalChan returns a channel that receives SIGINT and SIGTERM signals.
func signalChan() <-chan os.Signal {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	return ch
}

// shutdownServer gracefully stops the server, waiting for in-flight requests
// to complete.
//
// It is idempotent: calling it on an already stopped server returns nil. It
// returns an error wrapped with ErrShutdownFailed when the shutdown exceeds
// shutdownTimeout or the server reports an error while stopping.
func shutdownServer(srv *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	err := srv.Shutdown(ctx)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("graceful shutdown failed", "err", err)
		return fmt.Errorf("%w: %w", ErrShutdownFailed, err)
	}
	return nil
}

// waitForServerStop waits for the server to stop after a graceful shutdown.
//
// It returns an error wrapped with ErrShutdownFailed when the server does
// not stop within shutdownTimeout or reports an unexpected error.
func waitForServerStop(errCh <-chan error) error {
	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("%w: %w", ErrShutdownFailed, err)
		}
		return nil
	case <-time.After(shutdownTimeout):
		return fmt.Errorf("%w: server did not stop in time", ErrShutdownFailed)
	}
}
