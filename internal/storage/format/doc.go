// Package format contains the shared types of the storage layer.
//
// The package defines the storage format (JSON and binary), the storage
// errors and the item serialization used by the storage adapters (file,
// memory and sql). It exists so the adapters can share the format, the
// errors and the serialization without importing the root storage package
// (which imports the adapters and would create an import cycle).
package format
