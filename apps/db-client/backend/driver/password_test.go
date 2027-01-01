package driver

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/mm1995tk/kisui-terminal/apps/db-client/backend/connection"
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
	p := &Passwords{
		Keychain: func(_ context.Context, got connection.DBLogin) (string, bool) {
			if got != c {
				t.Errorf("keychain asked for %+v", got)
			}
			return "from-keychain", inKeychain
		},
		File:       func(connection.DBLogin) (string, bool) { return "from-file", inFile },
		mu:         sync.Mutex{},
		remembered: nil,
	}
	typed := "typed"
	p.Remember(c, "remembered")
	find := func(typed *string) (string, Source, error) { return p.Find(context.Background(), c, typed) }

	if pw, src, err := find(&typed); err != nil || pw != "typed" || src != SourceRequest {
		t.Errorf("with everything: %q, %q, %v", pw, src, err)
	}
	// An empty password is a password.
	empty := ""
	if pw, src, err := find(&empty); err != nil || pw != "" || src != SourceRequest {
		t.Errorf("an empty typed password: %q, %q, %v", pw, src, err)
	}
	if pw, src, err := find(nil); err != nil || pw != "remembered" || src != SourceMemory {
		t.Errorf("without a typed one: %q, %q, %v", pw, src, err)
	}
	p.Forget(c)
	if pw, src, err := find(nil); err != nil || pw != "from-keychain" || src != SourceKeychain {
		t.Errorf("without a remembered one: %q, %q, %v", pw, src, err)
	}
	inKeychain = false
	if pw, src, err := find(nil); err != nil || pw != "from-file" || src != SourceFile {
		t.Errorf("without the keychain: %q, %q, %v", pw, src, err)
	}
	inFile = false
	if _, _, err := find(nil); !errors.Is(err, ErrPasswordRequired) {
		t.Errorf("with nothing: %v", err)
	}
}

// A remembered password belongs to the server and the user, not to the name
// alone.
func TestRememberedPasswordIsPerServer(t *testing.T) {
	none := func(connection.DBLogin) (string, bool) { return "", false }
	p := &Passwords{
		Keychain:   func(context.Context, connection.DBLogin) (string, bool) { return "", false },
		File:       none,
		mu:         sync.Mutex{},
		remembered: nil,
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
	if _, _, err := p.Find(context.Background(), moved, nil); !errors.Is(err, ErrPasswordRequired) {
		t.Errorf("the password of host a was found for host b: %v", err)
	}
	if pw, _, err := p.Find(context.Background(), c, nil); err != nil || pw != "pw" {
		t.Errorf("%q, %v", pw, err)
	}
}

func TestPgpass(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pgpass")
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
			Kind:      "",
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
			Kind:      "",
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
			Kind:      "",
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
			Kind:      "",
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
			Kind:      "",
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
			Kind:      "",
			Database:  "",
			ReadOnly:  false,
			TLS:       "",
			TLSCA:     "",
			AgentUser: false,
		}, ""},
	} {
		got, ok := pgpassPassword(path, c.conn)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("%+v: %q, %v; want %q", c.conn, got, ok, c.want)
		}
	}
	if _, ok := pgpassPassword(filepath.Join(t.TempDir(), "missing"), connection.DBLogin{
		Name:      "",
		Variant:   "",
		Kind:      "",
		Host:      "",
		Port:      0,
		User:      "",
		Database:  "",
		ReadOnly:  false,
		TLS:       "",
		TLSCA:     "",
		AgentUser: false,
	}); ok {
		t.Error("a missing file gave a password")
	}
}

func TestMycnf(t *testing.T) {
	path := filepath.Join(t.TempDir(), "my.cnf")
	conn := connection.DBLogin{
		Host:      "db",
		Port:      3306,
		User:      "app",
		Name:      "",
		Variant:   "",
		Kind:      "",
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
		got, ok := mycnfPassword(path, conn)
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
	if s := keychainService(human); s != KeychainService {
		t.Errorf("service of the connection: %q", s)
	}
	if s := keychainService(agent); s != KeychainAgentService || s == KeychainService {
		t.Errorf("service of the agent: %q", s)
	}
	if KeychainAccount(agent) != KeychainAccount(human) {
		t.Errorf("account of the agent: %q", KeychainAccount(agent))
	}
	// ~/.my.cnf: a password with no user beside it is the connection's.
	path := filepath.Join(t.TempDir(), "my.cnf")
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
		if _, ok := mycnfPassword(path, human); ok != c.forHuman {
			t.Errorf("%s: for the connection's user: %v", name, ok)
		}
		if _, ok := mycnfPassword(path, agent); ok != c.forBot {
			t.Errorf("%s: for the agent's user: %v", name, ok)
		}
	}
	// ~/.pgpass is matched by the user.
	pg, pgAgent := human, agent
	pg.Kind, pgAgent.Kind = connection.DBPostgres, connection.DBPostgres
	pgpass := filepath.Join(t.TempDir(), "pgpass")
	os.WriteFile(pgpass, []byte("db:3306:*:app:human-pw\ndb:3306:*:bot:agent-pw\n"), 0o600)
	if pw, _ := pgpassPassword(pgpass, pg); pw != "human-pw" {
		t.Errorf("pgpass for the connection's user: %q", pw)
	}
	if pw, _ := pgpassPassword(pgpass, pgAgent); pw != "agent-pw" {
		t.Errorf("pgpass for the agent's user: %q", pw)
	}
	// A typed password that worked is remembered for its user only.
	none := func(connection.DBLogin) (string, bool) { return "", false }
	p := &Passwords{
		Keychain:   func(context.Context, connection.DBLogin) (string, bool) { return "", false },
		File:       none,
		mu:         sync.Mutex{},
		remembered: nil,
	}
	p.Remember(human, "human-secret")
	if _, _, err := p.Find(context.Background(), agent, nil); !errors.Is(err, ErrPasswordRequired) {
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
	if pw, ok := filePassword(connection.DBLogin{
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
	if pw, ok := filePassword(connection.DBLogin{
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
	var p Passwords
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
	}, nil); err != nil || pw != "my-pw" || src != SourceFile {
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
		if got := KeychainAccount(c); got != want {
			t.Errorf("KeychainAccount(%+v) = %q, want %q", c, got, want)
		}
	}
	none := func(connection.DBLogin) (string, bool) { return "", false }
	p := &Passwords{
		Keychain:   func(context.Context, connection.DBLogin) (string, bool) { return "", false },
		File:       none,
		mu:         sync.Mutex{},
		remembered: nil,
	}
	p.Remember(prod, "prod-secret")
	if pw, src, err := p.Find(context.Background(), prod, nil); err != nil || pw != "prod-secret" || src != SourceMemory {
		t.Errorf("the variant itself: %q, %q, %v", pw, src, err)
	}
	// The same server and user, but another variant (or none): not sent.
	for _, c := range []connection.DBLogin{local, plain} {
		if _, _, err := p.Find(context.Background(), c, nil); !errors.Is(err, ErrPasswordRequired) {
			t.Errorf("%q got the password of prod: %v", c.Variant, err)
		}
	}
}
