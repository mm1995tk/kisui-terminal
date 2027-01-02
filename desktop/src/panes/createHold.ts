// タブを切り替えた直後、新しいペインが最初の画面を描けるまで、前のタブのペインを前の位置・見た目のまま残す仕組み（PaneGrid が使う）。
// ペインの要素を作り直すと、新しい coneko-term は kisui serve から画面の状態が届くまで空なので、それを見せないため。
// どれを残すかの決まりは hold.ts（heldCells）。ここは、描けた印と、残しているペインの持ち物を Solid の計算として持つ。
import { createMemo, createSignal, untrack, type Accessor } from "solid-js";

import { heldCells, heldFrameOf, type Held } from "./hold.ts";
import { keepOrder } from "./place.ts";

/** createHold が返す持ち物。 */
export interface Hold<L, V, F> {
  /** 描くペイン（links と、残しているペイン）。もう描いているものの順は変えない（place.ts の keepOrder） */
  cells: Accessor<readonly L[]>;
  /** 残しているペインなら、外れたときの見た目。今のタブのペインなら undefined */
  heldOf: (link: L) => V | undefined;
  /** 前のタブのペインを残しているところか */
  holding: Accessor<boolean>;
  /** 出しているタブのペインが、全部描けたか */
  settled: Accessor<boolean>;
  /** ペインのまわり（Pane border のつまみ・並べているか）。残している間は、残し始めたときの前のタブのもの */
  frame: Accessor<F>;
  /**
   * ペインが最初の画面を描けた（on）・ペインの要素が消えた（off）。消えたら印を外す
   * （同じタブに戻ると、ペインは作り直されて空から描くため）。
   */
  markDrawn: (link: L, on: boolean) => void;
}

/**
 * 前のタブのペインを残す仕組みを作る。links は描くペイン（見せずに描いておくものも含む）、view はそのペインの今の見た目、
 * frame はペインのまわりの今の見た目（残すときに、どちらもこの見た目のまま固める）。
 */
export function createHold<L, V, F>(deps: {
  links: Accessor<readonly L[]>;
  view: (link: L, index: number) => V;
  /** この見た目のペインが、出しているタブのものか。違うもの（見せずに描いておくペイン）は、描けるのを待たない。省くと、どれもそう */
  seen?: (view: V) => boolean;
  frame: Accessor<F>;
}): Hold<L, V, F> {
  // 最初の画面を描けたペイン
  const [drawn, setDrawn] = createSignal<ReadonlySet<L>>(new Set());
  const seen = deps.seen ?? (() => true);
  /** 出しているタブのペイン。見せずに描いておくペインは入れない：出していたタブが、見せずに描いておくほうに回っても、残せるように */
  const views = createMemo(
    () =>
      new Map(
        deps
          .links()
          .map((l, i): [L, V] => [l, deps.view(l, i)])
          .filter(([, v]) => seen(v)),
      ),
  );
  // 残すペインは、並びと同じ計算の中で決める（効果で後から足すと、For が前のペインを先に消してしまう）
  const holding = createMemo(
    (prev: {
      views: ReadonlyMap<L, V>;
      frame: F | undefined;
      held: Held<L, V>[];
      heldFrame: F | undefined;
    }) => {
      const next = views();
      const frame = deps.frame();
      const d = drawn();
      const held = heldCells(prev.held, prev.views, next, (l) => d.has(l));
      return {
        views: next,
        frame,
        held,
        // 残し始めたときは前のタブのまわりを固め、残している間はそれを使い続ける（hold.ts）
        heldFrame: heldFrameOf(prev.held, held, prev.frame, prev.heldFrame),
      };
    },
    { views: new Map(), frame: undefined, held: [], heldFrame: undefined },
  );
  const held = () => holding().held;
  const cells = createMemo<readonly L[]>(
    (was) => keepOrder(was, [...deps.links(), ...held().map((h) => h.link)]),
    [],
  );
  return {
    cells,
    heldOf: (l) => held().find((h) => h.link === l)?.view,
    holding: () => held().length > 0,
    settled: createMemo(() => [...views().keys()].every((l) => drawn().has(l))),
    frame: () => {
      const h = holding();
      return (h.heldFrame !== undefined ? h.heldFrame : h.frame) as F;
    },
    markDrawn(link, on) {
      const d = untrack(drawn);
      if (d.has(link) === on) return;
      const next = new Set(d);
      if (on) next.add(link);
      else next.delete(link);
      setDrawn(next);
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { createRoot } = await import("solid-js");

  const { floatOps } = await import("./float.ts");

  /** 出しているタブのペイン shown と、見せずに描いておくペイン kept を動かしながら試す。 */
  function setup(f: (t: ReturnType<typeof make>) => void) {
    createRoot((dispose) => {
      f(make());
      dispose();
    });
  }
  function make() {
    const [tab, setTab] = createSignal({ shown: ["a"], kept: [] as string[] });
    const hold = createHold<string, { behind: boolean; of: string }, string>({
      links: () => [...tab().shown, ...tab().kept],
      view: (l) => ({
        behind: !tab().shown.includes(l),
        of: tab().shown.join("+"),
      }),
      seen: (v) => !v.behind,
      frame: () => tab().shown.join("+"),
    });
    hold.markDrawn("a", true);
    return {
      hold,
      go: (shown: string[], kept: string[] = []) => setTab({ shown, kept }),
    };
  }

  describe("createHold", () => {
    it("出していたタブが、見せずに描いておくほうに回っても、新しいタブが描けるまで、前の見た目のまま残す", () =>
      setup(({ hold, go }) => {
        go(["b"], ["a"]);
        expect(hold.cells()).toStrictEqual(["a", "b"]);
        expect(hold.heldOf("a")).toStrictEqual({ behind: false, of: "a" });
        expect(hold.frame()).toBe("a");
        expect(hold.settled()).toBe(false);
        hold.markDrawn("b", true);
        expect(hold.holding()).toBe(false);
        expect(hold.heldOf("a")).toBeUndefined();
        expect(hold.settled()).toBe(true);
      }));

    it("描いてあるタブに戻るときは、待たずに切り替え、描いているペインの順を変えない", () =>
      setup(({ hold, go }) => {
        go(["b"], ["a"]);
        hold.markDrawn("b", true);
        const cells = hold.cells();
        go(["a"], ["b"]);
        expect(hold.holding()).toBe(false);
        expect(hold.cells()).toStrictEqual(cells);
        expect(hold.frame()).toBe("a");
      }));

    it("見せずに描いておくペインが描けるのは待たない", () =>
      setup(({ hold, go }) => {
        go(["a"], ["b"]);
        expect(hold.holding()).toBe(false);
        expect(hold.settled()).toBe(true);
      }));

    it("浮かせた Pane の帯は、Tab を切り替えて残している間も、見せずに描いておく間も消えない（押しても何もしない）", () =>
      createRoot((dispose) => {
        const [shown, show] = createSignal("a");
        let hides = 0;
        // Tab a では Pane a が浮いている。Tab b には、浮かせた Pane が無い
        const hold = createHold<
          string,
          { behind: boolean; floating: boolean },
          string
        >({
          links: () => ["a", "b"],
          view: (l) => ({ behind: l !== shown(), floating: l === "a" }),
          seen: (v) => !v.behind,
          frame: shown,
        });
        const float = (l: string) =>
          floatOps({
            floating: hold.heldOf(l)?.floating ?? l === "a",
            usable: () => !hold.heldOf(l) && l === shown(),
            grab: () => {},
            hide: () => void hides++,
          });
        hold.markDrawn("a", true);
        float("a")!.hide();
        expect(hides).toBe(1);
        show("b");
        expect(hold.heldOf("a")).toBeTruthy();
        expect(float("a")).toBeTruthy();
        float("a")!.hide();
        hold.markDrawn("b", true);
        expect(hold.heldOf("a")).toBeUndefined();
        expect(float("a")).toBeTruthy();
        float("a")!.hide();
        expect(hides).toBe(1);
        expect(float("b")).toBeUndefined();
        dispose();
      }));
  });
}
