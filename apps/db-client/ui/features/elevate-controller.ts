// DB の権限を、時間を決めて一時的に強める（#383）の操作：強める Dialog を出す（DB のタブの Dialog の `p`）・強める・時間の前に戻す（`P`）・
// 強めていることと残りの時間を DB のタブに出す。強めた状態を持つのは kisui serve（メモリだけ。止まる・引き継がれると元に戻る）で、
// Window は db.connections の答えから「誰の権限を、あと何秒強めているか」を覚え、時計で残りを数える。画面にも Tauri にも触らない。
import { T } from "../i18n/index.ts";
import { createSignal, untrack } from "solid-js";

import type { DbConnection } from "#desktop/infrastructure/rpc/protocol.ts";
import type { Session } from "#desktop/features/sessions/session.ts";
import {
  dbRefLabel,
  dbRefParams,
  type DbRef,
} from "#desktop/features/workspaces/model.ts";
import {
  ACTORS,
  actorText,
  durationText,
  elevateFailure,
  elevateRows,
  elevationsOf,
  elevationTexts,
  type DbActor,
  type ElevateRow,
  type Elevation,
} from "./elevate.ts";
import { connectionOf } from "./connections.ts";

/** 強める Dialog に出すもの。rows は聞き終えるまで無い。 */
export interface DbElevateAsk {
  /** 強める接続の DB のタブ */
  tab: string;
  /** 接続の名前（環境の変種があれば `接続 (変種)`） */
  connection: string;
  /** 強められる権限（人・エージェントの順） */
  rows?: ElevateRow[];
  /** 強められなかった理由（Dialog は開いたまま、時間を直せる） */
  error?: string;
}

/** 接続 1 つ（マシン・接続・変種）の名前。強めた状態は、DB のタブごとではなく接続ごと。 */
type ConnKey = string;
const keyOf = (ref: Pick<DbRef, "target" | "connection" | "variant">) =>
  JSON.stringify([ref.target, ref.connection, ref.variant ?? ""]);

interface Held {
  ref: Pick<DbRef, "target" | "connection" | "variant">;
  list: Elevation[];
}

/** 強める操作の持ち物を作る。 */
export function createDbElevate(deps: {
  refOf: (id: string) => DbRef | undefined;
  /** ref のマシンの、DB を扱える接続（つながっていない・古い kisui serve なら、理由を投げる） */
  sessionFor: (ref: Pick<DbRef, "target">) => Session;
  /** ref のマシンの kisui serve が、権限を強める要求（db-elevate）を受けるか。unknown：つながっていない */
  supported: (ref: Pick<DbRef, "target">) => "yes" | "no" | "unknown";
  /** 少しの間だけ出る短い知らせ */
  showToast: (text: string) => void;
  /** できなかったことを伝える（題と理由） */
  fail: (title: string, text: string) => void;
  /** 今使っているペイン（DB のタブを出していれば SQL の入力欄）にキーを向ける */
  focusTerminal: () => void;
  /** 今の時刻（ミリ秒。テストで決める） */
  now?: () => number;
  /** 残りの時間を数える時計（テストで止める）。tick を 1 秒ごとに呼び、止める関数を返す */
  startClock?: (tick: () => void) => () => void;
}) {
  const clockNow = deps.now ?? (() => Date.now());
  const startClock =
    deps.startClock ??
    ((tick: () => void) => {
      const t = setInterval(tick, 1000);
      return () => clearInterval(t);
    });

  /** 今強めている権限（接続ごと）。強めていない接続は入らない。 */
  const [held, setHeld] = createSignal<Readonly<Record<ConnKey, Held>>>({});
  /** 残りの時間を出すための時刻（時計が動いている間、1 秒ごとに進む）。 */
  const [now, setNow] = createSignal(clockNow());
  let stopClock: (() => void) | undefined;

  /** 強めているものがある間だけ、時計を動かす。 */
  function syncClock() {
    const any = Object.keys(untrack(held)).length > 0;
    if (any && !stopClock) {
      setNow(clockNow());
      stopClock = startClock(tick);
    } else if (!any && stopClock) {
      stopClock();
      stopClock = undefined;
    }
  }

  /** 時計の 1 回：時間の過ぎたものを外し、その接続を kisui serve に聞き直す（本当に戻ったかは kisui serve が決める）。 */
  function tick() {
    const t = clockNow();
    setNow(t);
    const expired = Object.values(untrack(held)).filter((h) =>
      h.list.some((e) => e.deadline <= t),
    );
    if (expired.length === 0) return;
    for (const h of expired) {
      put(
        h.ref,
        h.list.filter((e) => e.deadline > t),
      );
      void refresh(h.ref);
    }
  }

  function put(ref: Held["ref"], list: Elevation[]) {
    const key = keyOf(ref);
    setHeld((all) => {
      const { [key]: _, ...rest } = all;
      return list.length > 0
        ? {
            ...rest,
            [key]: {
              ref: {
                target: ref.target,
                connection: ref.connection,
                ...(ref.variant ? { variant: ref.variant } : {}),
              },
              list,
            },
          }
        : rest;
    });
    syncClock();
  }

  /** kisui serve が答えた接続 c から、強めている権限を覚え直す。 */
  function note(ref: Held["ref"], c: DbConnection | undefined) {
    put(ref, c ? elevationsOf(c, clockNow()) : []);
  }

  /** ref の接続を kisui serve に聞く（設定に無ければ undefined）。聞けなければ投げる。 */
  async function ask(ref: Held["ref"]): Promise<DbConnection | undefined> {
    const { connections } = await deps
      .sessionFor(ref)
      .request("db.connections", {});
    return connectionOf(connections, ref);
  }

  /**
   * ref の接続の強めている権限を、kisui serve に聞き直す（DB のタブを出したとき・つなぎ直したとき・時間が過ぎたとき）。
   * 聞けなければ（つながっていない・古い kisui serve）、強めていないことにする：kisui serve が替わったなら、強めた状態はもう無い。
   */
  async function refresh(ref: Held["ref"]): Promise<void> {
    if (deps.supported(ref) !== "yes") {
      note(ref, undefined);
      return;
    }
    try {
      note(ref, await ask(ref));
    } catch {
      note(ref, undefined);
    }
  }

  /** タブ id の接続で今強めている権限の字（見出しに出す。強めていなければ空）。残りの時間は 1 秒ごとに変わる。 */
  function elevatedOf(id: string): string[] {
    const ref = deps.refOf(id);
    const h = ref && held()[keyOf(ref)];
    return h ? elevationTexts(h.list, now()) : [];
  }

  // ---- 強める Dialog ----
  const [elevateAsk, setElevateAsk] = createSignal<DbElevateAsk | null>(null);
  let gen = 0;

  /** 古い kisui serve（権限を強める要求を知らない）なら、理由を伝えて true。 */
  function oldServe(ref: DbRef): boolean {
    if (deps.supported(ref) !== "no") return false;
    deps.fail(T("cannot.dbElevate.title"), T("cannot.dbElevate.old"));
    return true;
  }

  /**
   * タブ id の接続の権限を強める Dialog を出す。その接続の強められる権限を kisui serve に聞き、1 つも無ければ Dialog を出さずに理由を伝える。
   */
  async function openElevate(id: string): Promise<void> {
    const ref = deps.refOf(id);
    if (!ref || oldServe(ref)) return;
    const mine = ++gen;
    const connection = dbRefLabel(ref);
    setElevateAsk({ tab: id, connection });
    let c: DbConnection | undefined;
    try {
      c = await ask(ref);
    } catch (e) {
      if (mine !== gen) return;
      setElevateAsk(null);
      deps.fail(T("cannot.dbElevate.title"), elevateFailure(e));
      return;
    }
    if (mine !== gen) return;
    note(ref, c);
    const rows = c ? elevateRows(c) : [];
    if (rows.length === 0) {
      setElevateAsk(null);
      deps.fail(
        T("cannot.dbElevate.title"),
        c ? T("cannot.dbElevate.none") : T("db.err.noConnection"),
      );
      return;
    }
    setElevateAsk({ tab: id, connection, rows });
  }

  /** Dialog をやめる（キーを今のペインに戻す）。 */
  function closeElevate() {
    gen++;
    setElevateAsk(null);
    deps.focusTerminal();
  }

  /**
   * Dialog で決めた：actor の権限を、duration（打たれた字のまま。読むのは kisui serve）の間だけ強める。強められたら Dialog を閉じて知らせ、
   * 断られたら（上限を超える・書き方が違う）理由を Dialog に出して、開いたままにする。
   */
  async function submitElevate(actor: DbActor, duration: string) {
    const a = untrack(elevateAsk);
    const ref = a && deps.refOf(a.tab);
    if (!a || !ref) return;
    const mine = ++gen;
    try {
      const { connection } = await deps.sessionFor(ref).request("db.elevate", {
        ...dbRefParams(ref),
        actor,
        duration: duration.trim(),
      });
      note(ref, connection);
      const on = connection[actor];
      deps.showToast(
        T("db.elevate.done", {
          who: actorText(actor),
          permission: on?.permission ?? "",
          time: durationText(on?.elevated?.remainingSeconds ?? 0),
        }),
      );
      if (mine !== gen) return;
      setElevateAsk(null);
      deps.focusTerminal();
    } catch (e) {
      if (mine !== gen) return;
      setElevateAsk({ ...a, error: elevateFailure(e) });
    }
  }

  /**
   * タブ id の接続の、強めている権限を全部、時間の前に元に戻す（人のものもエージェントのものも。戻すのは弱める向きなので、聞かない）。
   * 戻した権限の持ち主の字（`人 と エージェント` など）か、戻せなかった理由（題と文）を返す。強めているものが無いときも理由。
   * Toast も知らせも出さない（`kisui db elevate-end` と、キーの endElevation が使う）。
   */
  async function endNow(
    id: string,
  ): Promise<{ who: string } | { title: string; text: string }> {
    const ref = deps.refOf(id);
    if (!ref)
      return {
        title: T("cannot.dbElevateEnd.title"),
        text: T("db.err.noConnection"),
      };
    if (deps.supported(ref) === "no")
      return {
        title: T("cannot.dbElevate.title"),
        text: T("cannot.dbElevate.old"),
      };
    try {
      let c = await ask(ref);
      const actors = ACTORS.filter((actor) => c?.[actor]?.elevated);
      if (actors.length === 0) {
        note(ref, c);
        return {
          title: T("cannot.dbElevateEnd.title"),
          text: T("cannot.dbElevateEnd.none"),
        };
      }
      const session = deps.sessionFor(ref);
      for (const actor of actors)
        c = (
          await session.request("db.elevateEnd", {
            ...dbRefParams(ref),
            actor,
          })
        ).connection;
      note(ref, c);
      return { who: actors.map(actorText).join(T("db.elevate.and")) };
    } catch (e) {
      void refresh(ref);
      return {
        title: T("cannot.dbElevateEnd.title"),
        text: elevateFailure(e),
      };
    }
  }

  /** タブ id の接続の、強めている権限を全部、時間の前に元に戻す（キー）。戻したら Toast で、戻せなければ知らせで伝える。 */
  async function endElevation(id: string): Promise<void> {
    if (!deps.refOf(id)) return;
    const r = await endNow(id);
    if ("who" in r) deps.showToast(T("db.elevate.ended", { who: r.who }));
    else deps.fail(r.title, r.text);
  }

  /**
   * alive が false を返す接続（DB のタブが 1 つも残っていない）の強めた状態を忘れる（Window が覚えている分だけ。kisui serve の
   * 強めた状態は変えない）。次にその接続の DB のタブを出したときに、聞き直す。閉じたタブの強める Dialog も閉じる。
   */
  function forgetElevations(alive: (ref: Held["ref"]) => boolean) {
    for (const h of Object.values(untrack(held)))
      if (!alive(h.ref)) put(h.ref, []);
    const a = untrack(elevateAsk);
    if (a && !deps.refOf(a.tab)) {
      gen++;
      setElevateAsk(null);
    }
  }

  return {
    elevatedOf,
    refreshElevation: refresh,
    forgetElevations,
    elevateAsk,
    openElevate,
    closeElevate,
    submitElevate,
    endElevation,
    endNow,
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { ErrorCode, RpcError } =
    await import("#desktop/infrastructure/rpc/message.ts");
  const { dbConnection } = await import("../tests/support/connection.ts");

  const ref: DbRef = {
    kind: "db",
    id: "d1",
    target: "a",
    connection: "shop",
    variant: "prod",
  };
  const elevate = { to: "free", run: "free", maxSeconds: 1800 } as const;
  const reader = dbConnection({
    variant: "prod",
    human: { permission: "reader", run: "read", elevate },
  });
  /** 人の権限を、あと 10 分、free に強めている接続。 */
  const elevated = dbConnection({
    variant: "prod",
    human: {
      permission: "free",
      run: "free",
      elevate,
      elevated: {
        from: "reader",
        until: "2026-01-02T03:04:05Z",
        remainingSeconds: 600,
      },
    },
  });
  /** タブの見出しに出す、残りの時間の字。 */
  const badge = (time: string) =>
    T("db.elevate.badge", {
      who: T("db.elevate.human"),
      permission: "free",
      time,
    });

  /** DB のタブ d1 の、kisui serve（偽物）と、進められる時計。s の中身は、途中で書き換えてよい。 */
  function setup(
    over: {
      current?: DbConnection;
      supported?: "yes" | "no" | "unknown";
      refuse?: unknown;
    } = {},
  ) {
    const s = {
      current: reader,
      supported: "yes" as "yes" | "no" | "unknown",
      /** db.elevate を断る理由 */
      refuse: undefined as unknown,
      ...over,
    };
    let time = 1_000_000;
    let tick: (() => void) | undefined;
    /** kisui serve に送ったもの */
    const sent: [string, unknown][] = [];
    /** 利用者に見えたこと（Toast・知らせ・キーを戻した） */
    const seen: string[][] = [];
    const answers: Record<string, () => unknown> = {
      "db.connections": () => ({ connections: [s.current], problems: [] }),
      "db.elevate": () => {
        if (s.refuse) throw s.refuse;
        return { connection: (s.current = elevated) };
      },
      "db.elevateEnd": () => ({ connection: (s.current = reader) }),
    };
    const e = createDbElevate({
      refOf: (id) => (id === ref.id ? ref : undefined),
      sessionFor: () =>
        ({
          request: async (method: string, params: unknown) => {
            sent.push([method, params]);
            return answers[method]!();
          },
        }) as unknown as Session,
      supported: () => s.supported,
      showToast: (text) => seen.push(["toast", text]),
      fail: (title, text) => seen.push(["fail", title, text]),
      focusTerminal: () => seen.push(["focus"]),
      now: () => time,
      startClock: (f) => {
        tick = f;
        return () => (tick = undefined);
      },
    });
    return {
      s,
      e,
      sent,
      seen,
      advance: (ms: number) => {
        time += ms;
        tick?.();
      },
      clockRunning: () => tick !== undefined,
    };
  }

  /** 強めている接続のタブを出した所から。 */
  async function setupElevated() {
    const t = setup({ current: elevated });
    await t.e.refreshElevation(ref);
    expect(t.e.elevatedOf("d1")).toStrictEqual([badge("10m")]);
    expect(t.clockRunning()).toBe(true);
    t.sent.length = 0;
    return t;
  }

  /** 強めていない状態に戻り、時計も止まっている。 */
  function expectOver(t: ReturnType<typeof setup>) {
    expect(t.e.elevatedOf("d1")).toStrictEqual([]);
    expect(t.clockRunning()).toBe(false);
  }

  describe("強める", () => {
    it("Dialog を出し、打った時間をそのまま送る。強められたら Dialog を閉じて知らせ、残りの時間を出す", async () => {
      const t = setup();
      await t.e.openElevate("d1");
      expect(t.e.elevateAsk()?.rows?.map((r) => r.actor)).toStrictEqual([
        "human",
      ]);
      expectOver(t);
      await t.e.submitElevate("human", " 10m ");
      expect(t.sent.at(-1)).toStrictEqual([
        "db.elevate",
        {
          connection: "shop",
          variant: "prod",
          actor: "human",
          duration: "10m",
        },
      ]);
      expect(t.e.elevateAsk()).toBeNull();
      expect(t.seen).toStrictEqual([
        [
          "toast",
          T("db.elevate.done", {
            who: T("db.elevate.human"),
            permission: "free",
            time: "10m",
          }),
        ],
        ["focus"],
      ]);
      expect(t.e.elevatedOf("d1")).toStrictEqual([badge("10m")]);
      expect(t.clockRunning()).toBe(true);
    });

    it("断られたら、理由を Dialog に出して開いたままにする", async () => {
      const t = setup({
        refuse: new RpcError({
          code: ErrorCode.Denied,
          message: "raw",
          data: { reason: "over_max", maxSeconds: 1800 },
        }),
      });
      await t.e.openElevate("d1");
      await t.e.submitElevate("human", "2h");
      expect(t.e.elevateAsk()?.error).toBe(
        T("db.elevate.err.overMax", { max: "30m" }),
      );
      expect(t.e.elevateAsk()?.rows?.length).toBe(1);
      expect(t.seen).toStrictEqual([]);
      expectOver(t);
    });

    it("強められる権限が無ければ、Dialog を出さずに理由を伝える", async () => {
      const t = setup({ current: dbConnection({ variant: "prod" }) });
      await t.e.openElevate("d1");
      expect(t.e.elevateAsk()).toBeNull();
      expect(t.seen).toStrictEqual([
        ["fail", T("cannot.dbElevate.title"), T("cannot.dbElevate.none")],
      ]);
    });
  });

  it("残りの時間は時計で減り、過ぎたら外して kisui serve に聞き直す", async () => {
    const t = await setupElevated();
    t.advance(9 * 60_000 + 30_000);
    expect(t.e.elevatedOf("d1")).toStrictEqual([badge("30s")]);
    t.s.current = reader;
    t.advance(30_000);
    expect(t.e.elevatedOf("d1")).toStrictEqual([]);
    expect(t.sent).toStrictEqual([["db.connections", {}]]);
    await new Promise((r) => setTimeout(r, 0));
    expectOver(t);
  });

  it("元に戻す：強めているものを全部戻して知らせる。無ければ、その旨を伝える", async () => {
    const t = await setupElevated();
    await t.e.endElevation("d1");
    expect(t.sent.at(-1)).toStrictEqual([
      "db.elevateEnd",
      { connection: "shop", variant: "prod", actor: "human" },
    ]);
    expectOver(t);
    await t.e.endElevation("d1");
    expect(t.seen).toStrictEqual([
      ["toast", T("db.elevate.ended", { who: T("db.elevate.human") })],
      ["fail", T("cannot.dbElevateEnd.title"), T("cannot.dbElevateEnd.none")],
    ]);
  });

  it("古い kisui serve には、強めるのも戻すのも頼まずに、理由を伝える", async () => {
    const t = setup({ supported: "no" });
    await t.e.openElevate("d1");
    await t.e.endElevation("d1");
    expect(t.sent).toStrictEqual([]);
    const old = [
      "fail",
      T("cannot.dbElevate.title"),
      T("cannot.dbElevate.old"),
    ];
    expect(t.seen).toStrictEqual([old, old]);
  });

  it("つながっていない間に聞き直すと、kisui serve には聞かず、強めていないことにする", async () => {
    const t = await setupElevated();
    t.s.supported = "unknown";
    await t.e.refreshElevation(ref);
    expect(t.sent).toStrictEqual([]);
    expectOver(t);
  });

  it("DB のタブが残っていない接続の分は忘れる", async () => {
    const t = await setupElevated();
    t.e.forgetElevations(() => true);
    expect(t.e.elevatedOf("d1").length).toBe(1);
    t.e.forgetElevations(() => false);
    expectOver(t);
  });
}
