import { describe, expect, it } from "vitest";

import { setLang } from "#desktop/i18n/index.ts";
import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type {
  DbConnection,
  DbQueryResult,
} from "#desktop/infrastructure/rpc/protocol.ts";
import type { KeyValueStore } from "#desktop/features/keyValueStore.ts";
import {
  catalogError,
  cellText,
  collectConnections,
  connectionDetail,
  connectionOf,
  DB_TABS_KEY,
  elapsedText,
  loadDrafts,
  parseDrafts,
  PasswordCancelled,
  queryFailure,
  resultSummary,
  saveDrafts,
  withPassword,
} from "./model.ts";

setLang("en");

function memStore(): KeyValueStore & { data: Map<string, string> } {
  const data = new Map<string, string>();
  return {
    data,
    getItem: (k) => data.get(k) ?? null,
    setItem: (k, v) => void data.set(k, v),
  };
}

const conn = (
  name: string,
  extra: Partial<DbConnection> = {},
): DbConnection => ({
  name,
  kind: "postgres",
  host: "db.example",
  port: 5432,
  user: "app",
  database: "shop",
  readOnly: false,
  ...extra,
});

describe("書きかけの SQL の記録", () => {
  it("書いて読むと戻る。開いているタブ（ids）の分だけ書き、空の SQL は書かない", () => {
    const store = memStore();
    saveDrafts(
      store,
      { db1: "select 1", db2: "", gone: "select 2" },
      new Set(["db1", "db2"]),
    );
    expect(loadDrafts(store)).toStrictEqual({ db1: "select 1" });
    expect(JSON.parse(store.data.get(DB_TABS_KEY)!)).toStrictEqual({
      version: 1,
      sql: { db1: "select 1" },
    });
  });

  it("無い・壊れている・版が違う・形が違うときは空", () => {
    const store = memStore();
    expect(loadDrafts(store)).toStrictEqual({});
    expect(loadDrafts(undefined)).toStrictEqual({});
    store.setItem(DB_TABS_KEY, "{");
    expect(loadDrafts(store)).toStrictEqual({});
    expect(parseDrafts({ version: 2, sql: { a: "x" } })).toStrictEqual({});
    expect(parseDrafts({ version: 1, sql: { a: 1, b: "y" } })).toStrictEqual({
      b: "y",
    });
  });

  it("書けなくても投げない", () => {
    const store: KeyValueStore = {
      getItem: () => null,
      setItem: () => {
        throw new Error("full");
      },
    };
    saveDrafts(store, { a: "x" }, new Set(["a"]));
  });
});

describe("接続の一覧をまとめる", () => {
  it("マシンの順、その中は設定の順。どのマシンのものかを付ける。設定の間違いと聞けなかったマシンは知らせにする", () => {
    const r = collectConnections([
      {
        target: "@local",
        machine: "Local",
        color: "#1",
        connections: [conn("dev"), conn("test")],
        problems: ["db.connections[2]: unknown key password"],
      },
      { target: "host-b", machine: "B", color: "#2", error: "closed" },
      {
        target: "host-c",
        machine: "C",
        color: "#3",
        connections: [conn("prod", { readOnly: true })],
      },
    ]);
    expect(r.choices.map((c) => [c.target, c.connection.name])).toStrictEqual([
      ["@local", "dev"],
      ["@local", "test"],
      ["host-c", "prod"],
    ]);
    expect(r.choices[2].machine).toBe("C");
    expect(r.notes).toStrictEqual([
      "Local: db.connections[2]: unknown key password",
      "B: could not get the connections (closed)",
    ]);
  });

  it("接続が 1 つも無ければ空", () => {
    expect(collectConnections([])).toStrictEqual({ choices: [], notes: [] });
  });

  it("接続の行き先の説明（Unix ソケットはパス、DB 名・ユーザーが無ければ省く）", () => {
    expect(connectionDetail(conn("x"))).toBe(
      "postgres · app@db.example:5432/shop",
    );
    expect(
      connectionDetail(
        conn("x", {
          kind: "mysql",
          host: "/run/mysqld",
          user: "",
          database: "",
        }),
      ),
    ).toBe("mysql · /run/mysqld");
  });
});

describe("kisui serve の断り", () => {
  const rpc = (code: number, message: string, data?: unknown) =>
    new RpcError({ code, message, data });

  it("password_required は、パスワードを聞く（missing・rejected）", () => {
    expect(
      queryFailure(rpc(ErrorCode.PasswordRequired, "x", { reason: "missing" })),
    ).toStrictEqual({ kind: "password", reason: "missing" });
    expect(
      queryFailure(
        rpc(ErrorCode.PasswordRequired, "x", { reason: "rejected" }),
      ),
    ).toStrictEqual({ kind: "password", reason: "rejected" });
    // キーチェーンかファイルで見つけたものが断られたら、その場所も（#356）。知らない値は捨てる。
    expect(
      queryFailure(
        rpc(ErrorCode.PasswordRequired, "x", {
          reason: "rejected",
          passwordSource: "file",
        }),
      ),
    ).toStrictEqual({
      kind: "password",
      reason: "rejected",
      passwordSource: "file",
    });
    expect(
      queryFailure(
        rpc(ErrorCode.PasswordRequired, "x", {
          reason: "rejected",
          passwordSource: "nope",
        }),
      ),
    ).toStrictEqual({ kind: "password", reason: "rejected" });
  });

  it("db_error は DB の言葉そのまま（コードを前に付けない）と SQLSTATE。取り消しは cancelled", () => {
    expect(
      queryFailure(
        rpc(ErrorCode.DbError, 'relation "nope" does not exist', {
          kind: "query",
          sqlState: "42P01",
        }),
      ),
    ).toStrictEqual({
      kind: "error",
      message: 'relation "nope" does not exist',
      sqlState: "42P01",
    });
    expect(
      queryFailure(rpc(ErrorCode.DbError, "canceled", { kind: "cancelled" })),
    ).toStrictEqual({ kind: "cancelled" });
  });

  it("not_found・busy・denied は画面の文。ほかの Error はその文", () => {
    expect(queryFailure(rpc(ErrorCode.NotFound, "x"))).toStrictEqual({
      kind: "error",
      message: "This connection is no longer in the settings of its machine.",
    });
    expect(
      (queryFailure(rpc(ErrorCode.Busy, "x")) as { message: string }).message,
    ).toBe(
      "Too many statements are running on this machine. Run it again when one ends.",
    );
    expect(
      (queryFailure(rpc(ErrorCode.Denied, "x")) as { message: string }).message,
    ).toBe(
      "The permission of this connection does not allow running SQL here. It is set in the settings of its machine (human-permission).",
    );
    expect(queryFailure(new Error("closed"))).toStrictEqual({
      kind: "error",
      message: "closed",
    });
  });
});

describe("結果を画面に出す", () => {
  it("NULL は null、改行・タブは見える字、長い値は切る", () => {
    expect(cellText(null)).toBeNull();
    expect(cellText("")).toBe("");
    expect(cellText("a\nb\r\nc\td")).toBe("a↵b↵c⇥d");
    expect(cellText("あいうえお", 3)).toBe("あいう…");
    expect(cellText("abc", 3)).toBe("abc");
  });

  it("かかった時間", () => {
    expect(elapsedText(3.456)).toBe("3.5 ms");
    expect(elapsedText(123.4)).toBe("123 ms");
    expect(elapsedText(2345)).toBe("2.35 s");
  });

  const result = (r: Partial<DbQueryResult>): DbQueryResult => ({
    columns: [],
    rows: [],
    rowCount: 0,
    truncated: false,
    elapsedMs: 1.5,
    ...r,
  });

  it("件数：行を返す文は行数（切ったらそう書く）、返さない文は変えた行数", () => {
    const col = { name: "a", type: "integer", kind: "number" } as const;
    expect(resultSummary(result({ columns: [col], rowCount: 2 }))).toBe(
      "2 rows · 1.5 ms",
    );
    expect(
      resultSummary(
        result({ columns: [col], rowCount: 1000, truncated: true }),
      ),
    ).toBe("1000 rows · the rows after these were not read · 1.5 ms");
    // ページ送りのある結果（#373）は、何行目から何行目か
    expect(
      resultSummary(
        result({
          columns: [col],
          rowCount: 1000,
          truncated: true,
          wrappable: true,
        }),
      ),
    ).toBe("rows 1–1000 · more rows on the next page · 1.5 ms");
    expect(
      resultSummary(
        result({ columns: [col], rowCount: 5, wrappable: true, offset: 1000 }),
      ),
    ).toBe("rows 1001–1005 · 1.5 ms");
    expect(resultSummary(result({ rowsAffected: 3 }))).toBe(
      "3 rows changed · 1.5 ms",
    );
    expect(resultSummary(result({}))).toBe("done · 1.5 ms");
  });
});

describe("withPassword（password_required なら聞いて送り直す）", () => {
  const need = (reason: "missing" | "rejected") =>
    new RpcError({
      code: ErrorCode.PasswordRequired,
      message: "password required",
      data: { reason },
    });

  it("要らなければ、パスワードを付けずに 1 回送るだけ", async () => {
    const sent: (string | undefined)[] = [];
    const r = await withPassword(
      async (p) => {
        sent.push(p);
        return "ok";
      },
      async () => expect.unreachable("聞かない"),
    );
    expect(r).toBe("ok");
    expect(sent).toStrictEqual([undefined]);
  });

  it("missing なら聞いて、それを付けて送り直す。rejected ならまた聞く", async () => {
    const sent: (string | undefined)[] = [];
    const asked: string[] = [];
    const answers = ["wrong", "right"];
    const r = await withPassword(
      async (p) => {
        sent.push(p);
        if (p === undefined) throw need("missing");
        if (p === "wrong") throw need("rejected");
        return 42;
      },
      async (reason) => {
        asked.push(reason);
        return answers.shift()!;
      },
    );
    expect(r).toBe(42);
    expect(sent).toStrictEqual([undefined, "wrong", "right"]);
    expect(asked).toStrictEqual(["missing", "rejected"]);
  });

  it("見つけたパスワードが断られたら、その場所を ask に渡す", async () => {
    const asked: unknown[] = [];
    await withPassword(
      async (p) => {
        if (p === undefined)
          throw new RpcError({
            code: ErrorCode.PasswordRequired,
            message: "refused",
            data: { reason: "rejected", passwordSource: "keychain" },
          });
        return 1;
      },
      async (reason, source) => {
        asked.push([reason, source]);
        return "typed";
      },
    );
    expect(asked).toStrictEqual([["rejected", "keychain"]]);
  });

  it("聞く Dialog をやめたら PasswordCancelled を投げ、送り直さない", async () => {
    let n = 0;
    await expect(
      withPassword(
        async () => {
          n++;
          throw need("missing");
        },
        async () => null,
      ),
    ).rejects.toThrow(PasswordCancelled);
    expect(n).toBe(1);
  });

  it("ほかの断りは、聞かずにそのまま投げる", async () => {
    const err = new RpcError({ code: ErrorCode.DbError, message: "syntax" });
    await expect(
      withPassword(
        async () => {
          throw err;
        },
        async () => expect.unreachable("聞かない"),
      ),
    ).rejects.toSatisfy((e) => e === err);
  });
});

describe("catalogError（木の一覧を聞けなかった理由の文）", () => {
  const rpc = (code: number, message: string, data?: unknown) =>
    new RpcError({ code, message, data });

  it("パスワードを入れなかった・取り消した・パスワードを断られた・DB の言葉", () => {
    expect(catalogError(new PasswordCancelled())).toMatch(
      /password was not given/,
    );
    expect(
      catalogError(rpc(ErrorCode.DbError, "boom", { kind: "cancelled" })),
    ).toBe("Cancelled.");
    expect(
      catalogError(
        rpc(ErrorCode.PasswordRequired, "x", { reason: "rejected" }),
      ),
    ).toBe("The password was not accepted.");
    expect(
      catalogError(rpc(ErrorCode.DbError, "no route", { kind: "connect" })),
    ).toBe("no route");
  });
});

describe("connectionOf", () => {
  const c = (name: string, variant?: string) =>
    ({ name, kind: "mysql", ...(variant ? { variant } : {}) }) as DbConnection;
  const list = [c("shop"), c("shop", "prod"), c("log")];

  it("名前と変種が両方合うものを探す。変種が無ければ変種の無い接続", () => {
    expect(connectionOf(list, { connection: "shop" })).toBe(list[0]);
    expect(connectionOf(list, { connection: "shop", variant: "prod" })).toBe(
      list[1],
    );
    expect(connectionOf(list, { connection: "x" })).toBeUndefined();
    expect(
      connectionOf(list, { connection: "log", variant: "dev" }),
    ).toBeUndefined();
  });
});
