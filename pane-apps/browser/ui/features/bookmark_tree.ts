// 手元の Firefox のブックマーク（#543・#275）を、Firefox と同じフォルダの入れ子で出すための木と行。
// DOM も Tauri も使わない。
// native 側（pane-apps/browser/native/src/bookmarks.rs の FirefoxNode）が、根のフォルダ（ブックマークツールバー・ブックマークメニュー・他のブックマーク・
// モバイルのブックマーク）を、Firefox と同じ入れ子と並びのまま返す。一覧のダイアログ（bookmark_dialog.tsx）と新しいタブのページ（new_tab_page.tsx）は、
// 開け閉めの状態から「いま見える行」を bookmarkRows で作り、その行の上で選びを動かす。

import { T, type Key } from "../i18n/index.ts";
import { filterBookmarks, type Bookmark } from "./bookmarks.ts";

/** Firefox のブックマークの木の節。 */
export type FirefoxNode =
  | { kind: "folder"; name: string; children: FirefoxNode[] }
  | { kind: "bookmark"; bookmark: Bookmark };

/** 一覧の 1 行。key は、根から数えた番号の道（`0/2/1`。同じ名前のフォルダがあっても区別できる）。 */
export type BookmarkRow =
  | { kind: "folder"; key: string; name: string; depth: number; open: boolean }
  | { kind: "bookmark"; bookmark: Bookmark; depth: number };

/** 木の深さの上限（native 側の MAX_DEPTH と同じ。形の違うものが深くても、たどりきれるように） */
const MAX_DEPTH = 32;

/** 根のフォルダの名前の鍵（places.sqlite の根の題は `toolbar` などの内部名なので、native 側が渡す root から引く） */
const ROOT_NAMES: Record<string, Key> = {
  toolbar: "bookmarks.root.toolbar",
  menu: "bookmarks.root.menu",
  unfiled: "bookmarks.root.unfiled",
  mobile: "bookmarks.root.mobile",
};

function nodeFromLoaded(v: unknown, depth: number): FirefoxNode | undefined {
  if (typeof v !== "object" || v === null || depth > MAX_DEPTH) return;
  const n = v as Record<string, unknown>;
  if (n.type === "url") {
    if (typeof n.url !== "string") return;
    return {
      kind: "bookmark",
      bookmark: {
        url: n.url,
        title: typeof n.title === "string" ? n.title : "",
        source: "firefox",
      },
    };
  }
  if (n.type === "folder") {
    const children = Array.isArray(n.children)
      ? (n.children as unknown[]).flatMap(
          (c) => nodeFromLoaded(c, depth + 1) ?? [],
        )
      : [];
    const root =
      depth === 0 &&
      typeof n.root === "string" &&
      Object.hasOwn(ROOT_NAMES, n.root)
        ? ROOT_NAMES[n.root]
        : undefined;
    return {
      kind: "folder",
      name: root ? T(root) : typeof n.name === "string" ? n.name : "",
      children,
    };
  }
}

/** native 側が読んだ Firefox のブックマーク（`{ roots, problem }` の形）の、根のフォルダ。形の違うものは捨てる。 */
export function firefoxTreeFromLoaded(v: unknown): FirefoxNode[] {
  const roots =
    typeof v === "object" && v !== null
      ? (v as { roots?: unknown }).roots
      : undefined;
  if (!Array.isArray(roots)) return [];
  return (roots as unknown[]).flatMap((r) => nodeFromLoaded(r, 0) ?? []);
}

/** Firefox のブックマークを読めなかった理由（#265）。native 側の `FirefoxProblem`。 */
export type FirefoxProblem = {
  path: string;
  reason: string;
  needsPermission: boolean;
};

/** native 側が返した Firefox のブックマークの読み込みから、読めなかった理由を取り出す。無い・形が違うときは undefined。 */
export function firefoxProblemFromLoaded(
  v: unknown,
): FirefoxProblem | undefined {
  if (typeof v !== "object" || v === null || !("problem" in v)) return;
  const p = (v as { problem: unknown }).problem;
  if (typeof p !== "object" || p === null) return;
  const { path, reason, needsPermission } = p as Record<string, unknown>;
  if (typeof path !== "string" || typeof reason !== "string") return;
  return { path, reason, needsPermission: needsPermission === true };
}

/** 同じ理由を何度も知らせないための印（読もうとしたファイルと理由が同じなら同じ）。 */
export function firefoxProblemKey(p: FirefoxProblem): string {
  return `${p.path}\n${p.reason}\n${p.needsPermission}`;
}

/** 木にあるブックマークの数。 */
export function countFirefox(nodes: readonly FirefoxNode[]): number {
  let n = 0;
  for (const x of nodes)
    n += x.kind === "bookmark" ? 1 : countFirefox(x.children);
  return n;
}

/**
 * いま見える行。kisui-terminal 自身のブックマークが先（平ら。深さ 0）、そのあとに Firefox の木。
 * フォルダは、根だけ最初から開いていて、flipped に入っている key のものは逆（開いていれば閉じ、閉じていれば開く）。
 * Firefox のブックマークのうち、自身のものと同じ URL のものは出さない（同じ URL は自身のものを残す。#239 からの決まり）。
 * 絞り込む（query が空でない）ときは、題か URL が当たったブックマークと、それが入っているフォルダ（すべて開いた状態）だけを出す。
 */
export function bookmarkRows(
  own: readonly Bookmark[] | undefined,
  firefox: readonly FirefoxNode[] | undefined,
  flipped: ReadonlySet<string>,
  query: string,
): BookmarkRow[] {
  const rows: BookmarkRow[] = filterBookmarks(own ?? [], query).map((b) => ({
    kind: "bookmark",
    bookmark: b,
    depth: 0,
  }));
  const ownUrls = new Set((own ?? []).map((b) => b.url));
  const filtering = query.trim() !== "";
  // 絞り込みに当たる URL の集まり（木のブックマークだけを filterBookmarks に通す）
  const hits = filtering
    ? new Set(
        filterBookmarks(
          leaves(firefox ?? []).filter((b) => !ownUrls.has(b.url)),
          query,
        ),
      )
    : undefined;
  function walk(nodes: readonly FirefoxNode[], depth: number, path: string) {
    nodes.forEach((n, i) => {
      if (n.kind === "bookmark") {
        if (ownUrls.has(n.bookmark.url)) return;
        if (hits && !hits.has(n.bookmark)) return;
        rows.push({ kind: "bookmark", bookmark: n.bookmark, depth });
        return;
      }
      const key = path === "" ? String(i) : `${path}/${i}`;
      const at = rows.length;
      // 子は、親の行の後ろに足す
      const open = filtering || (depth === 0) !== flipped.has(key);
      rows.push({ kind: "folder", key, name: n.name, depth, open });
      if (open) {
        walk(n.children, depth + 1, key);
      }
      // 子の行が 1 つも足されなかった開いたフォルダは外す（絞り込みで当たるものが無い・根の中身がすべて自身のものと同じ URL）。
      // 根は、中が空なら閉じていても出さない（モバイルのブックマークが無い、など）
      if (
        (open && rows.length === at + 1 && (filtering || depth === 0)) ||
        (!filtering && depth === 0 && n.children.length === 0)
      )
        rows.pop();
    });
  }
  walk(firefox ?? [], 0, "");
  return rows;
}

function leaves(nodes: readonly FirefoxNode[]): Bookmark[] {
  return nodes.flatMap((n) =>
    n.kind === "bookmark" ? [n.bookmark] : leaves(n.children),
  );
}

/** key のフォルダの開け閉めを逆にした flipped を返す（渡したものは変えない）。 */
export function toggleFolder(
  flipped: ReadonlySet<string>,
  key: string,
): Set<string> {
  const next = new Set(flipped);
  if (!next.delete(key)) next.add(key);
  return next;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const url = (title: string) => ({
    type: "url",
    url: `https://${title.toLowerCase()}.example/`,
    title,
  });
  const folder = (name: string, ...children: unknown[]) => ({
    type: "folder",
    name,
    children,
  });
  // Firefox のファイルと同じ形（フォルダとブックマークが混ざった並び）
  const roots = [
    folder(
      "Bar",
      url("Alpha"),
      folder("Dev", url("Beta"), folder("Deep", url("Delta"))),
      url("Gamma"),
    ),
    folder("Other", url("Epsilon")),
    folder("Mobile"),
  ];
  const own = (title: string, site: string): Bookmark => ({
    url: `https://${site}.example/`,
    title,
  });

  /** 見える行を、字下げした名前の並びにする（開いているフォルダは v、閉じているのは >）。 */
  const rows = (
    mine?: Bookmark[],
    { flipped = [] as string[], query = "" } = {},
  ) =>
    bookmarkRows(
      mine,
      firefoxTreeFromLoaded({ roots }),
      new Set(flipped),
      query,
    ).map(
      (r) =>
        "-".repeat(r.depth) +
        (r.kind === "folder"
          ? `${r.open ? "v" : ">"}${r.name}`
          : r.bookmark.title),
    );

  describe("firefoxTreeFromLoaded（native 側が返した Firefox のブックマーク。#275・#543）", () => {
    it("入れ子と並びのまま読み、形の違うものは捨てる", () => {
      expect(
        firefoxTreeFromLoaded({
          roots: [
            folder("Bar", url("A"), { type: "url" }, folder("Sub")),
            null,
            1,
            { type: "url" },
          ],
        }),
      ).toStrictEqual([
        {
          kind: "folder",
          name: "Bar",
          children: [
            {
              kind: "bookmark",
              bookmark: {
                url: "https://a.example/",
                title: "A",
                source: "firefox",
              },
            },
            { kind: "folder", name: "Sub", children: [] },
          ],
        },
      ]);
      expect(firefoxTreeFromLoaded("x")).toStrictEqual([]);
      expect(countFirefox(firefoxTreeFromLoaded({ roots }))).toBe(5);
    });

    it.each([
      ["toolbar", "Bookmarks Toolbar"],
      ["menu", T("bookmarks.root.menu")],
      ["unfiled", T("bookmarks.root.unfiled")],
      ["mobile", T("bookmarks.root.mobile")],
      // 分からない root は、native 側の名前のまま
      ["tags", "raw"],
      ["toString", "raw"],
    ])(
      "根のフォルダは、Firefox の内部名 %s から名前を引く（#543）",
      (root, name) => {
        const sub = { ...folder("Sub"), root: "menu" }; // 根でないフォルダは root を見ない
        expect(
          firefoxTreeFromLoaded({ roots: [{ ...folder("raw", sub), root }] }),
        ).toMatchObject([{ name, children: [{ name: "Sub" }] }]);
      },
    );
  });

  describe("firefoxProblemFromLoaded（Firefox のブックマークを読めなかった理由。#265）", () => {
    it("理由があれば取り出す。無い・形が違えば undefined", () => {
      const problem = {
        path: "/h/Bookmarks",
        reason: "Operation not permitted (os error 1)",
        needsPermission: true,
      };
      expect(firefoxProblemFromLoaded({ roots: [], problem })).toStrictEqual(
        problem,
      );
      for (const none of [
        { roots, problem: null },
        { problem: { path: 1 } },
        [],
      ])
        expect(firefoxProblemFromLoaded(none)).toBeUndefined();
      // 同じ理由を何度も知らせないための印は、理由が違えば違う
      expect(firefoxProblemKey({ ...problem })).toBe(
        firefoxProblemKey(problem),
      );
      expect(firefoxProblemKey({ ...problem, reason: "x" })).not.toBe(
        firefoxProblemKey(problem),
      );
    });
  });

  describe("bookmarkRows（いま見える行）", () => {
    it("根は開き、その下のフォルダは閉じている。空の根は出さない", () => {
      expect(rows()).toStrictEqual([
        "vBar",
        "-Alpha",
        "->Dev",
        "-Gamma",
        "vOther",
        "-Epsilon",
      ]);
    });

    it("開け閉めを逆にする（根も、入れ子の中も）", () => {
      expect(rows(undefined, { flipped: ["0/1", "1"] })).toStrictEqual([
        "vBar",
        "-Alpha",
        "-vDev",
        "--Beta",
        "-->Deep",
        "-Gamma",
        ">Other",
      ]);
      const once = toggleFolder(new Set(), "0/1");
      expect([...once]).toStrictEqual(["0/1"]);
      expect([...toggleFolder(once, "0/1")]).toStrictEqual([]);
    });

    it("自身のブックマークが先に平らに並び、同じ URL の Firefox のもの（と、それで空になった根）は出さない", () => {
      expect(
        rows([own("Mine", "alpha"), own("Zed", "z"), own("E", "epsilon")]),
      ).toStrictEqual(["Mine", "Zed", "E", "vBar", "->Dev", "-Gamma"]);
    });

    it("絞り込むと、当たったブックマークと、入っているフォルダ（開いた状態）だけを出す", () => {
      expect(rows(undefined, { query: "delta" })).toStrictEqual([
        "vBar",
        "-vDev",
        "--vDeep",
        "---Delta",
      ]);
      expect(rows(undefined, { query: "nothing" })).toStrictEqual([]);
      expect(rows(undefined, { query: "  " })).toStrictEqual(rows());
    });

    it("読み込み中のものは出ない（自身だけでも出る）", () => {
      const none = new Set<string>();
      expect(bookmarkRows(undefined, undefined, none, "")).toStrictEqual([]);
      const bookmark = own("M", "m");
      expect(bookmarkRows([bookmark], undefined, none, "")).toStrictEqual([
        { kind: "bookmark", bookmark, depth: 0 },
      ]);
    });
  });
}
