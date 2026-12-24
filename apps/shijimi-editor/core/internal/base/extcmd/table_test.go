package extcmd

import "testing"

// Every row of the table that says the editor names the server can check it,
// and gh is left to choose among the hosts the user logged in to.
func TestExtCommandsTable(t *testing.T) {
	for name, c := range extCommands {
		if c.dest == destNamed && c.named == nil {
			t.Errorf("%s: names its server, but nothing checks that it does", name)
		}
	}
	if ghCommand.dest != destLoggedIn {
		t.Error("gh is not left to choose among the hosts the user logged in to")
	}
}
