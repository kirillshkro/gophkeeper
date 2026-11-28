package format

import "errors"

// ErrNotFound is returned when an item with the given ID is not stored.
var ErrNotFound = errors.New("item not found")

// ErrConflict is returned when saving an item whose ID is already stored or
// when updating an item with a stale version.
var ErrConflict = errors.New("item conflict")

// ErrStorageFull is returned when the storage cannot be written because the
// disk is full or the file system has reached its limit.
var ErrStorageFull = errors.New("storage full")

// ErrCorruptData is returned when the stored data cannot be decrypted or
// parsed (damaged file, corrupted payload).
var ErrCorruptData = errors.New("corrupt data")

// ErrNotOwner is returned when the item owner does not match the storage
// owner.
var ErrNotOwner = errors.New("item owner mismatch")

// ErrUnknownStorageType is returned when the storage type in the config is
// not known.
var ErrUnknownStorageType = errors.New("unknown storage type")

// ErrConfigInvalid is returned when the storage config is invalid: the
// storage type, the format or the key is wrong.
var ErrConfigInvalid = errors.New("invalid storage config")
