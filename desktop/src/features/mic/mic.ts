// ssh 先のターミナルの中のプログラム（Claude Code の /voice）に、Window の動くコンピュータのマイクの音を渡す（#717）。
// 設計は docs/design/gui-protocol.md の「マイク（kisui arecord）」。画面にも Tauri にも触らない。
//
// serve の mic.start（`kisui arecord` が録りたい）を受けたら、そのマシンにいつも許していなければユーザーに聞き
// （micPrompt.ts。Do not allow・Allow once・Always allow on <Machine>）、許されたらマイクを開いて音を mic.data で送る。
// serve の mic.stop（`kisui arecord` が止まった）か、頼みを受けた接続が切れたら、マイクを閉じる。
// 録っている間、そのターミナルのタブに MIC の印を出す（recording）。
import { createSignal } from "solid-js";

import { T } from "../../i18n/index.ts";
import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import type { MicLink, MicStart } from "./micLink.ts";
import { askMic, type MicAnswer } from "./micPrompt.ts";

/** マイクから録る受け口（本物は infrastructure/audio/microphone.ts）。 */
export interface MicCapture {
  /**
   * マイクを開いて録り始める。onChunk には 16kHz・16 bit・モノラルの raw（リトルエンディアン）が、録れた順に届く。
   * onEnd は、マイクが使えなくなったとき（OS が止めた・機器が外れた）に 1 度だけ呼ばれる。
   * 開けなければ投げる。返す関数で閉じる。
   */
  open(
    onChunk: (pcm: Uint8Array) => void,
    onEnd: () => void,
  ): Promise<() => void>;
}

/** いつも許すマシンを覚える記録の名前。 */
export const MIC_ALWAYS_KEY = "kisui.mic.always";

/** 録っている 1 本。 */
interface Recording {
  target: string;
  ws: WorkspaceId;
  close?: () => void;
  /** 接続が切れたのを見るのをやめる */
  offGone?: () => void;
  ended: boolean;
}

/** バイト列を base64 にする。 */
export function toBase64(b: Uint8Array): string {
  let s = "";
  for (let i = 0; i < b.length; i += 0x8000)
    s += String.fromCharCode(...b.subarray(i, i + 0x8000));
  return btoa(s);
}

/** マイクの持ち物を作る。 */
export function createMic(deps: {
  capture: MicCapture | undefined;
  store: KeyValueStore | undefined;
  /** マシンの名前（Dialog に出す） */
  labelOf: (target: string) => string;
  /** マシン target のワークスペース ws の Terminal tab の名前（Dialog に出す） */
  tabTitle: (target: string, ws: WorkspaceId) => string;
  /** 人に聞く（テストで差し替える） */
  ask?: typeof askMic;
}) {
  const ask = deps.ask ?? askMic;
  const read = (): string[] => {
    try {
      const v: unknown = JSON.parse(
        deps.store?.getItem(MIC_ALWAYS_KEY) ?? "[]",
      );
      return Array.isArray(v)
        ? v.filter((x): x is string => typeof x === "string")
        : [];
    } catch {
      return [];
    }
  };
  const [always, setAlways] = createSignal<string[]>(read());
  const saveAlways = (list: string[]) => {
    setAlways(list);
    deps.store?.setItem(MIC_ALWAYS_KEY, JSON.stringify(list));
  };
  // 録っている（または聞いている）録音（"マシン\n録音 id" → Recording）
  const [recs, setRecs] = createSignal<ReadonlyMap<string, Recording>>(
    new Map(),
  );
  const key = (target: string, id: string) => `${target}\n${id}`;
  const cancels = new Map<string, () => void>();

  const end = (target: string, id: string) => {
    const k = key(target, id);
    cancels.get(k)?.();
    cancels.delete(k);
    const r = recs().get(k);
    if (!r) return;
    r.ended = true;
    r.offGone?.();
    r.close?.();
    setRecs((m) => {
      const n = new Map(m);
      n.delete(k);
      return n;
    });
  };

  async function start(
    target: string,
    ev: MicStart,
    link: MicLink,
  ): Promise<void> {
    const k = key(target, ev.id);
    if (!deps.capture) {
      link.started(T("mic.err.unavailable"));
      return;
    }
    const rec: Recording = { target, ws: ev.workspaceId, ended: false };
    setRecs((m) => new Map(m).set(k, rec));
    // 頼みを受けた接続が切れたら（ssh が落ちた・マシンを切った）、聞いている途中でも録っている途中でもやめる。
    // 切れた serve からは mic.stop が来ないので、ここで見る
    const offGone = link.onGone(() => end(target, ev.id));
    rec.offGone = offGone;
    if (rec.ended) return;
    let answer: MicAnswer = "once";
    if (!always().includes(target)) {
      const asked = ask({
        machine: deps.labelOf(target),
        tab: deps.tabTitle(target, ev.workspaceId),
        program: ev.program,
      });
      cancels.set(k, asked.cancel);
      answer = await asked.answer;
      cancels.delete(k);
    }
    if (rec.ended || !link.alive()) return end(target, ev.id);
    if (answer === "deny") {
      link.started(T("mic.err.declined"));
      return end(target, ev.id);
    }
    if (answer === "always" && !always().includes(target))
      saveAlways([...always(), target]);
    try {
      const close = await deps.capture.open(
        (pcm) => {
          if (!link.alive()) return end(target, ev.id);
          link.send(toBase64(pcm));
        },
        () => {
          link.stopped();
          end(target, ev.id);
        },
      );
      if (rec.ended) return close();
      rec.close = close;
      // 録っている間だけ、タブに印を出す（聞いている間は出さない）
      setRecs((m) => new Map(m).set(k, rec));
      link.started();
    } catch (e) {
      link.started(
        T("mic.err.open", {
          reason: e instanceof Error ? e.message : String(e),
        }),
      );
      end(target, ev.id);
    }
  }

  return {
    /** serve の mic.start。link は頼みを受けた接続への口。投げない */
    start: (target: string, ev: MicStart, link: MicLink) =>
      void start(target, ev, link),
    /** serve の mic.stop */
    stop: end,
    /** マシン target のワークスペース ws の Terminal tab で、今マイクで録っているか（タブの MIC の印） */
    recording: (target: string, ws: WorkspaceId): boolean => {
      for (const r of recs().values())
        if (r.target === target && r.ws === ws && r.close !== undefined)
          return true;
      return false;
    },
    /** マシン target にいつも許しているか（Machine Dialog） */
    alwaysAllowed: (target: string): boolean => always().includes(target),
    /** マシン target のいつもの許しを取り消す（Machine Dialog。録っている最中のものは止めない） */
    forget: (target: string): void =>
      saveAlways(always().filter((t) => t !== target)),
  };
}

export type Mic = ReturnType<typeof createMic>;

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
      expect(q.asked).toStrictEqual(["label-dev/tab/claude"]);
      expect(l.log).toStrictEqual(["started"]);
      expect(mic.recording("dev", "w1")).toBe(true);
      cap.st.chunk!(new Uint8Array([1, 2, 3]));
      expect(l.log).toStrictEqual([
        "started",
        `data:${toBase64(new Uint8Array([1, 2, 3]))}`,
      ]);
      mic.stop("dev", "a1");
      expect(cap.st.closed).toBe(1);
      expect(mic.recording("dev", "w1")).toBe(false);
      expect(mic.alwaysAllowed("dev")).toBe(false);
      mic.start("dev", ev("a2"), fakeLink().link);
      await flush();
      expect(q.asked.length).toBe(2);
    });

    it("Do not allow なら断り、マイクを開かない", async () => {
      const { mic, cap } = make(["deny"]);
      const l = fakeLink();
      mic.start("dev", ev("a1"), l.link);
      await flush();
      expect(cap.st.opened).toBe(0);
      expect(l.log.length).toBe(1);
      expect(l.log[0]!).toMatch(/^error:/);
      expect(mic.recording("dev", "w1")).toBe(false);
    });

    it("Always allow なら覚えて次は聞かず、forget で取り消す", async () => {
      const { mic, q, store } = make(["always"]);
      mic.start("dev", ev("a1"), fakeLink().link);
      await flush();
      expect(mic.alwaysAllowed("dev")).toBe(true);
      expect(JSON.parse(store.getItem(MIC_ALWAYS_KEY)!)).toStrictEqual(["dev"]);
      const l = fakeLink();
      mic.start("dev", ev("a2"), l.link);
      await flush();
      expect(q.asked.length).toBe(1);
      expect(l.log).toStrictEqual(["started"]);
      // ほかのマシンは聞く
      mic.start("other", ev("b1"), fakeLink().link);
      await flush();
      expect(q.asked.length).toBe(2);
      mic.forget("dev");
      expect(mic.alwaysAllowed("dev")).toBe(false);
      expect(JSON.parse(store.getItem(MIC_ALWAYS_KEY)!)).toStrictEqual([]);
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
      expect(cancelled).toBe(1);
      expect(cap.st.opened).toBe(0);
      expect(l.log).toStrictEqual([]);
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
      expect(cancelled).toBe(1);
      expect(cap.st.opened).toBe(0);
    });

    it("接続が切れたら、マイクを閉じる", async () => {
      const { mic, cap } = make(["once"]);
      const l = fakeLink();
      mic.start("dev", ev("a1"), l.link);
      await flush();
      l.kill();
      expect(cap.st.closed).toBe(1);
      expect(mic.recording("dev", "w1")).toBe(false);
    });

    it("マイクが使えなくなったら mic.stopped を送る", async () => {
      const { mic, cap } = make(["once"]);
      const l = fakeLink();
      mic.start("dev", ev("a1"), l.link);
      await flush();
      cap.st.end!();
      expect(l.log).toStrictEqual(["started", "stopped"]);
      expect(mic.recording("dev", "w1")).toBe(false);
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
      expect(q.asked.length).toBe(0);
      expect(l.log[0]!).toMatch(/^error:/);
    });
  });
}
