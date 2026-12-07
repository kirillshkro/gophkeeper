// This file contains the tests for the CLI dispatch (Run).
package cli

import (
	"errors"
	"net/http"

	"github.com/kirillshkro/gophkeeper/internal/client"
)

// TestRun verifies the dispatch of the subcommands.
func (s *CLISuite) TestRun() {
	// unknown command.
	err := Run(nil, &Options{Command: "unknown"})
	s.Error(err)
	s.True(errors.Is(err, ErrUsage))

	// no subcommand.
	err = Run(nil, &Options{})
	s.Error(err)
	s.True(errors.Is(err, ErrNoArgs))

	// help.
	err = Run(nil, &Options{Help: true})
	s.Error(err)
	s.True(errors.Is(err, ErrHelp))

	// version flag: the version is shown even when a command is given.
	err = Run(nil, &Options{Version: true, Command: "register"})
	s.NoError(err)

	// version command.
	err = Run(nil, &Options{Command: "version"})
	s.NoError(err)

	// register.
	srv := newServerTest(s.T())
	err = Run(srv.newClient(""), &Options{Command: "register", Login: "alice", Password: "secret"})
	s.NoError(err)
	s.Len(srv.recorded, 1)
	s.Equal("POST", srv.recorded[0].method)
	s.Equal("/register", srv.recorded[0].path)

	// login.
	srv = newServerTest(s.T())
	err = Run(srv.newClient(""), &Options{Command: "login", Login: "alice", Password: "secret"})
	s.NoError(err)
	s.Equal("/auth/login", srv.recorded[0].path)

	// add.
	srv = newServerTest(s.T())
	err = Run(srv.newClient(srv.tokenWire()), &Options{Command: "add", ItemType: "text", Content: "hello"})
	s.NoError(err)
	s.Equal("/data", srv.recorded[0].path)

	// get.
	srv = newServerTest(s.T())
	item := srv.testTextItem("hello", testOwnerID)
	srv.item = item
	err = Run(srv.newClient(srv.tokenWire()), &Options{Command: "get", Args: []string{item.ID()}})
	s.NoError(err)
	s.Equal("/data/"+item.ID(), srv.recorded[0].path)

	// edit.
	srv = newServerTest(s.T())
	srv.item = item
	setItemVersion(item, 2)
	err = Run(srv.newClient(srv.tokenWire()), &Options{Command: "edit", Args: []string{item.ID()}, Content: "world"})
	s.NoError(err)
	s.Len(srv.recorded, 2)
	s.Equal("/data/"+item.ID(), srv.recorded[1].path)

	// delete.
	srv = newServerTest(s.T())
	err = Run(srv.newClient(srv.tokenWire()), &Options{Command: "delete", Args: []string{item.ID()}})
	s.NoError(err)
	s.Equal("/data/"+item.ID(), srv.recorded[0].path)

	// sync: with an empty local storage the sync up is a no-op and only the
	// sync down is sent.
	srv = newServerTest(s.T())
	err = Run(srv.newClient(srv.tokenWire()), &Options{Command: "sync"})
	s.NoError(err)
	s.Len(srv.recorded, 1)
	s.Equal("/sync", srv.recorded[0].path)

	// unknown command error message.
	err = Run(nil, &Options{Command: "nope"})
	s.Error(err)
	s.Contains(err.Error(), "unknown command \"nope\"")
}

// TestRunSyncFailure verifies that the sync error is propagated.
func (s *CLISuite) TestRunSyncFailure() {
	srv := newServerTest(s.T())
	srv.syncStatus = http.StatusInternalServerError
	err := Run(srv.newClient(srv.tokenWire()), &Options{Command: "sync"})
	s.Error(err)
	s.True(errors.Is(err, client.ErrServer))
}
