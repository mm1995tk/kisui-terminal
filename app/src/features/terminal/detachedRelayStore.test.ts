// 中継を、接続とワークスペースの一覧の持ち物につなぐ所（detachedRelayStore.ts。#609）を確かめる。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { Workspace } from "../../infrastructure/rpc/protocol.ts";
import type { Session, TermEvent } from "../sessions/session.ts";
import type {
  FromDetached,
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
  const state = new Set<() => void>();
  const s = {
    state: { kind: "connected" },
    request: async () => ({}),
    ackTerm: () => {},
    onTerm(h: (e: TermEvent) => void) {
      term.add(h);
      return () => term.delete(h);
    },
    onState(h: () => void) {
      state.add(h);
      return () => state.delete(h);
    },
  };
  return {
    session: s as unknown as Session,
    raw: s,
    listeners: () => term.size + state.size,
    emit: (e: TermEvent) => term.forEach((h) => h(e)),
    changed: () => state.forEach((h) => h()),
  };
}

function fakeOs() {
  const delivered: ToDetached[] = [];
  const closed: string[] = [];
  let moved: ((e: TermDetachedEvent) => void) | undefined;
  let from:
    ((e: { label: string; messages: FromDetached[] }) => void) | undefined;
  const os: TermRelayOs = {
    deliver: async (_label, messages) => void delivered.push(...messages),
    closeWindow: async (label) => {
      closed.push(label);
      // 殻は、閉じた Window が持っていたタブについて知らせる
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
  };
  return {
    os,
    delivered,
    closed,
    moved: (e: TermDetachedEvent) => moved?.(e),
    from: (messages: FromDetached[]) => from?.({ label: "d1", messages }),
    listening: () => moved !== undefined && from !== undefined,
  };
}

const output: TermEvent = {
  method: "term.output",
  params: { termId: "t1", seq: 1, data: "YQ==" },
};

describe("createTermRelay", () => {
  it("殻の知らせ・接続の通知・一覧の変化を中継につなぎ、接続を外したら Window を閉じる。片付けたら聞くのをやめる", async () => {
    const shell = fakeOs();
    const a = fakeSession();
    const [sessions, setSessions] = createSignal<Record<string, Session>>({
      m1: a.session,
    });
    const [workspaces, setWorkspaces] = createSignal<
      Record<string, Workspace[]>
    >({ m1: [workspace("w1", ["t1"])] });
    const { relay, dispose } = createRoot((dispose) => ({
      relay: createTermRelay({ os: shell.os, sessions, workspaces }),
      dispose,
    }));
    await settle();
    assert.ok(shell.listening());
    assert.equal(a.listeners(), 2);

    shell.moved({ machine: "m1", workspace: "w1", label: "d1" });
    assert.equal(relay.holder("m1", "w1"), "d1");
    shell.from([{ kind: "hello", client: "c1" }]);
    a.emit(output);
    await settle();
    assert.deepEqual(shell.delivered, [
      {
        kind: "state",
        workspace: { id: "w1", terms: ["t1"] },
        connected: true,
      },
      { kind: "event", ...output },
    ]);

    // 一覧が変わったら、状態を渡し直す
    shell.delivered.length = 0;
    setWorkspaces({ m1: [workspace("w1", ["t1", "t2"])] });
    await settle();
    assert.deepEqual(shell.delivered, [
      {
        kind: "state",
        workspace: { id: "w1", terms: ["t1", "t2"] },
        connected: true,
      },
    ]);

    // つなぎ直したら、画面の状態を取り直させる
    shell.delivered.length = 0;
    a.changed();
    await settle();
    assert.deepEqual(shell.delivered, [{ kind: "connected" }]);

    // 接続を外したら、聞くのをやめ、タブを持っていた Window を閉じる
    setSessions({});
    await settle();
    assert.equal(a.listeners(), 0);
    assert.deepEqual(shell.closed, ["d1"]);
    assert.equal(relay.holder("m1", "w1"), undefined);

    const b = fakeSession();
    setSessions({ m1: b.session });
    await settle();
    assert.equal(b.listeners(), 2);
    dispose();
    assert.equal(b.listeners(), 0);
    assert.ok(!shell.listening());
  });
});
