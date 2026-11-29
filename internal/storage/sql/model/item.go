// Package model contains the GORM models of the sql storage adapter.
package model

import "time"

// Item is the SQL row of a stored data item.
//
// The core fields (ID, OwnerID, Type, Version, CreatedAt, UpdatedAt) and the
// Metadata are stored in their own columns so they can be queried; the
// type-specific payload (login, password, content, binary data, card
// fields) is stored encrypted in the Payload column.
type Item struct {
	// ID is the unique identifier of the item.
	ID string `gorm:"primaryKey"`
	// OwnerID is the identifier of the item owner.
	OwnerID string `gorm:"index"`
	// Type is the kind of the item.
	Type string `gorm:"not null"`
	// Version is the data version used by synchronization.
	Version int
	// CreatedAt is the creation time of the item.
	CreatedAt time.Time
	// UpdatedAt is the last update time of the item.
	UpdatedAt time.Time
	// Metadata is the item metadata as a JSON document.
	Metadata string `gorm:"type:text"`
	// Payload is the encrypted type-specific payload of the item.
	Payload []byte `gorm:"type:blob"`
}
