package sync

// Tests for the sync package (tests-specs:
// internal/tests/sync/tests-specs.md).
//
// Every error is checked through errors.Is against the package sentinels.

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"

	"github.com/kirillshkro/gophkeeper/internal/data"
	"github.com/kirillshkro/gophkeeper/internal/protocol"
	"github.com/kirillshkro/gophkeeper/internal/security"
	"github.com/kirillshkro/gophkeeper/internal/storage/memory"
	"github.com/kirillshkro/gophkeeper/internal/sync/mocks"
)

// testOwnerID is the owner identifier used by every fixture of this file.
const testOwnerID = "owner"

// testUserID is the user identifier used by every fixture of this file.
const testUserID = "user"

// testKey is the master key used by every fixture of this file.
var testKey = make([]byte, security.MasterKeyLen)

// testNow is the timestamp used by the fixtures; the relative order of the
// timestamps is set explicitly by the setters.
var testNow = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// newText builds a text item with the given content, ID, owner, version and
// update time.
func newText(t *testing.T, id, owner, content string, version int, updatedAt time.Time) *data.Text {
	t.Helper()
	item, err := data.NewText(content, data.Metadata{})
	require.NoError(t, err)
	text := item.(*data.Text)
	text.SetID(id)
	text.SetOwnerID(owner)
	text.SetVersion(version)
	text.SetUpdatedAt(updatedAt)
	return text
}

// newCredential builds a credential item with the given login, password, ID,
// owner, version and update time.
func newCredential(t *testing.T, id, owner, login, password string, version int, updatedAt time.Time) *data.Credential {
	t.Helper()
	item, err := data.NewCredential(login, password)
	require.NoError(t, err)
	cred := item.(*data.Credential)
	cred.SetID(id)
	cred.SetOwnerID(owner)
	cred.SetVersion(version)
	cred.SetUpdatedAt(updatedAt)
	return cred
}

// newBinary builds a binary item with the given data, ID, owner, version and
// update time.
func newBinary(t *testing.T, id, owner string, d []byte, version int, updatedAt time.Time) *data.Binary {
	t.Helper()
	item, err := data.NewBinary(d, data.Metadata{})
	require.NoError(t, err)
	bin := item.(*data.Binary)
	bin.SetID(id)
	bin.SetOwnerID(owner)
	bin.SetVersion(version)
	bin.SetUpdatedAt(updatedAt)
	return bin
}

// newCard builds a card item with the given number, expiry, CVV, holder, ID,
// owner, version and update time.
func newCard(t *testing.T, id, owner, number, expiry, cvv, holder string, version int, updatedAt time.Time) *data.Card {
	t.Helper()
	item, err := data.NewCard(number, expiry)
	require.NoError(t, err)
	card := item.(*data.Card)
	card.SetID(id)
	card.SetOwnerID(owner)
	card.CVV = cvv
	card.Holder = holder
	card.SetVersion(version)
	card.SetUpdatedAt(updatedAt)
	return card
}

// genCardNumber returns a 16-digit card number, valid according to the Luhn
// algorithm: the body is the given prefix, padded with zeros to 15 digits,
// and the check digit is computed with the Luhn algorithm.
func genCardNumber(t *testing.T, prefix string) string {
	t.Helper()
	body := prefix
	for len(body) < 15 {
		body += "0"
	}
	sum := 0
	for i := 0; i < len(body); i++ {
		d := int(body[i] - '0')
		if i%2 == 0 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	check := (10 - sum%10) % 10
	return body + string(rune('0'+check))
}

// SyncSuite is the testify suite for the sync package.
type SyncSuite struct {
	suite.Suite

	storage   *memory.Memory
	client    *Client
	mockTransport *mocks.MockTransport
}

// SetupTest creates a fresh in-memory storage, the mocks and the client.
func (s *SyncSuite) SetupTest() {
	s.storage = memory.New(testKey, testOwnerID, slog.Default())
	s.client = s.newClient()
}

// newClient creates a client with the in-memory storage and the mocks. The
// transport mock allows every call by default; the tests set their
// expectations per case.
func (s *SyncSuite) newClient() *Client {
	s.T().Helper()
	ctrl := gomock.NewController(s.T())
	s.T().Cleanup(ctrl.Finish)
	transport := mocks.NewMockTransport(ctrl)
	authz := mocks.NewMockAuthz(ctrl)
	authz.EXPECT().CanSync(testUserID, testOwnerID).Return(nil).AnyTimes()
	client, err := NewClient(testOwnerID, testUserID,
		WithStorage(s.storage),
		WithTransport(transport),
		WithAuthz(authz),
	)
	s.Require().NoError(err)
	s.mockTransport = transport
	return client
}

// transport returns the mock transport of the suite client.
func (s *SyncSuite) transport() *mocks.MockTransport {
	s.T().Helper()
	return s.mockTransport
}

// saveItem saves an item to the storage of the suite.
func (s *SyncSuite) saveItem(t *testing.T, item data.Item) {
	t.Helper()
	require.NoError(t, s.storage.Save(item))
}

// syncResponse builds a server response with the given changes and the next
// base version.
func syncResponse(nextBaseVersion int, changes []Change) *protocol.SyncResponse {
	return &protocol.SyncResponse{NextBaseVersion: nextBaseVersion, Changes: changes}
}

// TestSync runs the sync package suite.
func TestSync(t *testing.T) {
	suite.Run(t, &SyncSuite{})
}
