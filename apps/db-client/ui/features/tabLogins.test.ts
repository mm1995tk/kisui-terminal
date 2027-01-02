import { describe, expect, it } from "vitest";

import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type { DbQueryResult } from "#desktop/infrastructure/rpc/protocol.ts";
import { firstPage } from "./paging.ts";
import { TabLogins } from "./tabLogins.ts";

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
