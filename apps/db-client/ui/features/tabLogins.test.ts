import assert from "node:assert/strict";
import { describe, it } from "node:test";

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
    assert.deepEqual(l.params("a", page), { tab: "a" });
    l.done("a", "local", page, result(true));
    assert.deepEqual(l.params("a", page), { tab: "a", loginKept: true });
    assert.deepEqual(l.params("b", page), { tab: "b" });
  });
  it("木で選んだテーブルの文（apart）は、残したログインを使わず、印も変えない", () => {
    const l = new TabLogins();
    l.done("a", "local", page, result(true));
    const apart = { ...page, apart: true as const };
    assert.deepEqual(l.params("a", apart), {});
    l.done("a", "local", apart, result());
    assert.deepEqual(l.params("a", page), { tab: "a", loginKept: true });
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
    assert.deepEqual(l.params("a", page), { tab: "a", loginKept: true });
    l.failed(
      "a",
      new RpcError({
        code: ErrorCode.DbError,
        message: "x",
        data: { kind: "login_closed" },
      }),
    );
    assert.deepEqual(l.params("a", page), { tab: "a" });
  });
  it("閉じたら、残しているマシンを 1 度だけ返す", () => {
    const l = new TabLogins();
    l.done("a", "local", page, result(true));
    assert.equal(l.close("a"), "local");
    assert.equal(l.close("a"), undefined);
  });
});
