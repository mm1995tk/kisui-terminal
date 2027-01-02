// DB の要求の名前と、実行している要求を見分ける名前。マシンの接続（Session.request）に、ここにある要求だけを送る。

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

/** db.cancel で取り消すための、Dialog が付ける名前。 */
export function newQueryId(random: () => number = Math.random): string {
  let s = "q";
  for (let i = 0; i < 12; i++) s += Math.floor(random() * 36).toString(36);
  return s;
}
