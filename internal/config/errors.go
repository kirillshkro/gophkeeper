package config

import "errors"

// ErrConfigMissing is returned when the configuration file is not found.
var ErrConfigMissing = errors.New("config file not found")

// ErrConfigInvalid is returned when the configuration is invalid:
// missing required fields, wrong types, or impossible values.
var ErrConfigInvalid = errors.New("invalid config")

// ErrUnknownStorageType is returned when the storage type in the
// configuration is not known.
var ErrUnknownStorageType = errors.New("unknown storage type")
