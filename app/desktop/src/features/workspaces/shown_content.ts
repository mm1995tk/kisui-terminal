// ワークスペースの記録から決まる、画面に出るもの：今出している中身・サイドバーに出るタブ・キーで移れるタブ・行に出るワークスペース。
// ワークスペースごとに出しているページのタブを覚えるのは shown_pages.ts。DOM も Tauri も Solid も使わない。

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import { termsOf, type Gws } from "./model.ts";
import { refKey, type PageRef, type TabRef, type TermRef } from "./refs.ts";

/**
 * ワークスペースが今出すターミナルのタブ。focus（GUI のフォーカス）がこのワークスペースのタブならそれ、
 * そうでなければ最後に使っていたもの、無ければ最初のもの。ターミナルのタブが 1 つも無いワークスペースは undefined。
 * up を渡すと、フォーカスのタブでないとき、そのマシンがつながっていなければ（up が false）、つながっているマシンの最初のタブを選び直す
 * （つながっているタブも持つワークスペースに、移れなくなるのを避ける）。つながっているタブが無ければ、そのまま。
 */
export function repTerm(
  g: Gws,
  focus?: { target: string; id: WorkspaceId } | null,
  up?: (target: string) => boolean,
): TermRef | undefined {
  const terms = termsOf(g);
  if (terms.length === 0) return undefined;
  const find = (target: string, ws: WorkspaceId) =>
    terms.find((r) => r.target === target && r.ws === ws);
  const focused = focus ? find(focus.target, focus.id) : undefined;
  if (focused) return focused;
  const last =
    (g.term ? find(g.term.target, g.term.ws) : undefined) ?? terms[0];
  if (!up || up(last.target)) return last;
  return terms.find((r) => up(r.target)) ?? last;
}

/**
 * ワークスペース g が今出している中身。ページのタブを出していればそれ（shownPage）、そうでなければ最後に使ったターミナルのタブ（repTerm）。
 * タブが無ければ undefined。引数は shownPage と同じ。種類の違う Pane を並べた Tab では、キーを向けている Pane の中身。
 */
export const shownContent = (
  g: Gws,
  view: string | undefined,
  hasBrowser: (id: string) => boolean,
): TabRef | undefined => shownPage(g, view, hasBrowser) ?? repTerm(g);

/**
 * サイドバーに出ているタブ（タブの操作のコマンドが数える並び。tab.nth・tab.move）。ブラウザのタブのほかは全部。
 * ブラウザのタブは、タブがまだあるもの（hasBrowser）だけ（内蔵ブラウザを無効にしたあとも記録は残るが、サイドバーには出ない）。
 */
export function visibleTabs(
  g: Gws,
  hasBrowser: (id: string) => boolean,
): TabRef[] {
  return g.tabs.filter((r) => r.kind !== "browser" || hasBrowser(r.id));
}

/**
 * tab.step で移れるタブ。visibleTabs のうち、つながっていないマシンのターミナルのタブ（移れず、止まってしまう）を除く。
 * 今のタブ cur は、つながっていなくても残す（そこから数えるため）。
 */
export function steppableTabs(
  visible: readonly TabRef[],
  up: (target: string) => boolean,
  cur: string,
): TabRef[] {
  return visible.filter(
    (r) => r.kind !== "term" || up(r.target) || refKey(r) === cur,
  );
}

/**
 * ワークスペース g が今出しているページのタブ（ブラウザ・DB・空のタブのどれか）。view は、ワークスペースが出すと覚えているページのタブの id
 * （shown_pages.ts の Views）。ターミナルのタブを出していれば undefined。ターミナルのタブが無いワークスペースは、いつもページのタブを出す
 * （view のタブが無ければ、並びで最初のページのタブ）。hasBrowser は、そのブラウザのタブがまだあるか（ほかのページのタブは、記録にあればある）。
 * 画面に出すページ（pane-apps/browser/ui/features/pages.ts・pane-apps/db-client/ui/features/controller.ts）とサイドバーで強調する行（features/workspaces/rows.ts）は、どれもこれで決める。
 */
export function shownPage(
  g: Gws,
  view: string | undefined,
  hasBrowser: (id: string) => boolean,
): PageRef | undefined {
  const pages = g.tabs.filter(
    (r): r is PageRef =>
      r.kind === "db" ||
      r.kind === "empty" ||
      (r.kind === "browser" && hasBrowser(r.id)),
  );
  const v = view === undefined ? undefined : pages.find((r) => r.id === view);
  if (v) return v;
  if (termsOf(g).length > 0) return undefined;
  return pages[0];
}

/**
 * ワークスペース g に足すブラウザのタブの「開いたところ」（タブが覚えるマシンとワークスペース。リモートの localhost の中継に使う）。
 * ターミナルのタブがあれば、最後に使ったそのタブ（今いるワークスペースなら、出しているもの）。
 * 無ければ（ブラウザのタブだけ #257・空 #307）、中のブラウザのタブ（browserTabs のうち g のもの）と同じマシンか fallback のマシンと、空のワークスペース。
 * ほかのワークスペースのタブを元にすることは無い（そうすると、整理がタブをそのワークスペースへ入れてしまう）。
 */
export function browserOriginOf(
  g: Gws,
  browserTabs: readonly { id: string; target: string }[],
  fallback: string,
): { target: string; ws: WorkspaceId } {
  const rep = repTerm(g);
  if (rep) return { target: rep.target, ws: rep.ws };
  const own = browserTabs.find((t) =>
    g.tabs.some((r) => r.kind === "browser" && r.id === t.id),
  );
  return { target: own?.target ?? fallback, ws: "" };
}

/**
 * サイドバーの行に出ないワークスペースか。内蔵ブラウザを使わない（browser が false）ときの、ターミナルのタブも DB のタブも無く、
 * ブラウザのタブの記録を持つもの（記録は残し、有効に戻せばまた出る）。タブが 1 つも無い空のワークスペースは出る（#307）。
 * そこへは移らず、居る間にそうなったら（最後のターミナルのタブを閉じた）隣のワークスペースへ移る。
 */
export function hiddenGws(g: Gws, browser: boolean): boolean {
  return (
    !browser && g.tabs.length > 0 && g.tabs.every((r) => r.kind === "browser")
  );
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { key, tab, workspaces } =
    await import("../../../tests/support/workspaces.ts");

  /** タブ tabs を持つワークスペース。last は、最後に使ったターミナルのタブ（省くと最初のもの） */
  const g = (tabs: string[], last?: `${string}:${string}`): Gws => {
    const t = last && tab(last);
    return workspaces(
      { g1: tabs },
      t?.kind === "term"
        ? { g1: { term: { target: t.target, ws: t.ws } } }
        : {},
    ).list[0];
  };
  const keyOf = (r: TabRef | undefined) => r && refKey(r);
  const all = () => true;
  const none = () => false;

  describe("今出しているもの", () => {
    it("repTerm：フォーカスのタブ、無ければ最後に使ったもの、無ければ最初のターミナルのタブ", () => {
      const tabs = ["a:w1", "b:w2"];
      const at = (x: Gws, ...rest: [Parameters<typeof repTerm>[1]?]) =>
        keyOf(repTerm(x, ...rest));
      expect(at({ ...g(tabs), term: undefined })).toBe(key("a:w1"));
      expect(at(g(tabs, "b:w2"))).toBe(key("b:w2"));
      expect(at(g(tabs), { target: "b", id: "w2" })).toBe(key("b:w2"));
      expect(at(g(tabs), { target: "b", id: "other" })).toBe(key("a:w1"));
      expect(at(g(["page:t1"]))).toBeUndefined();
    });

    it("repTerm：最後に使ったタブのマシンが切れていれば、つながっているマシンのタブ。フォーカスのタブと、どれも切れているときは替えない", () => {
      const x = g(["a:w1", "b:w2"], "b:w2");
      expect(keyOf(repTerm(x, null, (t) => t === "a"))).toBe(key("a:w1"));
      expect(keyOf(repTerm(x, null, none))).toBe(key("b:w2"));
      expect(
        keyOf(repTerm(g(["a:w1", "b:w2"]), { target: "b", id: "w2" }, none)),
      ).toBe(key("b:w2"));
    });

    it.each<
      [
        string[],
        string | undefined,
        string | undefined,
        ((id: string) => boolean)?,
      ]
    >([
      // ターミナルのタブがあれば、覚えているページだけ
      [["a:w1", "page:t1"], undefined, undefined],
      [["a:w1", "page:t1"], "t1", "page:t1"],
      [["a:w1", "page:t1"], "t1", undefined, none],
      [["a:w1", "db:d1"], "d1", "db:d1", none],
      [["a:w1", "empty:e1"], "e1", "empty:e1", none],
      // 無ければ、覚えているページか、並びで最初のページ（#257）
      [["page:t1", "page:t2"], undefined, "page:t1"],
      [["page:t1", "page:t2"], "t2", "page:t2"],
      [["page:t1", "page:t2"], "gone", "page:t1"],
      [["page:t1", "page:t2"], "t1", "page:t2", (id) => id === "t2"],
      [["page:t1"], undefined, undefined, none],
      [["db:d1", "page:t1"], undefined, "db:d1"],
      [[], undefined, undefined],
    ])(
      "shownPage：%j で %s を覚えていれば %s",
      (tabs, view, want, has = all) => {
        expect(keyOf(shownPage(g(tabs), view, has))).toBe(want && key(want));
      },
    );

    it("shownContent：ページを出していなければ、最後に使ったターミナルのタブ。タブが無ければ undefined", () => {
      const x = g(["a:w1", "page:t1"]);
      expect(keyOf(shownContent(x, "t1", all))).toBe(key("page:t1"));
      expect(keyOf(shownContent(x, undefined, all))).toBe(key("a:w1"));
      expect(shownContent(g([]), undefined, all)).toBeUndefined();
    });
  });

  describe("サイドバーに出るもの", () => {
    it("タブは、もう無いブラウザのタブのほかは全部出る。キーでは、つながっていないマシンのターミナルを飛ばす（今のタブなら残す）", () => {
      const x = g(["on:w1", "page:gone", "off:w2", "page:t1", "db:d1"]);
      const shown = visibleTabs(x, (id) => id === "t1");
      expect(shown.map(refKey)).toStrictEqual(
        ["on:w1", "off:w2", "page:t1", "db:d1"].map(key),
      );
      const up = (m: string) => m === "on";
      expect(steppableTabs(shown, up, key("on:w1")).map(refKey)).toStrictEqual(
        ["on:w1", "page:t1", "db:d1"].map(key),
      );
      expect(steppableTabs(shown, up, key("off:w2"))).toStrictEqual(shown);
    });

    it("hiddenGws：内蔵ブラウザを使わないとき、ブラウザのタブしか持たないワークスペースだけが、行に出ない", () => {
      expect(hiddenGws(g(["page:t1"]), false)).toBe(true);
      expect(hiddenGws(g(["page:t1"]), true)).toBe(false);
      for (const tabs of [["page:t1", "a:w1"], ["page:t1", "db:d1"], []])
        expect(hiddenGws(g(tabs), false), tabs.join()).toBe(false);
    });
  });

  it("browserOriginOf：足すブラウザのタブは、最後に使ったターミナルのタブ、無ければ中のブラウザのタブのマシンか fallback で開く。ほかのワークスペースのタブは見ない（#307）", () => {
    const pages = [
      { id: "other", target: "far" },
      { id: "t1", target: "dev" },
    ];
    const at = (tabs: string[]) => browserOriginOf(g(tabs), pages, "local");
    expect(at(["b:w2", "page:t1"])).toStrictEqual({ target: "b", ws: "w2" });
    expect(at(["page:t1"])).toStrictEqual({ target: "dev", ws: "" });
    expect(at([])).toStrictEqual({ target: "local", ws: "" });
  });
}
