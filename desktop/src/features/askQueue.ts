// 人に 1 つずつ順に聞く列。頼みが重なったら先頭の 1 つだけを画面に出し、答えたら次を出す。答えは覚えない。
// 頼みが画面に出てから少しの間は、許す答えを受け付けない（allowDelay.ts）。
// クリップボードの読み取りの許可（clipboard/clipboardPrompt.ts）と、`kisui workspace context add` の許可
// （workspace-context/addPrompt.ts）と、ファイルの転送の許可（file-transfer/transferPrompt.ts）が使う。画面にも Tauri にも触らない。
import { createSignal } from "solid-js";

import { createAllowDelay } from "./allowDelay.ts";

/**
 * 答えを待っている頼み。resolve で、許す（true）か断る（false）かを答える。
 * 許す答えは、その頼みを画面に出してから少したつまで効かない（canAllow が true になるまで）。
 */
export type Asking<A> = A & { resolve: (allowed: boolean) => void };

/** 聞いた頼みの答え。cancel は、答えが要らなくなったときに断りとして取り下げる。 */
export interface Asked {
  allowed: Promise<boolean>;
  cancel: () => void;
}

/** 列を作る。 */
export function createAskQueue<A extends object>() {
  const [queue, setQueue] = createSignal<Asking<A>[]>([]);
  const delay = createAllowDelay<Asking<A>>();
  const update = (f: (q: Asking<A>[]) => Asking<A>[]) => {
    setQueue(f);
    delay.shown(queue()[0]);
  };
  return {
    /** 頼み what を列の最後に足す */
    ask(what: A): Asked {
      let entry!: Asking<A>;
      const allowed = new Promise<boolean>((resolve) => {
        entry = {
          ...what,
          resolve: (ok) => {
            // 出したばかり（または出していない）頼みを許す答えは受け付けない
            if (ok && !delay.canAllow(entry)) return;
            update((q) => q.filter((e) => e !== entry));
            resolve(ok);
          },
        };
      });
      update((q) => [...q, entry]);
      return { allowed, cancel: () => entry.resolve(false) };
    },
    /** いま画面に出す頼み（先頭 1 つ。残りは順に出す） */
    current: (): Asking<A> | undefined => queue()[0],
    /** いま画面に出している頼みを、許せるようになったか（許すボタンを押せるか） */
    canAllow: (): boolean => {
      const head = queue()[0];
      return head !== undefined && delay.canAllow(head);
    },
    /** 今出している頼みの後ろで待っている数 */
    waiting: (): number => Math.max(0, queue().length - 1),
  };
}
