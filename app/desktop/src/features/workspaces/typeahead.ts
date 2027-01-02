// ターミナルのタブへ移っている間に打たれたキーを取っておき、移り終えてから、移った先のターミナルに打ち直す。
// 移るには、kisui serve の返事と、移った先のターミナルが描かれるのを待つ。その間、キーの行き先は前のターミナルのままなので、
// 取っておかないと、続けて打った字が、前のターミナルや、続けて移る途中のターミナルに入る。
// 移れなかった・ほかの所へ移ったときは、その時点で取っておいたキーを捨てる（違うターミナルにも、あとの移動の先にも打たない）。
// 画面には触らない（取るキーを選ぶのと、打ち直すのは views/main_window/replay_key.ts）。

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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  /** a にいて、キーも a に届いている所から始める。 */
  function start() {
    const at = { movingTo: undefined as string | undefined, shown: "a" };
    const typed: string[] = [];
    const t = createTypeahead<string>({
      movingTo: () => at.movingTo,
      shown: () => at.shown,
      replay: (k) => typed.push(`${at.shown}:${k}`),
    });
    t.focusing();
    t.focused(true);
    /** 返事が来て、id へ移り、キーを向け始めた */
    const arrive = (id: string) => {
      at.movingTo = undefined;
      at.shown = id;
      t.focusing();
    };
    return { at, t, typed, arrive };
  }

  describe("移っている間に打ったキー", () => {
    it("移っていなければ取らない", () => {
      const { t, typed } = start();
      expect(t.take("x")).toBe(false);
      t.focusing();
      expect(t.take("y")).toBe(false);
      t.focused(true);
      expect(typed).toStrictEqual([]);
    });

    it("返事を待つ間と、キーが届くまでの間に打ったものを、打った順に、移った先に打つ", () => {
      const { at, t, typed, arrive } = start();
      at.movingTo = "b";
      expect(t.take("1")).toBe(true);
      arrive("b");
      expect(t.take("2")).toBe(true);
      expect(typed).toStrictEqual([]);
      t.focused(true);
      expect(typed).toStrictEqual(["b:1", "b:2"]);
      expect(t.take("3")).toBe(false);
    });

    it("続けて移ったら、最後の行き先のために打ったものだけを、そこに打つ", () => {
      const { at, t, typed, arrive } = start();
      at.movingTo = "b";
      arrive("b");
      at.movingTo = "c"; // b にキーが届く前に、もう 1 つ先へ
      expect(t.take("x")).toBe(true);
      t.focused(true);
      expect(typed).toStrictEqual([]);
      arrive("c");
      t.focused(true);
      expect(typed).toStrictEqual(["c:x"]);
    });

    it("移れなかったら捨てる。あとで同じ所へ移っても打たない", () => {
      const { at, t, typed, arrive } = start();
      at.movingTo = "b";
      t.take("x");
      at.movingTo = undefined; // 断られた
      expect(t.take("y")).toBe(false);
      at.movingTo = "b";
      arrive("b");
      t.focused(true);
      expect(typed).toStrictEqual([]);
    });

    it("移らないまま終わったら、続けて何も打たなくても捨てる", () => {
      const { at, t, typed, arrive } = start();
      at.movingTo = "b";
      t.take("x");
      t.gaveUp();
      at.movingTo = "b";
      t.take("y");
      arrive("b");
      t.focused(true);
      expect(typed).toStrictEqual(["b:y"]);
    });

    it("着いた先にキーが届くのを待つ間に、次の移動が終わっても、着いた先のために打ったものは残す", () => {
      const { at, t, typed, arrive } = start();
      at.movingTo = "b";
      t.take("x");
      arrive("b");
      t.gaveUp();
      t.focused(true);
      expect(typed).toStrictEqual(["b:x"]);
    });

    it("待つ間にほかの所へ移ったら捨てる", () => {
      const { at, t, typed, arrive } = start();
      at.movingTo = "b";
      t.take("x");
      arrive("c");
      t.focused(true);
      expect(typed).toStrictEqual([]);
    });

    it("キーが届かなかったら、打たずに捨てる", () => {
      const { at, t, typed, arrive } = start();
      at.movingTo = "b";
      t.take("x");
      arrive("b");
      t.focused(false);
      expect(typed).toStrictEqual([]);
      expect(t.take("y")).toBe(false);
    });

    it("出しているターミナルのために取ったキーがある間は、待っている", () => {
      const { at, t, arrive } = start();
      expect(t.waiting()).toBe(false);
      at.movingTo = "b";
      t.take("x");
      expect(t.waiting()).toBe(false);
      arrive("b");
      expect(t.waiting()).toBe(true);
      t.focused(true);
      expect(t.waiting()).toBe(false);
    });
  });
}
