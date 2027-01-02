// `kisui machine add`（#514。controller.ts の addNow）の、つないでから書く手順。足す Dialog（controller.ts の submitAdd と、
// それを待つ effect）と同じ決まり：つながったら config.local.toml に書き、書けなければ切る。つなげない・取り下げられたときは、書かずに切る。
// ほかの所が先に切った（closed）ときは、切り直さない。もう接続がある行き先（足す Dialog がつないでいる最中など）には触らない。
// Solid にも Tauri にも触らない。

import { T } from "../../i18n/index.ts";
import type { SessionState } from "./session.ts";

/** 待つ相手の接続（Session のうち、ここが使うもの）。 */
export interface AddSession {
  readonly state: SessionState;
  onState(h: (s: SessionState) => void): () => void;
}

/** 決まった接続の状態（つながった・つなげなかった・ほかの所が切った）。 */
type Settled = Extract<
  SessionState,
  { kind: "connected" | "failed" | "superseded" | "closed" }
>;

const settled = (s: SessionState): s is Settled =>
  s.kind === "connected" ||
  s.kind === "failed" ||
  s.kind === "superseded" ||
  s.kind === "closed";

/** s の状態が決まるまで待つ。signal で取り下げられたら "aborted"（先に取り下げられていても）。 */
export function waitSettled(
  s: AddSession,
  signal: AbortSignal,
): Promise<Settled | "aborted"> {
  return new Promise((resolve) => {
    let finished = false;
    const done = (v: Settled | "aborted") => {
      if (finished) return;
      finished = true;
      off();
      signal.removeEventListener("abort", onAbort);
      resolve(v);
    };
    const check = (x: SessionState) => {
      if (settled(x)) done(x);
    };
    const onAbort = () => done("aborted");
    const off = s.onState(check);
    signal.addEventListener("abort", onAbort);
    if (signal.aborted) onAbort();
    else check(s.state);
  });
}

/** addAfterConnect が使うもの（controller.ts の持ち物）。 */
export interface AddDeps {
  /** 行き先に、もう接続があるか */
  hasSession(): boolean;
  /** 行き先につなぎ始め、その接続を返す */
  connect(): AddSession;
  /** 今の、行き先の接続（無ければ undefined） */
  current(): AddSession | undefined;
  /** config.local.toml に書く。書けなければ理由 */
  write(): Promise<string | undefined>;
  /** 行き先の接続を切る */
  disconnect(): void;
  /** 理由に出す、行き先の名前 */
  label: string;
  signal: AbortSignal;
}

/** つないでから書く。足せたら undefined、足せなければ理由。 */
export async function addAfterConnect(d: AddDeps): Promise<string | undefined> {
  if (d.hasSession()) return T("machine.err.connecting", { label: d.label });
  const s = d.connect();
  const st = await waitSettled(s, d.signal);
  if (st !== "aborted" && st.kind === "connected") {
    const err = await d.write();
    if (err !== undefined) d.disconnect();
    return err;
  }
  // 取り下げられた・つなげなかった。書かずに切る（ほかの所が先に切っていれば、切らない）
  if (d.current() === s) d.disconnect();
  if (st === "aborted" || st.kind === "closed")
    return T("machine.err.addCancelled");
  return st.kind === "failed"
    ? T("err.machine.connect", { machine: d.label, message: st.message })
    : T("err.machine.usedByOther", { machine: d.label });
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  /** 状態を外から変えられる接続。 */
  class FakeSession implements AddSession {
    state: SessionState = { kind: "connecting", attempt: 0, max: 0 };
    private hs = new Set<(s: SessionState) => void>();
    onState(h: (s: SessionState) => void) {
      this.hs.add(h);
      return () => this.hs.delete(h);
    }
    set(s: SessionState) {
      this.state = s;
      for (const h of [...this.hs]) h(s);
    }
    get listeners() {
      return this.hs.size;
    }
  }

  const connected = {
    kind: "connected",
    hello: {},
  } as unknown as SessionState;

  /** addAfterConnect を動かす。session は connect が返し、disconnect で current から外れる。 */
  function setup(
    opts: { has?: boolean; write?: string; signal?: AbortSignal } = {},
  ) {
    const s = new FakeSession();
    let cur: FakeSession | undefined;
    const log: string[] = [];
    const result = addAfterConnect({
      hasSession: () => opts.has ?? false,
      connect: () => {
        log.push("connect");
        cur = s;
        return s;
      },
      current: () => cur,
      write: async () => {
        log.push("write");
        return opts.write;
      },
      disconnect: () => {
        log.push("disconnect");
        cur = undefined;
      },
      label: "dev",
      signal: opts.signal ?? new AbortController().signal,
    });
    return {
      s,
      log,
      result,
      /** ほかの所が切った */
      closeElsewhere() {
        cur = undefined;
        s.set({ kind: "closed" });
      },
    };
  }

  describe("addAfterConnect", () => {
    it("writes once connected", async () => {
      const t = setup();
      t.s.set({ kind: "needs-install" } as unknown as SessionState);
      t.s.set(connected);
      expect(await t.result).toBeUndefined();
      expect(t.log).toStrictEqual(["connect", "write"]);
      expect(t.s.listeners).toBe(0);
    });

    it("disconnects when it cannot write", async () => {
      const t = setup({ write: "no file" });
      t.s.set(connected);
      expect(await t.result).toBe("no file");
      expect(t.log).toStrictEqual(["connect", "write", "disconnect"]);
    });

    it("disconnects without writing when it cannot connect", async () => {
      const t = setup();
      t.s.set({ kind: "failed", message: "refused" });
      expect(await t.result).toBe(
        T("err.machine.connect", { machine: "dev", message: "refused" }),
      );
      expect(t.log).toStrictEqual(["connect", "disconnect"]);

      const u = setup();
      u.s.set({ kind: "superseded" });
      expect(await u.result).toBe(
        T("err.machine.usedByOther", { machine: "dev" }),
      );
      expect(u.log).toStrictEqual(["connect", "disconnect"]);
    });

    it("does not disconnect again what was disconnected elsewhere", async () => {
      const t = setup();
      t.closeElsewhere();
      expect(await t.result).toBe(T("machine.err.addCancelled"));
      expect(t.log).toStrictEqual(["connect"]);
    });

    it("disconnects without writing when the request is taken back", async () => {
      const ac = new AbortController();
      const t = setup({ signal: ac.signal });
      ac.abort();
      expect(await t.result).toBe(T("machine.err.addCancelled"));
      expect(t.log).toStrictEqual(["connect", "disconnect"]);
      // そのあとつながっても、書かない
      t.s.set(connected);
      await Promise.resolve();
      expect(t.log).toStrictEqual(["connect", "disconnect"]);
      expect(t.s.listeners).toBe(0);

      const pre = new AbortController();
      pre.abort();
      const u = setup({ signal: pre.signal });
      expect(await u.result).toBe(T("machine.err.addCancelled"));
      expect(u.log).toStrictEqual(["connect", "disconnect"]);
    });

    it("does not touch a destination that already has a connection", async () => {
      const t = setup({ has: true });
      expect(await t.result).toBe(
        T("machine.err.connecting", { label: "dev" }),
      );
      expect(t.log).toStrictEqual([]);
    });

    it("waitSettled answers at once for a state already settled", async () => {
      const s = new FakeSession();
      s.state = connected;
      expect(await waitSettled(s, new AbortController().signal)).toBe(
        connected,
      );
      expect(s.listeners).toBe(0);
    });
  });
}
