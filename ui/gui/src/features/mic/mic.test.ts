import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { KeyValueStore } from "../keyValueStore.ts";
import type { MicLink } from "../sessions/session.ts";
import { createMic, MIC_ALWAYS_KEY, toBase64, type MicCapture } from "./mic.ts";
import type { MicAnswer } from "./micPrompt.ts";

const flush = () => new Promise((r) => setTimeout(r, 0));

function memStore(): KeyValueStore {
  const m = new Map<string, string>();
  return {
    getItem: (k: string) => m.get(k) ?? null,
    setItem: (k: string, v: string) => void m.set(k, v),
  };
}

function fakeLink() {
  const log: string[] = [];
  let alive = true;
  const gone = new Set<() => void>();
  const link: MicLink = {
    started: (e) => log.push(e === undefined ? "started" : `error:${e}`),
    send: (d) => log.push(`data:${d}`),
    stopped: () => log.push("stopped"),
    alive: () => alive,
    onGone: (h) => {
      gone.add(h);
      return () => gone.delete(h);
    },
  };
  return {
    link,
    log,
    kill: () => {
      alive = false;
      for (const h of [...gone]) h();
    },
  };
}

function fakeCapture() {
  const st = { opened: 0, closed: 0 } as {
    opened: number;
    closed: number;
    chunk?: (b: Uint8Array) => void;
    end?: () => void;
  };
  const capture: MicCapture = {
    open: (onChunk, onEnd) => {
      st.opened++;
      st.chunk = onChunk;
      st.end = onEnd;
      return Promise.resolve(() => void st.closed++);
    },
  };
  return { capture, st };
}

/** 人の答えを、決めた順に返す */
function answers(list: MicAnswer[]) {
  const asked: string[] = [];
  const cancelled: string[] = [];
  return {
    asked,
    cancelled,
    ask: (info: { machine: string; tab: string; program: string }) => {
      asked.push(`${info.machine}/${info.tab}/${info.program}`);
      const a = list.shift() ?? "deny";
      return {
        answer: Promise.resolve(a),
        cancel: () => cancelled.push(info.machine),
      };
    },
  };
}

const ev = (id: string) => ({
  id,
  pane: "t1",
  workspaceId: "w1",
  program: "claude",
});

function make(list: MicAnswer[], store = memStore()) {
  const cap = fakeCapture();
  const q = answers(list);
  const mic = createMic({
    capture: cap.capture,
    store,
    labelOf: (t) => `label-${t}`,
    tabTitle: () => "tab",
    ask: q.ask,
  });
  return { mic, cap, q, store };
}

describe("ssh 先の kisui arecord にマイクの音を渡す", () => {
  it("Allow once なら録って送り、次はまた聞く", async () => {
    const { mic, cap, q } = make(["once", "once"]);
    const l = fakeLink();
    mic.start("dev", ev("a1"), l.link);
    await flush();
    assert.deepEqual(q.asked, ["label-dev/tab/claude"]);
    assert.deepEqual(l.log, ["started"]);
    assert.equal(mic.recording("dev", "w1"), true);
    cap.st.chunk!(new Uint8Array([1, 2, 3]));
    assert.deepEqual(l.log, [
      "started",
      `data:${toBase64(new Uint8Array([1, 2, 3]))}`,
    ]);
    mic.stop("dev", "a1");
    assert.equal(cap.st.closed, 1);
    assert.equal(mic.recording("dev", "w1"), false);
    assert.equal(mic.alwaysAllowed("dev"), false);
    mic.start("dev", ev("a2"), fakeLink().link);
    await flush();
    assert.equal(q.asked.length, 2);
  });

  it("Do not allow なら断り、マイクを開かない", async () => {
    const { mic, cap } = make(["deny"]);
    const l = fakeLink();
    mic.start("dev", ev("a1"), l.link);
    await flush();
    assert.equal(cap.st.opened, 0);
    assert.equal(l.log.length, 1);
    assert.match(l.log[0]!, /^error:/);
    assert.equal(mic.recording("dev", "w1"), false);
  });

  it("Always allow なら覚えて次は聞かず、forget で取り消す", async () => {
    const { mic, q, store } = make(["always"]);
    mic.start("dev", ev("a1"), fakeLink().link);
    await flush();
    assert.equal(mic.alwaysAllowed("dev"), true);
    assert.deepEqual(JSON.parse(store.getItem(MIC_ALWAYS_KEY)!), ["dev"]);
    const l = fakeLink();
    mic.start("dev", ev("a2"), l.link);
    await flush();
    assert.equal(q.asked.length, 1);
    assert.deepEqual(l.log, ["started"]);
    // ほかのマシンは聞く
    mic.start("other", ev("b1"), fakeLink().link);
    await flush();
    assert.equal(q.asked.length, 2);
    mic.forget("dev");
    assert.equal(mic.alwaysAllowed("dev"), false);
    assert.deepEqual(JSON.parse(store.getItem(MIC_ALWAYS_KEY)!), []);
  });

  it("聞いている間に止まったら、聞くのをやめてマイクを開かない", async () => {
    const cap = fakeCapture();
    let cancelled = 0;
    let answer!: (a: MicAnswer) => void;
    const mic = createMic({
      capture: cap.capture,
      store: undefined,
      labelOf: (t) => t,
      tabTitle: () => "",
      ask: () => ({
        answer: new Promise<MicAnswer>((r) => (answer = r)),
        cancel: () => {
          cancelled++;
          answer("deny");
        },
      }),
    });
    const l = fakeLink();
    mic.start("dev", ev("a1"), l.link);
    await flush();
    mic.stop("dev", "a1");
    await flush();
    assert.equal(cancelled, 1);
    assert.equal(cap.st.opened, 0);
    assert.deepEqual(l.log, []);
  });

  it("聞いている間に接続が切れたら、聞くのをやめる（切れた serve からは mic.stop が来ない）", async () => {
    const cap = fakeCapture();
    let cancelled = 0;
    let answer!: (a: MicAnswer) => void;
    const mic = createMic({
      capture: cap.capture,
      store: undefined,
      labelOf: (t) => t,
      tabTitle: () => "",
      ask: () => ({
        answer: new Promise<MicAnswer>((r) => (answer = r)),
        cancel: () => {
          cancelled++;
          answer("deny");
        },
      }),
    });
    const l = fakeLink();
    mic.start("dev", ev("a1"), l.link);
    await flush();
    l.kill();
    await flush();
    assert.equal(cancelled, 1);
    assert.equal(cap.st.opened, 0);
  });

  it("接続が切れたら、マイクを閉じる", async () => {
    const { mic, cap } = make(["once"]);
    const l = fakeLink();
    mic.start("dev", ev("a1"), l.link);
    await flush();
    l.kill();
    assert.equal(cap.st.closed, 1);
    assert.equal(mic.recording("dev", "w1"), false);
  });

  it("マイクが使えなくなったら mic.stopped を送る", async () => {
    const { mic, cap } = make(["once"]);
    const l = fakeLink();
    mic.start("dev", ev("a1"), l.link);
    await flush();
    cap.st.end!();
    assert.deepEqual(l.log, ["started", "stopped"]);
    assert.equal(mic.recording("dev", "w1"), false);
  });

  it("マイクの無い Window は、聞かずに断る", async () => {
    const q = answers(["once"]);
    const mic = createMic({
      capture: undefined,
      store: undefined,
      labelOf: (t) => t,
      tabTitle: () => "",
      ask: q.ask,
    });
    const l = fakeLink();
    mic.start("dev", ev("a1"), l.link);
    await flush();
    assert.equal(q.asked.length, 0);
    assert.match(l.log[0]!, /^error:/);
  });
});
