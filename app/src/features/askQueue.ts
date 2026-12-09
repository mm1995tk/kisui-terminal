// 人に 1 つずつ順に聞く列。頼みが重なったら先頭の 1 つだけを画面に出し、答えたら次を出す。答えは覚えない。
// クリップボードの読み取りの許可（clipboard/clipboardPrompt.ts）と、`kisui workspace context add` の許可
// （workspace-context/addPrompt.ts）が使う。画面にも Tauri にも触らない。
import { createSignal } from "solid-js";

/** 答えを待っている頼み。resolve で、許す（true）か断る（false）かを答える。 */
export type Asking<A> = A & { resolve: (allowed: boolean) => void };

/** 聞いた頼みの答え。cancel は、答えが要らなくなったときに断りとして取り下げる。 */
export interface Asked {
  allowed: Promise<boolean>;
  cancel: () => void;
}

/** 列を作る。 */
export function createAskQueue<A extends object>() {
  const [queue, setQueue] = createSignal<Asking<A>[]>([]);
  return {
    /** 頼み what を列の最後に足す */
    ask(what: A): Asked {
      let entry!: Asking<A>;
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
    },
    /** いま画面に出す頼み（先頭 1 つ。残りは順に出す） */
    current: (): Asking<A> | undefined => queue()[0],
    /** 今出している頼みの後ろで待っている数 */
    waiting: (): number => Math.max(0, queue().length - 1),
  };
}
