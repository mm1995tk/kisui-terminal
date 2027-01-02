// ssh 先のマシンのペインが、手元の PC（local）のペインに頼んだこと（kisui pane … --machine local）を、Window の前の人に聞く。
// 聞くのは、人がそのマシンに時間を決めて許している間（pane_grant.ts）だけ。画面にも Tauri にも触らない。
//
// - ペインを作る頼み（open）は、そのたびに聞く。人は、作ったペインへのその後の操作を「聞かない」か「毎回聞く」かを選ぶ。
// - 「毎回聞く」と決めたペインと、そのペインから作られたペインへの send・keys・read・close（op）は、そのたびに聞く。
// 頼みの中身（コマンド・送る字）は、ssh 先が決めた字。どのマシンの頼みか（from）は、Dialog が接続から決めた名前で、別に出す。
// 頼みが画面に出てから少しの間は、許す答えを受け付けない（allow_delay.ts）。
import { createSignal } from "solid-js";

import { createAllowDelay } from "../allow_delay.ts";

/** ペインを作る頼みへの答え：許す（以後聞かない）・許す（毎回聞く）・断る。 */
export type OpenDecision = "allow" | "allow-ask" | "deny";

/** 聞いている頼み 1 つ。id は、頼んだ serve の待ちの id（取り下げで使う）。from は頼んだマシン（ssh の行き先）。 */
export type PaneApproval = {
  id: string;
  from: string;
} & (
  | {
      kind: "open";
      /** 足す先のワークスペースの名前と、新しく作るか */
      workspace: string;
      isNew: boolean;
      /** 作るペインの名前 */
      name: string;
      /** 始めるフォルダ（無ければ、手元の PC の始めのフォルダ） */
      cwd: string;
      /** 動かすコマンド（空ならシェル） */
      argv: string[];
      resolve: (d: OpenDecision) => void;
    }
  | {
      kind: "op";
      cmd: "send" | "keys" | "read" | "close";
      /** 相手のペイン（名前、無ければ id） */
      pane: string;
      /** send の字 */
      text?: string;
      /** keys のキー */
      keys?: string[];
      resolve: (allowed: boolean) => void;
    }
);

const [queue, setQueue] = createSignal<PaneApproval[]>([]);
// 頼みが画面に出てから少しの間は、許す答えを受け付けない（allow_delay.ts）
const delay = createAllowDelay<PaneApproval>();
const update = (f: (q: PaneApproval[]) => PaneApproval[]) => {
  setQueue(f);
  delay.shown(queue()[0]);
};

/** いま画面に出す頼み（先頭 1 つ。残りは順に出す）。 */
export const currentPaneApproval = () => queue()[0];

/** いま画面に出している頼みを、許せるようになったか（許すボタンを押せるか）。 */
export const canAllowPaneApproval = (): boolean => {
  const head = queue()[0];
  return head !== undefined && delay.canAllow(head);
};

type OpenAsk = Omit<Extract<PaneApproval, { kind: "open" }>, "resolve">;
type OpAsk = Omit<Extract<PaneApproval, { kind: "op" }>, "resolve">;

/** ペインを作ってよいかを聞く。答えが決まるまで待つ（取り下げ・許可の終わりは「断る」）。 */
export function askPaneOpen(ask: OpenAsk): Promise<OpenDecision> {
  return new Promise<OpenDecision>((resolve) => {
    const entry: PaneApproval = {
      ...ask,
      resolve: (d: OpenDecision) => {
        // 出したばかり（または出していない）頼みを許す答えは受け付けない
        if (d !== "deny" && !delay.canAllow(entry)) return;
        update((q) => q.filter((e) => e !== entry));
        resolve(d);
      },
    };
    update((q) => [...q, entry]);
  });
}

/** ペインへの操作をしてよいかを聞く。答えが決まるまで待つ（取り下げ・許可の終わりは「断る」）。 */
export function askPaneOp(ask: OpAsk): Promise<boolean> {
  return new Promise<boolean>((resolve) => {
    const entry: PaneApproval = {
      ...ask,
      resolve: (ok: boolean) => {
        if (ok && !delay.canAllow(entry)) return;
        update((q) => q.filter((e) => e !== entry));
        resolve(ok);
      },
    };
    update((q) => [...q, entry]);
  });
}

function refuse(e: PaneApproval): void {
  if (e.kind === "open") e.resolve("deny");
  else e.resolve(false);
}

/** 頼んだ serve が取り下げた頼み（pane.relayCancel。コマンドが止められた・時間切れ）を、断りとして片付ける。 */
export function cancelPaneApproval(from: string, id: string): void {
  for (const e of queue()) if (e.from === from && e.id === id) refuse(e);
}

/** マシン from の、聞いている途中の頼みを全部、断りとして片付ける（許可が終わった・接続が切れた）。 */
export function cancelPaneApprovalsFrom(from: string): void {
  for (const e of queue()) if (e.from === from) refuse(e);
}

// 「毎回聞く」と決めたペイン（手元の PC の serve の serverId と、ターミナルの id）
const askEach = new Set<string>();
const eachKey = (server: string, pane: string) => `${server}\n${pane}`;

/** 手元の PC のペイン pane（serve は server）を、「毎回聞く」ペインにする。 */
export function markAskEach(server: string, pane: string): void {
  askEach.add(eachKey(server, pane));
}

/** 「毎回聞く」ペインが 1 つでもあるか（無ければ、相手のペインを調べずに済む）。 */
export const anyAskEach = (): boolean => askEach.size > 0;

/**
 * 手元の PC のペイン pane と、そのペインを作った側（openedFrom。手元の PC のペインの id）のどれかが、「毎回聞く」ペインか。
 * 「毎回聞く」ペインから作られたペインも、毎回聞く（作らせたペインを通して、聞かれずに操作できないように）。
 */
export function mustAskEach(
  server: string,
  pane: string,
  openedFrom: readonly string[],
): boolean {
  return [pane, ...openedFrom].some((p) => askEach.has(eachKey(server, p)));
}

/** テスト用：覚えたものを全部捨てる。 */
export function resetPaneApprovals(): void {
  for (const e of queue()) refuse(e);
  askEach.clear();
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;
  const { ALLOW_DELAY_MS } = await import("../allow_delay.ts");

  const open = (id: string, from: string) =>
    askPaneOpen({
      kind: "open",
      id,
      from,
      workspace: "w",
      isNew: false,
      name: "a",
      cwd: "",
      argv: [],
    });

  describe("別のマシンからの頼みを、人に聞く", () => {
    beforeEach(() =>
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
    );
    afterEach(() => {
      resetPaneApprovals();
      vi.useRealTimers();
    });

    it("頼みは 1 つずつ、来た順に出す。答えたら次を出す", async () => {
      const a = open("r1", "dev");
      const b = askPaneOp({
        kind: "op",
        id: "r2",
        from: "dev",
        cmd: "send",
        pane: "a",
        text: "ls",
      });
      const first = currentPaneApproval();
      expect(first?.id).toBe("r1");
      vi.advanceTimersByTime(ALLOW_DELAY_MS);
      if (first?.kind === "open") first.resolve("allow-ask");
      expect(await a).toBe("allow-ask");
      const second = currentPaneApproval();
      expect(second?.id).toBe("r2");
      vi.advanceTimersByTime(ALLOW_DELAY_MS);
      if (second?.kind === "op") second.resolve(true);
      expect(await b).toBe(true);
      expect(currentPaneApproval()).toBeUndefined();
    });

    it("出したばかりの頼み（取り下げで替わった直後を含む）を許す答えは効かず、断る答えは効く", async () => {
      const a = open("r1", "dev");
      const b = open("r2", "dev");
      vi.advanceTimersByTime(ALLOW_DELAY_MS);
      expect(canAllowPaneApproval()).toBe(true);
      cancelPaneApproval("dev", "r1");
      expect(await a).toBe("deny");
      const shown = currentPaneApproval();
      expect(shown?.id).toBe("r2");
      expect(canAllowPaneApproval()).toBe(false);
      if (shown?.kind === "open") shown.resolve("allow");
      expect(currentPaneApproval()).toBe(shown);
      vi.advanceTimersByTime(ALLOW_DELAY_MS - 1);
      if (shown?.kind === "open") shown.resolve("allow-ask");
      expect(currentPaneApproval()).toBe(shown);
      vi.advanceTimersByTime(1);
      expect(canAllowPaneApproval()).toBe(true);
      if (shown?.kind === "open") shown.resolve("allow");
      expect(await b).toBe("allow");

      const c = askPaneOp({
        kind: "op",
        id: "r3",
        from: "dev",
        cmd: "keys",
        pane: "a",
        keys: ["Enter"],
      });
      const op = currentPaneApproval();
      if (op?.kind === "op") op.resolve(true);
      expect(currentPaneApproval()).toBe(op);
      if (op?.kind === "op") op.resolve(false);
      expect(await c).toBe(false);
    });

    it("取り下げた頼みは、断ったことにして片付ける（同じマシンの、その id だけ）", async () => {
      const a = open("r1", "dev");
      const b = open("r1", "build");
      const c = open("r2", "dev");
      cancelPaneApproval("dev", "r1");
      expect(await a).toBe("deny");
      expect(currentPaneApproval()?.from).toBe("build");
      cancelPaneApprovalsFrom("dev");
      expect(await c).toBe("deny");
      vi.advanceTimersByTime(ALLOW_DELAY_MS);
      const left = currentPaneApproval();
      if (left?.kind === "open") left.resolve("allow");
      expect(await b).toBe("allow");
    });

    it("「毎回聞く」は、そのペインと、そこから作られたペインに当たる", () => {
      expect(anyAskEach()).toBe(false);
      markAskEach("sid", "t8");
      expect(anyAskEach()).toBe(true);
      expect(mustAskEach("sid", "t8", [])).toBe(true);
      expect(mustAskEach("sid", "t9", ["t8"])).toBe(true);
      expect(mustAskEach("sid", "t10", ["t3", "t8", "t9"])).toBe(true);
      expect(mustAskEach("sid", "t5", [])).toBe(false);
      expect(mustAskEach("sid", "t5", ["t3"])).toBe(false);
      // serve が替われば（id が同じでも）別のペイン
      expect(mustAskEach("other", "t8", [])).toBe(false);
    });
  });
}
