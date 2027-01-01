// ターミナルのタブへ移っている間に打たれたキーを取っておき、移り終えてから、移った先のターミナルに打ち直す。
// 移るには、kisui serve の返事と、移った先のターミナルが描かれるのを待つ。その間、キーの行き先は前のターミナルのままなので、
// 取っておかないと、続けて打った字が、前のターミナルや、続けて移る途中のターミナルに入る。
// 移れなかった・ほかの所へ移ったときは、その時点で取っておいたキーを捨てる（違うターミナルにも、あとの移動の先にも打たない）。
// 画面には触らない（取るキーを選ぶのと、打ち直すのは views/main-window/replayKey.ts）。

/** createTypeahead が返すもの。 */
export type Typeahead<E> = ReturnType<typeof createTypeahead<E>>;

export function createTypeahead<E>(deps: {
  /** 返事を待っている移動の行き先（ターミナルのタブの key）。移っていなければ undefined */
  movingTo: () => string | undefined;
  /** 今出しているターミナルのタブの key。ターミナルのタブを出していなければ undefined */
  shown: () => string | undefined;
  /** キーを、今キーの向いている所に打ち直す */
  replay: (e: E) => void;
}) {
  /** 取っておいたキーと、その行き先 */
  let held: { e: E; to: string }[] = [];
  /** 移った先のターミナルにキーを向けている途中なら、そのタブの key */
  let landing: string | undefined;
  /** 最後にキーを向け終えたターミナルのタブの key */
  let landed: string | undefined;
  /** 打ち直している間か（打ち直したキーを、もう一度取らない） */
  let replaying = false;

  return {
    /** キー e が打たれた。取っておいたら true（前のターミナルには渡さない） */
    take(e: E): boolean {
      if (replaying) return false;
      const to = deps.movingTo() ?? landing;
      if (to === undefined) {
        held = [];
        return false;
      }
      held.push({ e, to });
      return true;
    },
    /** 待っていた移動が、移らないまま終わった。その行き先のために取っておいたキーを捨てる（もう着いて、キーが届くのを待つものは残す）。 */
    gaveUp() {
      held = held.filter((h) => h.to === landing);
    },
    /** 今使っているターミナルにキーを向け始めた。 */
    focusing() {
      const to = deps.shown();
      landing = to === landed ? undefined : to;
    },
    /** 今使っているターミナルのために取っておいたキーがあるか（あれば、キーが届くまで、もう少し待つ）。 */
    waiting: () => held.some((h) => h.to === deps.shown()),
    /** 向け終えた（reached は、キーが届いたか）。このターミナルのために取っておいたキーを打ち直す。 */
    focused(reached: boolean) {
      const to = deps.shown();
      landing = undefined;
      landed = reached ? to : undefined;
      const mine = held.filter((h) => h.to === to);
      const next = deps.movingTo();
      held = held.filter((h) => h.to === next && h.to !== to);
      if (!reached) return;
      replaying = true;
      try {
        for (const { e } of mine) deps.replay(e);
      } finally {
        replaying = false;
      }
    },
  };
}
