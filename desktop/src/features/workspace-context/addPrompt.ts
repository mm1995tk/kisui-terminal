// `kisui workspace context add`・`kisui global-context add` の頼みを、許すかを人に聞く列。頼みが重なったら 1 つずつ順に出す（列は askQueue.ts。clipboard/clipboardPrompt.ts と同じ）。
// そのたびに聞き、答えを覚えない（人が中身を見て許したものだけが Workspace context に入るように）。
// 画面に出すのは views/main-window/dialogs/workspace-context/ContextAddDialog.tsx。画面にも Tauri にも触らない。
import { createAskQueue, type Asked, type Asking } from "../askQueue.ts";
import type { ContextInfo } from "./contextCommands.ts";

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

/** 聞く列を作る（テストで、列を 1 つずつ作れるように）。 */
export const createContextAddPrompts = () => createAskQueue<ContextAddAsk>();

const prompts = createContextAddPrompts();

/** `kisui workspace context add` の頼みを、許すかを人に聞く。 */
export const askContextAdd: AskContextAdd = (a) => prompts.ask(a);
/** いま画面に出す頼み。 */
export const currentContextAdd = prompts.current;
/** いま画面に出している頼みを、許せるようになったか（許すボタンを押せるか）。 */
export const canAllowContextAdd = prompts.canAllow;
/** 今出している頼みの後ろで待っている数。 */
export const waitingContextAdds = prompts.waiting;
