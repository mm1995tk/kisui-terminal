import { describe, expect, it } from "vitest";

const { createRoot, createSignal } = await import("solid-js");
const { createHold } = await import("./createHold.ts");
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
