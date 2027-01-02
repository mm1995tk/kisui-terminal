// Detached Window をいつ前に出すか（移す・戻すのは detach.ts）。前に出すと、キーもその Window へ移る。
// - 出しているタブが Detached Window にあるなら、Main Window のペインには何も無く、打った字が消えるので、その Window を前に出す。
// - 利用者がペインのほか（Dialog・サイドバー・リーダーなど）を使っていれば、キーを取らない。
import { createEffect, on, untrack } from "solid-js";

import { refKey, type TabRef } from "./model.ts";

/** 前に出すのに要る、native 側とのやりとり。 */
export interface RaiseOs {
  /** Detached Window（label）を前に出す。開き直して、まだキーを受けられない Window なら、何もしない（受けられるようになったら ready が届く）。 */
  focusWindow(label: string): Promise<void>;
  /** Main Window を前に出す。 */
  focusMain(): Promise<void>;
}

/** Detached Window を前に出すよう頼んでから、実際に前に出るまでにかかるとみなす時間（ミリ秒） */
const RAISE_MS = 300;

/** Detached Window を前に出すかを決めるものを作る。出しているタブが替わったら、自分で前に出す。Solid の所有者の中で呼ぶ。 */
export function createRaiseDetached(deps: {
  os: RaiseOs;
  /** タブを今持っている Detached Window のラベル（Main Window にあれば undefined） */
  holder: (tab: TabRef) => string | undefined;
  /** タブか、一緒に並べている中身のどれかを持っている Detached Window のラベル。signal として読める */
  windowOf: (tab: TabRef) => string | undefined;
  /** 今出しているタブ（無ければ undefined）。signal として読める */
  shown: () => TabRef | undefined;
  /** Main Window の画面のキーが、ペインにあるか（Dialog・サイドバーなど、ほかの所を使っていれば false） */
  keyInPane: () => boolean;
}) {
  const { os, holder, windowOf } = deps;

  /**
   * 開き直しで移したタブ（refKey）。次の起動で Detached Window に開き直すとき（#616）、そのタブが Main Window で出しているタブなら、
   * Main Window のペインにはもう何も無く、打った字が消えるので、その Window を前に出してキーを渡す。ただし、利用者がペインのほか（Dialog・
   * サイドバーなど）を使っていれば、キーを取らない。下の createEffect が、そのタブの Window が替わったのを見たら外す。利用者が
   * そのタブを選び直したとき（出しているタブが替わった）は、いつも前に出す
   */
  const quiet = new Set<string>();
  /** 画面の頼みで、中身を Main Window へ戻している途中の Window。出しているタブが替わっても、前に出さない */
  const returning = new Set<string>();
  /** Detached Window を前に出すのを見送ったか（リーダーを閉じたときに、決め直す） */
  let putOff = false;
  /** 最後に、Detached Window を前に出すよう頼んだ時刻 */
  let raisedAt = -Infinity;

  function raise(label: string) {
    raisedAt = Date.now();
    os.focusWindow(label).catch(() => {});
  }

  /** 出しているタブの Window（label を渡せば、それに限る）を、キーがペインにあれば、前に出して true */
  function raiseShown(label?: string): boolean {
    const t = untrack(deps.shown);
    const at = t && untrack(() => windowOf(t));
    if (!at || (label && at !== label) || !deps.keyInPane()) return false;
    raise(at);
    return true;
  }

  /**
   * 出しているタブと、それを持つ Window（`<refKey>\n<ラベル>`。Main Window にあればラベルは空）が was から now に替わったとき、
   * 前に出す Detached Window のラベル（出さなければ undefined）。開き直しで移したタブが、出しているタブのまま Window だけが替わり、
   * キーがほかの所にあるなら、前に出さない
   */
  function toRaise(now: string, was: string | undefined): string | undefined {
    if (now === was) return undefined;
    const [key, label] = now.split("\n");
    if (
      quiet.has(key) &&
      key === was?.split("\n")[0] &&
      !untrack(deps.keyInPane)
    )
      return undefined;
    return label || undefined;
  }

  // 出しているタブが替わって、それが Detached Window にあるタブなら、その Window を前に出す（どの道で選んでも）。
  // タブを選び直した（同じタブをもう一度押した）ときは、画面が reveal を呼ぶ
  createEffect(
    on(
      // タブの種類・id と、それを持つ Window を、字にして比べる（タブの記録は作り直されることがあるので、値そのものでは比べない）
      () => {
        const t = deps.shown();
        return t ? `${refKey(t)}\n${windowOf(t) ?? ""}` : "";
      },
      (now, was) => {
        const label = toRaise(now, was);
        // 開き直しの印は、出しているタブの Window として 1 度見たら外す（あとで Window が替わったとき・選び直したときは、前に出す）。
        // まだ Window が無いうちは残す：起動したときに選んでいたタブに戻る（last_tab.ts）のが、開き直しの途中になることがある
        const [key, held] = now.split("\n");
        if (now !== was && held) quiet.delete(key);
        if (label && !returning.has(label)) raise(label);
      },
    ),
  );

  return {
    /**
     * タブ tab が Detached Window にあれば、その Window を前に出す。Main Window でそのタブを選んだとき（サイドバー・Workspace switcher・
     * 順に回る・番号・`kisui tab show` など）に、画面が呼ぶ。Main Window にあれば何もしない（false）。
     */
    reveal(tab: TabRef): boolean {
      const label = untrack(() => windowOf(tab));
      if (label === undefined) return false;
      raise(label);
      return true;
    },
    /** タブ refs を、次の起動で Detached Window に開き直す（move が移す）。前に出すかは、上の quiet のとおり。移せなければ失敗する。 */
    async restoring(
      refs: readonly TabRef[],
      move: () => Promise<void>,
    ): Promise<void> {
      for (const r of refs) quiet.add(refKey(r));
      try {
        await move();
      } catch (e) {
        for (const r of refs) quiet.delete(refKey(r));
        throw e;
      }
      // Window が替わったことが、もう届いている（出しているタブなら、上の createEffect がもう外した）。まだ届いていなければ、
      // 届いたときに createEffect が外す（出していないタブなら、利用者がそのタブを選んだときに外す）
      for (const r of refs)
        if (untrack(() => holder(r)) !== undefined) quiet.delete(refKey(r));
    },
    /** Detached Window（label）の中身を Main Window へ戻す（move が戻す）。その間は、出しているタブが替わっても、その Window を前に出さない */
    async returning(label: string, move: () => Promise<void>): Promise<void> {
      returning.add(label);
      try {
        await move();
      } finally {
        returning.delete(label);
      }
    },
    /**
     * 開き直した Detached Window（label）が、キーを受けられるようになった。待つ間に、利用者が Dialog を開いた・ほかのタブへ移ったかも
     * しれないので、今の様子で決める
     */
    ready(label: string): void {
      if (!raiseShown(label)) putOff = true;
    },
    /**
     * Main Window でリーダーを閉じたときに呼ぶ。リーダーの途中に Detached Window を前に出すのを見送っていれば、今の様子で決め直す（1 回だけ）。
     * 決め直さないと、打った字が、案内しか無い Main Window のペインで消える
     */
    leaderLeft(): void {
      const again = putOff;
      putOff = false;
      if (again) raiseShown();
    },
    /**
     * Main Window からキーが離れたとき、利用者がリーダーの途中なら呼ぶ。直前に Detached Window を前に出すよう頼んでいて、前に出るまでの間に
     * リーダーに入ったのなら、Main Window を前に戻して true（リーダーを続けてよい）。利用者がほかの Window へ移ったのなら false
     */
    takeBack(): boolean {
      if (Date.now() - raisedAt > RAISE_MS) return false;
      raisedAt = -Infinity;
      putOff = true;
      os.focusMain().catch(() => {});
      return true;
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it, onTestFinished } = import.meta.vitest;
  const { createRoot, createSignal } = await import("solid-js");

  const TAB: TabRef = { kind: "browser", id: "b1" };
  const OTHER: TabRef = { kind: "browser", id: "b2" };

  /** TAB を出していて、キーがペインにある Main Window。calls は、native 側に頼んだこと */
  function setup() {
    const calls: string[] = [];
    const [label, setLabel] = createSignal<string>();
    const [shown, setShown] = createSignal<TabRef>(TAB);
    let inPane = true;
    const holder = (t: TabRef) => (t === TAB ? label() : undefined);
    const raising = createRoot((dispose) => {
      onTestFinished(dispose);
      return createRaiseDetached({
        os: {
          focusWindow: async (l) => void calls.push(`focus ${l}`),
          focusMain: async () => void calls.push("main"),
        },
        holder,
        windowOf: holder,
        shown,
        keyInPane: () => inPane,
      });
    });
    return {
      ...raising,
      setLabel,
      setShown,
      /** キーをペインに置くか（false なら、Dialog・サイドバー・リーダーなど） */
      setInPane: (v: boolean) => void (inPane = v),
      /** TAB を、次の起動で label の Window に開き直す。before は、移る前にすること */
      restore: (label = "d1", before = () => {}) =>
        raising.restoring([TAB], async () => {
          await Promise.resolve();
          before();
          setLabel(label);
        }),
      /** 前に見てから、native 側に頼んだこと */
      calls: () => calls.splice(0),
    };
  }
  type Setup = ReturnType<typeof setup>;

  describe("出しているタブの Window が替わったとき（#616）", () => {
    it("出しているタブを移したら、その Window を前に出す。戻したら、何もしない", () => {
      const x = setup();
      x.setInPane(false);
      x.setLabel("d1");
      expect(x.calls()).toStrictEqual(["focus d1"]);
      x.setLabel(undefined);
      expect(x.calls()).toStrictEqual([]);
    });

    it.each<[string, (x: Setup) => void, string[]]>([
      [
        "キーがペインにあれば、前に出す（打った字が消えない）",
        () => {},
        ["focus d1"],
      ],
      [
        "Dialog やサイドバーを使っていれば、前に出さない",
        (x) => x.setInPane(false),
        [],
      ],
      ["ほかのタブを出していれば、前に出さない", (x) => x.setShown(OTHER), []],
    ])("開き直しで移したとき：%s", async (_, before, calls) => {
      const x = setup();
      before(x);
      await x.restore();
      expect(x.calls()).toStrictEqual(calls);
    });

    it("開き直しの印は残らない：キーがペインに無くても、あとで移す・選び直すと前に出す。開き直しに失敗したときも同じ", async () => {
      const x = setup();
      x.setInPane(false);
      await x.restore();
      x.setLabel(undefined);
      x.setLabel("d2");
      expect(x.calls()).toStrictEqual(["focus d2"]);
      x.setShown(OTHER);
      x.setShown(TAB);
      expect(x.calls()).toStrictEqual(["focus d2"]);

      const failed = setup();
      failed.setInPane(false);
      await expect(
        failed.restoring([TAB], () => Promise.reject(new Error("no page"))),
      ).rejects.toThrow("no page");
      failed.setLabel("d1");
      expect(failed.calls()).toStrictEqual(["focus d1"]);
    });

    it("開き直しの途中でそのタブが出た（起動したときに選んでいたタブに戻った。last_tab.ts）ときも、キーがペインになければ前に出さない", async () => {
      const x = setup();
      x.setInPane(false);
      x.setShown(OTHER);
      await x.restore("d1", () => x.setShown(TAB));
      expect(x.calls()).toStrictEqual([]);
    });

    it("移し終えたあとで Window の知らせが届いたタブも、あとで選んだときは、キーがペインになくても前に出す", async () => {
      const x = setup();
      x.setInPane(false);
      x.setShown(OTHER);
      await x.restoring([TAB], async () => {});
      x.setLabel("d1");
      expect(x.calls()).toStrictEqual([]);
      x.setShown(TAB);
      expect(x.calls()).toStrictEqual(["focus d1"]);
    });

    it("開き直しで移し終えたあとに、Window が替わった知らせが届いても、キーがペインになければ前に出さない", async () => {
      const x = setup();
      x.setInPane(false);
      await x.restoring([TAB], async () => {});
      x.setLabel("d1");
      expect(x.calls()).toStrictEqual([]);
    });

    it("中身を Main Window へ戻している途中の Window は、出しているタブが替わっても前に出さない", async () => {
      const x = setup();
      x.setShown(OTHER);
      x.setLabel("d1");
      await x.returning("d1", async () => void x.setShown(TAB));
      expect(x.calls()).toStrictEqual([]);
    });
  });

  describe("開き直した Window が、キーを受けられるようになったとき（ready）", () => {
    /** TAB を d1 に開き直した所 */
    async function restored() {
      const x = setup();
      await x.restore();
      x.calls();
      return x;
    }

    it.each<[string, (x: Setup) => void, string, string[]]>([
      ["そのタブを出したままなら、前に出す", () => {}, "d1", ["focus d1"]],
      [
        "見えるまでに Dialog を開いたなら、前に出さない",
        (x) => x.setInPane(false),
        "d1",
        [],
      ],
      [
        "見えるまでにほかのタブへ移ったなら、前に出さない",
        (x) => x.setShown(OTHER),
        "d1",
        [],
      ],
      [
        "出しているタブのものでない Window なら、前に出さない",
        () => {},
        "d2",
        [],
      ],
    ])("%s", async (_, meanwhile, label, calls) => {
      const x = await restored();
      meanwhile(x);
      x.ready(label);
      expect(x.calls()).toStrictEqual(calls);
    });

    it("リーダーの途中なら、閉じてキーがペインに戻ったときに前に出す（1 回だけ）。出していないタブの Window の知らせが後から届いても同じ", async () => {
      const x = await restored();
      x.setInPane(false);
      x.ready("d1");
      x.ready("d9");
      expect(x.calls()).toStrictEqual([]);
      x.setInPane(true);
      x.leaderLeft();
      x.leaderLeft();
      expect(x.calls()).toStrictEqual(["focus d1"]);
    });

    it("リーダーで Dialog などを開いたら、前に出さない。あとでリーダーを閉じても出さない", async () => {
      const x = await restored();
      x.setInPane(false);
      x.ready("d1");
      x.leaderLeft();
      x.setInPane(true);
      x.leaderLeft();
      expect(x.calls()).toStrictEqual([]);
    });
  });

  describe("前に出すのと行き違いに、リーダーに入ったとき（takeBack）", () => {
    it("頼んだ直後なら、Main Window を前に戻して、リーダーを続ける（1 回だけ）。リーダーを閉じたら、もう一度前に出す", () => {
      const x = setup();
      x.setLabel("d1");
      expect(x.reveal(TAB)).toBe(true);
      expect(x.calls()).toStrictEqual(["focus d1", "focus d1"]);
      expect(x.takeBack()).toBe(true);
      expect(x.takeBack()).toBe(false);
      expect(x.calls()).toStrictEqual(["main"]);
      x.leaderLeft();
      expect(x.calls()).toStrictEqual(["focus d1"]);
    });

    it("頼んでいなければ、利用者がほかの Window へ移ったので、何もしない", () => {
      const x = setup();
      expect(x.takeBack()).toBe(false);
      expect(x.calls()).toStrictEqual([]);
    });
  });
}
