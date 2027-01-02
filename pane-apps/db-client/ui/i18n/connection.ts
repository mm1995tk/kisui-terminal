// 接続：選ぶ・足す・パスワード・権限を上げるの文。
import type { Entries } from "#desktop/i18n/index.ts";

export const connection = {
  "dbPicker.keys.add": "add",
  "dbPicker.keys.edit": "edit",
  "dbPicker.keys.remove": "delete",
  "dbPicker.foot.selected": { ja: "選んでいる接続", en: "Selected connection" },
  "dbPicker.foot.list": { ja: "この PC の接続", en: "Connections of this PC" },
  "db.picker.label": { ja: "DB の接続", en: "Database connections" },
  "db.picker.title": "Choose a connection",
  "db.picker.loading": {
    ja: "マシンに聞いています…",
    en: "Asking the machines…",
  },
  "db.picker.empty": { ja: "接続がありません", en: "No connections" },
  "db.picker.emptyHint": {
    ja: "接続するマシンの config.toml の [[db.connections]] に書きます。",
    en: "Write them under [[db.connections]] in config.toml on the machine that should connect.",
  },
  "db.picker.readOnly": { ja: "読み取り専用", en: "read-only" },
  "db.picker.problem": {
    ja: "{machine}：{problem}",
    en: "{machine}: {problem}",
  },
  "db.picker.failed": {
    ja: "{machine}：接続の一覧を取れませんでした（{error}）",
    en: "{machine}: could not get the connections ({error})",
  },
  "dbConn.title.add": "Add a connection",
  "dbConn.title.edit": "Edit connection",
  "dbConn.save": "Save",
  "dbConn.lead": {
    ja: "この PC の config.local.toml に書きます（config.toml には書きません）。パスワードは書きません。つなぐときに聞きます。環境の変種と権限は、設定ファイルに書きます。",
    en: "This is written to config.local.toml of this PC (not to config.toml). The password is not written: it is asked when you connect. Write variants and permissions in the settings file.",
  },
  "dbConn.removeVariants": {
    ja: "{name} の変種が、全部一緒に消えます。",
    en: "All the variants of {name} are deleted together. ",
  },
  "dbConn.removeLead": {
    ja: "この PC の config.local.toml から消えます。この接続で開いている DB のタブは、SQL を実行できなくなります。",
    en: "It is deleted from config.local.toml of this PC. DB tabs open on it can no longer run SQL.",
  },
  "dbConn.removeLeadOverride": {
    ja: "この PC の config.local.toml から消えます。config.toml の同じ名前の接続に戻ります。",
    en: "It is deleted from config.local.toml of this PC. It goes back to the connection of the same name in config.toml.",
  },
  "dbConn.mark.local": {
    ja: "config.local.toml で登録",
    en: "in config.local.toml",
  },
  "dbConn.field.name": { ja: "名前", en: "Name" },
  "dbConn.field.kind": { ja: "種類", en: "Kind" },
  "dbConn.field.host": { ja: "ホスト", en: "Host" },
  "dbConn.field.port": { ja: "ポート", en: "Port" },
  "dbConn.field.user": { ja: "ユーザー", en: "User" },
  "dbConn.field.database": { ja: "データベース", en: "Database" },
  "dbConn.field.tls": "TLS",
  "dbConn.field.tlsCa": {
    ja: "証明書の認証局（PEM のファイル）",
    en: "Certificate authority (PEM file)",
  },
  "dbConn.field.readOnly": {
    ja: "読み取り専用：すべての文を読み取り専用のトランザクションで実行する",
    en: "Read only: run every statement in a read-only transaction",
  },
  "dbConn.placeholder.host": {
    ja: "localhost か、/run/postgresql のようなソケット",
    en: "localhost, or a socket such as /run/postgresql",
  },
  "dbConn.placeholder.port": {
    ja: "種類の既定（5432 / 3306）",
    en: "the default of the kind (5432 / 3306)",
  },
  "dbConn.placeholder.database": {
    ja: "空なら、PostgreSQL はユーザーと同じ名前のもの、MySQL は選ばない",
    en: "empty: PostgreSQL opens the one named like the user, MySQL selects none",
  },
  "dbConn.placeholder.tlsCa": {
    ja: "絶対パスか ~/…。空なら OS の認証局",
    en: "an absolute path or ~/…; empty: the authorities of the OS",
  },
  "dbConn.tls.prefer": {
    ja: "prefer：DB が出せば TLS。証明書は確かめない",
    en: "prefer: TLS when offered, without checking the certificate",
  },
  "dbConn.tls.disable": {
    ja: "disable：TLS を使わない",
    en: "disable: never TLS",
  },
  "dbConn.tls.require": {
    ja: "require：いつも TLS。証明書は確かめない",
    en: "require: always TLS, without checking the certificate",
  },
  "dbConn.tls.verify": {
    ja: "verify：いつも TLS。証明書を確かめる",
    en: "verify: always TLS, and check the certificate",
  },
  "dbConn.note.fileOnly": {
    ja: "この接続には、ダイアログで直さないキーか値（環境の変種・権限・パスワード・ダイアログの知らないキー・型の違う値）があります。config.local.toml で直してください（消すことはここでできます）。",
    en: "This connection has keys or values the window does not edit (variants, permissions, a password, a key the window does not know, or a value of another type). Edit it in config.local.toml; you can remove it here.",
  },
  "dbConn.note.fixed": {
    ja: "この接続は config.toml に書いてあり、ダイアログからは変えません。config.toml で直してください。",
    en: "This connection is written in config.toml, which the window does not change. Edit config.toml.",
  },
  "dbConn.note.remote": {
    ja: "この接続は、そのマシンの設定にあります。ダイアログが書くのはこの PC の設定だけです。そのマシンの config.local.toml で直してください。",
    en: "This connection is in the settings of that machine. The window only writes the settings of this PC: edit config.local.toml on that machine.",
  },
  "dbConn.note.unknown": {
    ja: "この PC の設定を読めなかったので、この接続はここでは変えられません。",
    en: "The settings of this PC could not be read, so this connection cannot be changed here.",
  },
  "dbConn.note.listFailed": {
    ja: "この PC の設定を読めませんでした：{error}",
    en: "Could not read the settings of this PC: {error}",
  },
  "dbConn.err.problem": { ja: "{key}：{why}", en: "{key}: {why}" },
  "dbConn.err.required": { ja: "省けません", en: "is required" },
  "dbConn.err.string": { ja: "文字列で書いてください", en: "must be a string" },
  "dbConn.err.int": { ja: "整数で書いてください", en: "must be an integer" },
  "dbConn.err.bool": {
    ja: "true か false で書いてください",
    en: "must be true or false",
  },
  "dbConn.err.control": {
    ja: "制御文字は使えません",
    en: "must not have a control character",
  },
  "dbConn.err.toolong": {
    ja: "{arg} 文字までで書いてください",
    en: "must be {arg} characters or fewer",
  },
  "dbConn.err.port": {
    ja: "1 から 65535 までで書いてください",
    en: "must be from 1 to 65535",
  },
  "dbConn.err.oneof": {
    ja: "値が正しくないか、この版の kisui では使えない値です。次のどれかで書いてください: {arg}",
    en: "is not valid, or this version of kisui cannot use it. It must be one of: {arg}",
  },
  "dbConn.err.abspath": {
    ja: "絶対パスか、~ で始めて書いてください",
    en: "must be an absolute path, or start with ~",
  },
  "dbConn.err.tlssocket": {
    ja: "Unix ソケット（/ で始まる host）では TLS を使わないので、次のどれかで書いてください: {arg}",
    en: "a Unix socket (a host that starts with /) carries no TLS, so this must be one of: {arg}",
  },
  "dbConn.err.tlsca": {
    ja: "証明書を確かめるときにだけ使います。TLS の「{arg}」と一緒に入れてください",
    en: 'is only used to check the certificate: choose the TLS "{arg}"',
  },
  "dbConn.err.password": {
    ja: "パスワードは設定に書きません。config.local.toml でこのキーを消し、パスワードは聞かれたときに入力してください",
    en: "a password is not written in the settings. Remove this key in config.local.toml, and type the password when asked",
  },
  "dbConn.err.unknown": {
    ja: "接続のキーではありません。使えるキー: {arg}",
    en: "is not a key of a connection. The keys are: {arg}",
  },
  "dbConn.err.fileonly": {
    ja: "ダイアログでは直さないキーです。この接続は config.local.toml で直してください",
    en: "the window does not edit this key. Edit this connection in config.local.toml",
  },
  "dbConn.err.hosturl": {
    ja: "ホスト名・アドレス・ソケットだけを書きます。URL・user@host・接続の文字列は書けません（中のパスワードがファイルに書かれるため）",
    en: "write only a host name, an address or a socket here, not a URL, user@host or a connection string (a password in it would be written to the file)",
  },
  "dbConn.err.url": {
    ja: "値だけを書きます。URL は書けません（中のパスワードがファイルに書かれるため）",
    en: "write the value itself here, not a URL (a password in it would be written to the file)",
  },
  "dbConn.err.exists": {
    ja: "{name} は config.local.toml にもうあります",
    en: "{name} is already in config.local.toml",
  },
  "dbConn.err.missing": {
    ja: "{name} は config.local.toml にありません",
    en: "{name} is not in config.local.toml",
  },
  "dbConn.err.fixed": {
    ja: "{name} は config.toml の接続で、ダイアログからは変えません。ほかの名前にするか、config.toml で直してください",
    en: "{name} is a connection of config.toml, which the window does not change. Choose another name, or edit config.toml",
  },
  "dbConn.err.failed": {
    ja: "config.local.toml に書けませんでした：{error}",
    en: "Could not write config.local.toml: {error}",
  },
  "db.password.label": "Database password",
  "db.password.missing": {
    ja: "{machine} の {connection} のパスワード",
    en: "Password for {connection} on {machine}",
  },
  "db.password.rejected": {
    ja: "{machine} の {connection} のパスワードを DB が断りました。もう一度入れてください。",
    en: "The database refused the password for {connection} on {machine}. Type it again.",
  },
  "db.password.rejectedKeychain": {
    ja: "{machine} の {connection} の、キーチェーンにあったパスワードを DB が断りました。代わりに使うパスワードを入れてください。",
    en: "The database refused the password found in the keychain for {connection} on {machine}. Type the password to use instead.",
  },
  "db.password.rejectedFile": {
    ja: "{machine} の {connection} の、~/.pgpass か ~/.my.cnf にあったパスワードを DB が断りました。代わりに使うパスワードを入れてください。",
    en: "The database refused the password found in ~/.pgpass or ~/.my.cnf for {connection} on {machine}. Type the password to use instead.",
  },
  "db.password.note": {
    ja: "パスワードはファイルに書きません。ログインが通ると、このダイアログと、そのマシンの kisui serve が、ダイアログを閉じるまでメモリに覚えます。",
    en: "It is not written to any file. After the login works, this window and kisui serve on that machine keep it in memory until you close the window.",
  },
  "db.password.reveal": { ja: "表示する", en: "Show the password" },
  "db.password.ok": "Run",
  "cannot.dbElevate.title": {
    ja: "権限を強められません",
    en: "Cannot elevate the permission",
  },
  "cannot.dbElevate.old": {
    ja: "このマシンの kisui serve は古く、権限を強められません。つなぎ直すと新しい版になります。",
    en: "The kisui serve of this machine is older and cannot elevate a permission. Reconnecting brings the new version.",
  },
  "cannot.dbElevate.none": {
    ja: "この接続には、強められる権限がありません。強められるようにするには、そのマシンの設定の権限（[db.permissions]）に elevate-to と elevate-max を書きます。",
    en: "No permission of this connection can be elevated. To allow it, write elevate-to and elevate-max in the permission ([db.permissions]) in the settings of its machine.",
  },
  "cannot.dbElevateEnd.title": { ja: "元に戻せません", en: "Nothing to end" },
  "cannot.dbElevateEnd.none": {
    ja: "この接続で、今強めている権限はありません。",
    en: "No permission of this connection is elevated now.",
  },
  "db.elevate.label": { ja: "権限を強める", en: "Elevate a permission" },
  "db.elevate.title": "Elevate a permission of {connection} for a time",
  "db.elevate.text": {
    ja: "時間が過ぎると、元の権限に戻ります。kisui serve が止まったとき・新しい版に替わったときも戻ります。",
    en: "After the time, the permission goes back to what the settings say. It also goes back when kisui serve stops or is replaced by a new version.",
  },
  "db.elevate.loading": { ja: "読み込み中", en: "Loading" },
  "db.elevate.list": { ja: "強める権限", en: "The permission to elevate" },
  "db.elevate.row.human": { ja: "自分の権限", en: "Your permission" },
  "db.elevate.row.agent": {
    ja: "コーディングエージェントの権限",
    en: "The coding agent's permission",
  },
  "db.elevate.row.detail": {
    ja: "{from} → {to}（実行は {run}）",
    en: "{from} → {to} (runs: {run})",
  },
  "db.elevate.row.on": {
    ja: "強めています（残り {time}）",
    en: "elevated ({time} left)",
  },
  "db.elevate.row.max": { ja: "上限 {max}", en: "at most {max}" },
  "db.elevate.time": {
    ja: "強める時間（30m・1h・1h30m のように書く）",
    en: "For how long (written like 30m, 1h or 1h30m)",
  },
  "db.elevate.timePlaceholder": "30m",
  "db.elevate.do": "Elevate",
  "db.elevate.human": { ja: "自分の権限", en: "your permission" },
  "db.elevate.agent": {
    ja: "エージェントの権限",
    en: "the agent's permission",
  },
  "db.elevate.and": { ja: "と", en: " and " },
  "db.elevate.badge": {
    ja: "強めています：{who} → {permission}（残り {time}）",
    en: "Elevated: {who} → {permission} ({time} left)",
  },
  "db.elevate.done": {
    ja: "{who}を {permission} に強めました（{time}）",
    en: "Elevated {who} to {permission} for {time}",
  },
  "db.elevate.ended": {
    ja: "{who}を元に戻しました",
    en: "Ended the elevation of {who}",
  },
  "db.elevate.err.overMax": {
    ja: "一度に強められるのは {max} までです。",
    en: "At most {max} at a time.",
  },
  "db.elevate.err.notElevatable": {
    ja: "この権限は、強められるように設定されていません。",
    en: "The settings do not allow elevating this permission.",
  },
  "db.elevate.err.time": {
    ja: "時間は 30m・1h・1h30m のように、数と h・m・s で書いてください。",
    en: "Write the time with numbers and h, m, s: 30m, 1h or 1h30m.",
  },
} as const satisfies Entries;
