// SET を実行した DB のタブに、kisui serve が残しているログイン（pane-apps/db-client/backend/tab.go）を、Window の側で覚える。画面にも Solid にも
// 触らない。
// kisui serve は、ふつう文ごとにログインし直すので、SET の変数は次の文に続かない（MySQL では NULL になり、SELECT が 0 件になる）。
// db.query にタブの id を付けると、SET のあとのログインが、同じタブの次の文のために残る。
// 残っているつもりで送った文は、ログインが無くなっていたら、kisui serve が実行せずに断る（login_closed）。

import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type {
  DbErrorData,
  DbQueryResult,
} from "#desktop/infrastructure/rpc/protocol.ts";
import type { DbPage } from "./paging.ts";

export class TabLogins {
  /** ログインを残しているタブの id → そのマシン */
  private readonly kept = new Map<string, string>();

  /** タブ id で page を実行する db.query に付ける引数。 */
  params(id: string, page: DbPage): { tab?: string; loginKept?: true } {
    if (page.apart) return {};
    return { tab: id, ...(this.kept.has(id) ? { loginKept: true } : {}) };
  }

  /** マシン target に送った、タブ id の page の結果が返った。 */
  done(id: string, target: string, page: DbPage, result: DbQueryResult) {
    if (page.apart) return;
    if (result.loginKept) this.kept.set(id, target);
    else this.kept.delete(id);
  }

  /** タブ id の文が e で失敗した。ログインが無くなっていたなら、次の文は新しいログインで実行する（断られるのは 1 度だけ）。 */
  failed(id: string, e: unknown) {
    if (
      e instanceof RpcError &&
      e.code === ErrorCode.DbError &&
      (e.data as Partial<DbErrorData> | undefined)?.kind === "login_closed"
    )
      this.kept.delete(id);
  }

  /** タブ id を閉じた。ログインを残していれば、切るように頼むマシンを返す。 */
  close(id: string): string | undefined {
    const target = this.kept.get(id);
    this.kept.delete(id);
    return target;
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { firstPage } = await import("./paging.ts");

  const result = (loginKept?: boolean): DbQueryResult => ({
    columns: [],
    rows: [],
    rowCount: 0,
    truncated: false,
    elapsedMs: 1,
    ...(loginKept ? { loginKept } : {}),
  });
  const page = firstPage("select 1");

  describe("TabLogins（SET のあとに残したログイン）", () => {
    it("残っていると返ったタブだけ、次の文に loginKept を付ける", () => {
      const l = new TabLogins();
      expect(l.params("a", page)).toStrictEqual({ tab: "a" });
      l.done("a", "local", page, result(true));
      expect(l.params("a", page)).toStrictEqual({ tab: "a", loginKept: true });
      expect(l.params("b", page)).toStrictEqual({ tab: "b" });
    });
    it("木で選んだテーブルの文（apart）は、残したログインを使わず、印も変えない", () => {
      const l = new TabLogins();
      l.done("a", "local", page, result(true));
      const apart = { ...page, apart: true as const };
      expect(l.params("a", apart)).toStrictEqual({});
      l.done("a", "local", apart, result());
      expect(l.params("a", page)).toStrictEqual({ tab: "a", loginKept: true });
    });
    it("ログインが切れたと断られたら印を外す。ほかの失敗では外さない", () => {
      const l = new TabLogins();
      l.done("a", "local", page, result(true));
      l.failed(
        "a",
        new RpcError({
          code: ErrorCode.DbError,
          message: "x",
          data: { kind: "query" },
        }),
      );
      expect(l.params("a", page)).toStrictEqual({ tab: "a", loginKept: true });
      l.failed(
        "a",
        new RpcError({
          code: ErrorCode.DbError,
          message: "x",
          data: { kind: "login_closed" },
        }),
      );
      expect(l.params("a", page)).toStrictEqual({ tab: "a" });
    });
    it("閉じたら、残しているマシンを 1 度だけ返す", () => {
      const l = new TabLogins();
      l.done("a", "local", page, result(true));
      expect(l.close("a")).toBe("local");
      expect(l.close("a")).toBeUndefined();
    });
  });
}
