package driver_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/connection"
	"github.com/mm1995tk/kisui-terminal/pane-apps/db-client/backend/driver"
)

// The order of the places a password is looked for: the password the window
// sent (now, then earlier), the keychain, the password file, and the error
// when there is none.
func TestPasswordOrder(t *testing.T) {
	c := connection.DBLogin{
		Name:      "dev",
		Kind:      connection.DBPostgres,
		Host:      "h",
		Port:      5432,
		User:      "u",
		Variant:   "",
		Database:  "",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}
	inKeychain, inFile := true, true
	p := &driver.Passwords{
		Keychain: func(_ context.Context, service, account string) (string, bool) {
			if service != driver.KeychainService || account != "dev" {
				t.Errorf("keychain asked for %q %q", service, account)
			}
			return "from-keychain", inKeychain
		},
		File: func(connection.DBLogin) (string, bool) { return "from-file", inFile },
	}
	typed := "typed"
	p.Remember(c, "remembered")
	find := func(typed *string) (string, driver.Source, error) { return p.Find(context.Background(), c, typed) }

	if pw, src, err := find(&typed); err != nil || pw != "typed" || src != driver.SourceRequest {
		t.Errorf("with everything: %q, %q, %v", pw, src, err)
	}
	// An empty password is a password.
	empty := ""
	if pw, src, err := find(&empty); err != nil || pw != "" || src != driver.SourceRequest {
		t.Errorf("an empty typed password: %q, %q, %v", pw, src, err)
	}
	if pw, src, err := find(nil); err != nil || pw != "remembered" || src != driver.SourceMemory {
		t.Errorf("without a typed one: %q, %q, %v", pw, src, err)
	}
	p.Forget(c)
	if pw, src, err := find(nil); err != nil || pw != "from-keychain" || src != driver.SourceKeychain {
		t.Errorf("without a remembered one: %q, %q, %v", pw, src, err)
	}
	inKeychain = false
	if pw, src, err := find(nil); err != nil || pw != "from-file" || src != driver.SourceFile {
		t.Errorf("without the keychain: %q, %q, %v", pw, src, err)
	}
	inFile = false
	if _, _, err := find(nil); !errors.Is(err, driver.ErrPasswordRequired) {
		t.Errorf("with nothing: %v", err)
	}
}

// A remembered password belongs to the server and the user, not to the name
// alone.
func TestRememberedPasswordIsPerServer(t *testing.T) {
	none := func(connection.DBLogin) (string, bool) { return "", false }
	p := &driver.Passwords{
		Keychain: noKeychain,
		File:     none,
	}
	c := connection.DBLogin{
		Name:      "dev",
		Kind:      connection.DBMySQL,
		Host:      "a",
		Port:      3306,
		User:      "u",
		Variant:   "",
		Database:  "",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}
	p.Remember(c, "pw")
	moved := c
	moved.Host = "b"
	if _, _, err := p.Find(context.Background(), moved, nil); !errors.Is(err, driver.ErrPasswordRequired) {
		t.Errorf("the password of host a was found for host b: %v", err)
	}
	if pw, _, err := p.Find(context.Background(), c, nil); err != nil || pw != "pw" {
		t.Errorf("%q, %v", pw, err)
	}
}

// noKeychain is a keychain with nothing in it.
func noKeychain(context.Context, string, string) (string, bool) { return "", false }

// filePassword is the password of c in the files of the home folder.
func filePassword(t *testing.T, c connection.DBLogin) (string, bool) {
	t.Helper()
	pw, src, err := (&driver.Passwords{Keychain: noKeychain, File: nil}).Find(context.Background(), c, nil)
	if err != nil && !errors.Is(err, driver.ErrPasswordRequired) || err == nil && src != driver.SourceFile {
		t.Fatalf("%+v: %q %v", c, src, err)
	}
	return pw, err == nil
}

func TestPgpass(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pgpass")
	t.Setenv("PGPASSFILE", path)
	os.WriteFile(path, []byte("# comment\ndb.example.com:5432:shop:app:p1\nlocalhost:*:*:local:p2\n*:*:*:any:p\\:3\n"), 0o600)
	for _, c := range []struct {
		conn connection.DBLogin
		want string
	}{
		{connection.DBLogin{
			Host:      "db.example.com",
			Port:      5432,
			User:      "app",
			Database:  "shop",
			Name:      "",
			Variant:   "",
			Kind:      connection.DBPostgres,
			ReadOnly:  false,
			TLS:       "",
			TLSCA:     "",
			AgentUser: false,
		}, "p1"},
		{connection.DBLogin{
			Host:      "db.example.com",
			Port:      5433,
			User:      "app",
			Database:  "shop",
			Name:      "",
			Variant:   "",
			Kind:      connection.DBPostgres,
			ReadOnly:  false,
			TLS:       "",
			TLSCA:     "",
			AgentUser: false,
		}, ""},
		// No database: the one named like the user.
		{connection.DBLogin{
			Host:      "localhost",
			Port:      1,
			User:      "local",
			Name:      "",
			Variant:   "",
			Kind:      connection.DBPostgres,
			Database:  "",
			ReadOnly:  false,
			TLS:       "",
			TLSCA:     "",
			AgentUser: false,
		}, "p2"},
		// A Unix socket matches localhost.
		{connection.DBLogin{
			Host:      "/run/postgresql",
			Port:      5432,
			User:      "local",
			Name:      "",
			Variant:   "",
			Kind:      connection.DBPostgres,
			Database:  "",
			ReadOnly:  false,
			TLS:       "",
			TLSCA:     "",
			AgentUser: false,
		}, "p2"},
		{connection.DBLogin{
			Host:      "x",
			Port:      5432,
			User:      "any",
			Name:      "",
			Variant:   "",
			Kind:      connection.DBPostgres,
			Database:  "",
			ReadOnly:  false,
			TLS:       "",
			TLSCA:     "",
			AgentUser: false,
		}, "p:3"},
		{connection.DBLogin{
			Host:      "x",
			Port:      5432,
			User:      "nobody",
			Name:      "",
			Variant:   "",
			Kind:      connection.DBPostgres,
			Database:  "",
			ReadOnly:  false,
			TLS:       "",
			TLSCA:     "",
			AgentUser: false,
		}, ""},
	} {
		got, ok := filePassword(t, c.conn)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("%+v: %q, %v; want %q", c.conn, got, ok, c.want)
		}
	}
	t.Setenv("PGPASSFILE", filepath.Join(t.TempDir(), "missing"))
	if _, ok := filePassword(t, connection.DBLogin{
		Kind:      connection.DBPostgres,
		Host:      "db.example.com",
		Port:      5432,
		User:      "app",
		Database:  "shop",
		Name:      "",
		Variant:   "",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}); ok {
		t.Error("a missing file gave a password")
	}
}

func TestMycnf(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".my.cnf")
	conn := connection.DBLogin{
		Host:      "db",
		Port:      3306,
		User:      "app",
		Name:      "",
		Variant:   "",
		Kind:      connection.DBMySQL,
		Database:  "",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}
	for name, c := range map[string]struct {
		file string
		want string
		ok   bool
	}{
		"plain":           {"[client]\npassword = secret\n", "secret", true},
		"other groups":    {"[mysqld]\npassword = no\n[client]\npassword=yes\n[mysqldump]\npassword = no\n", "yes", true},
		"quoted":          {"[client]\npassword = \"p#ss word\"  # the password\n", "p#ss word", true},
		"single quoted":   {"[client]\npassword='a\\'b'\n", "a'b", true},
		"comment":         {"[client]\n; x\n# y\npassword = abc # tail\n", "abc", true},
		"escapes":         {"[client]\npassword = a\\sb\\\\c\n", "a b\\c", true},
		"empty":           {"[client]\npassword =\n", "", true},
		"none":            {"[client]\nuser = app\n", "", false},
		"same user":       {"[client]\nuser = app\nhost = db\nport = 3306\npassword = p\n", "p", true},
		"another user":    {"[client]\nuser = root\npassword = p\n", "", false},
		"another host":    {"[client]\nhost = elsewhere\npassword = p\n", "", false},
		"another port":    {"[client]\nport = 3307\npassword = p\n", "", false},
		"group name case": {"[ Client ]\npassword = p\n", "p", true},
	} {
		os.WriteFile(path, []byte(c.file), 0o600)
		got, ok := filePassword(t, conn)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: %q, %v; want %q, %v", name, got, ok, c.want, c.ok)
		}
	}
}

// A login as the agent's own user looks for the password of that user, and
// never gets the password of the connection's user.
func TestPasswordOfAgentUser(t *testing.T) {
	human := connection.DBLogin{
		Name:      "shop",
		Variant:   "prod",
		Kind:      connection.DBMySQL,
		Host:      "db",
		Port:      3306,
		User:      "app",
		Database:  "",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}
	agent := human
	agent.User, agent.AgentUser = "bot", true
	// The keychain item has the same account in a service of its own.
	var asked [][2]string
	inKeychain := &driver.Passwords{Keychain: func(_ context.Context, service, account string) (string, bool) {
		asked = append(asked, [2]string{service, account})
		return "p", true
	}, File: nil}
	for _, c := range []connection.DBLogin{human, agent} {
		if _, src, err := inKeychain.Find(context.Background(), c, nil); err != nil || src != driver.SourceKeychain {
			t.Errorf("%s: %q %v", c.User, src, err)
		}
	}
	if want := [][2]string{{"kisui-terminal-db", "shop/prod"}, {"kisui-terminal-db-agent", "shop/prod"}}; !slices.Equal(asked, want) {
		t.Errorf("the keychain was asked for %q, want %q", asked, want)
	}
	// ~/.my.cnf: a password with no user beside it is the connection's.
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, ".my.cnf")
	for name, c := range map[string]struct {
		file             string
		forHuman, forBot bool
	}{
		"no user":      {"[client]\npassword = p\n", true, false},
		"the human":    {"[client]\nuser = app\npassword = p\n", true, false},
		"the agent":    {"[client]\nuser = bot\npassword = p\n", false, true},
		"another user": {"[client]\nuser = root\npassword = p\n", false, false},
	} {
		os.WriteFile(path, []byte(c.file), 0o600)
		if _, ok := filePassword(t, human); ok != c.forHuman {
			t.Errorf("%s: for the connection's user: %v", name, ok)
		}
		if _, ok := filePassword(t, agent); ok != c.forBot {
			t.Errorf("%s: for the agent's user: %v", name, ok)
		}
	}
	// ~/.pgpass is matched by the user.
	pg, pgAgent := human, agent
	pg.Kind, pgAgent.Kind = connection.DBPostgres, connection.DBPostgres
	pgpass := filepath.Join(t.TempDir(), "pgpass")
	t.Setenv("PGPASSFILE", pgpass)
	os.WriteFile(pgpass, []byte("db:3306:*:app:human-pw\ndb:3306:*:bot:agent-pw\n"), 0o600)
	if pw, _ := filePassword(t, pg); pw != "human-pw" {
		t.Errorf("pgpass for the connection's user: %q", pw)
	}
	if pw, _ := filePassword(t, pgAgent); pw != "agent-pw" {
		t.Errorf("pgpass for the agent's user: %q", pw)
	}
	// A typed password that worked is remembered for its user only.
	none := func(connection.DBLogin) (string, bool) { return "", false }
	p := &driver.Passwords{
		Keychain: noKeychain,
		File:     none,
	}
	p.Remember(human, "human-secret")
	if _, _, err := p.Find(context.Background(), agent, nil); !errors.Is(err, driver.ErrPasswordRequired) {
		t.Errorf("the agent got the password of the connection's user: %v", err)
	}
	p.Remember(agent, "agent-secret")
	if pw, _, _ := p.Find(context.Background(), human, nil); pw != "human-secret" {
		t.Errorf("the connection's user: %q", pw)
	}
	if pw, _, _ := p.Find(context.Background(), agent, nil); pw != "agent-secret" {
		t.Errorf("the agent's user: %q", pw)
	}
}

// The real files are the ones in the home directory.
func TestFilePassword(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PGPASSFILE", "")
	os.WriteFile(filepath.Join(home, ".pgpass"), []byte("*:*:*:u:pg-pw\n"), 0o600)
	os.WriteFile(filepath.Join(home, ".my.cnf"), []byte("[client]\npassword = my-pw\n"), 0o600)
	if pw, ok := filePassword(t, connection.DBLogin{
		Kind:      connection.DBPostgres,
		Host:      "h",
		Port:      5432,
		User:      "u",
		Name:      "",
		Variant:   "",
		Database:  "",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}); !ok || pw != "pg-pw" {
		t.Errorf("postgres: %q, %v", pw, ok)
	}
	if pw, ok := filePassword(t, connection.DBLogin{
		Kind:      connection.DBMySQL,
		Host:      "h",
		Port:      3306,
		User:      "u",
		Name:      "",
		Variant:   "",
		Database:  "",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}); !ok || pw != "my-pw" {
		t.Errorf("mysql: %q, %v", pw, ok)
	}
	// The zero Passwords uses them (the keychain has nothing outside macOS;
	// on macOS the test connection is not in it).
	var p driver.Passwords
	if pw, src, err := p.Find(context.Background(), connection.DBLogin{
		Name:      "kisui-test-not-in-keychain",
		Kind:      connection.DBMySQL,
		Host:      "h",
		Port:      3306,
		User:      "u",
		Variant:   "",
		Database:  "",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}, nil); err != nil || pw != "my-pw" || src != driver.SourceFile {
		t.Errorf("zero Passwords: %q, %q, %v", pw, src, err)
	}
}

// Each variant of a connection has a keychain item and a remembered password
// of its own; a connection without variants keeps the account it had.
func TestPasswordPerVariant(t *testing.T) {
	plain := connection.DBLogin{
		Name:      "shop",
		Kind:      connection.DBPostgres,
		Host:      "h",
		Port:      5432,
		User:      "u",
		Variant:   "",
		Database:  "",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}
	local, prod := plain, plain
	local.Variant, prod.Variant = "local", "prod"
	for c, want := range map[connection.DBLogin]string{plain: "shop", local: "shop/local", prod: "shop/prod"} {
		if got := driver.KeychainAccount(c); got != want {
			t.Errorf("KeychainAccount(%+v) = %q, want %q", c, got, want)
		}
	}
	none := func(connection.DBLogin) (string, bool) { return "", false }
	p := &driver.Passwords{
		Keychain: noKeychain,
		File:     none,
	}
	p.Remember(prod, "prod-secret")
	if pw, src, err := p.Find(context.Background(), prod, nil); err != nil || pw != "prod-secret" || src != driver.SourceMemory {
		t.Errorf("the variant itself: %q, %q, %v", pw, src, err)
	}
	// The same server and user, but another variant (or none): not sent.
	for _, c := range []connection.DBLogin{local, plain} {
		if _, _, err := p.Find(context.Background(), c, nil); !errors.Is(err, driver.ErrPasswordRequired) {
			t.Errorf("%q got the password of prod: %v", c.Variant, err)
		}
	}
}
