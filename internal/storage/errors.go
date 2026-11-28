package storage

import "github.com/kirillshkro/gophkeeper/internal/storage/format"

// ErrNotFound is returned when an item with the given ID is not stored.
var ErrNotFound = format.ErrNotFound

// ErrConflict is returned when saving an item whose ID is already stored or
// when updating an item with a stale version.
var ErrConflict = format.ErrConflict

// ErrStorageFull is returned when the storage cannot be written because the
// disk is full or the file system has reached its limit.
var ErrStorageFull = format.ErrStorageFull

// ErrCorruptData is returned when the stored data cannot be decrypted or
// parsed (damaged file, corrupted payload).
var ErrCorruptData = format.ErrCorruptData

// ErrNotOwner is returned when the item owner does not match the storage
// owner.
var ErrNotOwner = format.ErrNotOwner

// ErrUnknownStorageType is returned when the storage type in the config is
// not known.
var ErrUnknownStorageType = format.ErrUnknownStorageType

// ErrConfigInvalid is returned when the storage config is invalid: the
// storage type, the format or the key is wrong.
var ErrConfigInvalid = format.ErrConfigInvalid
