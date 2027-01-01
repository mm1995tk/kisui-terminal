// 開き直し（restore）と、出しているタブの Window が替わったら前に出す createEffect の、つなぎ目を確かめる（detach.ts。#616）。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { DetachedAskEvent, DetachOs } from "./detach.ts";
import type { TabRef } from "./model.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createRoot, createSignal } = await import("solid-js");
const { createDetach } = await import("./detach.ts");

const BROWSER: TabRef = { kind: "browser", id: "b1" };

/** BROWSER を出したまま、native 側の「移す」・「戻す」で、それを持つ Window が替わる。keyInPane は、Main Window のキーがペインにあるか。 */
function setup(keyInPane = true) {
  let inPane = keyInPane;
  const calls: string[] = [];
  const [holder, setHolder] = createSignal<string | undefined>();
  let next = 0;
  let request: ((e: DetachedAskEvent) => void) | undefined;
  /** 記録にあるタブ */
  const [record, setRecord] = createSignal<readonly TabRef[]>([]);
  const os: DetachOs = {
    detach: async () => {
      // native 側の知らせは、頼んだあとで届く
      await Promise.resolve();
      const label = `detached-${++next}`;
      setHolder(label);
      return label;
    },
    attach: async (t) => {
      if (t.kind === "term") calls.push(`attach ${t.ws}`);
      setHolder(undefined);
    },
    closePage: async (t) => void calls.push(`page ${t.id}`),
    focusWindow: async (l) => void calls.push(`focus ${l}`),
    focusMain: async () => void calls.push("main"),
    onRequest: async (h) => {
      request = h;
      return () => {};
    },
  };
  const [shown, setShown] = createSignal<TabRef>(BROWSER);
  const { d, dispose } = createRoot((dispose) => ({
    d: createDetach({
      os,
      holder: (t) => (t === BROWSER ? holder() : undefined),
      members: (t) => [t],
      tabs: record,
      closeTabs: (refs) =>
        void calls.push(`close ${refs.map((t) => t.kind).join(" ")}`),
      tabOf: () => BROWSER,
      activeIn: () => undefined,
      shown,
      pageReady: async () => true,
      connected: () => true,
      activate: () => {},
      openSwitcher: () => {},
      newTab: () => {},
      keyInPane: () => inPane,
      report: () => {},
      cannot: () => {},
    }),
    dispose,
  }));
  const ask = (e: DetachedAskEvent) => request?.(e);
  const setKeyInPane = (v: boolean) => void (inPane = v);
  return { d, calls, dispose, ask, setRecord, setShown, setKeyInPane };
}

describe("開き直したタブの Window を、前に出すか（つなぎ目。#616）", () => {
  it("出しているタブを開き直しで移したら、キーがペインにあれば、その Window を前に出す（打った字が消えない）", async () => {
    const { d, calls, dispose } = setup();
    await d.restore(BROWSER);
    assert.deepEqual(calls, ["focus detached-1"]);
    dispose();
  });

  it("Dialog やサイドバーを使っていれば、前に出さない", async () => {
    const { d, calls, dispose } = setup(false);
    await d.restore(BROWSER);
    assert.deepEqual(calls, []);
    dispose();
  });

  it("Main Window でほかのタブを出していれば、前に出さない", async () => {
    const { d, calls, dispose, setShown } = setup();
    setShown({ kind: "db", id: "d", target: "x", connection: "c" });
    await d.restore(BROWSER);
    assert.deepEqual(calls, []);
    dispose();
  });

  it("出しているタブを d で移したときは、その Window を前に出す", async () => {
    const { d, calls, dispose } = setup();
    d.detach(BROWSER);
    await new Promise((r) => setTimeout(r, 0));
    assert.deepEqual(calls, ["focus detached-1"]);
    dispose();
  });

  it("開き直したあと、戻してまた d で移したときは、前に出す（印は残らない）", async () => {
    const { d, calls, dispose } = setup(false);
    await d.restore(BROWSER);
    d.attach(BROWSER);
    await new Promise((r) => setTimeout(r, 0));
    d.detach(BROWSER);
    await new Promise((r) => setTimeout(r, 0));
    assert.deepEqual(calls, ["focus detached-2"]);
    dispose();
  });
});

describe("開き直した Window がキーを受けられるようになったとき（native 側の知らせ ready）に、キーを渡すかを決め直す", () => {
  const READY: DetachedAskEvent = { label: "detached-1", op: "ready" };
  /** 開き直してから Window が見えるまでに meanwhile をして、見えた後に前に出したものを返す。 */
  async function readyAfter(
    meanwhile: (x: ReturnType<typeof setup>) => void,
    event = READY,
  ) {
    const x = setup();
    await new Promise((r) => setTimeout(r, 0));
    await x.d.restore(BROWSER);
    x.calls.length = 0;
    meanwhile(x);
    x.ask(event);
    x.dispose();
    return x.calls;
  }

  it("そのタブを出したままで、キーがペインにあれば、前に出す", async () => {
    assert.deepEqual(await readyAfter(() => {}), ["focus detached-1"]);
  });

  it("見えるまでに Dialog を開いた・ほかのタブへ移ったなら、前に出さない", async () => {
    assert.deepEqual(await readyAfter((x) => x.setKeyInPane(false)), []);
    assert.deepEqual(
      await readyAfter((x) =>
        x.setShown({ kind: "db", id: "d", target: "x", connection: "c" }),
      ),
      [],
    );
  });

  it("出しているタブのものでない Window なら、前に出さない", async () => {
    const other: DetachedAskEvent = { label: "detached-2", op: "ready" };
    assert.deepEqual(await readyAfter(() => {}, other), []);
  });
});

describe("開き直しの途中で、そのタブが出た（起動したときに選んでいたタブに戻った。lastTab.ts）", () => {
  it("キーがペインになければ、その Window を前に出さない。あとで選び直したときは、前に出す", async () => {
    const OTHER: TabRef = { kind: "db", id: "d", target: "x", connection: "c" };
    const { d, calls, dispose, setShown } = setup(false);
    setShown(OTHER);
    const done = d.restore(BROWSER);
    setShown(BROWSER);
    await done;
    assert.deepEqual(calls, []);
    setShown(OTHER);
    setShown(BROWSER);
    assert.deepEqual(calls, ["focus detached-1"]);
    dispose();
  });
});

describe("種類の違う Pane を並べた Detached Window を閉じる（#753）", () => {
  const term = (ws: string): TabRef => ({
    kind: "term",
    target: "dev",
    ws,
    title: "",
  });
  const close: DetachedAskEvent = {
    label: "detached-1",
    op: "close",
    tabs: [
      { kind: "term", machine: "dev", workspace: "1" },
      { kind: "term", machine: "dev", workspace: "2" },
      { kind: "browser", id: "b1" },
    ],
  };
  const settle = () => new Promise((r) => setTimeout(r, 0));

  it("native 側の並びのタブを全部閉じ、記録から無くなったターミナルを Window から外す", async () => {
    const { calls, dispose, ask, setRecord } = setup();
    await settle();
    setRecord([term("1"), term("2"), BROWSER]);
    ask(close);
    assert.deepEqual(calls, ["close term term browser"]);
    // 確認の Dialog で答えるまで、残るものがある
    setRecord([term("2"), BROWSER]);
    assert.deepEqual(calls.slice(1), ["attach 1"]);
    setRecord([]);
    assert.deepEqual(calls.slice(1), ["attach 1", "attach 2", "page b1"]);
    dispose();
  });

  it("もう記録に無いタブは、Window から外し、ページは native 側に閉じさせる（接続が切れている間に閉じた・画面を読み込み直した）", async () => {
    const { calls, dispose, ask } = setup();
    await settle();
    ask(close);
    assert.deepEqual(calls, ["attach 1", "attach 2", "page b1"]);
    dispose();
  });
});

describe("Detached Window の d で、ターミナルとページを並べた Tab を戻す", () => {
  const TERM: TabRef = { kind: "term", target: "dev", ws: "1", title: "" };
  const OTHER: TabRef = { kind: "browser", id: "b2" };

  /** native 側と画面が順に受けたこと。before は、Main Window で出しているタブ、active は、Detached Window でキーを向けている中身 */
  async function back(before: TabRef, active: TabRef | undefined) {
    const calls: string[] = [];
    const name = (t: TabRef) => (t === OTHER ? "other" : t.kind);
    const [held, setHeld] = createSignal<readonly TabRef[]>([TERM, BROWSER]);
    const [shown, setShown] = createSignal(before);
    let request!: (e: DetachedAskEvent) => void;
    const dispose = createRoot((dispose) => {
      createDetach({
        os: {
          detach: async () => "d1",
          attach: async (t) => {
            // ページは、戻ったときに自分が向ける中身なら、自分にキーを向ける
            calls.push(`attach ${name(t)} (${name(shown())})`);
            setHeld((all) => all.filter((r) => r !== t));
          },
          closePage: async () => {},
          focusWindow: async (l) => void calls.push(`raise ${l}`),
          focusMain: async () => void calls.push("main"),
          onRequest: async (h) => {
            request = h;
            return () => {};
          },
        },
        holder: (t) => (held().includes(t) ? "d1" : undefined),
        members: (t) => (t === OTHER ? [t] : [TERM, BROWSER]),
        tabs: () => [TERM, BROWSER, OTHER],
        closeTabs: () => {},
        tabOf: () => held()[0],
        activeIn: () => active,
        shown,
        pageReady: async () => true,
        connected: () => true,
        activate: (t) => {
          calls.push(`activate ${name(t)}`);
          setShown(t);
        },
        openSwitcher: () => {},
        newTab: () => {},
        keyInPane: () => true,
        report: () => {},
        cannot: () => {},
      });
      return dispose;
    });
    await new Promise((r) => setTimeout(r, 0));
    calls.length = 0;
    request({ label: "d1", op: "attach" });
    await new Promise((r) => setTimeout(r, 0));
    dispose();
    return calls;
  }

  it("ページを使っていたら、ページにキーを向けて戻す", async () => {
    assert.deepEqual(await back(BROWSER, BROWSER), [
      "activate browser",
      "attach term (browser)",
      "attach browser (browser)",
      "activate browser",
    ]);
  });

  it("Main Window ではページを選んでいても、ターミナルを使っていたら、ページが戻る前にターミナルを選ぶ。Window は前に出さない", async () => {
    assert.deepEqual(await back(BROWSER, TERM), [
      "activate term",
      "attach term (term)",
      "attach browser (term)",
      "activate term",
    ]);
  });

  it("Main Window でほかの Tab を出していたら、戻し終えてから出す", async () => {
    assert.deepEqual(await back(OTHER, BROWSER), [
      "attach term (other)",
      "attach browser (other)",
      "activate browser",
    ]);
  });

  it("使っていた中身が分からなければ、Window が持つ最初のタブを出す", async () => {
    assert.deepEqual(await back(OTHER, undefined), [
      "attach term (other)",
      "attach browser (other)",
      "activate term",
    ]);
  });
});

describe("Detached Window を前に出すのと行き違いに、リーダーに入ったとき", () => {
  it("頼んだ直後なら、Main Window を前に戻して、リーダーを続ける（1 回だけ）", async () => {
    const x = setup();
    await x.d.detach(BROWSER);
    x.d.reveal(BROWSER);
    x.calls.length = 0;
    assert.equal(x.d.takeBack(), true);
    assert.deepEqual(x.calls, ["main"]);
    assert.equal(x.d.takeBack(), false);
    // リーダーを閉じたら、もう一度前に出す
    x.calls.length = 0;
    x.d.leaderLeft();
    assert.deepEqual(x.calls, ["focus detached-1"]);
    x.dispose();
  });

  it("頼んでいなければ、利用者がほかの Window へ移ったので、何もしない", () => {
    const x = setup();
    assert.equal(x.d.takeBack(), false);
    assert.deepEqual(x.calls, []);
    x.dispose();
  });
});

describe("リーダーの途中で、開き直した Window がキーを受けられるようになったとき", () => {
  /** リーダーの途中（キーがペインに無い）で知らせを受けた様子 */
  async function readyInLeader() {
    const x = setup();
    await new Promise((r) => setTimeout(r, 0));
    await x.d.restore(BROWSER);
    x.calls.length = 0;
    x.setKeyInPane(false);
    x.ask({ label: "detached-1", op: "ready" });
    assert.deepEqual(x.calls, []);
    return x;
  }

  it("リーダーを閉じてキーがペインに戻ったら、前に出す（1 回だけ）", async () => {
    const x = await readyInLeader();
    x.setKeyInPane(true);
    x.d.leaderLeft();
    x.d.leaderLeft();
    assert.deepEqual(x.calls, ["focus detached-1"]);
    x.dispose();
  });

  it("出していないタブの Window の知らせが後から届いても、出しているタブの Window を前に出す", async () => {
    const x = await readyInLeader();
    x.ask({ label: "detached-9", op: "ready" });
    x.setKeyInPane(true);
    x.d.leaderLeft();
    assert.deepEqual(x.calls, ["focus detached-1"]);
    x.dispose();
  });

  it("リーダーで Dialog などを開いたら、前に出さない。あとでリーダーを閉じても出さない", async () => {
    const x = await readyInLeader();
    x.d.leaderLeft();
    x.setKeyInPane(true);
    x.d.leaderLeft();
    assert.deepEqual(x.calls, []);
    x.dispose();
  });
});
