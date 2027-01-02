// kisui serve の断り（password_required・db_error など）を、DB のタブの画面で扱う形と文にする。画面にも Solid にも Tauri にも依存しない。
import { T } from "../i18n/index.ts";
import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type {
  DbErrorData,
  DbPasswordRequiredData,
} from "#desktop/infrastructure/rpc/protocol.ts";

/** SQL を実行できなかった理由（画面に出す形）。 */
export type QueryFailure =
  /** パスワードが要る（どこにも無い・DB が断った）。聞いて送り直す */
  | ({ kind: "password" } & DbPasswordRequiredData)
  /** 取り消した */
  | { kind: "cancelled" }
  /** それ以外。message をそのまま出す */
  | { kind: "error"; message: string; sqlState?: string };

/** 要求が投げたものを、QueryFailure にする。 */
export function queryFailure(e: unknown): QueryFailure {
  if (e instanceof RpcError) {
    if (e.code === ErrorCode.PasswordRequired) {
      const d = e.data as Partial<DbPasswordRequiredData> | undefined;
      const source = d?.passwordSource;
      return {
        kind: "password",
        reason: d?.reason === "rejected" ? "rejected" : "missing",
        ...(source === "keychain" || source === "file"
          ? { passwordSource: source }
          : {}),
      };
    }
    if (e.code === ErrorCode.DbError) {
      const d = (e.data ?? {}) as Partial<DbErrorData>;
      if (d.kind === "cancelled") return { kind: "cancelled" };
      if (d.kind === "login_closed")
        return { kind: "error", message: T("db.err.loginClosed") };
      return {
        kind: "error",
        message: e.reason,
        ...(d.sqlState ? { sqlState: d.sqlState } : {}),
      };
    }
    if (e.code === ErrorCode.NotFound)
      return { kind: "error", message: T("db.err.noConnection") };
    if (e.code === ErrorCode.Busy)
      return { kind: "error", message: T("db.err.busy") };
    // 権限（#381）が実行を許していない（人の実行の段階が「しない」）
    if (e.code === ErrorCode.Denied)
      return { kind: "error", message: T("db.err.denied") };
    return { kind: "error", message: e.reason };
  }
  return { kind: "error", message: e instanceof Error ? e.message : String(e) };
}

/** 要求が投げたものが、ログインが通ったあとの断り（DB が文を断った。db_error の query）か。 */
export function failedAfterLogin(e: unknown): boolean {
  if (!(e instanceof RpcError) || e.code !== ErrorCode.DbError) return false;
  return (e.data as Partial<DbErrorData> | undefined)?.kind === "query";
}

/** パスワードを聞く Dialog をやめた（要求は送らずに終える）。 */
export class PasswordCancelled extends Error {
  constructor() {
    super("password cancelled");
    this.name = "PasswordCancelled";
  }
}

/** 聞かずに送った要求（見えているだけの Pane の一覧）に、パスワードが要った。 */
export class PasswordNeeded extends Error {
  constructor() {
    super("password needed");
    this.name = "PasswordNeeded";
  }
}

/** 木のペインの一覧を聞けなかった理由の文（PasswordCancelled はパスワードを入れなかった、PasswordNeeded はまだ聞いていない、それ以外は queryFailure の分け方）。 */
export function catalogError(e: unknown): string {
  if (e instanceof PasswordCancelled) return T("db.tree.passwordCancelled");
  if (e instanceof PasswordNeeded) return T("db.tree.passwordNeeded");
  const f = queryFailure(e);
  switch (f.kind) {
    case "error":
      return f.message;
    case "cancelled":
      return T("db.view.cancelled");
    case "password":
      return T("db.err.password");
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const rpc = (code: number, message: string, data?: unknown) =>
    new RpcError({ code, message, data });
  const need = (data: object) => rpc(ErrorCode.PasswordRequired, "x", data);

  describe("queryFailure", () => {
    it.each([
      [{ reason: "missing" }, { reason: "missing" }],
      [{ reason: "rejected" }, { reason: "rejected" }],
      // キーチェーンかファイルで見つけたものが断られたら、その場所も（#356）。知らない値は捨てる
      [
        { reason: "rejected", passwordSource: "file" },
        { reason: "rejected", passwordSource: "file" },
      ],
      [{ reason: "rejected", passwordSource: "nope" }, { reason: "rejected" }],
    ])("password_required は、パスワードを聞く：%j", (data, want) => {
      expect(queryFailure(need(data))).toStrictEqual({
        kind: "password",
        ...want,
      });
    });

    it("db_error は DB の言葉そのまま（コードを前に付けない）と SQLSTATE。取り消しは cancelled", () => {
      const message = 'relation "nope" does not exist';
      expect(
        queryFailure(
          rpc(ErrorCode.DbError, message, { kind: "query", sqlState: "42P01" }),
        ),
      ).toStrictEqual({ kind: "error", message, sqlState: "42P01" });
      expect(
        queryFailure(rpc(ErrorCode.DbError, "canceled", { kind: "cancelled" })),
      ).toStrictEqual({ kind: "cancelled" });
    });

    it("not_found・busy・denied は画面の文。ほかの Error はその文", () => {
      const message = (e: unknown) => {
        const f = queryFailure(e);
        return f.kind === "error" ? f.message : f.kind;
      };
      expect(message(rpc(ErrorCode.NotFound, "x"))).toBe(
        T("db.err.noConnection"),
      );
      expect(message(rpc(ErrorCode.Busy, "x"))).toBe(T("db.err.busy"));
      expect(message(rpc(ErrorCode.Denied, "x"))).toBe(T("db.err.denied"));
      expect(message(new Error("closed"))).toBe("closed");
    });
  });

  describe("catalogError（木の一覧を聞けなかった理由の文）", () => {
    it("パスワードを入れなかった・取り消した・パスワードを断られた・DB の言葉", () => {
      expect(catalogError(new PasswordCancelled())).toBe(
        T("db.tree.passwordCancelled"),
      );
      expect(
        catalogError(rpc(ErrorCode.DbError, "boom", { kind: "cancelled" })),
      ).toBe(T("db.view.cancelled"));
      expect(catalogError(need({ reason: "rejected" }))).toBe(
        T("db.err.password"),
      );
      expect(
        catalogError(rpc(ErrorCode.DbError, "no route", { kind: "connect" })),
      ).toBe("no route");
    });
  });
}
