// DB の要求の名前。マシンの接続（Session.request）に、ここにあるものだけを送る。

/** DB の要求（#345・#347・#349。capabilities に "db" がある kisui serve だけが受ける）。 */
export type DbMethod =
  | "db.connections"
  | "db.query"
  | "db.cancel"
  | "db.releaseLogin"
  | "db.schema"
  | "db.structure"
  | "db.history"
  | "db.elevate"
  | "db.elevateEnd"
  | "db.remember";
