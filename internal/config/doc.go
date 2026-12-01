// Package config implements application configuration for the
// GophKeeper system.
//
// This package contains the server configuration (network
// parameters, data store selection) and the client configuration
// (remote server address, local data store selection and data
// storage format). Configuration is loaded from an INI file,
// environment variables and CLI flags. The priority is:
// flags > environment variables > file.
package config
