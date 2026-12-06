// Package main is the entry point of the GophKeeper server (cmd/server).
//
// It loads the server configuration (from an INI file, environment
// variables and command line flags), initializes the storage, builds the
// HTTP API server from the api package and runs it until SIGTERM or SIGINT
// is received.
//
// The package contains no business logic: it only wires the components and
// manages the server lifecycle (start, graceful shutdown, signal
// handling). All output goes through log/slog.
package main
