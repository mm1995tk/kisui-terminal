// Main Window の画面の側の中継（detachedRelay.ts の TermRelay）を、接続とワークスペースの一覧の持ち物につなぐ（#609）。
// 作るのは features/compose.ts。画面にも Tauri にも触らない。
import {
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  untrack,
  type Accessor,
} from "solid-js";

import type { Workspace } from "../../infrastructure/rpc/protocol.ts";
import type { Session } from "../sessions/session.ts";
import {
  TermRelay,
  type RelaySession,
  type TermRelayOs,
} from "./detachedRelay.ts";
import type { TermEvent } from "../sessions/session.ts";
import type {
  FromDetached,
  RelayTab,
  TermDetachedEvent,
  ToDetached,
} from "./detachedRelay.ts";

/** createTermRelay が返す持ち物。 */
export type TermRelayStore = ReturnType<typeof createTermRelay>;

/**
 * Detached Window に置いた Terminal tab の中継を始める。native 側の知らせ（タブを持つ Window が替わった・Detached Window の画面からの要求）と、
 * 接続に届くターミナルの通知・接続の状態・ワークスペースの一覧を、TermRelay に渡す。
 * Solid の所有者の中で呼ぶ。
 */
export function createTermRelay(deps: {
  os: TermRelayOs;
  /** つないでいるマシンの接続 */
  sessions: Accessor<Record<string, Session>>;
  /**
   * Detached Window の画面からの頼みを渡す先（ペインの並びの持ち主。layouts.ts）。つないでいないマシンは undefined。
   * 接続に直に渡すと、並びへの頼みが手元の木に届かない
   */
  port: (machine: string) => RelaySession | undefined;
  /** マシンごとの、kisui serve のワークスペースの一覧 */
  workspaces: Accessor<Record<string, Workspace[]>>;
  /**
   * Terminal tab（マシンと、kisui serve のワークスペース）を閉じる。利用者が Detached Window を閉じようとしたときに呼ぶ
   * （Detached Window を閉じると、そのタブも閉じる）。プログラムが動いていれば、渡す側が確認の Dialog を出す（Main Window で
   * タブを閉じるときと同じもの）。返す値は、タブがもう無いか（閉じた・記録から外した）。確認を待っている・閉じられなかった
   * ときは false。渡さなければ、閉じようとしても何もしない。
   */
  closeTab?: (machine: string, workspace: string) => Promise<boolean>;
}) {
  const { os, sessions, workspaces } = deps;
  // Detached Window にあるタブが変わったら進める（TermRelay は signal ではない）
  const [version, setVersion] = createSignal(0);
  const relay = new TermRelay({
    os,
    session: (machine) => deps.port(machine),
    appSession: (machine) => untrack(sessions)[machine],
    workspaces: (machine) => untrack(workspaces)[machine],
    onChange: () => setVersion((v) => v + 1),
  });

  // 接続ごとに、ターミナルの通知と状態の変化を聞く。接続が替わった・外れたら、聞き直す
  const heard = new Map<string, { session: Session; off: () => void }>();
  createEffect(() => {
    const all = sessions();
    for (const [machine, h] of [...heard]) {
      if (all[machine] === h.session) continue;
      h.off();
      heard.delete(machine);
      untrack(() => relay.sessionChanged(machine));
    }
    for (const [machine, session] of Object.entries(all)) {
      if (heard.has(machine)) continue;
      const offTerm = session.onTerm((e) => relay.termEvent(machine, e));
      const offApp = session.onApp((e) => relay.appEvent(machine, e));
      const offState = session.onState(() => relay.sessionChanged(machine));
      heard.set(machine, {
        session,
        off: () => {
          offTerm();
          offApp();
          offState();
        },
      });
    }
  });
  onCleanup(() => {
    for (const h of heard.values()) h.off();
    heard.clear();
  });

  // ワークスペースの一覧が変わったマシンの、タブの状態を渡し直す
  let before: Record<string, Workspace[]> = {};
  createEffect(() => {
    const now = workspaces();
    const was = before;
    before = now;
    untrack(() => {
      for (const machine of new Set([...Object.keys(was), ...Object.keys(now)]))
        if (was[machine] !== now[machine]) relay.listChanged(machine);
    });
  });

  // await の後は Owner が無いので、onCleanup は先に登録する
  const offs: (() => void)[] = [];
  let disposed = false;
  onCleanup(() => {
    disposed = true;
    offs.forEach((f) => f());
  });
  onMount(async () => {
    const listening = [
      await os.onTermDetached((e) => relay.moved(e)),
      await os.onFromDetached((e) =>
        relay.fromDetached(e.label, e, e.messages),
      ),
    ];
    const closeTab = deps.closeTab;
    if (os.onCloseRequested && closeTab)
      listening.push(
        await os.onCloseRequested((e) => {
          void closeTab(e.machine, e.workspace).then(
            (gone) => {
              // タブが無くなったら、Window から外す（native 側が Window を閉じる）。つながっている kisui serve の一覧から消えたときは
              // TermRelay も外すが、つながっていないマシンのタブは記録から外れるだけなので、ここでも外す（もう外したタブを
              // もう一度外しても、何も起きない）。TermRelay がその Window を覚えているかは見ない：この画面が読み込み直された
              // あとは、TermRelay は忘れているが、native 側は覚えたまま閉じるのを止めるので、ここで外さないと Window が残る
              if (gone)
                os.release({
                  machine: e.machine,
                  workspace: e.workspace,
                }).catch(() => {});
            },
            () => {},
          );
        }),
      );
    if (disposed) listening.forEach((f) => f());
    else offs.push(...listening);
  });

  return {
    /**
     * Terminal tab（マシンと、kisui serve のワークスペース）を今持っている Detached Window のラベル。Main Window にあれば undefined。
     * signal として読める。
     */
    holder(machine: string, workspace: string): string | undefined {
      void version();
      return relay.holder(machine, workspace);
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { createRoot } = await import("solid-js");

  // 中継を、接続とワークスペースの一覧の持ち物につなぐ所（detachedRelayStore.ts。#609）を確かめる。

  const { LayoutRecords, MachineLayouts } = await import("./layouts.ts");

  async function settle(): Promise<void> {
    for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
  }

  function workspace(id: string, terms: string[]): Workspace {
    return { id, folder: "/w", kind: "cwd", name: id, terms };
  }

  /** 偽の接続。聞いている数と、通知・状態の変化を送る口を持つ。 */
  function fakeSession() {
    const term = new Set<(e: TermEvent) => void>();
    const app = new Set<() => void>();
    const state = new Set<() => void>();
    const s = {
      state: { kind: "connected" },
      request: async (_method?: string): Promise<unknown> => ({}),
      ackTerm: () => {},
      onTerm(h: (e: TermEvent) => void) {
        term.add(h);
        return () => term.delete(h);
      },
      onApp(h: () => void) {
        app.add(h);
        return () => app.delete(h);
      },
      onState(h: () => void) {
        state.add(h);
        return () => state.delete(h);
      },
    };
    return {
      session: s as unknown as Session,
      raw: s,
      listeners: () => term.size + app.size + state.size,
      emit: (e: TermEvent) => term.forEach((h) => h(e)),
      changed: () => state.forEach((h) => h()),
    };
  }

  function fakeOs() {
    const delivered: ToDetached[] = [];
    const released: string[] = [];
    let moved: ((e: TermDetachedEvent) => void) | undefined;
    let from:
      | ((e: RelayTab & { label: string; messages: FromDetached[] }) => void)
      | undefined;
    let closing:
      | ((e: { machine: string; workspace: string; label: string }) => void)
      | undefined;
    const os: TermRelayOs = {
      deliver: async (_label, _tab, messages) =>
        void delivered.push(...messages),
      release: async ({ workspace }) => {
        released.push(workspace);
        // native 側は、外したタブについて知らせる
        moved?.({ machine: "m1", workspace: "w1", label: null });
      },
      onTermDetached: async (h) => {
        moved = h;
        return () => (moved = undefined);
      },
      onFromDetached: async (h) => {
        from = h;
        return () => (from = undefined);
      },
      onCloseRequested: async (h) => {
        closing = h;
        return () => (closing = undefined);
      },
    };
    return {
      os,
      delivered,
      released,
      moved: (e: TermDetachedEvent) => moved?.(e),
      from: (messages: FromDetached[]) =>
        from?.({ machine: "m1", workspace: "w1", label: "d1", messages }),
      /** 利用者が、タブ m1・w1 を持つ Detached Window d1 を閉じようとした */
      closeRequested: () =>
        closing?.({ machine: "m1", workspace: "w1", label: "d1" }),
      listening: () => moved !== undefined && from !== undefined,
    };
  }

  const output: TermEvent = {
    method: "term.output",
    params: { termId: "t1", seq: 1, data: "YQ==" },
  };

  describe("createTermRelay", () => {
    it("native 側の知らせ・接続の通知・一覧の変化を中継につなぎ、接続を外したら Window を閉じる。片付けたら聞くのをやめる", async () => {
      const native = fakeOs();
      const a = fakeSession();
      const [sessions, setSessions] = createSignal<Record<string, Session>>({
        m1: a.session,
      });
      const [workspaces, setWorkspaces] = createSignal<
        Record<string, Workspace[]>
      >({ m1: [workspace("w1", ["t1"])] });
      const { relay, dispose } = createRoot((dispose) => ({
        relay: createTermRelay({
          os: native.os,
          sessions,
          port: (m) => sessions()[m] as unknown as RelaySession,
          workspaces,
        }),
        dispose,
      }));
      await settle();
      expect(native.listening()).toBeTruthy();
      expect(a.listeners()).toBe(3);

      native.moved({ machine: "m1", workspace: "w1", label: "d1" });
      expect(relay.holder("m1", "w1")).toBe("d1");
      native.from([{ kind: "hello", client: "c1" }]);
      a.emit(output);
      await settle();
      expect(native.delivered).toStrictEqual([
        {
          kind: "state",
          workspace: { id: "w1", terms: ["t1"] },
          connected: true,
        },
        { kind: "event", ...output },
      ]);

      // 一覧が変わったら、状態を渡し直す
      native.delivered.length = 0;
      setWorkspaces({ m1: [workspace("w1", ["t1", "t2"])] });
      await settle();
      expect(native.delivered).toStrictEqual([
        {
          kind: "state",
          workspace: { id: "w1", terms: ["t1", "t2"] },
          connected: true,
        },
      ]);

      // つなぎ直したら、画面の状態を取り直させる
      native.delivered.length = 0;
      a.changed();
      await settle();
      expect(native.delivered).toStrictEqual([{ kind: "connected" }]);

      // 接続を外したら、聞くのをやめ、タブを持っていた Window を閉じる
      setSessions({});
      await settle();
      expect(a.listeners()).toBe(0);
      expect(native.released).toStrictEqual(["w1"]);
      expect(relay.holder("m1", "w1")).toBeUndefined();

      const b = fakeSession();
      setSessions({ m1: b.session });
      await settle();
      expect(b.listeners()).toBe(3);
      dispose();
      expect(b.listeners()).toBe(0);
      expect(!native.listening()).toBeTruthy();
    });

    it("Detached Window からの並びへの頼みは、Main Window の持つ木を変える。kisui serve には送らず、変わった状態を返事より先に渡す", async () => {
      const native = fakeOs();
      const a = fakeSession();
      const asked: string[] = [];
      a.raw.request = async (method?: string) => {
        asked.push(method!);
        return {};
      };
      const [sessions] = createSignal<Record<string, Session>>({
        m1: a.session,
      });
      const [workspaces, setWorkspaces] = createSignal<
        Record<string, Workspace[]>
      >({});
      const layouts = new MachineLayouts<{ kind: string }>({
        target: "m1",
        port: a.raw as never,
        records: new LayoutRecords(undefined),
        changed: (list) => setWorkspaces({ m1: list }),
      });
      setWorkspaces({ m1: layouts.list([workspace("w1", ["t1", "t2"])]) });
      const dispose = createRoot((dispose) => {
        createTermRelay({
          os: native.os,
          sessions,
          port: (m) => (m === "m1" ? layouts : undefined),
          workspaces,
        });
        return dispose;
      });
      await settle();
      native.moved({ machine: "m1", workspace: "w1", label: "d1" });
      native.from([{ kind: "hello", client: "c1" }]);
      await settle();
      native.delivered.length = 0;

      const swap = { workspaceId: "w1", pane: "t1", other: "t2" };
      native.from([
        { kind: "request", id: 1, method: "layout.swap", params: swap },
      ]);
      await settle();
      const resize = { workspaceId: "w1", pane: "t1", ratio: 0.3 };
      native.from([
        { kind: "request", id: 2, method: "layout.resize", params: resize },
      ]);
      await new Promise((r) => setTimeout(r, 80));
      await settle();
      const got = native.delivered.map((m) =>
        m.kind === "state" ? m.workspace?.layout : m,
      );
      const tree = (ratio: number) => ({
        dir: "right",
        ratio,
        a: { pane: "t2" },
        b: { pane: "t1" },
      });
      expect(got).toStrictEqual([
        tree(0.5),
        { kind: "reply", id: 1, client: "c1", result: {} },
        tree(0.3),
        { kind: "reply", id: 2, client: "c1", result: { ratio: 0.3 } },
      ]);
      expect(asked).toStrictEqual([]);
      dispose();
    });

    it("利用者が Detached Window を閉じようとしたら、そのタブを閉じる。タブが無くなったら Window を閉じ、確認を待つ間は閉じない", async () => {
      const native = fakeOs();
      const a = fakeSession();
      const [sessions] = createSignal<Record<string, Session>>({
        m1: a.session,
      });
      const [workspaces] = createSignal<Record<string, Workspace[]>>({
        m1: [workspace("w1", ["t1"])],
      });
      const asked: string[] = [];
      let gone = false;
      const dispose = createRoot((dispose) => {
        createTermRelay({
          os: native.os,
          sessions,
          port: (m) => sessions()[m] as unknown as RelaySession,
          workspaces,
          closeTab: async (machine, ws) => {
            asked.push(`${machine}/${ws}`);
            return gone;
          },
        });
        return dispose;
      });
      await settle();
      native.moved({ machine: "m1", workspace: "w1", label: "d1" });

      // プログラムが動いていて、確認の Dialog を出した（タブはまだある）。Window は閉じない
      native.closeRequested();
      await settle();
      expect(asked).toStrictEqual(["m1/w1"]);
      expect(native.released).toStrictEqual([]);

      // タブが閉じた（つながっていないマシンのタブは、記録から外れるだけ）。Window を閉じる
      gone = true;
      native.closeRequested();
      await settle();
      expect(asked).toStrictEqual(["m1/w1", "m1/w1"]);
      expect(native.released).toStrictEqual(["w1"]);
      dispose();
    });

    it("この画面が読み込み直されたあと（どの Window がタブを持っているかを、中継が覚えていない）でも、閉じようとした Detached Window を、タブが無くなったら閉じる", async () => {
      const native = fakeOs();
      const [sessions] = createSignal<Record<string, Session>>({});
      const [workspaces] = createSignal<Record<string, Workspace[]>>({});
      const dispose = createRoot((dispose) => {
        const relay = createTermRelay({
          os: native.os,
          sessions,
          port: (m) => sessions()[m] as unknown as RelaySession,
          workspaces,
          closeTab: async () => true,
        });
        expect(relay.holder("m1", "w1")).toBeUndefined();
        return dispose;
      });
      await settle();
      // タブが移った知らせ（onTermDetached）は、読み込み直す前の画面に届いたきり。native 側は、Window がタブを持っていると覚えている
      native.closeRequested();
      await settle();
      expect(native.released).toStrictEqual(["w1"]);
      dispose();
    });
  });
}
