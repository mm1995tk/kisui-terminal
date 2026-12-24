// Detached Window の画面の、Terminal tab の持ち物（detachedTerminal.ts。#609）を確かめる。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type {
  DetachedTermOs,
  FromDetached,
  ToDetached,
} from "./detachedRelay.ts";
import type { TermSink } from "./link.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createRoot, createEffect } = await import("solid-js");
const { createAppTerminal } = await import("./appTerminal.ts");
const { createDetachedTerminal } = await import("./detachedTerminal.ts");

async function settle(): Promise<void> {
  for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
}

/** 偽の殻。画面が送ったものを溜め、Main Window の画面が渡すものを deliver で届ける。要求には、すぐ空の返事を返す。 */
function fakeOs() {
  const sent: FromDetached[] = [];
  let handler: ((messages: ToDetached[]) => void) | undefined;
  let client = "";
  const deliver = (...messages: ToDetached[]) => handler?.(messages);
  const os: DetachedTermOs = {
    send: async (messages) => {
      sent.push(...messages);
      for (const m of messages) {
        if (m.kind === "hello") client = m.client;
        if (m.kind === "request")
          queueMicrotask(() =>
            deliver({
              kind: "reply",
              id: m.id,
              client,
              result:
                m.method === "term.attach"
                  ? { seq: 0, snapshot: "", cols: 80, rows: 24 }
                  : {},
            }),
          );
      }
      return [];
    },
    onMessages: async (h) => {
      handler = h;
      return () => (handler = undefined);
    },
  };
  return { os, sent, deliver, listening: () => handler !== undefined };
}

function sink(): TermSink & { text: string } {
  const s = {
    text: "",
    write(data: Uint8Array, done: () => void) {
      s.text += new TextDecoder().decode(data);
      done();
    },
    notice(t: string) {
      s.text += t;
    },
    reset() {
      s.text = "";
    },
    drawn() {},
  };
  return s;
}

describe("createDetachedTerminal", () => {
  it("届いたタブの状態でペインを作り、変わったら並べ直し、出力を書いて term.ack を返す。タブが無くなったら外す", async () => {
    const shell = fakeOs();
    let versions = 0;
    const { term, dispose } = createRoot((dispose) => {
      const term = createDetachedTerminal({ os: shell.os });
      createEffect(() => {
        void term.group();
        versions++;
      });
      return { term, dispose };
    });
    await settle();
    assert.ok(shell.listening());
    assert.equal(
      shell.sent[0]?.kind,
      "hello",
      "動き出したら、タブの状態を頼む",
    );
    assert.equal(term.group(), undefined, "状態が届くまで、タブは無い");
    assert.equal(term.connected(), false);

    shell.deliver({
      kind: "state",
      workspace: { id: "w1", terms: ["t1", "t2"], focused: "t2" },
      connected: true,
    });
    await settle();
    const g = term.group();
    assert.deepEqual(
      g?.list.map((l) => l.id),
      ["t1", "t2"],
    );
    assert.equal(g?.active?.id, "t2", "serve が覚えているフォーカスで始める");
    assert.equal(term.connected(), true);

    // 出力は、つないだ画面に書き、書き終えたら term.ack を中継に渡す
    const s = sink();
    g!.list[0]!.bind(s);
    await settle();
    shell.deliver({
      kind: "event",
      method: "term.output",
      params: { termId: "t1", seq: 1, data: "YQ==" },
    });
    await settle();
    assert.equal(s.text, "a");
    assert.deepEqual(
      shell.sent.filter((m) => m.kind === "ack"),
      [{ kind: "ack", termId: "t1", seq: 1 }],
    );

    // 同じタブの状態が変わったら、同じ持ち物のまま並べ直す
    const before = versions;
    shell.deliver({
      kind: "state",
      workspace: { id: "w1", terms: ["t1", "t2", "t3"] },
      connected: true,
    });
    await settle();
    assert.equal(term.group(), g);
    assert.deepEqual(
      g?.list.map((l) => l.id),
      ["t1", "t2", "t3"],
    );
    assert.ok(versions > before, "並びが変わったら、描き直させる");

    // タブが無くなった
    shell.deliver({ kind: "state", workspace: null, connected: true });
    await settle();
    assert.equal(term.group(), undefined);

    dispose();
    assert.ok(!shell.listening(), "片付けたら、聞くのをやめる");
  });

  it("Main Window で App のペインの隣に足したターミナルを見つけて、もう 1 つ足さずに使う", async () => {
    const shell = fakeOs();
    const { term, dispose } = createRoot((dispose) => ({
      term: createDetachedTerminal({ os: shell.os }),
      dispose,
    }));
    await settle();
    assert.equal(term.places(), undefined, "状態が届くまで、分からない");
    shell.deliver({
      kind: "state",
      workspace: {
        id: "w1",
        terms: ["t1", "t2"],
        extras: [
          {
            id: "x1",
            kind: "app",
            app: "editor",
            path: "/a",
            mime: "",
            size: 0,
          },
        ],
        places: { t2: { target: "x1", dir: "down" } },
        focused: "x1",
      },
      connected: true,
    });
    await settle();
    const shown: string[] = [];
    let splits = 0;
    const ask = createAppTerminal({
      pane: "x1",
      group: term.group,
      places: term.places,
      zoomed: () => false,
      zoom: () => {},
      show: (id) => void shown.push(id),
      split: async () => {
        splits++;
        return undefined;
      },
    });
    await ask("run", "ls");
    await settle();
    assert.equal(splits, 0);
    assert.deepEqual(shown, ["t2"]);
    assert.deepEqual(
      shell.sent.flatMap((m) =>
        m.kind === "request" && m.method === "term.input"
          ? [(m.params as { termId: string }).termId]
          : [],
      ),
      ["t2"],
    );
    dispose();
  });
});
