import { describe, expect, it } from "vitest";

import { T } from "../i18n/index.ts";
import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type { DbConnection } from "#desktop/infrastructure/rpc/protocol.ts";
import type { Session } from "#desktop/features/sessions/session.ts";
import type { DbRef } from "#desktop/features/workspaces/model.ts";
import {
  durationText,
  elevateFailure,
  elevateRows,
  elevationsOf,
  elevationTexts,
  remainingSeconds,
  remainingText,
} from "./elevate.ts";
import { createDbElevate } from "./elevateController.ts";
import { dbElevateKey } from "./keys.ts";

const conn = (over: Partial<DbConnection> = {}): DbConnection => ({
  name: "shop",
  variant: "prod",
  kind: "postgres",
  host: "db.example.com",
  port: 5432,
  user: "app",
  database: "shop",
  readOnly: true,
  human: {
    permission: "reader",
    run: "read",
    elevate: { to: "free", run: "free", maxSeconds: 1800 },
  },
  agent: { permission: "off", run: "none", propose: true, user: "app" },
  ...over,
});

/** 人の権限を free に強めている接続（残り seconds 秒）。 */
const elevatedConn = (seconds: number): DbConnection =>
  conn({
    readOnly: false,
    human: {
      permission: "free",
      run: "free",
      elevate: { to: "free", run: "free", maxSeconds: 1800 },
      elevated: {
        from: "reader",
        until: "2026-01-02T03:04:05Z",
        remainingSeconds: seconds,
      },
    },
  });

describe("時間の字", () => {
  it("durationText は kisui serve が読む書き方（0 の単位は書かない）", () => {
    expect(durationText(1800)).toBe("30m");
    expect(durationText(3600)).toBe("1h");
    expect(durationText(5400)).toBe("1h30m");
    expect(durationText(90)).toBe("1m30s");
    expect(durationText(3605)).toBe("1h5s");
    expect(durationText(0)).toBe("0s");
  });

  it("remainingText は 1 分より短ければ秒、長ければ分に切り上げる", () => {
    expect(remainingText(45)).toBe("45s");
    expect(remainingText(60)).toBe("1m");
    expect(remainingText(61)).toBe("2m");
    expect(remainingText(725)).toBe("13m");
    expect(remainingText(3601)).toBe("1h1m");
    expect(remainingText(-5)).toBe("0s");
  });

  it("remainingSeconds は切り上げ、過ぎていれば 0", () => {
    expect(remainingSeconds(10_000, 9_001)).toBe(1);
    expect(remainingSeconds(10_000, 4_000)).toBe(6);
    expect(remainingSeconds(10_000, 10_000)).toBe(0);
    expect(remainingSeconds(10_000, 12_000)).toBe(0);
  });
});

describe("強められる権限と、強めている権限", () => {
  it("elevateRows は、強められるものだけを人・エージェントの順に", () => {
    expect(elevateRows(conn())).toStrictEqual([
      {
        actor: "human",
        from: "reader",
        to: "free",
        run: "free",
        maxSeconds: 1800,
      },
    ]);
    const both = conn({
      agent: {
        permission: "off",
        run: "none",
        propose: true,
        user: "app",
        elevate: { to: "reader", run: "read", maxSeconds: 600 },
      },
    });
    expect(elevateRows(both).map((r) => r.actor)).toStrictEqual([
      "human",
      "agent",
    ]);
    // 権限を知らない古い kisui serve の接続（human・agent が無い）
    expect(
      elevateRows(conn({ human: undefined, agent: undefined })),
    ).toStrictEqual([]);
  });

  it("強めている間の行は、元の権限の名前と残りの時間を持つ", () => {
    expect(elevateRows(elevatedConn(100))).toStrictEqual([
      {
        actor: "human",
        from: "reader",
        to: "free",
        run: "free",
        maxSeconds: 1800,
        remainingSeconds: 100,
      },
    ]);
  });

  it("elevationsOf は、残りの時間を Window の時計の時刻にする", () => {
    expect(elevationsOf(conn(), 1000)).toStrictEqual([]);
    expect(elevationsOf(elevatedConn(100), 1000)).toStrictEqual([
      { actor: "human", permission: "free", deadline: 101_000 },
    ]);
  });

  it("elevationTexts は、誰の権限を・何に・残りどれだけ", () => {
    expect(
      elevationTexts(elevationsOf(elevatedConn(100), 1000), 41_000),
    ).toStrictEqual([
      T("db.elevate.badge", {
        who: T("db.elevate.human"),
        permission: "free",
        time: "1m",
      }),
    ]);
  });
});

describe("db.elevate の断りの文", () => {
  const err = (code: number, data?: unknown) =>
    new RpcError({ code, message: "raw", ...(data ? { data } : {}) });

  it("上限を超えた・強められない・時間の書き方・接続が無い", () => {
    expect(
      elevateFailure(
        err(ErrorCode.Denied, { reason: "over_max", maxSeconds: 1800 }),
      ),
    ).toBe(T("db.elevate.err.overMax", { max: "30m" }));
    expect(
      elevateFailure(err(ErrorCode.Denied, { reason: "not_elevatable" })),
    ).toBe(T("db.elevate.err.notElevatable"));
    expect(elevateFailure(err(ErrorCode.InvalidParams))).toBe(
      T("db.elevate.err.time"),
    );
    expect(elevateFailure(err(ErrorCode.NotFound))).toBe(
      T("db.err.noConnection"),
    );
  });

  it("ほかは、相手の文のまま", () => {
    expect(elevateFailure(err(ErrorCode.Denied))).toBe("raw");
    expect(elevateFailure(new Error("boom"))).toBe("boom");
  });
});

describe("強める Dialog のキー", () => {
  const key = (key: string, mod: Partial<KeyboardEvent> = {}) =>
    ({ key, ...mod }) as KeyboardEvent;

  it("↓ ↑・Ctrl+J / Ctrl+K で選び、Enter で強める。字と ? は入力欄へ", () => {
    expect(dbElevateKey(key("ArrowDown"))).toStrictEqual({
      kind: "step",
      step: 1,
    });
    expect(dbElevateKey(key("k", { ctrlKey: true }))).toStrictEqual({
      kind: "step",
      step: -1,
    });
    expect(dbElevateKey(key("Enter"))).toStrictEqual({ kind: "choose" });
    expect(dbElevateKey(key("j"))).toBeNull();
    expect(dbElevateKey(key("?"))).toBeNull();
  });

  it("かな漢字変換を確定する Enter は受けない", () => {
    expect(dbElevateKey(key("Enter", { isComposing: true }))).toBeNull();
  });
});

describe("強める操作（elevateController）", () => {
  const ref: DbRef = {
    kind: "db",
    id: "d1",
    target: "a",
    connection: "shop",
    variant: "prod",
  };

  function setup(
    opts: { supported?: "yes" | "no" | "unknown"; current?: DbConnection } = {},
  ) {
    let current: DbConnection | undefined = opts.current ?? conn();
    let time = 1_000_000;
    let tickFn: (() => void) | undefined;
    const sent: { method: string; params: unknown }[] = [];
    const toasts: string[] = [];
    const fails: [string, string][] = [];
    let focused = 0;
    let elevateError: unknown;
    let supported = opts.supported ?? "yes";
    const session = {
      request: async (method: string, params: unknown) => {
        sent.push({ method, params });
        if (method === "db.connections")
          return { connections: current ? [current] : [], problems: [] };
        if (method === "db.elevate") {
          if (elevateError) throw elevateError;
          current = elevatedConn(600);
          return { connection: current };
        }
        if (method === "db.elevateEnd") {
          current = conn();
          return { connection: current };
        }
        throw new Error(`unexpected ${method}`);
      },
    } as unknown as Session;
    const e = createDbElevate({
      refOf: (id) => (id === ref.id ? ref : undefined),
      sessionFor: () => session,
      supported: () => supported,
      showToast: (t) => toasts.push(t),
      fail: (title, text) => fails.push([title, text]),
      focusTerminal: () => {
        focused++;
      },
      now: () => time,
      startClock: (tick) => {
        tickFn = tick;
        return () => {
          tickFn = undefined;
        };
      },
    });
    return {
      e,
      sent,
      toasts,
      fails,
      focused: () => focused,
      methods: () => sent.map((s) => s.method),
      advance: (ms: number) => {
        time += ms;
        tickFn?.();
      },
      clockRunning: () => tickFn !== undefined,
      setCurrent: (c: DbConnection | undefined) => {
        current = c;
      },
      setSupported: (v: "yes" | "no" | "unknown") => {
        supported = v;
      },
      failElevate: (err: unknown) => {
        elevateError = err;
      },
    };
  }
  /** 約束が進むのを待つ。 */
  const settle = () => new Promise((r) => setTimeout(r, 0));

  it("Dialog を出し、強める：打った時間をそのまま送り、Dialog を閉じて知らせ、残りの時間を出す", async () => {
    const s = setup();
    await s.e.openElevate("d1");
    expect(s.e.elevateAsk()?.rows?.map((r) => r.actor)).toStrictEqual([
      "human",
    ]);
    expect(s.e.elevatedOf("d1")).toStrictEqual([]);
    await s.e.submitElevate("human", " 10m ");
    expect(s.sent.at(-1)).toStrictEqual({
      method: "db.elevate",
      params: {
        connection: "shop",
        variant: "prod",
        actor: "human",
        duration: "10m",
      },
    });
    expect(s.e.elevateAsk()).toBeNull();
    expect(s.focused()).toBe(1);
    expect(s.toasts).toStrictEqual([
      T("db.elevate.done", {
        who: T("db.elevate.human"),
        permission: "free",
        time: "10m",
      }),
    ]);
    expect(s.e.elevatedOf("d1")).toStrictEqual([
      T("db.elevate.badge", {
        who: T("db.elevate.human"),
        permission: "free",
        time: "10m",
      }),
    ]);
    expect(s.clockRunning()).toBe(true);
  });

  it("残りの時間は時計で減り、過ぎたら外して kisui serve に聞き直す", async () => {
    const s = setup();
    await s.e.openElevate("d1");
    await s.e.submitElevate("human", "10m");
    s.advance(9 * 60_000 + 30_000);
    expect(s.e.elevatedOf("d1")).toStrictEqual([
      T("db.elevate.badge", {
        who: T("db.elevate.human"),
        permission: "free",
        time: "30s",
      }),
    ]);
    s.setCurrent(conn());
    const before = s.sent.length;
    s.advance(30_000);
    expect(s.e.elevatedOf("d1")).toStrictEqual([]);
    await settle();
    expect(s.methods().slice(before)).toStrictEqual(["db.connections"]);
    expect(s.clockRunning()).toBe(false);
  });

  it("断られたら、理由を Dialog に出して開いたままにする", async () => {
    const s = setup();
    await s.e.openElevate("d1");
    s.failElevate(
      new RpcError({
        code: ErrorCode.Denied,
        message: "raw",
        data: { reason: "over_max", maxSeconds: 1800 },
      }),
    );
    await s.e.submitElevate("human", "2h");
    expect(s.e.elevateAsk()?.error).toBe(
      T("db.elevate.err.overMax", { max: "30m" }),
    );
    expect(s.e.elevateAsk()?.rows?.length).toBe(1);
    expect(s.toasts).toStrictEqual([]);
    expect(s.e.elevatedOf("d1")).toStrictEqual([]);
  });

  it("強められる権限が無ければ、Dialog を出さずに理由を伝える", async () => {
    const s = setup({
      current: conn({ human: { permission: "reader", run: "read" } }),
    });
    await s.e.openElevate("d1");
    expect(s.e.elevateAsk()).toBeNull();
    expect(s.fails).toStrictEqual([
      [T("cannot.dbElevate.title"), T("cannot.dbElevate.none")],
    ]);
  });

  it("古い kisui serve には頼まずに、理由を伝える", async () => {
    const s = setup({ supported: "no" });
    await s.e.openElevate("d1");
    await s.e.endElevation("d1");
    expect(s.sent).toStrictEqual([]);
    expect(s.fails).toStrictEqual([
      [T("cannot.dbElevate.title"), T("cannot.dbElevate.old")],
      [T("cannot.dbElevate.title"), T("cannot.dbElevate.old")],
    ]);
  });

  it("元に戻す：強めているものを全部戻して知らせる。無ければ、その旨を伝える", async () => {
    const s = setup({ current: elevatedConn(600) });
    await s.e.refreshElevation(ref);
    expect(s.e.elevatedOf("d1").length).toBe(1);
    await s.e.endElevation("d1");
    expect(s.sent.at(-1)).toStrictEqual({
      method: "db.elevateEnd",
      params: { connection: "shop", variant: "prod", actor: "human" },
    });
    expect(s.toasts).toStrictEqual([
      T("db.elevate.ended", { who: T("db.elevate.human") }),
    ]);
    expect(s.e.elevatedOf("d1")).toStrictEqual([]);
    expect(s.clockRunning()).toBe(false);
    await s.e.endElevation("d1");
    expect(s.fails).toStrictEqual([
      [T("cannot.dbElevateEnd.title"), T("cannot.dbElevateEnd.none")],
    ]);
  });

  it("つながっていない間に聞き直すと、強めていないことにする（kisui serve には聞かない）", async () => {
    const s = setup({ current: elevatedConn(600) });
    await s.e.refreshElevation(ref);
    expect(s.e.elevatedOf("d1").length).toBe(1);
    s.setSupported("unknown");
    const before = s.sent.length;
    await s.e.refreshElevation(ref);
    expect(s.e.elevatedOf("d1")).toStrictEqual([]);
    expect(s.sent.length).toBe(before);
    expect(s.clockRunning()).toBe(false);
  });

  it("DB のタブが残っていない接続の分は忘れる", async () => {
    const s = setup({ current: elevatedConn(600) });
    await s.e.refreshElevation(ref);
    s.e.forgetElevations(() => true);
    expect(s.e.elevatedOf("d1").length).toBe(1);
    s.e.forgetElevations(() => false);
    expect(s.e.elevatedOf("d1")).toStrictEqual([]);
    expect(s.clockRunning()).toBe(false);
  });
});
