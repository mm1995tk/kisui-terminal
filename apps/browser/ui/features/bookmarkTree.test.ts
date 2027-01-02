import { describe, expect, it } from "vitest";

import { T } from "../i18n/index.ts";
import type { Bookmark } from "./bookmarks.ts";
import {
  bookmarkRows,
  firefoxTreeFromLoaded,
  countFirefox,
  toggleFolder,
  type BookmarkRow,
} from "./bookmarkTree.ts";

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
  bookmarkRows(own, firefoxTreeFromLoaded(loaded), new Set(flipped), query).map(
    label,
  );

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
    expect(bookmarkRows(undefined, undefined, new Set(), "")).toStrictEqual([]);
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
