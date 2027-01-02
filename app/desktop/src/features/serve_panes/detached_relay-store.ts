// Main Window の画面の側の中継（detached_relay.ts の TermRelay）を、接続とワークスペースの一覧の持ち物につなぐ（#609）。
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
} from "./detached_relay.ts";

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
  const { settle } = await import("../../../tests/support/term_port.ts");
  type TermEvent = import("../sessions/session.ts").TermEvent;
  type ToDetached = import("./detached_relay.ts").ToDetached;

  /** 偽の接続。聞いている数と、知らせる口を持つ。 */
  function fakeSession() {
    const heard = {
      term: new Set<(e: TermEvent) => void>(),
      app: new Set<(e: never) => void>(),
      state: new Set<() => void>(),
    };
    const on =
      <H>(set: Set<H>) =>
      (h: H) => {
        set.add(h);
        return () => set.delete(h);
      };
    return {
      session: {
        state: { kind: "connected" },
        onTerm: on(heard.term),
        onApp: on(heard.app),
        onState: on(heard.state),
      } as unknown as Session,
      listeners: () => heard.term.size + heard.app.size + heard.state.size,
      emit: (e: TermEvent) => heard.term.forEach((h) => h(e)),
      changed: () => heard.state.forEach((h) => h()),
    };
  }

  const W1 = { machine: "m1", workspace: "w1" };
  const list = (...terms: string[]): Workspace[] => [
    { id: "w1", folder: "/w", kind: "cwd", name: "w1", terms },
  ];

  /** マシン m1 の接続と一覧から始めた中継と、native 側の代わり。 */
  async function setup(
    first: Record<string, Session>,
    closeTab?: () => Promise<boolean>,
  ) {
    const delivered: ToDetached[] = [];
    const released: string[] = [];
    type Heard = (e: never) => void;
    const heard: Partial<Record<"moved" | "from" | "closing", Heard>> = {};
    const hear = (name: keyof typeof heard) => async (h: Heard) => {
      heard[name] = h;
      return () => delete heard[name];
    };
    const tell = (name: keyof typeof heard, e: object) =>
      heard[name]?.({ ...W1, ...e } as never);
    const os: TermRelayOs = {
      deliver: async (_label, _tab, messages) =>
        void delivered.push(...messages),
      async release({ workspace }) {
        released.push(workspace);
        tell("moved", { label: null }); // native 側は、外したタブについて知らせる
      },
      onTermDetached: hear("moved"),
      onFromDetached: hear("from"),
      onCloseRequested: hear("closing"),
    };
    const [sessions, setSessions] = createSignal(first);
    const [workspaces, setWorkspaces] = createSignal<
      Record<string, Workspace[]>
    >({ m1: list("t1") });
    const { relay, dispose } = createRoot((dispose) => ({
      relay: createTermRelay({
        os,
        sessions,
        port: (m) => sessions()[m] as unknown as RelaySession,
        workspaces,
        closeTab,
      }),
      dispose,
    }));
    await settle();
    return {
      relay,
      dispose,
      released,
      setSessions,
      setWorkspaces,
      moved: (label: string) => tell("moved", { label }),
      hello: () =>
        tell("from", {
          label: "d1",
          messages: [{ kind: "hello", client: "c1" }],
        }),
      /** 利用者が、タブ w1 を持つ Window を閉じようとした */
      closeRequested: () => tell("closing", { label: "d1" }),
      listening: () => Object.keys(heard).length,
      /** 前に見たあとに、Window に渡したもの */
      async delivered() {
        await settle();
        return delivered.splice(0);
      },
    };
  }

  describe("createTermRelay", () => {
    it("native 側の知らせ・接続の通知・一覧の変化を中継につなぎ、接続を外したら Window を閉じる。片付けたら聞くのをやめる", async () => {
      const a = fakeSession();
      const t = await setup({ m1: a.session });
      expect(a.listeners()).toBe(3);
      t.moved("d1");
      expect(t.relay.holder("m1", "w1")).toBe("d1");
      t.hello();
      const output = {
        method: "term.output",
        params: { termId: "t1", seq: 1, data: "YQ==" },
      } as const;
      a.emit(output);
      const state = (...terms: string[]) => ({
        kind: "state",
        workspace: { id: "w1", terms },
        connected: true,
      });
      expect(await t.delivered()).toStrictEqual([
        state("t1"),
        { kind: "event", ...output },
      ]);
      t.setWorkspaces({ m1: list("t1", "t2") });
      expect(await t.delivered()).toStrictEqual([state("t1", "t2")]);
      a.changed();
      expect(await t.delivered()).toStrictEqual([{ kind: "connected" }]);

      t.setSessions({});
      await settle();
      expect(a.listeners()).toBe(0);
      expect(t.released).toStrictEqual(["w1"]);
      expect(t.relay.holder("m1", "w1")).toBeUndefined();

      const b = fakeSession();
      t.setSessions({ m1: b.session });
      await settle();
      expect(b.listeners()).toBe(3);
      t.dispose();
      expect([b.listeners(), t.listening()]).toStrictEqual([0, 0]);
    });

    it("利用者が Window を閉じようとしたら、そのタブを閉じ、タブが無くなったら Window から外す。確認を待つ間は外さない", async () => {
      let gone = false;
      // この画面が読み込み直されたあとは、どの Window がタブを持っているかを、中継は覚えていない（native 側は覚えたまま）
      const t = await setup({}, async () => gone);
      expect(t.relay.holder("m1", "w1")).toBeUndefined();
      t.closeRequested();
      await settle();
      expect(t.released).toStrictEqual([]);
      gone = true;
      t.closeRequested();
      await settle();
      expect(t.released).toStrictEqual(["w1"]);
      t.dispose();
    });
  });
}
