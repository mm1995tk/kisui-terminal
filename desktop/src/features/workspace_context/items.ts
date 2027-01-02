// Workspace context（#607）の項目と、その並び。ワークスペースごとに覚える、作業に使う URL と、ほかのフォルダへのパスと、メモ（memo.ts）。
// native 側がデータのフォルダの `workspace-context.json` に覚える（native/src/workspace_context.rs。形は ContextItem と同じ）。
// 並びは足した順（新しいものが下）。同じ URL・同じマシンの同じパスは 1 つだけ持つ。
// 値の字の決まりは shape.ts、native 側の答えの読み方は native_answers.ts、項目にできる操作は actions.ts、一覧のキーは keys.ts。

import { T } from "../../i18n/index.ts";

/** 項目 1 つ。 */
export type ContextItem =
  | {
      kind: "url";
      url: string;
      /** 題（付けていなければ空） */
      title: string;
      /**
       * 題の出どころ。`page` は、今見ているページを登録したとき（seen.ts の itemFromSeen）にページから取った題（ページが決めた文で、
       * 利用者が付けた題ではない）。無ければ、利用者が付けた題。題が空のときは付けない（native 側も確かめる。workspace_context.rs）
       */
      titleFrom?: "page";
    }
  | {
      kind: "path";
      /** そのパスがあるマシン（LOCAL か ssh の行き先） */
      machine: string;
      /** 絶対パスか、~・~/…（開くときに、そのマシンの kisui serve がホームに直す） */
      path: string;
      title: string;
    }
  | {
      /** Markdown のメモ（#612）。ファイルは、Window のある PC のメモのフォルダの `<id>.md`（native 側が id から決める） */
      kind: "memo";
      /** `m` と 16 進の 16 字（newMemoId） */
      id: string;
      title: string;
    };

/**
 * 項目がどこのものか。workspace は一覧を出しているワークスペース、global は Global context（#736。どのワークスペースにも属さず、
 * どのワークスペースからも読む）。
 */
export type ContextScope = "workspace" | "global";

/**
 * Global context を、ワークスペースの id の代わりに指す名前（native 側の workspace_context.rs の GLOBAL と同じ。ワークスペースの id は `g` と
 * 英数字 10 字なので重ならない）。
 */
export const GLOBAL = "global";

/** 人に出す名前（どちらの言語でも同じ）。 */
export const contextName = (scope: ContextScope): string =>
  T(
    scope === "global"
      ? "workspaceContext.name.global"
      : "workspaceContext.name.workspace",
  );

/** ワークスペース 1 つの項目の数の上限（workspace_context.rs の MAX_ITEMS と同じ）。 */
export const MAX_ITEMS = 200;

/** 入力欄に打ったものが、URL か、パスか（`/` か `~` で始まればパス。ほかは URL として確かめる）。 */
export function kindOfEntry(text: string): "url" | "path" {
  const v = text.trim();
  return v.startsWith("/") || v.startsWith("~") ? "path" : "url";
}

/**
 * 一覧の Dialog の入力欄に打ったもの（URL かパス・題・パスのマシン）から、項目を作る。登録できなければ理由。
 * machine は、パスのときだけ使う（選んでいなければ undefined）。
 * URL かパスは、前後の空白を削る（人が打ったものなので）。題は打ったまま。正しい形かを確かめ、直すのは native 側（saved.ts の fix。
 * URL は読んで書き戻した形に、題は空白をそろえる。パスは直さず、正しい形でなければ断る）。
 */
export function itemFromEntry(
  text: string,
  title: string,
  machine: string | undefined,
): { item: ContextItem } | { error: string } {
  const v = text.trim();
  if (v === "") return { error: T("workspaceContext.err.empty") };
  if (kindOfEntry(v) === "url") return { item: { kind: "url", url: v, title } };
  if (!machine) return { error: T("workspaceContext.err.noMachine") };
  return { item: { kind: "path", machine, path: v, title } };
}

/** 項目の題（と、その出どころの印）を外したもの。 */
export function untitled(item: ContextItem): ContextItem {
  if (item.kind === "url") return { kind: "url", url: item.url, title: "" };
  return { ...item, title: "" };
}

/**
 * 一覧の `e` で直した項目 next に、直す前の項目 old の、題の出どころの印を引き継ぐ。ページから取った題（titleFrom: "page"）を、
 * 題を変えずに直したとき（URL だけを直したときなど）は、題はページの題のままなので印を残す。題を変えたら、利用者が付けた題なので
 * 印を付けない。
 */
export function keepTitleFrom(
  old: ContextItem,
  next: ContextItem,
): ContextItem {
  if (
    old.kind === "url" &&
    old.titleFrom === "page" &&
    next.kind === "url" &&
    next.title !== "" &&
    next.title === old.title
  )
    return { ...next, titleFrom: "page" };
  return next;
}

/** 同じものを指す項目か（同じ URL、同じマシンの同じパス、または同じ id のメモ。題は見ない）。 */
export function sameItem(a: ContextItem, b: ContextItem): boolean {
  if (a.kind === "url") return b.kind === "url" && a.url === b.url;
  if (a.kind === "memo") return b.kind === "memo" && a.id === b.id;
  return b.kind === "path" && a.machine === b.machine && a.path === b.path;
}

/**
 * 項目を足す（一番下に）。同じものがあれば、足さずに、その題を新しいものにする（場所は変えない）。
 * 上限を超えるなら、足さずに理由を返す（黙って古いものを捨てない）。
 */
export function addItem(
  list: readonly ContextItem[],
  item: ContextItem,
): { list: ContextItem[] } | { error: string } {
  const at = list.findIndex((x) => sameItem(x, item));
  if (at >= 0) return { list: list.map((x, i) => (i === at ? item : x)) };
  if (list.length >= MAX_ITEMS)
    return { error: T("workspaceContext.err.full", { max: MAX_ITEMS }) };
  return { list: [...list, item] };
}

/**
 * 項目 old を next に置き換える（一覧の `e`。場所は変えない）。old がもう無ければ、置き換えずに理由を返す
 * （ほかの所で消したもの）。next が、old でないほかの項目と同じものを指すなら、置き換えずに理由を返す（同じものを 2 つ持たない）。
 * メモは、同じメモ（同じ id）にだけ置き換える。ほかのものと置き換えると、メモのファイルが一覧から辿れないまま残るため
 * （ファイルを消すのは、一覧から消す `d` だけ）。数は変わらないので、上限は見ない。
 */
export function replaceItem(
  list: readonly ContextItem[],
  old: ContextItem,
  next: ContextItem,
): { list: ContextItem[] } | { error: string } {
  if ((old.kind === "memo" || next.kind === "memo") && !sameItem(old, next))
    return { error: T("workspaceContext.err.memoKind") };
  const at = list.findIndex((x) => sameItem(x, old));
  if (at < 0) return { error: T("workspaceContext.err.goneItem") };
  if (list.some((x, i) => i !== at && sameItem(x, next)))
    return { error: T("workspaceContext.err.dup") };
  return { list: list.map((x, i) => (i === at ? next : x)) };
}

/** 項目 item の題を title に替えたもの（メモの `e` で題を直す）。題は打ったままで、正しい形に直すのは native 側（saved.ts の fix）。 */
export function retitled(
  item: ContextItem,
  title: string,
): { item: ContextItem } {
  if (item.kind === "url") {
    // 題を替えたら、利用者が付けた題なので、ページから取った題の印を外す（変えなければ残す）
    return {
      item: keepTitleFrom(item, { kind: "url", url: item.url, title }),
    };
  }
  return { item: { ...item, title } };
}

/** item と同じものを消す。 */
export function removeItem(
  list: readonly ContextItem[],
  item: ContextItem,
): ContextItem[] {
  return list.filter((x) => !sameItem(x, item));
}

/** コピーするもの・一覧に出すもの（URL か、パス。メモは題、無ければ「題の無いメモ」。メモはコピーできない）。 */
export const itemText = (item: ContextItem): string =>
  item.kind === "url"
    ? item.url
    : item.kind === "path"
      ? item.path
      : item.title || T("workspaceContext.memo.untitled");

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { dir, memo, url } =
    await import("../../../tests/support/context_os.ts");

  const a = url("https://a.example/", "A");
  const b = dir("dev", "/srv");
  const c = url("https://c.example/");
  const m = memo("てじゅん");
  const full = Array.from({ length: MAX_ITEMS }, (_, i) =>
    url(`https://full.example/${i}`),
  );
  const refused = { error: expect.stringMatching(/./) };

  describe("入力欄に打ったものから作る", () => {
    it("/ か ~ で始まればパス、ほかは URL。前後の空白だけを除き、題は打ったまま（正しい形かを確かめ、直すのは native 側）", () => {
      for (const [text, item] of [
        [" https://example.com/ ", url("https://example.com/", " Docs ")],
        ["work", url("work", " Docs ")],
        [" /srv ", dir("dev", "/srv", " Docs ")],
        ["~/work", dir("dev", "~/work", " Docs ")],
        ["~root", dir("dev", "~root", " Docs ")],
      ] as const)
        expect(itemFromEntry(text, " Docs ", "dev")).toStrictEqual({ item });
    });

    it("空のもの・マシンの無いパスは、理由を返す", () => {
      expect(itemFromEntry("  ", "", "m")).toStrictEqual(refused);
      expect(itemFromEntry("/srv", "", undefined)).toStrictEqual(refused);
    });
  });

  describe("足す・直す・消す", () => {
    it("足したものは一番下に入る。同じものは足さずに、題を書き換える。同じパスでも、マシンが違えば別のもの", () => {
      const other = dir("@local", "/srv");
      expect(addItem([a], b)).toStrictEqual({ list: [a, b] });
      expect(addItem([a, b], other)).toStrictEqual({ list: [a, b, other] });
      const titled = url("https://a.example/", "New");
      expect(addItem([a, b], titled)).toStrictEqual({ list: [titled, b] });
    });

    it("上限を超えるなら、足さずに理由を返す（古いものを黙って捨てない）。同じものの題の書き換えと、直すのは、上限でもできる", () => {
      expect(addItem(full, c)).toStrictEqual(refused);
      expect(addItem(full, { ...full[0]!, title: "t" })).toHaveProperty("list");
      expect(replaceItem(full, full[3]!, c)).toHaveProperty("list");
    });

    it("直すと、同じ場所で置き換わる", () => {
      const next = dir("dev", "/srv2", "S");
      expect(replaceItem([a, b, c], b, next)).toStrictEqual({
        list: [a, next, c],
      });
      const titled = url("https://a.example/", "B");
      expect(replaceItem([a, b], a, titled)).toStrictEqual({
        list: [titled, b],
      });
      expect(replaceItem([a, m], m, { ...m, title: "x" })).toStrictEqual({
        list: [a, { ...m, title: "x" }],
      });
    });

    it.each([
      ["ほかの項目と同じものになる", a, url("https://c.example/", "x")],
      [
        "直す項目がもう無い",
        url("https://gone.example/"),
        url("https://z.example/"),
      ],
      // メモのファイルが、一覧から辿れないまま残るため
      ["メモを、ほかのものにする", m, url("https://z.example/")],
      ["ほかのものを、メモにする", a, m],
      ["メモを、別のメモにする", m, memo("", "mfedcba9876543210")],
    ])("直せない：%s", (_, old, next) => {
      expect(replaceItem([a, b, c, m], old, next)).toStrictEqual(refused);
    });

    it("消すのは、同じものだけ（題は見ない）", () => {
      expect(removeItem([a, b], url("https://a.example/"))).toStrictEqual([b]);
      expect(removeItem([a, b], dir("other", "/srv"))).toStrictEqual([a, b]);
    });
  });

  describe("題", () => {
    const page: ContextItem = {
      kind: "url",
      url: "https://a.example/",
      title: "Docs",
      titleFrom: "page",
    };

    it("題だけを直しても、ほかは変わらない。題は打ったまま（正しい形に直すのは native 側）", () => {
      for (const item of [a, b, m])
        expect(retitled(item, "  手順 ")).toStrictEqual({
          item: { ...item, title: "  手順 " },
        });
    });

    it("ページから取った題の印は、題を変えずに直すと残り、題を変えるか外すと外れる", () => {
      expect(retitled(page, "Docs")).toStrictEqual({ item: page });
      expect(retitled(page, "Mine")).toStrictEqual({
        item: url("https://a.example/", "Mine"),
      });
      const moved = url("https://b.example/", "Docs");
      expect(keepTitleFrom(page, moved)).toStrictEqual({
        ...moved,
        titleFrom: "page",
      });
      expect(keepTitleFrom(page, c)).toStrictEqual(c);
      expect(keepTitleFrom(a, a)).toStrictEqual(a);
      expect(untitled(page)).toStrictEqual(url("https://a.example/"));
      expect(untitled(dir("dev", "/srv", "S"))).toStrictEqual(b);
    });

    it("一覧に出すのは、URL かパス。メモは題（無ければ「題の無いメモ」）", () => {
      expect([a, b, m, memo()].map(itemText)).toStrictEqual([
        "https://a.example/",
        "/srv",
        "てじゅん",
        "Untitled memo",
      ]);
    });
  });
}
