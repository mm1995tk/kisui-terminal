// Workspace context（#607）の項目の決まりと、一覧の Dialog のキーの判定。
import { assert, describe, expect, it } from "vitest";
import { readFileSync } from "node:fs";

import type { KeyLike } from "../commands/guiKeys.ts";
import {
  addItem,
  cannotDo,
  contextEntryKey,
  contextKey,
  fixedFrom,
  fromLoaded,
  isShownName,
  itemFromEntry,
  itemFromSeen,
  itemText,
  keepTitleFrom,
  kindOfEntry,
  MAX_ITEMS,
  MAX_MEMO_SHOWN,
  MAX_TITLE,
  memoFromEntry,
  memoOpenFrom,
  memoShownText,
  memoViewKey,
  newMemoId,
  pathProblem,
  removeItem,
  replaceItem,
  retitled,
  tidyFrom,
  titleProblem,
  untitled,
  urlProblem,
  type ContextItem,
  type ContextMachine,
} from "./items.ts";

const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
  key: k,
  ctrlKey: false,
  shiftKey: false,
  altKey: false,
  metaKey: false,
  ...mods,
});

const url = (u: string, title = ""): ContextItem => ({
  kind: "url",
  url: u,
  title,
});
const dir = (machine: string, path: string, title = ""): ContextItem => ({
  kind: "path",
  machine,
  path,
  title,
});
/** native 側が読んだ一覧（ワークスペースの id → 項目）から、画面が受けるもの */
const workspacesOf = (workspaces: unknown) =>
  fromLoaded({ workspaces }).workspaces;

// 3 か所（kisui・native 側・ここ）で同じ答えを出す表（core/contextrule/cases.json）
const CASES = (
  JSON.parse(
    readFileSync(
      new URL("../../../../core/contextrule/cases.json", import.meta.url),
      "utf8",
    ),
  ) as {
    cases: { kind: string; note: string; in: string; ok: boolean }[];
  }
).cases;

describe("正しい形の決まり（kisui・native 側と同じ表で確かめる）", () => {
  it("URL・パス・題・名前のどれも、表のとおりに答える", () => {
    expect(CASES.length > 100).toBeTruthy();
    for (const c of CASES) {
      const ok =
        c.kind === "url"
          ? urlProblem(c.in) === undefined
          : c.kind === "path"
            ? pathProblem(c.in) === undefined
            : c.kind === "title"
              ? titleProblem(c.in) === undefined
              : c.kind === "name"
                ? isShownName(c.in)
                : expect.unreachable(`kind ${c.kind}`);
      expect(ok, `${c.kind}: ${c.note}: ${JSON.stringify(c.in)}`).toBe(c.ok);
    }
  });

  it("URL は、ASCII の見える字だけで、小文字の http:// か https:// で始まる", () => {
    for (const u of ["https://example.com/", "http://localhost:3000/a?b=1#c"])
      expect(urlProblem(u), u).toBeUndefined();
    for (const u of [
      "javascript:alert(1)",
      "file:///etc/passwd",
      "example.com",
      "https://",
      "HTTPS://example.com/",
      "https://user:pw@example.com/",
      "https://例え.テスト/",
      "https://example.com/a b",
      "https://example.com/\n",
      `https://example.com/${"x".repeat(4096)}`,
      "",
    ])
      expect(urlProblem(u), u).toBeDefined();
  });

  it("パスは、絶対パスか ~・~/… で、許す字と 1 つずつの空白だけ", () => {
    for (const p of ["/", "/srv/data", "~", "~/work/a b", "/日本語/パス"])
      expect(pathProblem(p), p).toBeUndefined();
    for (const p of [
      "work",
      "./work",
      "~root",
      "~root/work",
      "/a\nb",
      "/a  b",
      "/a ",
      "/a\u200bb",
      `/${"x".repeat(4096)}`,
    ])
      expect(pathProblem(p), JSON.stringify(p)).toBeDefined();
  });

  it("題は、許す字と 1 つずつの空白だけで、長さに上限がある（空の題は正しい形）", () => {
    for (const t of [
      "",
      "設計の資料",
      "a b",
      "👩\u200d💻 の資料",
      "❤\ufe0f",
      "あ".repeat(MAX_TITLE),
    ])
      expect(titleProblem(t), JSON.stringify(t)).toBeUndefined();
    for (const t of [
      "あ".repeat(MAX_TITLE + 1),
      "a\tb",
      " a",
      "a ",
      "a  b",
      "a\u3000b",
      "a\u202eb",
      "a\u200bb",
      "\ufe0fa",
      "a\u3164b",
      "a\u2800b",
    ])
      expect(titleProblem(t), JSON.stringify(t)).toBeDefined();
  });

  it("名前（Machine・Terminal tab・ワークスペース）は、題と同じ字と空白の決まり", () => {
    for (const n of ["", "dev", "my box", "開発機"])
      expect(isShownName(n), JSON.stringify(n)).toBeTruthy();
    for (const n of ["a\u202eb", "a\nb", " a", "a\u200b", "x".repeat(1025)])
      expect(!isShownName(n), JSON.stringify(n)).toBeTruthy();
  });
});

describe("native 側が項目を直した答えを読む", () => {
  it("直した項目は、ここの判定にも通ったものだけを受ける", () => {
    const a = url("https://a.example/", "A");
    expect(fixedFrom({ item: a })).toStrictEqual({ item: a });
    expect(fixedFrom({ item: dir("dev", "/srv", "S") })).toStrictEqual({
      item: dir("dev", "/srv", "S"),
    });
    for (const bad of [
      url("https://a.example/a b"),
      url("https://a.example/", "a  b"),
      dir("dev", "srv"),
      dir("", "/srv"),
      dir("a\u202eb", "/srv"),
    ])
      expect(
        "error" in fixedFrom({ item: bad }),
        JSON.stringify(bad),
      ).toBeTruthy();
  });

  it("直せなかった理由と、形の違う答えは、理由にする", () => {
    for (const v of [
      { field: "url", problem: "userinfo" },
      { field: "title", problem: "chars" },
      { field: "x", problem: "y" },
      { item: { kind: "x" } },
      {},
      null,
      "x",
    ]) {
      const r = fixedFrom(v);
      expect("error" in r && r.error !== "", JSON.stringify(v)).toBeTruthy();
    }
    const a = fixedFrom({ field: "url", problem: "userinfo" });
    const b = fixedFrom({ field: "url", problem: "chars" });
    expect("error" in a && "error" in b && a.error !== b.error).toBeTruthy();
  });
});

describe("native 側が片付けた数を読む", () => {
  it("数と、控えのファイルの場所を読む。形の違うものは 0", () => {
    expect(
      tidyFrom({ fixed: 1, dropped: 2, untitled: 3, droppedFile: "/d.json" }),
    ).toStrictEqual({
      fixed: 1,
      dropped: 2,
      untitled: 3,
      droppedFile: "/d.json",
    });
    for (const v of [undefined, null, "x", { fixed: -1, dropped: "2" }])
      expect(tidyFrom(v)).toStrictEqual({
        fixed: 0,
        dropped: 0,
        untitled: 0,
        droppedFile: undefined,
      });
  });
});

describe("入力欄に打ったものから項目を作る", () => {
  it("/ か ~ で始まればパス、ほかは URL として確かめる", () => {
    expect(kindOfEntry(" /srv ")).toBe("path");
    expect(kindOfEntry("~/work")).toBe("path");
    expect(kindOfEntry("~root")).toBe("path");
    expect(kindOfEntry("https://example.com/")).toBe("url");
    expect(kindOfEntry("work")).toBe("url");
  });

  it("URL かパスの前後の空白を除いて、項目にする。題は打ったまま（正しい形に直すのは native 側）", () => {
    expect(
      itemFromEntry(" https://example.com/ ", " Docs ", "m"),
    ).toStrictEqual({
      item: url("https://example.com/", " Docs "),
    });
    expect(itemFromEntry("~/work", "", "dev")).toStrictEqual({
      item: dir("dev", "~/work"),
    });
    // 正しい形かは、ここでは確かめない（native 側が確かめ、直せなければ断る）
    expect(itemFromEntry("javascript:alert(1)", "a\nb", "m")).toStrictEqual({
      item: url("javascript:alert(1)", "a\nb"),
    });
  });

  it("空のもの・マシンの無いパスは、理由を返す", () => {
    for (const [text, title, machine] of [
      ["", "", "m"],
      ["  ", "", "m"],
      // パスはマシンが要る
      ["/srv", "", undefined],
    ] as const)
      expect("error" in itemFromEntry(text, title, machine), text).toBeTruthy();
  });
});

describe("足す・消す", () => {
  it("足したものは一番下に入る。同じものは足さずに、題を書き換える", () => {
    const a = url("https://a.example/", "A");
    const b = dir("dev", "/srv");
    let list: ContextItem[] = [];
    for (const item of [a, b]) {
      const r = addItem(list, item);
      assert("list" in r);
      list = r.list;
    }
    expect(list).toStrictEqual([a, b]);
    const again = addItem(list, url("https://a.example/", "New"));
    expect(again).toStrictEqual({
      list: [url("https://a.example/", "New"), b],
    });
    // 同じパスでも、マシンが違えば別のもの
    const other = addItem(list, dir("@local", "/srv"));
    expect("list" in other && other.list.length === 3).toBeTruthy();
  });

  it("上限を超えるなら、足さずに理由を返す（古いものを黙って捨てない）", () => {
    const full = Array.from({ length: MAX_ITEMS }, (_, i) =>
      url(`https://a.example/${i}`),
    );
    expect("error" in addItem(full, url("https://b.example/"))).toBeTruthy();
    // 同じものの題の書き換えは、上限でもできる
    expect(
      "list" in addItem(full, url("https://a.example/0", "t")),
    ).toBeTruthy();
  });

  it("消すのは、同じものだけ", () => {
    const a = url("https://a.example/", "A");
    const b = dir("dev", "/srv");
    expect(removeItem([a, b], url("https://a.example/"))).toStrictEqual([b]);
    expect(removeItem([a, b], dir("other", "/srv"))).toStrictEqual([a, b]);
    expect(itemText(a)).toBe("https://a.example/");
    expect(itemText(b)).toBe("/srv");
  });
});

describe("項目を直す（一覧の e）", () => {
  const a = url("https://a.example/", "A");
  const b = dir("dev", "/srv");
  const c = url("https://c.example/");

  it("同じ場所で置き換える（数は変わらない）", () => {
    expect(replaceItem([a, b, c], b, dir("dev", "/srv2", "S"))).toStrictEqual({
      list: [a, dir("dev", "/srv2", "S"), c],
    });
    // 題だけを替える（同じものを指す）
    expect(
      replaceItem([a, b], a, url("https://a.example/", "B")),
    ).toStrictEqual({
      list: [url("https://a.example/", "B"), b],
    });
  });

  it("ほかの項目と同じものになるなら、置き換えない", () => {
    const r = replaceItem([a, b, c], a, url("https://c.example/", "x"));
    expect("error" in r).toBeTruthy();
  });

  it("直す項目がもう無ければ、置き換えない（足しもしない）", () => {
    const r = replaceItem([b], a, url("https://z.example/"));
    expect("error" in r).toBeTruthy();
  });

  it("メモは、同じメモ（同じ id）にだけ置き換える", () => {
    const m: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "",
    };
    expect("list" in replaceItem([a, m], m, { ...m, title: "x" })).toBeTruthy();
    expect(
      "error" in replaceItem([a, m], m, url("https://z.example/")),
    ).toBeTruthy();
    expect("error" in replaceItem([a, m], a, m)).toBeTruthy();
    expect(
      "error" in replaceItem([a, m], m, { ...m, id: "mfedcba9876543210" }),
    ).toBeTruthy();
  });

  it("上限まであっても直せる", () => {
    const full = Array.from({ length: MAX_ITEMS }, (_, i) =>
      url(`https://a.example/${i}`),
    );
    const r = replaceItem(full, full[3]!, url("https://b.example/"));
    expect("list" in r && r.list.length === MAX_ITEMS).toBeTruthy();
  });

  it("題を直す（e）。題は打ったまま（正しい形に直すのは native 側）。どの種類も、題のほかは変えない", () => {
    const memo: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "てじゅん",
    };
    expect(retitled(memo, "  手順 ")).toStrictEqual({
      item: { ...memo, title: "  手順 " },
    });
    expect(retitled(b, "")).toStrictEqual({ item: b });
    expect(retitled(a, "B")).toStrictEqual({ item: { ...a, title: "B" } });
  });
});

describe("native 側が読んだものの形を確かめる", () => {
  const none = { fixed: 0, dropped: 0, untitled: 0, droppedFile: undefined };

  it("形の違うもの・同じものの 2 つ目は捨てる", () => {
    expect(
      workspacesOf({
        g0123456789: [
          { kind: "url", url: "https://a.example/", title: "A" },
          { kind: "url", url: "https://a.example/", title: "again" },
          { kind: "path", machine: "dev", path: "~/work" },
          { kind: "memo", text: "x" },
          { kind: "url" },
          { kind: "path", path: "/srv" },
          "text",
          null,
        ],
        gabcdefghij: "not a list",
        gzzzzzzzzzz: [],
      }),
    ).toStrictEqual({
      g0123456789: [url("https://a.example/", "A"), dir("dev", "~/work")],
    });
    for (const v of [undefined, null, "x", 1, []]) {
      expect(workspacesOf(v)).toStrictEqual({});
      expect(fromLoaded(v)).toStrictEqual({
        workspaces: {},
        tidy: none,
        pending: false,
      });
    }
  });

  it("片付けた数と、片付けたものをまだ書けていないかを読む", () => {
    expect(
      fromLoaded({
        workspaces: { g0123456789: [url("https://a.example/")] },
        fixed: 1,
        dropped: 2,
        untitled: 3,
        droppedFile: "/d.json",
        pending: true,
      }),
    ).toStrictEqual({
      workspaces: { g0123456789: [url("https://a.example/")] },
      tidy: { fixed: 1, dropped: 2, untitled: 3, droppedFile: "/d.json" },
      pending: true,
    });
    expect(fromLoaded({ workspaces: {}, pending: "yes" }).pending).toBe(false);
  });
});

describe("今できない操作と、その理由", () => {
  const up: ContextMachine = {
    label: "dev",
    connected: true,
    canOpenDir: true,
    canOpenPane: true,
  };
  const machines: Record<string, ContextMachine> = {
    dev: up,
    other: { ...up, label: "other" },
    down: { ...up, label: "down", connected: false },
    old: { ...up, label: "old", canOpenDir: false, canOpenPane: false },
    // フォルダを決めたタブは作れるが、フォルダを決めたペインは足せない kisui serve
    noPane: { ...up, label: "noPane", canOpenPane: false },
  };
  const of = (t: string) => machines[t];

  it("URL は、どの操作もできる", () => {
    for (const a of ["open", "external", "copy", "remove"] as const)
      expect(cannotDo(url("https://a.example/"), a, of), a).toBeNull();
  });

  it("別の Window（window）に開けるのは URL だけ（#617）", () => {
    expect(cannotDo(url("https://a.example/"), "window", of)).toBeNull();
    for (const m of ["dev", "down"])
      expect(cannotDo(dir(m, "/srv"), "window", of), m).not.toBeNull();
  });

  it("パスは、OS のブラウザでは開けない。コピーと消すのは、いつでもできる", () => {
    for (const m of ["dev", "down", "old", "gone"]) {
      expect(cannotDo(dir(m, "/srv"), "external", of), m).not.toBeNull();
      expect(cannotDo(dir(m, "/srv"), "copy", of), m).toBeNull();
      expect(cannotDo(dir(m, "/srv"), "remove", of), m).toBeNull();
    }
  });

  it("パスを開けるのは、マシンが一覧にあり、つながっていて、kisui serve が古くないときだけ", () => {
    expect(cannotDo(dir("dev", "/srv"), "open", of)).toBeNull();
    // 今のマシンの一覧に無い・つながっていない・古い kisui serve（黙って別のフォルダで始めるので、開かない）
    for (const m of ["gone", "down", "old"])
      expect(cannotDo(dir(m, "/srv"), "open", of), m).not.toBeNull();
    // フォルダを決めたペインを足せない kisui serve でも、新しいタブでは開ける
    expect(cannotDo(dir("noPane", "/srv"), "open", of)).toBeNull();
  });

  it("パスを今のタブのペインで開けるのは、出している Terminal tab と同じマシンのパスで、つながっていて、kisui serve が古くないときだけ（#610）", () => {
    expect(cannotDo(dir("dev", "/srv"), "pane", of, "dev")).toBeNull();
    // 違うマシンのパス（1 つのタブに 1 つのマシン）。理由に、両方のマシンの名前を出す
    const why = cannotDo(dir("other", "/srv"), "pane", of, "dev");
    expect(why ?? "").toMatch(/other/);
    expect(why ?? "").toMatch(/dev/);
    // Terminal tab を出していない（Browser tab・Database tab を出している・タブが無い）
    expect(cannotDo(dir("dev", "/srv"), "pane", of, undefined)).not.toBeNull();
    expect(cannotDo(dir("dev", "/srv"), "pane", of)).not.toBeNull();
    // 同じマシンでも、一覧に無い・つながっていない・古い kisui serve
    for (const m of ["gone", "down", "old", "noPane"])
      expect(cannotDo(dir(m, "/srv"), "pane", of, m), m).not.toBeNull();
    // URL は、ペインでは開けない
    expect(
      cannotDo(url("https://a.example/"), "pane", of, "dev"),
    ).not.toBeNull();
  });
});

describe("一覧の Dialog のキー", () => {
  it("選ぶ・開く・OS のブラウザで開く・コピー・足す・消す・キーの一覧", () => {
    expect(contextKey(key("j"))).toStrictEqual({ kind: "move", to: "next" });
    expect(contextKey(key("ArrowUp"))).toStrictEqual({
      kind: "move",
      to: "prev",
    });
    expect(contextKey(key("G", { shiftKey: true }))).toStrictEqual({
      kind: "move",
      to: "last",
    });
    expect(contextKey(key("k", { ctrlKey: true }))).toStrictEqual({
      kind: "move",
      to: "prev",
    });
    expect(contextKey(key("Enter"))).toStrictEqual({
      kind: "action",
      action: "open",
    });
    expect(contextKey(key("o"))).toStrictEqual({
      kind: "action",
      action: "external",
    });
    expect(contextKey(key("p"))).toStrictEqual({
      kind: "action",
      action: "pane",
    });
    expect(contextKey(key("y"))).toStrictEqual({
      kind: "action",
      action: "copy",
    });
    expect(contextKey(key("d"))).toStrictEqual({
      kind: "action",
      action: "remove",
    });
    expect(contextKey(key("a"))).toStrictEqual({ kind: "add" });
    expect(contextKey(key("A"))).toStrictEqual(null);
    expect(contextKey(key("?", { shiftKey: true }))).toStrictEqual({
      kind: "help",
    });
  });

  it("修飾キーを重ねたもの・変換の確定の Enter は受けない", () => {
    expect(contextKey(key("Enter", { shiftKey: true }))).toBeNull();
    expect(contextKey(key("Enter", { metaKey: true }))).toBeNull();
    expect(contextKey(key("d", { ctrlKey: true }))).toBeNull();
    expect(contextKey(key("y", { altKey: true }))).toBeNull();
    expect(contextKey(key("Enter", { isComposing: true }))).toBeNull();
    expect(contextKey(key("Enter", { keyCode: 229 }))).toBeNull();
    expect(contextKey(key("x"))).toBeNull();
  });

  it("足す入力欄は、修飾キーの無い Enter（変換の確定ではないもの）で登録する", () => {
    expect(contextEntryKey(key("Enter"))).toBe("submit");
    expect(contextEntryKey(key("Enter", { isComposing: true }))).toBeNull();
    expect(contextEntryKey(key("Enter", { keyCode: 229 }))).toBeNull();
    expect(contextEntryKey(key("Enter", { shiftKey: true }))).toBeNull();
    expect(contextEntryKey(key("a"))).toBeNull();
  });
});

describe("今見ているものから作る項目（入力せずに登録する。#610）", () => {
  const page = (u: string, title = "", incognito = false) =>
    ({ kind: "page", url: u, title, incognito }) as const;
  const pane = (machine: string, cwd: string) =>
    ({ kind: "pane", machine, cwd }) as const;

  it("ページの URL と題を、そのまま項目にし、題にはページから取った印を付ける", () => {
    expect(
      itemFromSeen(page("https://example.com/a?b=1", "Docs")),
    ).toStrictEqual({
      item: {
        kind: "url",
        url: "https://example.com/a?b=1",
        title: "Docs",
        titleFrom: "page",
      },
    });
    // 題の無いページには、印を付けない
    expect(itemFromSeen(page("https://example.com/", "  "))).toStrictEqual({
      item: url("https://example.com/"),
    });
  });

  it("ページから取った題の印は、題を変えずに直すと残り、題を変えると外れる", () => {
    const seen: ContextItem = {
      kind: "url",
      url: "https://example.com/",
      title: "Docs",
      titleFrom: "page",
    };
    // 一覧の e（URL かパス・題を入力欄で直す）
    expect(
      keepTitleFrom(seen, url("https://example.com/b", "Docs")),
    ).toStrictEqual({ ...seen, url: "https://example.com/b" });
    expect(
      keepTitleFrom(seen, url("https://example.com/", "Mine")),
    ).toStrictEqual(url("https://example.com/", "Mine"));
    expect(keepTitleFrom(seen, url("https://example.com/"))).toStrictEqual(
      url("https://example.com/"),
    );
    // 印の無い項目は、そのまま
    expect(
      keepTitleFrom(
        url("https://a.example/", "A"),
        url("https://a.example/", "A"),
      ),
    ).toStrictEqual(url("https://a.example/", "A"));
    // 題だけを直す
    expect(retitled(seen, "Docs")).toStrictEqual({ item: seen });
    expect(retitled(seen, "Mine")).toStrictEqual({
      item: url("https://example.com/", "Mine"),
    });
  });

  it('native 側が読んだ項目の、ページから取った題の印を受ける（題のある "page" だけ。ほかの印の付いた題は捨てる）', () => {
    expect(
      workspacesOf({
        g0123456789: [
          {
            kind: "url",
            url: "https://a.example/",
            title: "A",
            titleFrom: "page",
          },
          {
            kind: "url",
            url: "https://b.example/",
            title: "B",
            titleFrom: "x",
          },
          {
            kind: "url",
            url: "https://c.example/",
            title: "",
            titleFrom: "page",
          },
        ],
      }),
    ).toStrictEqual({
      g0123456789: [
        {
          kind: "url",
          url: "https://a.example/",
          title: "A",
          titleFrom: "page",
        },
        url("https://b.example/"),
        url("https://c.example/"),
      ],
    });
  });

  it("ページの URL と題は見たまま（正しい形かを確かめ、直すのは native 側）", () => {
    expect(itemFromSeen(page("about:blank", "a\u0007b"))).toStrictEqual({
      item: {
        kind: "url",
        url: "about:blank",
        title: "a\u0007b",
        titleFrom: "page",
      },
    });
  });

  it("まだページを開いていないタブ（URL が空）・シークレットのタブは登録しない", () => {
    expect("error" in itemFromSeen(page("", "New tab"))).toBeTruthy();
    expect(
      "error" in itemFromSeen(page("https://example.com/", "t", true)),
    ).toBeTruthy();
  });

  it("題を外したものは、題の出どころの印も無い", () => {
    expect(
      untitled({
        kind: "url",
        url: "https://example.com/",
        title: "Docs",
        titleFrom: "page",
      }),
    ).toStrictEqual(url("https://example.com/"));
    expect(untitled(dir("dev", "/srv", "S"))).toStrictEqual(dir("dev", "/srv"));
  });

  it("ペインの作業ディレクトリは、マシンと一緒に、題なしで項目にする", () => {
    expect(itemFromSeen(pane("dev", "/srv/app"))).toStrictEqual({
      item: dir("dev", "/srv/app"),
    });
  });

  it("作業ディレクトリは絶対パスだけ（~ で始まる答え・相対パスは登録しない）", () => {
    for (const p of ["", "srv/app", "~", "~/work"])
      expect(
        "error" in itemFromSeen(pane("dev", p)),
        JSON.stringify(p),
      ).toBeTruthy();
  });

  it("マシンが分からなければ登録しない", () => {
    expect("error" in itemFromSeen(pane("", "/srv/app"))).toBeTruthy();
  });
});

describe("メモ（#612）", () => {
  const ID = "m0123456789abcdef";
  const memo: ContextItem = { kind: "memo", id: ID, title: "手順" };
  const none = () => undefined;

  it("id は m と 16 進の 16 字", () => {
    expect(newMemoId((b) => b.map((_, i) => i * 17))).toBe("m0011223344556677");
    expect(newMemoId()).toMatch(/^m[0-9a-f]{16}$/);
    expect(newMemoId()).not.toBe(newMemoId());
  });

  it("題から作る。題は打ったまま（正しい形に直すのは native 側）", () => {
    expect(memoFromEntry("手順", ID)).toStrictEqual({ item: memo });
    expect(memoFromEntry("  手順 ", ID)).toStrictEqual({
      item: { ...memo, title: "  手順 " },
    });
    expect(memoFromEntry("", ID)).toStrictEqual({
      item: { kind: "memo", id: ID, title: "" },
    });
  });

  it("native 側が読んだもののうち、id の形が違うメモは捨てる。同じ id は 1 つ", () => {
    expect(
      workspacesOf({
        g0123456789: [
          { kind: "memo", id: ID, title: "手順" },
          { kind: "memo", id: ID, title: "2 つ目" },
          { kind: "memo", id: "../../etc/passwd" },
          { kind: "memo", id: "M0123456789ABCDEF" },
          { kind: "memo" },
        ],
      }),
    ).toStrictEqual({ g0123456789: [memo] });
  });

  it("メモはプレビュー（Enter）・直す（e）・消す（d）だけ。直す（e）はどの種類にも効く", () => {
    expect(cannotDo(memo, "open", none)).toBeNull();
    expect(cannotDo(memo, "edit", none)).toBeNull();
    expect(cannotDo(memo, "remove", none)).toBeNull();
    for (const a of ["pane", "external", "copy"] as const)
      expect(cannotDo(memo, a, none), a).not.toBeNull();
    for (const a of ["edit", "copy"] as const)
      expect(cannotDo(url("https://a.example/"), a, none), a).toBeNull();
    // マシンが一覧に無いパスも、直せる（開けないものを、直してから開けるように）
    expect(
      cannotDo(
        { kind: "path", machine: "gone", path: "/srv", title: "" },
        "edit",
        none,
      ),
    ).toBeNull();
  });

  it("一覧の e は書く、m はメモを足す。中身を出している間は e だけ", () => {
    expect(contextKey(key("e"))).toStrictEqual({
      kind: "action",
      action: "edit",
    });
    expect(contextKey(key("r"))).toBeNull();
    expect(contextKey(key("m"))).toStrictEqual({ kind: "addMemo" });
    expect(contextKey(key("M"))).toStrictEqual(null);
    expect(contextKey(key("m", { ctrlKey: true }))).toBeNull();
    expect(memoViewKey(key("e"))).toBe("edit");
    expect(memoViewKey(key("e", { metaKey: true }))).toBeNull();
    expect(memoViewKey(key("j"))).toBeNull();
  });

  it("一覧に出すのは題（無ければ「題の無いメモ」）", () => {
    expect(itemText(memo)).toBe("手順");
    expect(itemText({ ...memo, title: "" })).toBe("Untitled memo");
  });

  it("中身は、改行とタブのほかの制御文字と、文字の向きを変える字を落とし、長さを切る", () => {
    expect(
      memoShownText("a\r\nb\rc\td\u0000e\u001b[1mf\u202eg\u2066h"),
    ).toStrictEqual({
      text: "a\nb\nc\tde[1mfgh",
      truncated: false,
    });
    const long = memoShownText("あ".repeat(MAX_MEMO_SHOWN + 5));
    expect(long.truncated).toBe(true);
    expect([...long.text].length).toBe(MAX_MEMO_SHOWN);
  });

  it("native 側の答えは、run（最初の語が絶対パスで、closeOnExit がある）か text だけ", () => {
    expect(memoOpenFrom({ kind: "text", text: "x" })).toStrictEqual({
      kind: "text",
      text: "x",
    });
    expect(
      memoOpenFrom({ kind: "run", argv: ["/bin/sh", "-c"], closeOnExit: true }),
    ).toStrictEqual({
      kind: "run",
      argv: ["/bin/sh", "-c"],
      closeOnExit: true,
    });
    expect(
      memoOpenFrom({ kind: "run", argv: ["/bin/sh"], closeOnExit: false }),
    ).toStrictEqual({ kind: "run", argv: ["/bin/sh"], closeOnExit: false });
    for (const bad of [
      { kind: "run", argv: ["/bin/sh"] },
      { kind: "run", argv: ["/bin/sh"], closeOnExit: "yes" },
      { kind: "run", argv: ["sh"], closeOnExit: true },
      { kind: "run", argv: [] },
      { kind: "run", argv: "/bin/sh" },
      { kind: "text" },
      "x",
      null,
    ])
      expect(memoOpenFrom(bad)).toBeUndefined();
  });
});
