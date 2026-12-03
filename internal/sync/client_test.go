package sync

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/storage/memory"
	"github.com/kirillshkro/gophkeeper/internal/sync/mocks"
)

// TestNewClient checks the validation of the client options (tests-specs
// section 3.1.6).
func TestNewClient(t *testing.T) {
	newStorage := func(t *testing.T) *memory.Memory {
		t.Helper()
		return memory.New(make([]byte, security.MasterKeyLen), testOwnerID, slog.Default())
	}
	t.Run("EmptyOwnerID", func(t *testing.T) {
		_, err := NewClient("", "user", WithStorage(newStorage(t)))
		require.Error(t, err)
	})
	t.Run("EmptyUserID", func(t *testing.T) {
		_, err := NewClient("owner", "", WithStorage(newStorage(t)))
		require.Error(t, err)
	})
	t.Run("MissingStorage", func(t *testing.T) {
		_, err := NewClient("owner", "user", WithTransport(nil), WithAuthz(nil))
		require.Error(t, err)
	})
	t.Run("MissingTransport", func(t *testing.T) {
		_, err := NewClient("owner", "user", WithStorage(newStorage(t)), WithAuthz(nil))
		require.Error(t, err)
	})
	t.Run("MissingAuthz", func(t *testing.T) {
		_, err := NewClient("owner", "user", WithStorage(newStorage(t)), WithTransport(nil))
		require.Error(t, err)
	})
	t.Run("Valid", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		t.Cleanup(ctrl.Finish)
		_, err := NewClient("owner", "user",
			WithStorage(newStorage(t)),
			WithTransport(mocks.NewMockTransport(ctrl)),
			WithAuthz(mocks.NewMockAuthz(ctrl)),
		)
		require.NoError(t, err)
	})
}

// TestSync_LogsWithoutSensitiveData checks that the structured logs do not
// leak the item content (tests-specs section 3.5.3).
func TestSync_LogsWithoutSensitiveData(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	storage := memory.New(make([]byte, security.MasterKeyLen), testOwnerID, logger)
	secret := "super-secret-password-12345"
	item := newCredential(t, "creds", testOwnerID, "login", secret, 1, testNow)
	require.NoError(t, storage.Save(item))

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)
	transport := mocks.NewMockTransport(ctrl)
	authz := mocks.NewMockAuthz(ctrl)
	authz.EXPECT().CanSync(testUserID, testOwnerID).Return(nil).AnyTimes()
	transport.EXPECT().RoundTrip(gomock.Any()).Return(syncResponse(1, nil), nil)

	client, err := NewClient(testOwnerID, testUserID,
		WithStorage(storage),
		WithTransport(transport),
		WithAuthz(authz),
		WithLogger(logger),
	)
	require.NoError(t, err)

	require.NoError(t, SyncUp(client))

	require.NotContains(t, buf.String(), secret)
}

