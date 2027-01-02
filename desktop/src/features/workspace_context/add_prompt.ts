// `kisui workspace context add`・`kisui global-context add` の頼みを、許すかを人に聞く列。頼みが重なったら 1 つずつ順に出す（列は ask_queue.ts。clipboard/clipboard_prompt.ts と同じ）。
// そのたびに聞き、答えを覚えない（人が中身を見て許したものだけが Workspace context に入るように）。
// 画面に出すのは views/main_window/dialogs/workspace_context/context_add_dialog.tsx。画面にも Tauri にも触らない。
import { createAskQueue, type Asked, type Asking } from "../ask_queue.ts";
import type { ContextInfo } from "./info.ts";

/** 許すかを聞く頼み 1 つ。どれも画面に省かずに出す。 */
export interface ContextAddAsk {
  /** 頼んだ Machine の、画面に出す名前 */
  machine: string;
  /** 頼んだ Pane の Terminal tab の、Sidebar の名前 */
  tab: string;
  /** 足す先のワークスペースの、画面に出す名前。Global context に足すなら undefined（#736） */
  workspace: string | undefined;
  /** 足すもの（パスの machine は、頼んだ Machine の CLI での名前。パスの Machine は、いつも頼んだ Machine） */
  item: ContextInfo;
}

/** 許可を待っている頼み。resolve で、許す（true）か断る（false）かを答える。 */
export type ContextAddPrompt = Asking<ContextAddAsk>;

/** 許すかを聞く関数の形（本物は askContextAdd）。cancel は、答えが要らなくなったときに断りとして取り下げる。 */
export type AskContextAdd = (ask: ContextAddAsk) => Asked;

const prompts = createAskQueue<ContextAddAsk>();

/** `kisui workspace context add` の頼みを、許すかを人に聞く。 */
export const askContextAdd: AskContextAdd = (a) => prompts.ask(a);
/** いま画面に出す頼み。 */
export const currentContextAdd = prompts.current;
/** いま画面に出している頼みを、許せるようになったか（許すボタンを押せるか）。 */
export const canAllowContextAdd = prompts.canAllow;
/** 今出している頼みの後ろで待っている数。 */
export const waitingContextAdds = prompts.waiting;
