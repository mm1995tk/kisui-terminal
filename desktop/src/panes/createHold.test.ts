import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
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
      assert.deepEqual(hold.cells(), ["a", "b"]);
      assert.deepEqual(hold.heldOf("a"), { behind: false, of: "a" });
      assert.equal(hold.frame(), "a");
      assert.equal(hold.settled(), false);
      hold.markDrawn("b", true);
      assert.equal(hold.holding(), false);
      assert.equal(hold.heldOf("a"), undefined);
      assert.equal(hold.settled(), true);
    }));

  it("描いてあるタブに戻るときは、待たずに切り替え、描いているペインの順を変えない", () =>
    setup(({ hold, go }) => {
      go(["b"], ["a"]);
      hold.markDrawn("b", true);
      const cells = hold.cells();
      go(["a"], ["b"]);
      assert.equal(hold.holding(), false);
      assert.deepEqual(hold.cells(), cells);
      assert.equal(hold.frame(), "a");
    }));

  it("見せずに描いておくペインが描けるのは待たない", () =>
    setup(({ hold, go }) => {
      go(["a"], ["b"]);
      assert.equal(hold.holding(), false);
      assert.equal(hold.settled(), true);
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
      assert.equal(hides, 1);
      show("b");
      assert.ok(hold.heldOf("a"));
      assert.ok(float("a"));
      float("a")!.hide();
      hold.markDrawn("b", true);
      assert.equal(hold.heldOf("a"), undefined);
      assert.ok(float("a"));
      float("a")!.hide();
      assert.equal(hides, 1);
      assert.equal(float("b"), undefined);
      dispose();
    }));
});
