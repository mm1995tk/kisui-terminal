// `kisui workspace context add` の頼みを、許すかを人に聞く列。頼みが重なったら 1 つずつ順に出す（clipboard/clipboardPrompt.ts と同じ）。
// そのたびに聞き、答えを覚えない（人が中身を見て許したものだけが Workspace context に入るように）。
// 画面に出すのは ui/main-window/workspace-context/ContextAddDialog.tsx。画面にも Tauri にも触らない。
import { createSignal } from "solid-js";

import type { ContextInfo } from "./contextCommands.ts";

/** 許すかを聞く頼み 1 つ。どれも画面に省かずに出す。 */
export interface ContextAddAsk {
  /** 頼んだ Machine の、画面に出す名前 */
  machine: string;
  /** 頼んだ Pane の Terminal tab の、Sidebar の名前 */
  tab: string;
  /** 足す先のワークスペースの、画面に出す名前 */
  workspace: string;
  /** 足すもの（パスの machine は、頼んだ Machine の CLI での名前。パスの Machine は、いつも頼んだ Machine） */
  item: ContextInfo;
}

/** 許可を待っている頼み。resolve で、許す（true）か断る（false）かを答える。 */
export type ContextAddPrompt = ContextAddAsk & {
  resolve: (allowed: boolean) => void;
};

/** 許すかを聞く関数の形（本物は askContextAdd）。cancel は、答えが要らなくなったときに断りとして取り下げる。 */
export type AskContextAdd = (ask: ContextAddAsk) => {
  allowed: Promise<boolean>;
  cancel: () => void;
};

/** 聞く列を作る（テストで、列を 1 つずつ作れるように）。 */
export function createContextAddPrompts() {
  const [queue, setQueue] = createSignal<ContextAddPrompt[]>([]);
  const ask: AskContextAdd = (what) => {
    let entry!: ContextAddPrompt;
    const allowed = new Promise<boolean>((resolve) => {
      entry = {
        ...what,
        resolve: (ok) => {
          setQueue((q) => q.filter((e) => e !== entry));
          resolve(ok);
        },
      };
    });
    setQueue((q) => [...q, entry]);
    return { allowed, cancel: () => entry.resolve(false) };
  };
  return {
    ask,
    /** いま画面に出す頼み（先頭 1 つ。残りは順に出す） */
    current: (): ContextAddPrompt | undefined => queue()[0],
    /** 今出している頼みの後ろで待っている数 */
    waiting: (): number => Math.max(0, queue().length - 1),
  };
}

const prompts = createContextAddPrompts();

/** `kisui workspace context add` の頼みを、許すかを人に聞く。 */
export const askContextAdd: AskContextAdd = prompts.ask;
/** いま画面に出す頼み。 */
export const currentContextAdd = prompts.current;
/** 今出している頼みの後ろで待っている数。 */
export const waitingContextAdds = prompts.waiting;
