// Tests for the SQL storage adapter: error paths and corrupted data
// (tests-specs sections 3.3 "GORM Gen" and 3.5 "Logging and security").
//
// The adapter is exercised against the PostgreSQL instance provided by
// docker-compose.yml; every test runs on a clean database (see SetupTest in
// sql_test.go). Every error is checked through errors.Is against the format
// sentinels.
package sql

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/storage/format"
	"github.com/kirillshkro/gophkeeper/internal/storage/sql/model"
)

// TestNewInvalidDSN checks that New returns an error when the database cannot
// be reached (unreachable host/port).
func (s *SQLSuite) TestNewInvalidDSN() {
	requireDSN(s.T())
	dsn := fmt.Sprintf("postgres://%s:%s@127.0.0.1:1/%s?sslmode=disable&connect_timeout=1",
		envValue(envSQLUser, "postgres"), envValue(envSQLPassword, ""), envValue(envSQLDB, "gophkeeper"))
	_, err := New(dsn, testKey, testOwnerID, slog.Default())
	if err == nil {
		s.T().Fatal("New: expected an error, got nil")
	}
}

// TestNewAutoMigrateFailure checks that New returns an error when the database
// does not exist (the migration cannot be applied).
func (s *SQLSuite) TestNewAutoMigrateFailure() {
	requireDSN(s.T())
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/nonexistent-db-%d?sslmode=disable",
		envValue(envSQLUser, "postgres"), envValue(envSQLPassword, ""),
		envValue(envSQLHost, "127.0.0.1"), envValue(envSQLPort, "5432"), time.Now().UnixNano())
	_, err := New(dsn, testKey, testOwnerID, slog.Default())
	if err == nil {
		s.T().Fatal("New: expected an error, got nil")
	}
}

// TestWriteFailure checks that write failures are returned to the caller: the
// storage is rebound to a read-only role, so reads keep working while every
// write fails.
func (s *SQLSuite) TestWriteFailure() {
	requireDSN(s.T())
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}

	// Create a read-only role and rebind the storage to it. The role is
	// dropped again in a defer so a failed run does not leave it behind.
	const roUser, roPassword = "gophkeeper_ro", "ro-secret"
	dbName := envValue(envSQLDB, "gophkeeper")
	db := openTestDB(s.T(), s.dsn)
	// Remove any role left over from a previous failed run. These statements
	// are idempotent; errors are ignored because the role may not exist.
	cleanup := []string{
		"REVOKE SELECT ON items FROM " + roUser,
		"REVOKE CONNECT ON DATABASE " + dbName + " FROM " + roUser,
		"REVOKE USAGE ON SCHEMA public FROM " + roUser,
		"DROP ROLE IF EXISTS " + roUser,
	}
	for _, stmt := range cleanup {
		db.Exec(stmt) //nolint:errcheck // idempotent cleanup, ignore errors
	}
	if err := db.Exec("CREATE ROLE " + roUser + " LOGIN PASSWORD '" + roPassword + "'").Error; err != nil {
		s.T().Fatalf("create role: %v", err)
	}
	if err := db.Exec("GRANT CONNECT ON DATABASE " + dbName + " TO " + roUser).Error; err != nil {
		s.T().Fatalf("grant connect: %v", err)
	}
	if err := db.Exec("GRANT USAGE ON SCHEMA public TO " + roUser).Error; err != nil {
		s.T().Fatalf("grant usage: %v", err)
	}
	if err := db.Exec("GRANT SELECT ON items TO " + roUser).Error; err != nil {
		s.T().Fatalf("grant select: %v", err)
	}
	// Clean up the role regardless of how the test ends: revoke the grants
	// (so the role has no dependents) and then drop it. Errors are ignored
	// because the role may not exist if creation failed earlier.
	defer func() {
		for _, stmt := range cleanup {
			db.Exec(stmt) //nolint:errcheck // idempotent cleanup, ignore errors
		}
	}()

	roDSN := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		roUser, roPassword, envValue(envSQLHost, "127.0.0.1"), envValue(envSQLPort, "5432"), envValue(envSQLDB, "gophkeeper"))
	dbRO, err := gorm.Open(postgres.Open(roDSN), &gorm.Config{})
	if err != nil {
		s.T().Fatalf("gorm.Open (read-only): %v", err)
	}
	s.storage.q = Use(dbRO)

	another := newTestCredential(s.T(), "login2", "password2", testOwnerID)
	if err := s.storage.Save(another); err == nil {
		s.T().Fatal("Save: expected an error, got nil")
	}
	updated := newTestCredential(s.T(), "login", "other", testOwnerID)
	setID(updated, item.ID())
	if err := s.storage.Update(item.ID(), updated); err == nil {
		s.T().Fatal("Update: expected an error, got nil")
	}
	if err := s.storage.Delete(item.ID()); err == nil {
		s.T().Fatal("Delete: expected an error, got nil")
	}
	// Reads keep working on the read-only connection.
	if _, err := s.storage.Get(item.ID()); err != nil {
		s.T().Fatalf("Get (read-only): %v", err)
	}
}

// TestDatabaseUnavailable checks that when the database is unavailable, Ping
// reports it and every storage method returns an error instead of panicking.
func (s *SQLSuite) TestDatabaseUnavailable() {
	requireDSN(s.T())
	unreachable := fmt.Sprintf("postgres://%s:%s@127.0.0.1:1/%s?sslmode=disable&connect_timeout=1",
		envValue(envSQLUser, "postgres"), envValue(envSQLPassword, ""), envValue(envSQLDB, "gophkeeper"))
	// DisableAutomaticPing so that Open does not fail on the unreachable host;
	// the unavailability is detected with an explicit Ping.
	db, err := gorm.Open(postgres.Open(unreachable), &gorm.Config{DisableAutomaticPing: true})
	if err != nil {
		s.T().Fatalf("gorm.Open: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		s.T().Fatalf("db.DB: %v", err)
	}
	if err := sqlDB.Ping(); err == nil {
		s.T().Fatal("Ping: expected an error for the unavailable database, got nil")
	}
	// Rebind the storage to the unavailable database and verify that every
	// operation returns an error instead of panicking.
	s.storage.q = Use(db)
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err == nil {
		s.T().Fatal("Save: expected an error, got nil")
	}
	if _, err := s.storage.Get(item.ID()); err == nil {
		s.T().Fatal("Get: expected an error, got nil")
	}
	if _, err := s.storage.List(testOwnerID); err == nil {
		s.T().Fatal("List: expected an error, got nil")
	}
	if err := s.storage.Update(item.ID(), item); err == nil {
		s.T().Fatal("Update: expected an error, got nil")
	}
	if err := s.storage.Delete(item.ID()); err == nil {
		s.T().Fatal("Delete: expected an error, got nil")
	}
}

// TestConcurrentUpdates checks that concurrent updates of the same item
// leave exactly one winner: every other update fails with ErrConflict and
// the stored version is incremented by one.
func (s *SQLSuite) TestConcurrentUpdates() {
	item := newTestCredential(s.T(), "login", "password", testOwnerID)
	if err := s.storage.Save(item); err != nil {
		s.T().Fatalf("Save: %v", err)
	}
	const n = 5
	var wg sync.WaitGroup
	var conflicts int
	var mu sync.Mutex
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			updated := newTestCredential(s.T(), "login", "updated", testOwnerID)
			setID(updated, item.ID())
			if err := s.storage.Update(item.ID(), updated); err != nil {
				if !errors.Is(err, format.ErrConflict) {
					s.T().Errorf("Update: err = %v, want ErrConflict", err)
					return
				}
				mu.Lock()
				conflicts++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if conflicts != n-1 {
		s.T().Fatalf("concurrent updates: %d conflicts, want %d", conflicts, n-1)
	}
	got, err := s.storage.Get(item.ID())
	if err != nil {
		s.T().Fatalf("Get: %v", err)
	}
	if got.Version() != item.Version()+1 {
		s.T().Fatalf("Get: version = %d, want %d", got.Version(), item.Version()+1)
	}
}

// TestCorruptTypeRow checks that a row with an unknown type is reported as
// corrupted data on Get and List.
func (s *SQLSuite) TestCorruptTypeRow() {
	payload, err := security.Encrypt([]byte(`{"login":"a","password":"b"}`), testKey)
	if err != nil {
		s.T().Fatalf("Encrypt: %v", err)
	}
	insertRow(s.T(), s.dsn, &model.Item{
		ID: "corrupt-type", OwnerID: testOwnerID, Type: "unknown", Version: 1, Payload: payload,
		Metadata: "{}",
	})
	if _, err := s.storage.Get("corrupt-type"); !errors.Is(err, format.ErrCorruptData) {
		s.T().Fatalf("Get: err = %v, want ErrCorruptData", err)
	}
	if _, err := s.storage.List(testOwnerID); !errors.Is(err, format.ErrCorruptData) {
		s.T().Fatalf("List: err = %v, want ErrCorruptData", err)
	}
}

// TestCorruptMetadataRow checks that a row with invalid metadata JSON is
// reported as corrupted data on Get.
func (s *SQLSuite) TestCorruptMetadataRow() {
	payload, err := security.Encrypt([]byte(`{"login":"a","password":"b"}`), testKey)
	if err != nil {
		s.T().Fatalf("Encrypt: %v", err)
	}
	insertRow(s.T(), s.dsn, &model.Item{
		ID: "corrupt-metadata", OwnerID: testOwnerID, Type: "credential", Version: 1, Payload: payload,
		Metadata: "{invalid",
	})
	if _, err := s.storage.Get("corrupt-metadata"); !errors.Is(err, format.ErrCorruptData) {
		s.T().Fatalf("Get: err = %v, want ErrCorruptData", err)
	}
}

// TestCorruptPayloadRow checks that a row whose payload does not match the
// item type is reported as corrupted data on Get.
func (s *SQLSuite) TestCorruptPayloadRow() {
	payload, err := security.Encrypt([]byte(`{"data":"!!!not-base64!!!"}`), testKey)
	if err != nil {
		s.T().Fatalf("Encrypt: %v", err)
	}
	insertRow(s.T(), s.dsn, &model.Item{
		ID: "corrupt-payload", OwnerID: testOwnerID, Type: "binary", Version: 1, Payload: payload,
		Metadata: "{}",
	})
	if _, err := s.storage.Get("corrupt-payload"); !errors.Is(err, format.ErrCorruptData) {
		s.T().Fatalf("Get: err = %v, want ErrCorruptData", err)
	}
}
