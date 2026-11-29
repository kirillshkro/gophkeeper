package sql

import (
	"fmt"
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/storage/sql/model"
)

// testOwnerID is the owner identifier used by every fixture of this file.
const testOwnerID = "owner"

// testOtherID is the identifier of the other owner used by the scoping tests.
const testOtherID = "other"

// testKey is the master key used by every fixture of this file.
var testKey = make([]byte, security.MasterKeyLen)

// Connection parameters of the PostgreSQL instance used by the integration
// tests. They are read from the environment so the tests can be pointed at any
// database; the compose stack in docker-compose.yml provides one. The password
// is stored as a Docker secret (secrets/db_password) and exported as
// SQL_PASSWORD, so it never appears in the source tree.
const (
	envSQLHost     = "SQL_HOST"
	envSQLPort     = "SQL_PORT"
	envSQLUser     = "SQL_USER"
	envSQLPassword = "SQL_PASSWORD"
	envSQLDB       = "SQL_DB"
)

// envValue returns the value of the environment variable name or def when it
// is unset or empty.
func envValue(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// testDSN builds the PostgreSQL DSN from the SQL_* environment variables.
func testDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		envValue(envSQLUser, "postgres"),
		envValue(envSQLPassword, ""),
		envValue(envSQLHost, "127.0.0.1"),
		envValue(envSQLPort, "5432"),
		envValue(envSQLDB, "gophkeeper"),
	)
}

// requireDSN skips the test when no PostgreSQL password is configured.
func requireDSN(t *testing.T) {
	t.Helper()
	if envValue(envSQLPassword, "") == "" {
		t.Skip("SQL_PASSWORD is not set; skipping PostgreSQL integration tests")
	}
}

// openTestDB opens a raw PostgreSQL connection at dsn for direct row
// manipulation. AllowGlobalUpdate permits clearing the whole items table
// (a delete without a WHERE clause) in the test setup.
func openTestDB(t *testing.T, dsn string) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{AllowGlobalUpdate: true})
	if err != nil {
		t.Fatalf("gorm.Open: %v", err)
	}
	return db
}

// insertRow inserts a raw row into the items table.
func insertRow(t *testing.T, dsn string, row *model.Item) {
	t.Helper()
	db := openTestDB(t, dsn)
	if err := db.Table("items").Create(row).Error; err != nil {
		t.Fatalf("insert row: %v", err)
	}
}

// setOwner replaces the owner of the item via a type switch.
func setOwner(item data.Item, ownerID string) {
	switch v := item.(type) {
	case *data.Credential:
		v.SetOwnerID(ownerID)
	case *data.Text:
		v.SetOwnerID(ownerID)
	case *data.Binary:
		v.SetOwnerID(ownerID)
	case *data.Card:
		v.SetOwnerID(ownerID)
	}
}

// setID replaces the ID of the item (reconstruction path).
func setID(item data.Item, id string) {
	switch v := item.(type) {
	case *data.Credential:
		v.SetID(id)
	case *data.Text:
		v.SetID(id)
	case *data.Binary:
		v.SetID(id)
	case *data.Card:
		v.SetID(id)
	}
}

// setVersion replaces the version of the item.
func setVersion(item data.Item, version int) {
	switch v := item.(type) {
	case *data.Credential:
		v.SetVersion(version)
	case *data.Text:
		v.SetVersion(version)
	case *data.Binary:
		v.SetVersion(version)
	case *data.Card:
		v.SetVersion(version)
	}
}

// newTestCredential builds a credential item owned by ownerID.
func newTestCredential(t *testing.T, login, password string, ownerID string) data.Item {
	t.Helper()
	item, err := data.NewCredential(login, password)
	if err != nil {
		t.Fatalf("data.NewCredential: %v", err)
	}
	setOwner(item, ownerID)
	return item
}

// newTestText builds a text item owned by ownerID with the given content and
// metadata.
func newTestText(t *testing.T, content string, meta data.Metadata, ownerID string) data.Item {
	t.Helper()
	item, err := data.NewText(content, meta)
	if err != nil {
		t.Fatalf("data.NewText: %v", err)
	}
	setOwner(item, ownerID)
	return item
}

// newTestBinary builds a binary item owned by ownerID.
func newTestBinary(t *testing.T, blob []byte, ownerID string) data.Item {
	t.Helper()
	item, err := data.NewBinary(blob, data.Metadata{})
	if err != nil {
		t.Fatalf("data.NewBinary: %v", err)
	}
	setOwner(item, ownerID)
	return item
}
