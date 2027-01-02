// 手元の Firefox のブックマーク（#543・#275）を、Firefox と同じフォルダの入れ子で出すための木と行。
// DOM も Tauri も使わない。
// native 側（apps/browser/native/src/bookmarks.rs の FirefoxNode）が、根のフォルダ（ブックマークツールバー・ブックマークメニュー・他のブックマーク・
// モバイルのブックマーク）を、Firefox と同じ入れ子と並びのまま返す。一覧のダイアログ（BookmarkDialog.tsx）と新しいタブのページ（NewTabPage.tsx）は、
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

  const url = (u: string, t: string) => ({ type: "url", url: u, title: t });
  const folder = (name: string, children: unknown[]) => ({
    type: "folder",
    name,
    children,
  });

  // Firefox のファイルと同じ形（フォルダとブックマークが混ざった並び）
  const loaded = {
    roots: [
      folder("Bookmarks bar", [
        url("https://a.example/", "Alpha"),
        folder("Dev", [
          url("https://b.example/", "Beta"),
          folder("Deep", [url("https://d.example/", "Delta")]),
        ]),
        url("https://c.example/", "Gamma"),
      ]),
      folder("Other bookmarks", [url("https://e.example/", "Epsilon")]),
      folder("Mobile bookmarks", []),
    ],
  };

  const label = (r: BookmarkRow) =>
    r.kind === "folder"
      ? `${"-".repeat(r.depth)}${r.open ? "v" : ">"}${r.name}`
      : `${"-".repeat(r.depth)}${r.bookmark.title}`;
  const rows = (
    own: Bookmark[] | undefined,
    flipped: string[] = [],
    query = "",
  ) =>
    bookmarkRows(
      own,
      firefoxTreeFromLoaded(loaded),
      new Set(flipped),
      query,
    ).map(label);

  describe("Firefox のブックマークの木（#275・#543）", () => {
    it("native 側が返した木を、入れ子と並びのまま読み、形の違うものは捨てる", () => {
      const t = firefoxTreeFromLoaded(loaded);
      expect(t.length).toBe(3);
      expect(countFirefox(t)).toBe(5);
      const bar = t[0];
      expect(bar.kind).toBe("folder");
      expect(
        bar.kind === "folder" && bar.children.map((c) => c.kind),
      ).toStrictEqual(["bookmark", "folder", "bookmark"]);
      expect(firefoxTreeFromLoaded("x")).toStrictEqual([]);
      expect(
        firefoxTreeFromLoaded({ roots: [null, 1, { type: "url" }] }),
      ).toStrictEqual([]);
      const b = firefoxTreeFromLoaded({
        roots: [url("https://x.example/", "X")],
      })[0];
      expect(b.kind === "bookmark" && b.bookmark).toStrictEqual({
        url: "https://x.example/",
        title: "X",
        source: "firefox",
      });
    });

    it("根のフォルダは、native 側が渡す root（Firefox の内部名）から名前を引く（#543）", () => {
      const names = firefoxTreeFromLoaded({
        roots: ["toolbar", "menu", "unfiled", "mobile", "tags", "toString"].map(
          (root) => ({
            type: "folder",
            name: root,
            root,
            children: [
              { type: "folder", name: "Sub", root: "menu", children: [] },
            ],
          }),
        ),
      }).map((n) => [
        n.kind === "folder" && n.name,
        n.kind === "folder" &&
          n.children[0].kind === "folder" &&
          n.children[0].name,
      ]);
      // 分からない root は native 側の名前のまま。根でないフォルダは root を見ない
      expect(names).toStrictEqual([
        [T("bookmarks.root.toolbar"), "Sub"],
        [T("bookmarks.root.menu"), "Sub"],
        [T("bookmarks.root.unfiled"), "Sub"],
        [T("bookmarks.root.mobile"), "Sub"],
        ["tags", "Sub"],
        ["toString", "Sub"],
      ]);
      expect(T("bookmarks.root.toolbar")).toBe("Bookmarks Toolbar");
    });

    it("根は開き、その下のフォルダは閉じている。空の根は出さない", () => {
      expect(rows(undefined)).toStrictEqual([
        "vBookmarks bar",
        "-Alpha",
        "->Dev",
        "-Gamma",
        "vOther bookmarks",
        "-Epsilon",
      ]);
    });

    it("開け閉めを逆にする（根も、入れ子の中も）", () => {
      expect(rows(undefined, ["0/1"])).toStrictEqual([
        "vBookmarks bar",
        "-Alpha",
        "-vDev",
        "--Beta",
        "-->Deep",
        "-Gamma",
        "vOther bookmarks",
        "-Epsilon",
      ]);
      expect(rows(undefined, ["0", "1"])).toStrictEqual([
        ">Bookmarks bar",
        ">Other bookmarks",
      ]);
      const s = toggleFolder(new Set(), "0/1");
      expect([...s]).toStrictEqual(["0/1"]);
      expect([...toggleFolder(s, "0/1")]).toStrictEqual([]);
    });

    it("自身のブックマークが先に平らに並び、同じ URL の Firefox のものは出さない", () => {
      const own: Bookmark[] = [
        { url: "https://a.example/", title: "Mine" },
        { url: "https://z.example/", title: "Zed" },
      ];
      expect(rows(own)).toStrictEqual([
        "Mine",
        "Zed",
        "vBookmarks bar",
        "->Dev",
        "-Gamma",
        "vOther bookmarks",
        "-Epsilon",
      ]);
    });

    it("絞り込むと、当たったブックマークと、入っているフォルダ（開いた状態）だけを出す", () => {
      expect(rows(undefined, [], "delta")).toStrictEqual([
        "vBookmarks bar",
        "-vDev",
        "--vDeep",
        "---Delta",
      ]);
      expect(rows(undefined, [], "example")).toStrictEqual(
        rows(undefined, ["0/1", "0/1/1"]),
      );
      expect(rows(undefined, [], "nothing")).toStrictEqual([]);
      expect(rows(undefined, [], "  ")).toStrictEqual(rows(undefined));
    });

    it("根の中身がすべて自身のブックマークと同じ URL なら、その根の見出しも出さない", () => {
      const own: Bookmark[] = [{ url: "https://e.example/", title: "Mine" }];
      expect(rows(own)).toStrictEqual([
        "Mine",
        "vBookmarks bar",
        "-Alpha",
        "->Dev",
        "-Gamma",
      ]);
    });

    it("読み込み中は何も出ない。木だけ・自身だけでも出る", () => {
      expect(bookmarkRows(undefined, undefined, new Set(), "")).toStrictEqual(
        [],
      );
      expect(
        bookmarkRows(
          [{ url: "https://m.example/", title: "M" }],
          undefined,
          new Set(),
          "",
        ).map(label),
      ).toStrictEqual(["M"]);
    });
  });
}
