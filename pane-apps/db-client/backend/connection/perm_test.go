package connection_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mm1995tk/kisui-terminal/app/core/settings"
	"github.com/mm1995tk/kisui-terminal/app/dict"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
)

// A connection and a variant name the permissions of [db.permissions]; a
// variant takes the ones it does not write from its entry.
func TestLoadDBPermissions(t *testing.T) {
	dir := userDir(t)
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte(`
[db.permissions.all]
run = "free"

[db.permissions.reader]
run = "read"
propose = true
agent-user = "agent_ro"

[db.permissions.off]
run = "none"

[[db.connections]]
name = "shop"
kind = "postgres"
user = "app"
human-permission = "all"
agent-permission = "reader"

[[db.connections.variants]]
name = "local"

[[db.connections.variants]]
name = "prod"
human-permission = "reader"
agent-permission = "off"

[[db.connections]]
name = "plain"
kind = "mysql"
user = "u"
agent-permission = "all"

[[db.connections]]
name = "old"
kind = "mysql"
user = "u"
read-only = true
`), 0o644)
	all := connection.DBPermission{
		Name:       "all",
		Run:        connection.DBRunFree,
		Propose:    false,
		AgentUser:  "",
		ElevateTo:  "",
		ElevateMax: 0,
	}
	reader := connection.DBPermission{
		Name:       "reader",
		Run:        connection.DBRunRead,
		Propose:    true,
		AgentUser:  "agent_ro",
		ElevateTo:  "",
		ElevateMax: 0,
	}
	off := connection.DBPermission{
		Name:       "off",
		Run:        connection.DBRunNone,
		Propose:    false,
		AgentUser:  "",
		ElevateTo:  "",
		ElevateMax: 0,
	}
	got, probs := connection.LoadDB("")
	want := []connection.DBConnection{
		{
			Name:     "shop",
			Variant:  "local",
			Kind:     connection.DBPostgres,
			Host:     "localhost",
			Port:     5432,
			TLS:      connection.DBTLSPrefer,
			User:     "app",
			Human:    all,
			Agent:    reader,
			Database: "",
			ReadOnly: false,
			TLSCA:    "",
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		},
		{
			Name:     "shop",
			Variant:  "prod",
			Kind:     connection.DBPostgres,
			Host:     "localhost",
			Port:     5432,
			TLS:      connection.DBTLSPrefer,
			User:     "app",
			Human:    reader,
			Agent:    off,
			Database: "",
			ReadOnly: false,
			TLSCA:    "",
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		},
		{
			Name:     "plain",
			Kind:     connection.DBMySQL,
			Host:     "localhost",
			Port:     3306,
			TLS:      connection.DBTLSPrefer,
			User:     "u",
			Agent:    all,
			Variant:  "",
			Database: "",
			ReadOnly: false,
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		},
		{
			Name:     "old",
			Kind:     connection.DBMySQL,
			Host:     "localhost",
			Port:     3306,
			TLS:      connection.DBTLSPrefer,
			User:     "u",
			ReadOnly: true,
			Variant:  "",
			Database: "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		},
	}
	if len(probs) != 0 || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v", got, probs)
	}
}

// [db.permissions] of config.local.toml replaces the one of config.toml as
// a whole, apart from the list of connections.
func TestLoadDBPermissionsLocal(t *testing.T) {
	dir := userDir(t)
	os.WriteFile(filepath.Join(dir, "config.toml"), []byte(`
[db.permissions.a]
run = "free"
[db.permissions.b]
run = "free"
[[db.connections]]
name = "x"
kind = "mysql"
user = "u"
agent-permission = "a"
[[db.connections]]
name = "y"
kind = "mysql"
user = "u"
agent-permission = "b"
`), 0o644)
	// No [db.permissions] in the local file: its connections name the
	// permissions of config.toml.
	os.WriteFile(filepath.Join(dir, "config.local.toml"), []byte("[[db.connections]]\nname = \"l\"\nkind = \"mysql\"\nuser = \"u\"\nagent-permission = \"a\"\n"), 0o644)
	got, probs := connection.LoadDB("")
	if len(probs) != 0 || len(got) != 3 || got[2].Name != "l" || got[2].Agent.Run != connection.DBRunFree {
		t.Fatalf("the permissions of config.toml: %+v, %v", got, probs)
	}
	// With one, the permissions of config.toml are gone: `a` is the local
	// one, and the connection that names `b` is a mistake, not a connection
	// with other rights.
	os.WriteFile(filepath.Join(dir, "config.local.toml"), []byte("[db.permissions.a]\nrun = \"read\"\n"), 0o644)
	got, probs = connection.LoadDB("")
	if len(got) != 1 || got[0].Name != "x" || got[0].Agent.Run != connection.DBRunRead {
		t.Errorf("the local permissions: %+v", got)
	}
	if len(probs) != 1 || probs[0].Key != "db.connections[1].agent-permission" || !says(probs[0], settings.With(dict.Dict.ConfigErrNoPermission, "b")) || !strings.HasSuffix(probs[0].File, "config.toml") {
		t.Errorf("problems: %+v", probs)
	}
}

// A mistake in a permission leaves out the connections that name it: a
// connection never runs with other rights than its settings show.
func TestLoadDBPermissionMistakes(t *testing.T) {
	dir := userDir(t)
	const conns = "[[db.connections]]\nname = \"ok\"\nkind = \"postgres\"\nuser = \"u\"\n[[db.connections]]\nname = \"x\"\nkind = \"mysql\"\nuser = \"u\"\n"
	load := func(body string) ([]connection.DBConnection, []settings.Problem, string) {
		os.WriteFile(filepath.Join(dir, "config.toml"), []byte(body), 0o644)
		got, probs := connection.LoadDB("")
		var texts []string
		for _, p := range probs {
			texts = append(texts, p.Text())
		}
		return got, probs, strings.Join(texts, "\n")
	}
	// A mistake in a permission: reported once for the permission and once
	// for the connection that names it.
	for name, c := range map[string]struct{ perm, key string }{
		"no run":       {"propose = true\n", "db.permissions.p.run"},
		"unknown run":  {"run = \"write\"\n", "db.permissions.p.run"},
		"run type":     {"run = true\n", "db.permissions.p.run"},
		"propose type": {"run = \"read\"\npropose = \"yes\"\n", "db.permissions.p.propose"},
		"empty user":   {"run = \"read\"\nagent-user = \"\"\n", "db.permissions.p.agent-user"},
		"misspelt key": {"run = \"read\"\nagent_user = \"a\"\n", "db.permissions.p.agent_user"},
	} {
		got, probs, text := load("[db.permissions.p]\n" + c.perm + conns + "agent-permission = \"p\"\n")
		if len(got) != 1 || got[0].Name != "ok" || len(probs) != 2 || !strings.Contains(text, c.key+": ") ||
			probs[1].Key != "db.connections[1].agent-permission" || !says(probs[1], settings.With(dict.Dict.ConfigErrBrokenPermission, "p")) {
			t.Errorf("%s: connections %+v, problems %q", name, got, text)
		}
	}
	// A mistake in the key of a connection or of a variant.
	for name, c := range map[string]struct{ body, key string }{
		"no such permission": {"human-permission = \"nobody\"\n", "db.connections[1].human-permission"},
		"not a string":       {"agent-permission = 1\n", "db.connections[1].agent-permission"},
		"empty":              {"agent-permission = \"\"\n", "db.connections[1].agent-permission"},
		"in a variant":       {"[[db.connections.variants]]\nname = \"a\"\n[[db.connections.variants]]\nname = \"b\"\nagent-permission = \"nobody\"\n", "db.connections[1].variants[1].agent-permission"},
		"misspelt key":       {"agent-permision = \"p\"\n", "db.connections[1].agent-permision"},
	} {
		got, probs, text := load("[db.permissions.p]\nrun = \"read\"\n" + conns + c.body)
		if len(got) != 1 || got[0].Name != "ok" || len(probs) != 1 || !strings.Contains(text, c.key+": ") {
			t.Errorf("%s: connections %+v, problems %q", name, got, text)
		}
	}
	// Not a table.
	got, probs, _ := load("[db]\npermissions = 1\n" + conns + "agent-permission = \"p\"\n")
	if len(got) != 1 || len(probs) != 2 || probs[0].Key != "db.permissions" || !says(probs[1], settings.With(dict.Dict.ConfigErrNoPermission, "p")) {
		t.Errorf("permissions = 1: %+v, %+v", got, probs)
	}
	got, probs, _ = load("[db.permissions]\np = 1\n" + conns)
	if len(got) != 2 || len(probs) != 1 || probs[0].Key != "db.permissions.p" {
		t.Errorf("a permission that is no table: %+v, %+v", got, probs)
	}
}

// Access is the one place that decides what somebody may do.
func TestDBAccess(t *testing.T) {
	free := connection.DBPermission{
		Name:       "free",
		Run:        connection.DBRunFree,
		Propose:    true,
		AgentUser:  "bot",
		ElevateTo:  "",
		ElevateMax: 0,
	}
	read := connection.DBPermission{
		Name:       "read",
		Run:        connection.DBRunRead,
		Propose:    false,
		AgentUser:  "",
		ElevateTo:  "",
		ElevateMax: 0,
	}
	none := connection.DBPermission{
		Name:       "none",
		Run:        connection.DBRunNone,
		Propose:    true,
		AgentUser:  "",
		ElevateTo:  "",
		ElevateMax: 0,
	}
	sameUser := connection.DBPermission{
		Name:       "same",
		Run:        connection.DBRunRead,
		AgentUser:  "app",
		Propose:    false,
		ElevateTo:  "",
		ElevateMax: 0,
	}
	for name, c := range map[string]struct {
		conn  connection.DBConnection
		actor connection.DBActor
		want  connection.DBAccess
	}{
		// Nothing written: a person does what read-only says, an agent
		// runs nothing and may write into the input.
		"human, nothing": {connection.DBConnection{
			User:     "app",
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBHuman, connection.DBAccess{
			Actor:      connection.DBHuman,
			Run:        connection.DBRunFree,
			User:       "app",
			Permission: "",
			Propose:    false,
			AgentUser:  false,
		}},
		"human, read-only": {connection.DBConnection{
			User:     "app",
			ReadOnly: true,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			TLS:      "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBHuman, connection.DBAccess{
			Actor:      connection.DBHuman,
			Run:        connection.DBRunRead,
			User:       "app",
			Permission: "",
			Propose:    false,
			AgentUser:  false,
		}},
		"agent, nothing": {connection.DBConnection{
			User:     "app",
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBAgent, connection.DBAccess{
			Actor:      connection.DBAgent,
			Run:        connection.DBRunNone,
			Propose:    true,
			User:       "app",
			Permission: "",
			AgentUser:  false,
		}},
		"agent, read-only": {connection.DBConnection{
			User:     "app",
			ReadOnly: true,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			TLS:      "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBAgent, connection.DBAccess{
			Actor:      connection.DBAgent,
			Run:        connection.DBRunNone,
			Propose:    true,
			User:       "app",
			Permission: "",
			AgentUser:  false,
		}},
		// A permission.
		"human, read": {connection.DBConnection{
			User:     "app",
			Human:    read,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBHuman, connection.DBAccess{
			Actor:      connection.DBHuman,
			Permission: "read",
			Run:        connection.DBRunRead,
			User:       "app",
			Propose:    false,
			AgentUser:  false,
		}},
		"human, none": {connection.DBConnection{
			User:     "app",
			Human:    none,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBHuman, connection.DBAccess{
			Actor:      connection.DBHuman,
			Permission: "none",
			Run:        connection.DBRunNone,
			User:       "app",
			Propose:    false,
			AgentUser:  false,
		}},
		// What a permission says for an agent says nothing for a person.
		"human, free": {connection.DBConnection{
			User:     "app",
			Human:    free,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBHuman, connection.DBAccess{
			Actor:      connection.DBHuman,
			Permission: "free",
			Run:        connection.DBRunFree,
			User:       "app",
			Propose:    false,
			AgentUser:  false,
		}},
		"agent, free": {connection.DBConnection{
			User:     "app",
			Agent:    free,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBAgent, connection.DBAccess{Actor: connection.DBAgent, Permission: "free", Run: connection.DBRunFree, Propose: true, User: "bot", AgentUser: true}},
		"agent, read": {connection.DBConnection{
			User:     "app",
			Agent:    read,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBAgent, connection.DBAccess{
			Actor:      connection.DBAgent,
			Permission: "read",
			Run:        connection.DBRunRead,
			User:       "app",
			Propose:    false,
			AgentUser:  false,
		}},
		"agent, none": {connection.DBConnection{
			User:     "app",
			Agent:    none,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBAgent, connection.DBAccess{
			Actor:      connection.DBAgent,
			Permission: "none",
			Run:        connection.DBRunNone,
			Propose:    true,
			User:       "app",
			AgentUser:  false,
		}},
		// An agent-user that is the user of the connection is not a user
		// of the agent's own.
		"agent, same user": {connection.DBConnection{
			User:     "app",
			Agent:    sameUser,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBAgent, connection.DBAccess{
			Actor:      connection.DBAgent,
			Permission: "same",
			Run:        connection.DBRunRead,
			User:       "app",
			Propose:    false,
			AgentUser:  false,
		}},
		// The permission of one says nothing for the other.
		"human beside an agent": {connection.DBConnection{
			User:     "app",
			Agent:    free,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBHuman, connection.DBAccess{
			Actor:      connection.DBHuman,
			Run:        connection.DBRunFree,
			User:       "app",
			Permission: "",
			Propose:    false,
			AgentUser:  false,
		}},
		"agent beside a human": {connection.DBConnection{
			User:     "app",
			Human:    free,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBAgent, connection.DBAccess{
			Actor:      connection.DBAgent,
			Run:        connection.DBRunNone,
			Propose:    true,
			User:       "app",
			Permission: "",
			AgentUser:  false,
		}},
		// read-only = true holds for everybody: a permission cannot make
		// the connection writable.
		"human, free, read-only": {connection.DBConnection{
			User:     "app",
			ReadOnly: true,
			Human:    free,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			TLS:      "",
			TLSCA:    "",
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBHuman, connection.DBAccess{
			Actor:      connection.DBHuman,
			Permission: "free",
			Run:        connection.DBRunRead,
			User:       "app",
			Propose:    false,
			AgentUser:  false,
		}},
		"agent, free, read-only": {connection.DBConnection{
			User:     "app",
			ReadOnly: true,
			Agent:    free,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			TLS:      "",
			TLSCA:    "",
			Human: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBAgent, connection.DBAccess{Actor: connection.DBAgent, Permission: "free", Run: connection.DBRunRead, Propose: true, User: "bot", AgentUser: true}},
		"human, none, read-only": {connection.DBConnection{
			User:     "app",
			ReadOnly: true,
			Human:    none,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			TLS:      "",
			TLSCA:    "",
			Agent: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBHuman, connection.DBAccess{
			Actor:      connection.DBHuman,
			Permission: "none",
			Run:        connection.DBRunNone,
			User:       "app",
			Propose:    false,
			AgentUser:  false,
		}},
		// Nobody we know.
		"unknown actor": {connection.DBConnection{
			User:     "app",
			Human:    free,
			Agent:    free,
			Name:     "",
			Variant:  "",
			Kind:     "",
			Host:     "",
			Port:     0,
			Database: "",
			ReadOnly: false,
			TLS:      "",
			TLSCA:    "",
			HumanElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			AgentElevate: connection.DBPermission{
				Name:       "",
				Run:        "",
				Propose:    false,
				AgentUser:  "",
				ElevateTo:  "",
				ElevateMax: 0,
			},
			Local: false,
		}, connection.DBActor("robot"), connection.DBAccess{
			Actor:      "robot",
			Run:        connection.DBRunNone,
			User:       "app",
			Permission: "",
			Propose:    false,
			AgentUser:  false,
		}},
	} {
		if got := c.conn.Access(c.actor); got != c.want {
			t.Errorf("%s:\n got %+v\nwant %+v", name, got, c.want)
		}
	}
}

// Login is the connection as somebody logs in: their user, and read-only
// unless they may run freely.
func TestDBLogin(t *testing.T) {
	conn := connection.DBConnection{
		Name:     "shop",
		Variant:  "prod",
		Kind:     connection.DBPostgres,
		Host:     "h",
		Port:     5432,
		User:     "app",
		Database: "d",
		Agent: connection.DBPermission{
			Name:       "p",
			Run:        connection.DBRunRead,
			AgentUser:  "bot",
			Propose:    false,
			ElevateTo:  "",
			ElevateMax: 0,
		},
		ReadOnly: false,
		TLS:      "",
		TLSCA:    "",
		Human: connection.DBPermission{
			Name:       "",
			Run:        "",
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		},
		HumanElevate: connection.DBPermission{
			Name:       "",
			Run:        "",
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		},
		AgentElevate: connection.DBPermission{
			Name:       "",
			Run:        "",
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		},
		Local: false,
	}
	human := connection.DBLogin{
		Name:      "shop",
		Variant:   "prod",
		Kind:      connection.DBPostgres,
		Host:      "h",
		Port:      5432,
		User:      "app",
		Database:  "d",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}
	agent := human
	agent.User, agent.AgentUser, agent.ReadOnly = "bot", true, true
	if got := conn.Login(conn.Access(connection.DBAgent)); got != agent {
		t.Errorf("agent: %+v", got)
	}
	if got := conn.Login(conn.Access(connection.DBHuman)); got != human {
		t.Errorf("human: %+v", got)
	}
	// read-only = true of the connection makes the login of a person
	// read-only.
	guarded := conn
	guarded.ReadOnly = true
	if got := guarded.Login(guarded.Access(connection.DBHuman)); !got.ReadOnly {
		t.Errorf("human on a read-only connection: %+v", got)
	}
	// The agent's own user opens the database of the connection's user:
	// PostgreSQL would otherwise open the one named like the agent's user.
	noDB := conn
	noDB.Database = ""
	if got := noDB.Login(noDB.Access(connection.DBAgent)); got.Database != "app" || got.User != "bot" {
		t.Errorf("agent, postgres without a database: %+v", got)
	}
	if got := noDB.Login(noDB.Access(connection.DBHuman)); got.Database != "" || got.User != "app" {
		t.Errorf("human, postgres without a database: %+v", got)
	}
	noDB.Kind = connection.DBMySQL
	if got := noDB.Login(noDB.Access(connection.DBAgent)); got.Database != "" {
		t.Errorf("agent, mysql without a database: %+v", got)
	}
	// A level that runs nothing still logs in read-only (to list the schema).
	conn.Agent = connection.DBPermission{
		Name:       "",
		Run:        "",
		Propose:    false,
		AgentUser:  "",
		ElevateTo:  "",
		ElevateMax: 0,
	}
	if got := conn.Login(conn.Access(connection.DBAgent)); !got.ReadOnly || got.User != "app" || got.AgentUser {
		t.Errorf("agent with no permission: %+v", got)
	}
	conn.Agent = connection.DBPermission{
		Name:       "f",
		Run:        connection.DBRunFree,
		Propose:    false,
		AgentUser:  "",
		ElevateTo:  "",
		ElevateMax: 0,
	}
	if got := conn.Login(conn.Access(connection.DBAgent)); got.ReadOnly {
		t.Errorf("a free agent logs in read-only: %+v", got)
	}
}
