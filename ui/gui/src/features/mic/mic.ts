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
import type { MicLink, MicStart } from "../sessions/session.ts";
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
