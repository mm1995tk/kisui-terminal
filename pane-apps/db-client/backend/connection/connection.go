// Package connection reads the settings of the database App, [[db.connections]] and
// [db.permissions], from the settings files of kisui (app/core/settings).
package connection

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/mm1995tk/kisui-terminal/app/core/settings"
	"github.com/mm1995tk/kisui-terminal/app/dict"
	"github.com/mm1995tk/kisui-terminal/support/config"
)

// The kinds of database a [[db.connections]] entry can name.
const (
	DBPostgres = "postgres"
	DBMySQL    = "mysql"
)

// The values of the key `tls`: how a connection uses TLS.
const (
	// DBTLSPrefer uses TLS when the database offers it, without checking the
	// certificate (PostgreSQL's sslmode=prefer, MySQL's tls=preferred). It is
	// the default, what psql and mysql do.
	DBTLSPrefer = "prefer"
	// DBTLSDisable never uses TLS.
	DBTLSDisable = "disable"
	// DBTLSRequire always uses TLS, without checking the certificate: a
	// database that offers no TLS is not logged in to.
	DBTLSRequire = "require"
	// DBTLSVerify always uses TLS and checks the certificate, and that its
	// host name is the Host of the connection (PostgreSQL's
	// sslmode=verify-full).
	DBTLSVerify = "verify"
)

// dbTLSModes are the values of `tls`, in the order a message lists them.
var dbTLSModes = []string{DBTLSPrefer, DBTLSDisable, DBTLSRequire, DBTLSVerify}

// DBConnection is one database to log in to: where it is and who logs in. A
// [[db.connections]] entry without variants gives one; an entry with
// [[db.connections.variants]] gives one for each variant (the same database
// in another environment: local, dev, prod), all with the Name of the entry.
// Name and Variant together are unique in the list, and are what a request
// names a connection by.
//
// It holds no password; a password is never written in the settings
// (pane-apps/db-client/backend/driver finds it).
//
// It is the settings, not a login: who logs in, and whether that login only
// reads, depends on who asks (Access), and is a DBLogin (Login).
type DBConnection struct {
	// Name is what the user calls the connection (the entry).
	Name string
	// Variant is the name of the environment variant, "" for an entry without
	// variants. The variants of one entry follow each other in the list, in
	// the order they are written.
	Variant string
	// Kind is DBPostgres or DBMySQL. The variants of an entry have one kind.
	Kind string
	// Host is a host name or an address. One that starts with / is a Unix
	// socket: the folder of the socket for PostgreSQL, the socket file for
	// MySQL.
	Host string
	// Port is the TCP port. For a PostgreSQL socket it chooses the socket file
	// in the folder; for a MySQL socket it is not used.
	Port int
	User string
	// Database may be "": PostgreSQL then uses the database named like the
	// user, MySQL selects none.
	Database string
	// ReadOnly is the key `read-only`: with it every statement runs in a
	// read-only transaction, for everybody, whatever the permissions say
	// (Access).
	ReadOnly bool
	// TLS is the key `tls`, one of the DBTLS values (DBTLSPrefer when it is
	// not written). A Unix socket uses no TLS, so on one it is DBTLSPrefer or
	// DBTLSDisable.
	TLS string
	// TLSCA is the key `tls-ca`, as an absolute path: the file (PEM) of the
	// certificate authority that DBTLSVerify checks the certificate with.
	// "" is the certificate authorities of the OS. It is only written with
	// DBTLSVerify.
	TLSCA string
	// Human and Agent are the permissions the settings name for a person and
	// for a coding agent (`human-permission`, `agent-permission`). The zero
	// value (Name "") is none named; Access says what holds then.
	Human, Agent DBPermission
	// HumanElevate and AgentElevate are the permissions that Human and Agent
	// name with `elevate-to`: what a person and a coding agent have while
	// their permission is strengthened for a time (Elevated). The zero value
	// is "cannot be strengthened".
	HumanElevate, AgentElevate DBPermission
	// Local is true for a connection whose entry is written in
	// config.local.toml, the file the window writes, and false for one of
	// config.toml, which the window never changes.
	Local bool
}

// Label is the connection as it is shown to a person: the name, and the
// variant in parentheses when there is one ("shop (prod)").
func (c DBConnection) Label() string {
	if c.Variant == "" {
		return c.Name
	}
	return c.Name + " (" + c.Variant + ")"
}

// FindDB is the connection of list with this name and variant. An entry with
// variants has no connection for the variant "": the caller has to say which
// environment it means.
func FindDB(list []DBConnection, name, variant string) (DBConnection, bool) {
	for _, c := range list {
		if c.Name == name && c.Variant == variant {
			return c, true
		}
	}
	return DBConnection{
		Name:     "",
		Variant:  "",
		Kind:     "",
		Host:     "",
		Port:     0,
		User:     "",
		Database: "",
		ReadOnly: false,
		TLS:      "",
		TLSCA:    "",
		Human: DBPermission{
			Name:       "",
			Run:        "",
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		},
		Agent: DBPermission{
			Name:       "",
			Run:        "",
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		},
		HumanElevate: DBPermission{
			Name:       "",
			Run:        "",
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		},
		AgentElevate: DBPermission{
			Name:       "",
			Run:        "",
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		},
		Local: false,
	}, false
}

// dbNameMax is the longest name of a connection, in characters.
const dbNameMax = 100

// LoadDB reads [[db.connections]] and [db.permissions] from kisui-terminal's
// configuration directory.
//
// The lists of the two files are merged entry by entry, by name, as
// [[gui.machines]] is by ssh destination (app/desktop/native/src/config.rs): an
// entry of config.local.toml takes the place of the entry of config.toml
// with the same name, and an entry that only one file has stays. The order
// is the one of config.toml, then the entries only config.local.toml has.
// So the window can add one connection to config.local.toml (the only file
// it writes) without hiding the ones written in config.toml. An empty list
// (`connections = []`) adds nothing and takes nothing away, and there is no
// way to remove an entry of config.toml from config.local.toml.
//
// An entry with variants is one entry: it is replaced with all its variants.
//
// [db.permissions] is not a list of entries and is not merged this way: the
// one of config.local.toml replaces the one of config.toml as a whole. A file
// can keep its connections and take the permissions of the other.
//
// It is apart from Load because it is read each time the list is asked for,
// not once at startup, so that a connection can be added without stopping
// `kisui serve` (which would end its terminals). For the same reason a mistake
// here does not stop anything: the entry with the mistake is left out, the
// others are returned, and the mistakes come back as problems.
func LoadDB(suffix string) (conns []DBConnection, probs []settings.Problem) {
	// The list of each file that has one, and the permissions in use with
	// their mistakes. Permissions that were replaced take their mistakes with
	// them.
	type fileList struct {
		path  string
		local bool
		list  []map[string]any
	}
	var (
		lists     []fileList
		perms     dbPermissions
		permProbs []settings.Problem
	)
	for _, f := range settings.ReadFiles(suffix) {
		var t dbFile
		probs = append(probs, f.Problems...)
		probs = append(probs, f.Fill(dbFileKeys.On(&t))...)
		if t.permissions != nil {
			perms, permProbs = readDBPermissions(*t.permissions, f.Path)
		}
		if t.connections != nil {
			lists = append(lists, fileList{f.Path, f.Local, *t.connections})
		}
	}
	// The entries are read after the loop, with the permissions in use: an
	// entry of config.toml can name a permission of config.local.toml.
	var entries []dbListEntry
	for _, l := range lists {
		entries = overlayDBEntries(entries, dbConnections(l.list, l.path, l.local, perms))
	}
	probs = append(probs, permProbs...)
	for _, e := range entries {
		probs = append(probs, e.probs...)
		if len(e.probs) == 0 {
			conns = append(conns, e.conns...)
		}
	}
	return conns, probs
}

// dbListEntry is one [[db.connections]] entry as it was read from one file.
type dbListEntry struct {
	// name is the name the entry is merged by: "" when the entry has no name
	// that can be read (it then replaces nothing and is replaced by nothing).
	name string
	// conns are the connections of the entry. They are not used when the
	// entry has a mistake.
	conns []DBConnection
	// probs are the mistakes of the entry, with the file and the full key.
	probs []settings.Problem
}

// overlayDBEntries puts the entries of a later file over the entries of the
// files before it. An entry of over takes the place of the entries of base
// with its name, and their mistakes go away with them; the others of over
// follow, in their order.
//
// An entry of over with a mistake still takes the entry of base away: the
// user meant to change that connection, and the one of config.toml showing
// through (without, say, the `read-only` that was written with a mistake
// next to it) would look like the change.
func overlayDBEntries(base, over []dbListEntry) []dbListEntry {
	out := make([]dbListEntry, 0, len(base)+len(over))
	placed := make([]bool, len(over))
	for _, b := range base {
		at := -1
		if b.name != "" {
			at = slices.IndexFunc(over, func(o dbListEntry) bool { return o.name == b.name })
		}
		switch {
		case at < 0:
			out = append(out, b)
		case !placed[at]:
			// Every entry of over with this name goes here (a second one is
			// the mistake "same name", which has to be reported).
			for i, o := range over {
				if o.name == b.name {
					out = append(out, o)
					placed[i] = true
				}
			}
		}
	}
	for i, o := range over {
		if !placed[i] {
			out = append(out, o)
		}
	}
	return out
}

// dbFile is what one file says of the keys of this App; nil for a key it does
// not have.
type dbFile struct {
	permissions *any
	connections *[]map[string]any
}

// dbFileKeys are the keys of this App. What is in them is read once every file
// is (LoadDB).
var dbFileKeys = config.Of(
	config.At("db.permissions", func(f *dbFile) **any { return &f.permissions }, config.Maybe(config.Any)),
	config.At("db.connections", func(f *dbFile) **[]map[string]any { return &f.connections }, config.Maybe(tables)),
)

// dbConnections reads the entries of [[db.connections]] of the file at path,
// one dbListEntry for each, in order. local says that the file is
// config.local.toml, and perms are the permissions an entry can name. Two
// entries of one file with the same name are a mistake of the second.
func dbConnections(list []map[string]any, path string, local bool, perms dbPermissions) []dbListEntry {
	seen := map[string]bool{}
	out := make([]dbListEntry, 0, len(list))
	for i, e := range list {
		key := fmt.Sprintf("db.connections[%d]", i)
		cs, ps := dbConnection(e, perms)
		name := cs[0].Name
		if len(ps) == 0 && seen[name] {
			ps = append(ps, settings.Problem{
				Key:    "name",
				Reason: settings.With(dict.Dict.ConfigErrDupName, name),
				File:   "",
				Line:   0,
			})
		}
		entry := dbListEntry{name: name, conns: nil, probs: nil}
		for _, p := range ps {
			entry.probs = append(entry.probs, settings.Problem{
				File:   path,
				Key:    key + "." + p.Key,
				Reason: p.Reason,
				Line:   0,
			})
		}
		if len(ps) == 0 {
			seen[name] = true
			for j := range cs {
				cs[j].Local = local
			}
			entry.conns = cs
		}
		out = append(out, entry)
	}
	return out
}

// tables is an array of tables, whose keys are read later.
func tables(x any, at config.Place) ([]map[string]any, bool) {
	list, ok := config.Items(x)
	out := make([]map[string]any, 0, len(list))
	for _, e := range list {
		t, isTable := e.(map[string]any)
		ok = ok && isTable
		out = append(out, t)
	}
	if !ok {
		at.Wrong(config.WrongType{Want: config.KindTables, Got: x})
		return nil, false
	}
	return out, true
}

// headKeys are the keys of a [[db.connections]] entry that a variant does not
// have, but for `name`.
var headKeys = config.Of(
	config.At("name", func(h *dbHead) *string { return &h.name }, config.Then(required, connectionName)),
	config.At("kind", func(h *dbHead) *string { return &h.kind }, oneOf(required, DBPostgres, DBMySQL)),
)

// dbHead is what headKeys say; "" for a key that is missing or wrong.
type dbHead struct{ name, kind string }

// connectionName is a name of a connection or of a variant.
func connectionName(s string) (string, error) {
	if len([]rune(s)) > dbNameMax {
		return "", settings.Mistake(settings.With(dict.Dict.ConfigErrTooLong, dbNameMax))
	}
	return strings.TrimSpace(s), nil
}

// whereKeys are the keys that say where a database is, who logs in and what
// they may do. An entry and a variant can both have them: a variant takes the
// ones it does not write from its entry. perms are the permissions they can
// name.
func whereKeys(perms dbPermissions) config.Keys[dbWhere] {
	permission := config.Maybe(config.Then(required, perms.named))
	return config.Of(
		config.At("host", func(w *dbWhere) **string { return &w.host }, config.Maybe(text)),
		config.At("port", func(w *dbWhere) **int { return &w.port }, config.Maybe(config.Then(settings.Integer, port))),
		// A user that is written must not be empty, in an entry and in a variant.
		config.At("user", func(w *dbWhere) **string { return &w.user }, config.Maybe(required)),
		config.At("database", func(w *dbWhere) **string { return &w.database }, config.Maybe(text)),
		config.At("read-only", func(w *dbWhere) **bool { return &w.readOnly }, config.Maybe(config.Bool)),
		config.At("tls", func(w *dbWhere) **string { return &w.tls }, config.Maybe(oneOf(text, dbTLSModes...))),
		config.At("tls-ca", func(w *dbWhere) **string { return &w.tlsCA }, config.Maybe(config.Then(text, absPath))),
		config.At("human-permission", func(w *dbWhere) **DBPermission { return &w.human }, permission),
		config.At("agent-permission", func(w *dbWhere) **DBPermission { return &w.agent }, permission),
	)
}

func port(n int64) (int, error) {
	if n < 1 || n > 65535 {
		return 0, settings.Mistake(dict.Dict.ConfigErrPort)
	}
	return int(n), nil
}

// absPath is an absolute path or one under ~, as [server] start_dir: a relative
// path would depend on the folder kisui serve was started in.
func absPath(s string) (string, error) {
	p, ok := settings.ExpandHome(s)
	if !ok {
		return "", settings.Mistake(dict.Dict.ConfigErrAbsPath)
	}
	return p, nil
}

// text is a string without control characters.
func text(x any, at config.Place) (string, bool) {
	return config.Then(config.Text, func(s string) (string, error) {
		if strings.ContainsFunc(s, unicode.IsControl) {
			return "", settings.Mistake(dict.Dict.ConfigErrControl)
		}
		return s, nil
	})(x, at)
}

// required is a text that is not blank.
func required(x any, at config.Place) (string, bool) {
	if s, ok := x.(string); ok && strings.TrimSpace(s) == "" {
		at.Wrong(settings.Mistake(dict.Dict.ConfigErrRequired))
		return "", false
	}
	return text(x, at)
}

// oneOf is one of values, read with r.
func oneOf(r config.Read[string], values ...string) config.Read[string] {
	return config.Then(r, func(s string) (string, error) {
		if !slices.Contains(values, s) {
			return "", config.NotOneOf{Values: values}
		}
		return s, nil
	})
}

// dbKeys are the keys of a [[db.connections]] entry, and dbVariantKeys the
// keys of a [[db.connections.variants]] entry, in the order a message lists them.
var (
	dbWhereKeys   = whereKeys(dbPermissions{byName: nil, broken: nil}).Names()
	dbKeys        = slices.Concat(headKeys.Names(), dbWhereKeys, []string{"variants"})
	dbVariantKeys = append([]string{"name"}, dbWhereKeys...)
)

// dbEntry is one table whose keys are read: a [[db.connections]] entry, one of
// its variants, or a permission. Its problems have the key inside the table.
type dbEntry struct {
	e     map[string]any
	probs []settings.Problem
}

func (d *dbEntry) bad(key string, reason dict.Sentence) {
	d.probs = append(d.probs, settings.Problem{
		Key:    key,
		Reason: reason,
		File:   "",
		Line:   0,
	})
}

// has reports whether the table has key, right or wrong.
func (d *dbEntry) has(key string) bool {
	_, has := d.e[key]
	return has
}

// need reports each of keys that the table does not have.
func (d *dbEntry) need(keys ...string) {
	for _, key := range keys {
		if !d.has(key) {
			d.bad(key, dict.Dict.ConfigErrRequired)
		}
	}
}

// fill reads the table into b. A key that is not in b is a mistake, not
// something to skip: a misspelt `read-only` would otherwise give a connection
// that can write while its settings look protected. It is reported with unknown,
// which gets known, the keys there are.
func (d *dbEntry) fill(b config.Bound, unknown func(dict.Dict, string) string, known []string) {
	for _, p := range b.Fill(config.File{Raw: d.e}) {
		reason := settings.Reason(p.Err)
		if p.Err == (config.UnknownKey{}) {
			reason = settings.With(unknown, strings.Join(known, ", "))
		}
		d.bad(p.Key(), reason)
	}
}

// noPassword is the key `password` of an entry and of a variant: a mistake with
// a message of its own, which does not have its value.
var noPassword = config.Refused[dbHead]("password", settings.Mistake(dict.Dict.ConfigErrPassword))

// dbWhere is what the dbWhereKeys of one table say. A key that is not
// written (or is wrong, which is reported) is nil.
type dbWhere struct {
	host, user, database *string
	port                 *int
	readOnly             *bool
	tls, tlsCA           *string
	// tlsWrong is true when `tls` is written but wrong (and reported).
	tlsWrong     bool
	human, agent *DBPermission
	// humanElevate and agentElevate are what human and agent are
	// strengthened to. They go with human and agent (over, fill).
	humanElevate, agentElevate DBPermission
}

// done is w after its keys are read from d: what follows from them. perms are the
// permissions they can name.
func (w dbWhere) done(d *dbEntry, perms dbPermissions) dbWhere {
	if w.human != nil {
		w.humanElevate = perms.elevateTarget(*w.human)
	}
	if w.agent != nil {
		w.agentElevate = perms.elevateTarget(*w.agent)
	}
	if w.host != nil && *w.host == "" {
		w.host = nil
	}
	w.tlsWrong = d.has("tls") && w.tls == nil
	return w
}

// over is w with the keys that v writes taken from v.
func (w dbWhere) over(v dbWhere) dbWhere {
	if v.host != nil {
		w.host = v.host
	}
	if v.port != nil {
		w.port = v.port
	}
	if v.user != nil {
		w.user = v.user
	}
	if v.database != nil {
		w.database = v.database
	}
	if v.readOnly != nil {
		w.readOnly = v.readOnly
	}
	if v.tls != nil || v.tlsWrong {
		w.tls, w.tlsWrong = v.tls, v.tlsWrong
	}
	if v.tlsCA != nil {
		w.tlsCA = v.tlsCA
	}
	if v.human != nil {
		w.human, w.humanElevate = v.human, v.humanElevate
	}
	if v.agent != nil {
		w.agent, w.agentElevate = v.agent, v.agentElevate
	}
	return w
}

// fill puts w in c, with the defaults for the keys nobody wrote. ok is false
// when there is no user (the only key without a default).
func (w dbWhere) fill(c *DBConnection) (ok bool) {
	c.Host = "localhost"
	if w.host != nil {
		c.Host = *w.host
	}
	c.Port = 5432
	if c.Kind == DBMySQL {
		c.Port = 3306
	}
	if w.port != nil {
		c.Port = *w.port
	}
	if w.database != nil {
		c.Database = *w.database
	}
	if w.readOnly != nil {
		c.ReadOnly = *w.readOnly
	}
	c.TLS = DBTLSPrefer
	if w.tls != nil {
		c.TLS = *w.tls
	}
	if w.tlsCA != nil {
		c.TLSCA = *w.tlsCA
	}
	if w.human != nil {
		c.Human, c.HumanElevate = *w.human, w.humanElevate
	}
	if w.agent != nil {
		c.Agent, c.AgentElevate = *w.agent, w.agentElevate
	}
	if w.user == nil {
		return false
	}
	c.User = *w.user
	return true
}

// dbConnection reads one [[db.connections]] entry: one connection, or one
// for each of its variants. The Key of a problem is the key inside the entry
// (`port`, `variants[1].port`). With a problem anywhere, in a variant too,
// the entry gives no connection: half of the environments of a database
// would look like the whole.
func dbConnection(e map[string]any, perms dbPermissions) (conns []DBConnection, probs []settings.Problem) {
	d := &dbEntry{e: e, probs: nil}
	var (
		head     dbHead
		w        dbWhere
		variants []map[string]any
	)
	d.fill(slices.Concat(
		append(slices.Clone(headKeys), noPassword).On(&head),
		whereKeys(perms).On(&w),
		config.Of(config.At("variants", func(v *[]map[string]any) *[]map[string]any { return v }, tables)).On(&variants),
	), dict.Dict.ConfigErrUnknown, dbKeys)
	d.need("name", "kind")
	w = w.done(d, perms)
	base := DBConnection{
		Name:     head.name,
		Variant:  "",
		Kind:     head.kind,
		Host:     "",
		Port:     0,
		User:     "",
		Database: "",
		ReadOnly: false,
		TLS:      "",
		TLSCA:    "",
		Human: DBPermission{
			Name:       "",
			Run:        "",
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		},
		Agent: DBPermission{
			Name:       "",
			Run:        "",
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		},
		HumanElevate: DBPermission{
			Name:       "",
			Run:        "",
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		},
		AgentElevate: DBPermission{
			Name:       "",
			Run:        "",
			Propose:    false,
			AgentUser:  "",
			ElevateTo:  "",
			ElevateMax: 0,
		},
		Local: false,
	}
	// An entry without variants (an empty list is none) is one connection.
	if len(variants) == 0 {
		if !w.fill(&base) && e["user"] == nil {
			d.bad("user", dict.Dict.ConfigErrRequired)
		}
		d.checkTLS(base, w)
		return []DBConnection{base}, d.probs
	}
	seen := map[string]bool{}
	for i, ve := range variants {
		vd := &dbEntry{e: ve, probs: nil}
		var (
			own      dbHead
			ownWhere dbWhere
		)
		vd.fill(append(config.Of(headKeys[0], noPassword).On(&own), whereKeys(perms).On(&ownWhere)...), dict.Dict.ConfigErrUnknownVariant, dbVariantKeys)
		vd.need("name")
		c := base
		c.Variant = own.name
		// The keychain account of a variant is "name/variant" (pane-apps/db-client/backend/driver):
		// without a slash in the variant, the last slash of an account is the
		// border, so two variants never share an item.
		if strings.Contains(c.Variant, "/") {
			vd.bad("name", dict.Dict.ConfigErrNoSlash)
		}
		if c.Variant != "" && seen[c.Variant] {
			vd.bad("name", settings.With(dict.Dict.ConfigErrDupVariant, c.Variant))
		}
		seen[c.Variant] = true
		// The user may be written in the entry, in the variant, or in both.
		// When a written one is wrong, that is the problem to report, not that
		// it is missing.
		vw := w.over(ownWhere.done(vd, perms))
		if !vw.fill(&c) && e["user"] == nil && ve["user"] == nil {
			vd.bad("user", dict.Dict.ConfigErrRequired)
		}
		vd.checkTLS(c, vw)
		for _, p := range vd.probs {
			d.bad(fmt.Sprintf("variants[%d].%s", i, p.Key), p.Reason)
		}
		conns = append(conns, c)
	}
	return conns, d.probs
}

// checkTLS reports what c, filled from w, says about TLS that cannot hold. It
// looks at the connection as it ends up, so a variant is checked with the
// keys it takes from its entry. A key that was wrong (and so reported) is
// not in w, and is not reported again here.
func (d *dbEntry) checkTLS(c DBConnection, w dbWhere) {
	// A Unix socket carries no TLS (neither pgconn nor the MySQL driver tries
	// it there): a connection that asks for TLS on one would look protected
	// and not be.
	if strings.HasPrefix(c.Host, "/") && (c.TLS == DBTLSRequire || c.TLS == DBTLSVerify) {
		d.bad("tls", settings.With(dict.Dict.ConfigErrTLSSocket, DBTLSPrefer+", "+DBTLSDisable))
	}
	// A certificate authority is only used to check a certificate: written
	// with another mode, it would look like checking and not be.
	// When `tls` itself is wrong, that is the mistake to fix: c.TLS is then the
	// default, not what was meant.
	if w.tlsCA != nil && !w.tlsWrong && c.TLS != DBTLSVerify {
		d.bad("tls-ca", settings.With(dict.Dict.ConfigErrTLSCA, DBTLSVerify))
	}
}
