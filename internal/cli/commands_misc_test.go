// This file contains the tests for the remaining subcommands
// (CmdSync, CmdVersion).
package cli

import (
	"errors"

	"github.com/kirillshkro/gophkeeper/internal/client"
)

// TestCmdSync verifies the sync subcommand.
func (s *CLISuite) TestCmdSync() {
	// success: the synchronization runs (sync up + sync down).
	srv := newServerTest(s.T())
	srv.item = srv.testTextItem("local", testOwnerID)
	c := srv.newClient(srv.tokenWire())
	s.Require().NoError(CmdAdd(c, &Options{ItemType: "text", Content: "local"}))
	s.NoError(CmdSync(c))
	s.Len(srv.recorded, 3)
	s.Equal("/data", srv.recorded[0].path)
	s.Equal("/sync", srv.recorded[1].path)
	s.Equal("/sync", srv.recorded[2].path)

	// no session: the client is not authenticated.
	srv = newServerTest(s.T())
	err := CmdSync(srv.newClient(""))
	s.Error(err)
	s.True(errors.Is(err, client.ErrAuthFailed))
}

// TestCmdVersion verifies the version subcommand.
func (s *CLISuite) TestCmdVersion() {
	s.NoError(CmdVersion())
}
