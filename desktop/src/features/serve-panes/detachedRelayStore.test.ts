// 中継を、接続とワークスペースの一覧の持ち物につなぐ所（detachedRelayStore.ts。#609）を確かめる。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { Workspace } from "../../infrastructure/rpc/protocol.ts";
import type { Session, TermEvent } from "../sessions/session.ts";
import type {
  FromDetached,
  RelaySession,
  RelayTab,
  TermDetachedEvent,
  TermRelayOs,
  ToDetached,
} from "./detachedRelay.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createRoot, createSignal } = await import("solid-js");
const { LayoutRecords, MachineLayouts } = await import("./layouts.ts");
const { createTermRelay } = await import("./detachedRelayStore.ts");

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
    deliver: async (_label, _tab, messages) => void delivered.push(...messages),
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
    assert.ok(native.listening());
    assert.equal(a.listeners(), 3);

    native.moved({ machine: "m1", workspace: "w1", label: "d1" });
    assert.equal(relay.holder("m1", "w1"), "d1");
    native.from([{ kind: "hello", client: "c1" }]);
    a.emit(output);
    await settle();
    assert.deepEqual(native.delivered, [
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
    assert.deepEqual(native.delivered, [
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
    assert.deepEqual(native.delivered, [{ kind: "connected" }]);

    // 接続を外したら、聞くのをやめ、タブを持っていた Window を閉じる
    setSessions({});
    await settle();
    assert.equal(a.listeners(), 0);
    assert.deepEqual(native.released, ["w1"]);
    assert.equal(relay.holder("m1", "w1"), undefined);

    const b = fakeSession();
    setSessions({ m1: b.session });
    await settle();
    assert.equal(b.listeners(), 3);
    dispose();
    assert.equal(b.listeners(), 0);
    assert.ok(!native.listening());
  });

  it("Detached Window からの並びへの頼みは、Main Window の持つ木を変える。kisui serve には送らず、変わった状態を返事より先に渡す", async () => {
    const native = fakeOs();
    const a = fakeSession();
    const asked: string[] = [];
    a.raw.request = async (method?: string) => {
      asked.push(method!);
      return {};
    };
    const [sessions] = createSignal<Record<string, Session>>({ m1: a.session });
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
    assert.deepEqual(got, [
      tree(0.5),
      { kind: "reply", id: 1, client: "c1", result: {} },
      tree(0.3),
      { kind: "reply", id: 2, client: "c1", result: { ratio: 0.3 } },
    ]);
    assert.deepEqual(asked, []);
    dispose();
  });

  it("利用者が Detached Window を閉じようとしたら、そのタブを閉じる。タブが無くなったら Window を閉じ、確認を待つ間は閉じない", async () => {
    const native = fakeOs();
    const a = fakeSession();
    const [sessions] = createSignal<Record<string, Session>>({ m1: a.session });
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
    assert.deepEqual(asked, ["m1/w1"]);
    assert.deepEqual(native.released, []);

    // タブが閉じた（つながっていないマシンのタブは、記録から外れるだけ）。Window を閉じる
    gone = true;
    native.closeRequested();
    await settle();
    assert.deepEqual(asked, ["m1/w1", "m1/w1"]);
    assert.deepEqual(native.released, ["w1"]);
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
      assert.equal(relay.holder("m1", "w1"), undefined);
      return dispose;
    });
    await settle();
    // タブが移った知らせ（onTermDetached）は、読み込み直す前の画面に届いたきり。native 側は、Window がタブを持っていると覚えている
    native.closeRequested();
    await settle();
    assert.deepEqual(native.released, ["w1"]);
    dispose();
  });
});
