// ssh 先のターミナルの中のプログラム（Claude Code の /voice）に、Window の動くコンピュータのマイクの音を渡す（#717）。
// 設計は docs/design/gui-protocol.md の「マイク（kisui arecord）」。画面にも Tauri にも触らない。
//
// serve の mic.start（`kisui arecord` が録りたい）を受けたら、そのマシンにいつも許していなければユーザーに聞き
// （mic_prompt.ts。Do not allow・Allow once・Always allow on <Machine>）、許されたらマイクを開いて音を mic.data で送る。
// serve の mic.stop（`kisui arecord` が止まった）か、頼みを受けた接続が切れたら、マイクを閉じる。
// 録っている間、そのターミナルのタブに MIC の印を出す（recording）。
import { createSignal } from "solid-js";

import { T } from "../../i18n/index.ts";
import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { KeyValueStore } from "../key_value_store.ts";
import type { MicLink, MicStart } from "./mic_link.ts";
import { askMic, type MicAnswer } from "./mic_prompt.ts";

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
const MIC_ALWAYS_KEY = "kisui.mic.always";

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
function toBase64(b: Uint8Array): string {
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
  const { memoryStore } =
    await import("../../../tests/support/memory_store.ts");

  const flush = () => new Promise((r) => setTimeout(r, 0));

  /** 頼みを受けた接続。log は、serve に送ったもの */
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
    const kill = () => {
      alive = false;
      for (const h of [...gone]) h();
    };
    return { link, log, kill };
  }

  /** list は、人の答え（頼みの順）。無くなったら、答えずに待つ */
  function setup(list: MicAnswer[] = [], noMic = false) {
    const store = memoryStore();
    const asked: string[] = [];
    const seen = { opened: 0, closed: 0, cancelled: 0 };
    let heard!: (pcm: Uint8Array) => void;
    let unplug!: () => void;
    const mic = createMic({
      capture: noMic
        ? undefined
        : {
            open: async (onChunk, onEnd) => {
              seen.opened++;
              heard = onChunk;
              unplug = onEnd;
              return () => void seen.closed++;
            },
          },
      store,
      labelOf: (t) => `label-${t}`,
      tabTitle: () => "tab",
      ask: (info) => {
        asked.push(`${info.machine}/${info.tab}/${info.program}`);
        let resolve!: (a: MicAnswer) => void;
        const answer = new Promise<MicAnswer>((r) => (resolve = r));
        const next = list.shift();
        if (next) resolve(next);
        const cancel = () => {
          seen.cancelled++;
          resolve("deny");
        };
        return { answer, cancel };
      },
    });
    /** マシン target の `kisui arecord` が、録り始めたいと頼む */
    const start = async (target: string, id: string) => {
      const l = fakeLink();
      const ev = { id, pane: "t1", workspaceId: "w1", program: "claude" };
      mic.start(target, ev, l.link);
      await flush();
      return l;
    };
    return {
      mic,
      start,
      asked,
      seen,
      saved: () => JSON.parse(store.getItem(MIC_ALWAYS_KEY)!),
      heard: (pcm: number[]) => heard(new Uint8Array(pcm)),
      unplug: () => unplug(),
    };
  }

  describe("ssh 先の kisui arecord にマイクの音を渡す", () => {
    it("Allow once なら録って送り、次はまた聞く", async () => {
      const s = setup(["once", "once"]);
      const l = await s.start("dev", "a1");
      expect(s.asked).toStrictEqual(["label-dev/tab/claude"]);
      expect(s.mic.recording("dev", "w1")).toBe(true);
      s.heard([1, 2, 3]);
      expect(l.log).toStrictEqual(["started", `data:${btoa("\x01\x02\x03")}`]);
      s.mic.stop("dev", "a1");
      expect(s.seen.closed).toBe(1);
      expect(s.mic.recording("dev", "w1")).toBe(false);
      expect(s.mic.alwaysAllowed("dev")).toBe(false);
      await s.start("dev", "a2");
      expect(s.asked.length).toBe(2);
    });

    it("Always allow なら、そのマシンだけを覚えて次は聞かず、forget で取り消す", async () => {
      const s = setup(["always"]);
      await s.start("dev", "a1");
      expect(s.mic.alwaysAllowed("dev")).toBe(true);
      expect(s.saved()).toStrictEqual(["dev"]);
      expect((await s.start("dev", "a2")).log).toStrictEqual(["started"]);
      expect(s.asked.length).toBe(1);
      await s.start("other", "b1");
      expect(s.asked.length).toBe(2);
      s.mic.forget("dev");
      expect(s.mic.alwaysAllowed("dev")).toBe(false);
      expect(s.saved()).toStrictEqual([]);
    });

    it("Do not allow なら断り、マイクを開かない", async () => {
      const s = setup(["deny"]);
      const l = await s.start("dev", "a1");
      expect(l.log).toStrictEqual([expect.stringMatching(/^error:/)]);
      expect(s.seen.opened).toBe(0);
      expect(s.mic.recording("dev", "w1")).toBe(false);
    });

    it("マイクの無い Window は、聞かずに断る", async () => {
      const s = setup(["once"], true);
      const l = await s.start("dev", "a1");
      expect(l.log).toStrictEqual([expect.stringMatching(/^error:/)]);
      expect(s.asked).toStrictEqual([]);
    });

    // 切れた serve からは mic.stop が来ない
    it.each(["頼みが止まった", "接続が切れた"])(
      "聞いている間に%sら、聞くのをやめて、マイクを開かない",
      async (why) => {
        const s = setup();
        const l = await s.start("dev", "a1");
        if (why === "接続が切れた") l.kill();
        else s.mic.stop("dev", "a1");
        await flush();
        expect(s.seen).toStrictEqual({ opened: 0, closed: 0, cancelled: 1 });
        expect(l.log).toStrictEqual([]);
      },
    );

    it("録っている間に接続が切れたら、マイクを閉じる", async () => {
      const s = setup(["once"]);
      (await s.start("dev", "a1")).kill();
      expect(s.seen.closed).toBe(1);
      expect(s.mic.recording("dev", "w1")).toBe(false);
    });

    it("マイクが使えなくなったら、serve に知らせて終わる", async () => {
      const s = setup(["once"]);
      const l = await s.start("dev", "a1");
      s.unplug();
      expect(l.log).toStrictEqual(["started", "stopped"]);
      expect(s.mic.recording("dev", "w1")).toBe(false);
    });
  });
}
