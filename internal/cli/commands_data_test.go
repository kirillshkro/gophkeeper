// This file contains the tests for the data subcommands
// (CmdAdd, CmdGet, CmdEdit, CmdDelete).
package cli

import (
	"encoding/base64"
	"errors"
	"net/http"
	"testing"

	"github.com/kirillshkro/gophkeeper/internal/client"
	"github.com/kirillshkro/gophkeeper/internal/data"
)

// TestCmdAdd verifies the add subcommand.
func (s *CLISuite) TestCmdAdd() {
	// missing type.
	err := CmdAdd(nil, &Options{Content: "hello"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// missing content.
	err = CmdAdd(nil, &Options{ItemType: "text"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// unknown type.
	err = CmdAdd(nil, &Options{ItemType: "unknown", Content: "hello"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// invalid base64 for binary items.
	err = CmdAdd(nil, &Options{ItemType: "binary", Content: "not-base64!!"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// text success: the request is sent to the server.
	srv := newServerTest(s.T())
	err = CmdAdd(srv.newClient(srv.tokenWire()), &Options{ItemType: "text", Content: "hello"})
	s.NoError(err)
	s.Len(srv.recorded, 1)
	s.Equal("POST", srv.recorded[0].method)
	s.Equal("/data", srv.recorded[0].path)

	// binary success.
	srv = newServerTest(s.T())
	err = CmdAdd(srv.newClient(srv.tokenWire()), &Options{ItemType: "binary", Content: base64.StdEncoding.EncodeToString([]byte("payload"))})
	s.NoError(err)
	s.Len(srv.recorded, 1)

	// conflict: the item already exists.
	srv = newServerTest(s.T())
	srv.createStatus = http.StatusConflict
	err = CmdAdd(srv.newClient(srv.tokenWire()), &Options{ItemType: "text", Content: "hello"})
	s.Error(err)
	s.True(errors.Is(err, client.ErrConflict))
}

// TestCmdGet verifies the get subcommand.
func (s *CLISuite) TestCmdGet() {
	// missing item ID.
	err := CmdGet(nil, &Options{})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// success: the item is fetched from the server.
	srv := newServerTest(s.T())
	item := srv.testTextItem("hello", testOwnerID)
	srv.item = item
	err = CmdGet(srv.newClient(srv.tokenWire()), &Options{Args: []string{item.ID()}})
	s.NoError(err)
	s.Len(srv.recorded, 1)
	s.Equal("GET", srv.recorded[0].method)
	s.Equal("/data/"+item.ID(), srv.recorded[0].path)

	// not found: the server answers 404.
	srv = newServerTest(s.T())
	srv.readStatus = http.StatusNotFound
	err = CmdGet(srv.newClient(srv.tokenWire()), &Options{Args: []string{"missing"}})
	s.Error(err)
	s.True(errors.Is(err, client.ErrNotFound))
}

// TestCmdEdit verifies the edit subcommand.
func (s *CLISuite) TestCmdEdit() {
	// missing item ID.
	err := CmdEdit(nil, &Options{Content: "world"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// missing content.
	err = CmdEdit(nil, &Options{Args: []string{"id-1"}})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// text success: the item is fetched and updated.
	srv := newServerTest(s.T())
	item := srv.testTextItem("hello", testOwnerID)
	setItemVersion(item, 2)
	srv.item = item
	err = CmdEdit(srv.newClient(srv.tokenWire()), &Options{Args: []string{item.ID()}, Content: "world"})
	s.NoError(err)
	s.Len(srv.recorded, 2)
	s.Equal("GET", srv.recorded[0].method)
	s.Equal("PUT", srv.recorded[1].method)
	s.Equal("/data/"+item.ID(), srv.recorded[1].path)

	// binary item with invalid base64 content.
	srv = newServerTest(s.T())
	bin := s.testBinaryItem(s.T())
	srv.item = bin
	err = CmdEdit(srv.newClient(srv.tokenWire()), &Options{Args: []string{bin.ID()}, Content: "not-base64!!"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// binary item success.
	srv = newServerTest(s.T())
	setItemVersion(bin, 2)
	srv.item = bin
	err = CmdEdit(srv.newClient(srv.tokenWire()), &Options{Args: []string{bin.ID()}, Content: base64.StdEncoding.EncodeToString([]byte("new payload"))})
	s.NoError(err)
	s.Len(srv.recorded, 2)

	// unsupported item type: the content update is rejected.
	srv = newServerTest(s.T())
	cred, err := data.NewCredential("alice", "secret")
	s.Require().NoError(err)
	if c, ok := cred.(*data.Credential); ok {
		c.SetOwnerID(testOwnerID)
	}
	srv.item = cred
	err = CmdEdit(srv.newClient(srv.tokenWire()), &Options{Args: []string{cred.ID()}, Content: "hello"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// not found: the server answers 404.
	srv = newServerTest(s.T())
	srv.readStatus = http.StatusNotFound
	err = CmdEdit(srv.newClient(srv.tokenWire()), &Options{Args: []string{"missing"}, Content: "hello"})
	s.Error(err)
	s.True(errors.Is(err, client.ErrNotFound))
}

// TestCmdDelete verifies the delete subcommand.
func (s *CLISuite) TestCmdDelete() {
	// missing item ID.
	err := CmdDelete(nil, &Options{})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// success: the request is sent to the server.
	srv := newServerTest(s.T())
	err = CmdDelete(srv.newClient(srv.tokenWire()), &Options{Args: []string{"id-1"}})
	s.NoError(err)
	s.Len(srv.recorded, 1)
	s.Equal("DELETE", srv.recorded[0].method)
	s.Equal("/data/id-1", srv.recorded[0].path)

	// not found: the server answers 404.
	srv = newServerTest(s.T())
	srv.deleteStatus = http.StatusNotFound
	err = CmdDelete(srv.newClient(srv.tokenWire()), &Options{Args: []string{"missing"}})
	s.Error(err)
	s.True(errors.Is(err, client.ErrNotFound))
}

// testBinaryItem creates a binary item with the given owner.
func (s *CLISuite) testBinaryItem(t *testing.T) data.Item {
	item, err := data.NewBinary([]byte("payload"), data.Metadata{})
	if err != nil {
		t.Fatalf("NewBinary failed: %v", err)
	}
	if b, ok := item.(*data.Binary); ok {
		b.SetOwnerID(testOwnerID)
	}
	return item
}
