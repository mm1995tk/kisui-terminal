// Workspace context（#607）の項目の決まりと、一覧の Dialog のキーの判定。
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

import type { KeyLike } from "../commands/guiKeys.ts";
import {
  addItem,
  cannotDo,
  contextConfirmKey,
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
/** 殻が読んだ一覧（ワークスペースの id → 項目）から、画面が受けるもの */
const workspacesOf = (workspaces: unknown) =>
  fromLoaded({ workspaces }).workspaces;

// 3 か所（kisui・殻・ここ）で同じ答えを出す表（core/contextrule/cases.json）
const CASES = (
  JSON.parse(
    readFileSync(
      new URL("../../../../../core/contextrule/cases.json", import.meta.url),
      "utf8",
    ),
  ) as {
    cases: { kind: string; note: string; in: string; ok: boolean }[];
  }
).cases;

describe("正しい形の決まり（kisui・殻と同じ表で確かめる）", () => {
  it("URL・パス・題・名前のどれも、表のとおりに答える", () => {
    assert.ok(CASES.length > 100);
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
                : assert.fail(`kind ${c.kind}`);
      assert.equal(ok, c.ok, `${c.kind}: ${c.note}: ${JSON.stringify(c.in)}`);
    }
  });

  it("URL は、ASCII の見える字だけで、小文字の http:// か https:// で始まる", () => {
    for (const u of ["https://example.com/", "http://localhost:3000/a?b=1#c"])
      assert.equal(urlProblem(u), undefined, u);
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
      assert.notEqual(urlProblem(u), undefined, u);
  });

  it("パスは、絶対パスか ~・~/… で、許す字と 1 つずつの空白だけ", () => {
    for (const p of ["/", "/srv/data", "~", "~/work/a b", "/日本語/パス"])
      assert.equal(pathProblem(p), undefined, p);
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
      assert.notEqual(pathProblem(p), undefined, JSON.stringify(p));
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
      assert.equal(titleProblem(t), undefined, JSON.stringify(t));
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
      assert.notEqual(titleProblem(t), undefined, JSON.stringify(t));
  });

  it("名前（Machine・Terminal tab・ワークスペース）は、題と同じ字と空白の決まり", () => {
    for (const n of ["", "dev", "my box", "開発機"])
      assert.ok(isShownName(n), JSON.stringify(n));
    for (const n of ["a\u202eb", "a\nb", " a", "a\u200b", "x".repeat(1025)])
      assert.ok(!isShownName(n), JSON.stringify(n));
  });
});

describe("殻が項目を直した答えを読む", () => {
  it("直した項目は、ここの判定にも通ったものだけを受ける", () => {
    const a = url("https://a.example/", "A");
    assert.deepEqual(fixedFrom({ item: a }), { item: a });
    assert.deepEqual(fixedFrom({ item: dir("dev", "/srv", "S") }), {
      item: dir("dev", "/srv", "S"),
    });
    for (const bad of [
      url("https://a.example/a b"),
      url("https://a.example/", "a  b"),
      dir("dev", "srv"),
      dir("", "/srv"),
      dir("a\u202eb", "/srv"),
    ])
      assert.ok("error" in fixedFrom({ item: bad }), JSON.stringify(bad));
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
      assert.ok("error" in r && r.error !== "", JSON.stringify(v));
    }
    const a = fixedFrom({ field: "url", problem: "userinfo" });
    const b = fixedFrom({ field: "url", problem: "chars" });
    assert.ok("error" in a && "error" in b && a.error !== b.error);
  });
});

describe("殻が片付けた数を読む", () => {
  it("数と、控えのファイルの場所を読む。形の違うものは 0", () => {
    assert.deepEqual(
      tidyFrom({ fixed: 1, dropped: 2, untitled: 3, droppedFile: "/d.json" }),
      { fixed: 1, dropped: 2, untitled: 3, droppedFile: "/d.json" },
    );
    for (const v of [undefined, null, "x", { fixed: -1, dropped: "2" }])
      assert.deepEqual(tidyFrom(v), {
        fixed: 0,
        dropped: 0,
        untitled: 0,
        droppedFile: undefined,
      });
  });
});

describe("入力欄に打ったものから項目を作る", () => {
  it("/ か ~ で始まればパス、ほかは URL として確かめる", () => {
    assert.equal(kindOfEntry(" /srv "), "path");
    assert.equal(kindOfEntry("~/work"), "path");
    assert.equal(kindOfEntry("~root"), "path");
    assert.equal(kindOfEntry("https://example.com/"), "url");
    assert.equal(kindOfEntry("work"), "url");
  });

  it("URL かパスの前後の空白を除いて、項目にする。題は打ったまま（正しい形に直すのは殻）", () => {
    assert.deepEqual(itemFromEntry(" https://example.com/ ", " Docs ", "m"), {
      item: url("https://example.com/", " Docs "),
    });
    assert.deepEqual(itemFromEntry("~/work", "", "dev"), {
      item: dir("dev", "~/work"),
    });
    // 正しい形かは、ここでは確かめない（殻が確かめ、直せなければ断る）
    assert.deepEqual(itemFromEntry("javascript:alert(1)", "a\nb", "m"), {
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
      assert.ok("error" in itemFromEntry(text, title, machine), text);
  });
});

describe("足す・消す", () => {
  it("足したものは一番下に入る。同じものは足さずに、題を書き換える", () => {
    const a = url("https://a.example/", "A");
    const b = dir("dev", "/srv");
    let list: ContextItem[] = [];
    for (const item of [a, b]) {
      const r = addItem(list, item);
      assert.ok("list" in r);
      list = r.list;
    }
    assert.deepEqual(list, [a, b]);
    const again = addItem(list, url("https://a.example/", "New"));
    assert.deepEqual(again, {
      list: [url("https://a.example/", "New"), b],
    });
    // 同じパスでも、マシンが違えば別のもの
    const other = addItem(list, dir("@local", "/srv"));
    assert.ok("list" in other && other.list.length === 3);
  });

  it("上限を超えるなら、足さずに理由を返す（古いものを黙って捨てない）", () => {
    const full = Array.from({ length: MAX_ITEMS }, (_, i) =>
      url(`https://a.example/${i}`),
    );
    assert.ok("error" in addItem(full, url("https://b.example/")));
    // 同じものの題の書き換えは、上限でもできる
    assert.ok("list" in addItem(full, url("https://a.example/0", "t")));
  });

  it("消すのは、同じものだけ", () => {
    const a = url("https://a.example/", "A");
    const b = dir("dev", "/srv");
    assert.deepEqual(removeItem([a, b], url("https://a.example/")), [b]);
    assert.deepEqual(removeItem([a, b], dir("other", "/srv")), [a, b]);
    assert.equal(itemText(a), "https://a.example/");
    assert.equal(itemText(b), "/srv");
  });
});

describe("項目を直す（一覧の e）", () => {
  const a = url("https://a.example/", "A");
  const b = dir("dev", "/srv");
  const c = url("https://c.example/");

  it("同じ場所で置き換える（数は変わらない）", () => {
    assert.deepEqual(replaceItem([a, b, c], b, dir("dev", "/srv2", "S")), {
      list: [a, dir("dev", "/srv2", "S"), c],
    });
    // 題だけを替える（同じものを指す）
    assert.deepEqual(replaceItem([a, b], a, url("https://a.example/", "B")), {
      list: [url("https://a.example/", "B"), b],
    });
  });

  it("ほかの項目と同じものになるなら、置き換えない", () => {
    const r = replaceItem([a, b, c], a, url("https://c.example/", "x"));
    assert.ok("error" in r);
  });

  it("直す項目がもう無ければ、置き換えない（足しもしない）", () => {
    const r = replaceItem([b], a, url("https://z.example/"));
    assert.ok("error" in r);
  });

  it("メモは、同じメモ（同じ id）にだけ置き換える", () => {
    const m: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "",
    };
    assert.ok("list" in replaceItem([a, m], m, { ...m, title: "x" }));
    assert.ok("error" in replaceItem([a, m], m, url("https://z.example/")));
    assert.ok("error" in replaceItem([a, m], a, m));
    assert.ok(
      "error" in replaceItem([a, m], m, { ...m, id: "mfedcba9876543210" }),
    );
  });

  it("上限まであっても直せる", () => {
    const full = Array.from({ length: MAX_ITEMS }, (_, i) =>
      url(`https://a.example/${i}`),
    );
    const r = replaceItem(full, full[3]!, url("https://b.example/"));
    assert.ok("list" in r && r.list.length === MAX_ITEMS);
  });

  it("題を直す（e）。題は打ったまま（正しい形に直すのは殻）。どの種類も、題のほかは変えない", () => {
    const memo: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "てじゅん",
    };
    assert.deepEqual(retitled(memo, "  手順 "), {
      item: { ...memo, title: "  手順 " },
    });
    assert.deepEqual(retitled(b, ""), { item: b });
    assert.deepEqual(retitled(a, "B"), { item: { ...a, title: "B" } });
  });
});

describe("殻が読んだものの形を確かめる", () => {
  const none = { fixed: 0, dropped: 0, untitled: 0, droppedFile: undefined };

  it("形の違うもの・同じものの 2 つ目は捨てる", () => {
    assert.deepEqual(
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
      {
        g0123456789: [url("https://a.example/", "A"), dir("dev", "~/work")],
      },
    );
    for (const v of [undefined, null, "x", 1, []]) {
      assert.deepEqual(workspacesOf(v), {});
      assert.deepEqual(fromLoaded(v), {
        workspaces: {},
        tidy: none,
        pending: false,
      });
    }
  });

  it("片付けた数と、片付けたものをまだ書けていないかを読む", () => {
    assert.deepEqual(
      fromLoaded({
        workspaces: { g0123456789: [url("https://a.example/")] },
        fixed: 1,
        dropped: 2,
        untitled: 3,
        droppedFile: "/d.json",
        pending: true,
      }),
      {
        workspaces: { g0123456789: [url("https://a.example/")] },
        tidy: { fixed: 1, dropped: 2, untitled: 3, droppedFile: "/d.json" },
        pending: true,
      },
    );
    assert.equal(fromLoaded({ workspaces: {}, pending: "yes" }).pending, false);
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
      assert.equal(cannotDo(url("https://a.example/"), a, of), null, a);
  });

  it("別の Window（window）に開けるのは URL だけ（#617）", () => {
    assert.equal(cannotDo(url("https://a.example/"), "window", of), null);
    for (const m of ["dev", "down"])
      assert.notEqual(cannotDo(dir(m, "/srv"), "window", of), null, m);
  });

  it("パスは、OS のブラウザでは開けない。コピーと消すのは、いつでもできる", () => {
    for (const m of ["dev", "down", "old", "gone"]) {
      assert.notEqual(cannotDo(dir(m, "/srv"), "external", of), null, m);
      assert.equal(cannotDo(dir(m, "/srv"), "copy", of), null, m);
      assert.equal(cannotDo(dir(m, "/srv"), "remove", of), null, m);
    }
  });

  it("パスを開けるのは、マシンが一覧にあり、つながっていて、kisui serve が古くないときだけ", () => {
    assert.equal(cannotDo(dir("dev", "/srv"), "open", of), null);
    // 今のマシンの一覧に無い・つながっていない・古い kisui serve（黙って別のフォルダで始めるので、開かない）
    for (const m of ["gone", "down", "old"])
      assert.notEqual(cannotDo(dir(m, "/srv"), "open", of), null, m);
    // フォルダを決めたペインを足せない kisui serve でも、新しいタブでは開ける
    assert.equal(cannotDo(dir("noPane", "/srv"), "open", of), null);
  });

  it("パスを今のタブのペインで開けるのは、出している Terminal tab と同じマシンのパスで、つながっていて、kisui serve が古くないときだけ（#610）", () => {
    assert.equal(cannotDo(dir("dev", "/srv"), "pane", of, "dev"), null);
    // 違うマシンのパス（1 つのタブに 1 つのマシン）。理由に、両方のマシンの名前を出す
    const why = cannotDo(dir("other", "/srv"), "pane", of, "dev");
    assert.match(why ?? "", /other/);
    assert.match(why ?? "", /dev/);
    // Terminal tab を出していない（Browser tab・Database tab を出している・タブが無い）
    assert.notEqual(cannotDo(dir("dev", "/srv"), "pane", of, undefined), null);
    assert.notEqual(cannotDo(dir("dev", "/srv"), "pane", of), null);
    // 同じマシンでも、一覧に無い・つながっていない・古い kisui serve
    for (const m of ["gone", "down", "old", "noPane"])
      assert.notEqual(cannotDo(dir(m, "/srv"), "pane", of, m), null, m);
    // URL は、ペインでは開けない
    assert.notEqual(
      cannotDo(url("https://a.example/"), "pane", of, "dev"),
      null,
    );
  });
});

describe("一覧の Dialog のキー", () => {
  it("選ぶ・開く・OS のブラウザで開く・コピー・足す・消す・キーの一覧", () => {
    assert.deepEqual(contextKey(key("j")), { kind: "move", to: "next" });
    assert.deepEqual(contextKey(key("ArrowUp")), { kind: "move", to: "prev" });
    assert.deepEqual(contextKey(key("G", { shiftKey: true })), {
      kind: "move",
      to: "last",
    });
    assert.deepEqual(contextKey(key("k", { ctrlKey: true })), {
      kind: "move",
      to: "prev",
    });
    assert.deepEqual(contextKey(key("Enter")), {
      kind: "action",
      action: "open",
    });
    assert.deepEqual(contextKey(key("o")), {
      kind: "action",
      action: "external",
    });
    assert.deepEqual(contextKey(key("p")), { kind: "action", action: "pane" });
    assert.deepEqual(contextKey(key("y")), { kind: "action", action: "copy" });
    assert.deepEqual(contextKey(key("d")), {
      kind: "action",
      action: "remove",
    });
    assert.deepEqual(contextKey(key("a")), {
      kind: "add",
      scope: "workspace",
    });
    assert.deepEqual(contextKey(key("A")), { kind: "add", scope: "global" });
    assert.deepEqual(contextKey(key("?", { shiftKey: true })), {
      kind: "help",
    });
  });

  it("修飾キーを重ねたもの・変換の確定の Enter は受けない", () => {
    assert.equal(contextKey(key("Enter", { shiftKey: true })), null);
    assert.equal(contextKey(key("Enter", { metaKey: true })), null);
    assert.equal(contextKey(key("d", { ctrlKey: true })), null);
    assert.equal(contextKey(key("y", { altKey: true })), null);
    assert.equal(contextKey(key("Enter", { isComposing: true })), null);
    assert.equal(contextKey(key("Enter", { keyCode: 229 })), null);
    assert.equal(contextKey(key("x")), null);
  });

  it("消すかを聞いている間は、y と n だけを受ける", () => {
    assert.equal(contextConfirmKey(key("y")), "yes");
    assert.equal(contextConfirmKey(key("n")), "no");
    for (const k of ["Enter", "d", "j", "a"])
      assert.equal(contextConfirmKey(key(k)), null, k);
    assert.equal(contextConfirmKey(key("y", { ctrlKey: true })), null);
  });

  it("足す入力欄は、修飾キーの無い Enter（変換の確定ではないもの）で登録する", () => {
    assert.equal(contextEntryKey(key("Enter")), "submit");
    assert.equal(contextEntryKey(key("Enter", { isComposing: true })), null);
    assert.equal(contextEntryKey(key("Enter", { keyCode: 229 })), null);
    assert.equal(contextEntryKey(key("Enter", { shiftKey: true })), null);
    assert.equal(contextEntryKey(key("a")), null);
  });
});

describe("今見ているものから作る項目（入力せずに登録する。#610）", () => {
  const page = (u: string, title = "", incognito = false) =>
    ({ kind: "page", url: u, title, incognito }) as const;
  const pane = (machine: string, cwd: string) =>
    ({ kind: "pane", machine, cwd }) as const;

  it("ページの URL と題を、そのまま項目にし、題にはページから取った印を付ける", () => {
    assert.deepEqual(itemFromSeen(page("https://example.com/a?b=1", "Docs")), {
      item: {
        kind: "url",
        url: "https://example.com/a?b=1",
        title: "Docs",
        titleFrom: "page",
      },
    });
    // 題の無いページには、印を付けない
    assert.deepEqual(itemFromSeen(page("https://example.com/", "  ")), {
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
    assert.deepEqual(
      keepTitleFrom(seen, url("https://example.com/b", "Docs")),
      { ...seen, url: "https://example.com/b" },
    );
    assert.deepEqual(
      keepTitleFrom(seen, url("https://example.com/", "Mine")),
      url("https://example.com/", "Mine"),
    );
    assert.deepEqual(
      keepTitleFrom(seen, url("https://example.com/")),
      url("https://example.com/"),
    );
    // 印の無い項目は、そのまま
    assert.deepEqual(
      keepTitleFrom(
        url("https://a.example/", "A"),
        url("https://a.example/", "A"),
      ),
      url("https://a.example/", "A"),
    );
    // 題だけを直す
    assert.deepEqual(retitled(seen, "Docs"), { item: seen });
    assert.deepEqual(retitled(seen, "Mine"), {
      item: url("https://example.com/", "Mine"),
    });
  });

  it('殻が読んだ項目の、ページから取った題の印を受ける（題のある "page" だけ。ほかの印の付いた題は捨てる）', () => {
    assert.deepEqual(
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
      {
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
      },
    );
  });

  it("ページの URL と題は見たまま（正しい形かを確かめ、直すのは殻）", () => {
    assert.deepEqual(itemFromSeen(page("about:blank", "a\u0007b")), {
      item: {
        kind: "url",
        url: "about:blank",
        title: "a\u0007b",
        titleFrom: "page",
      },
    });
  });

  it("まだページを開いていないタブ（URL が空）・シークレットのタブは登録しない", () => {
    assert.ok("error" in itemFromSeen(page("", "New tab")));
    assert.ok("error" in itemFromSeen(page("https://example.com/", "t", true)));
  });

  it("題を外したものは、題の出どころの印も無い", () => {
    assert.deepEqual(
      untitled({
        kind: "url",
        url: "https://example.com/",
        title: "Docs",
        titleFrom: "page",
      }),
      url("https://example.com/"),
    );
    assert.deepEqual(untitled(dir("dev", "/srv", "S")), dir("dev", "/srv"));
  });

  it("ペインの作業ディレクトリは、マシンと一緒に、題なしで項目にする", () => {
    assert.deepEqual(itemFromSeen(pane("dev", "/srv/app")), {
      item: dir("dev", "/srv/app"),
    });
  });

  it("作業ディレクトリは絶対パスだけ（~ で始まる答え・相対パスは登録しない）", () => {
    for (const p of ["", "srv/app", "~", "~/work"])
      assert.ok("error" in itemFromSeen(pane("dev", p)), JSON.stringify(p));
  });

  it("マシンが分からなければ登録しない", () => {
    assert.ok("error" in itemFromSeen(pane("", "/srv/app")));
  });
});

describe("メモ（#612）", () => {
  const ID = "m0123456789abcdef";
  const memo: ContextItem = { kind: "memo", id: ID, title: "手順" };
  const none = () => undefined;

  it("id は m と 16 進の 16 字", () => {
    assert.equal(
      newMemoId((b) => b.map((_, i) => i * 17)),
      "m0011223344556677",
    );
    assert.match(newMemoId(), /^m[0-9a-f]{16}$/);
    assert.notEqual(newMemoId(), newMemoId());
  });

  it("題から作る。題は打ったまま（正しい形に直すのは殻）", () => {
    assert.deepEqual(memoFromEntry("手順", ID), { item: memo });
    assert.deepEqual(memoFromEntry("  手順 ", ID), {
      item: { ...memo, title: "  手順 " },
    });
    assert.deepEqual(memoFromEntry("", ID), {
      item: { kind: "memo", id: ID, title: "" },
    });
  });

  it("殻が読んだもののうち、id の形が違うメモは捨てる。同じ id は 1 つ", () => {
    assert.deepEqual(
      workspacesOf({
        g0123456789: [
          { kind: "memo", id: ID, title: "手順" },
          { kind: "memo", id: ID, title: "2 つ目" },
          { kind: "memo", id: "../../etc/passwd" },
          { kind: "memo", id: "M0123456789ABCDEF" },
          { kind: "memo" },
        ],
      }),
      { g0123456789: [memo] },
    );
  });

  it("メモはプレビュー（Enter）・直す（e）・消す（d）だけ。直す（e）はどの種類にも効く", () => {
    assert.equal(cannotDo(memo, "open", none), null);
    assert.equal(cannotDo(memo, "edit", none), null);
    assert.equal(cannotDo(memo, "remove", none), null);
    for (const a of ["pane", "external", "copy"] as const)
      assert.notEqual(cannotDo(memo, a, none), null, a);
    for (const a of ["edit", "copy"] as const)
      assert.equal(cannotDo(url("https://a.example/"), a, none), null, a);
    // マシンが一覧に無いパスも、直せる（開けないものを、直してから開けるように）
    assert.equal(
      cannotDo(
        { kind: "path", machine: "gone", path: "/srv", title: "" },
        "edit",
        none,
      ),
      null,
    );
  });

  it("一覧の e は書く、m はメモを足す。中身を出している間は e だけ", () => {
    assert.deepEqual(contextKey(key("e")), {
      kind: "action",
      action: "edit",
    });
    assert.equal(contextKey(key("r")), null);
    assert.deepEqual(contextKey(key("m")), {
      kind: "addMemo",
      scope: "workspace",
    });
    assert.deepEqual(contextKey(key("M")), {
      kind: "addMemo",
      scope: "global",
    });
    assert.equal(contextKey(key("m", { ctrlKey: true })), null);
    assert.equal(memoViewKey(key("e")), "edit");
    assert.equal(memoViewKey(key("e", { metaKey: true })), null);
    assert.equal(memoViewKey(key("j")), null);
  });

  it("一覧に出すのは題（無ければ「題の無いメモ」）", () => {
    assert.equal(itemText(memo), "手順");
    assert.equal(itemText({ ...memo, title: "" }), "Untitled memo");
  });

  it("中身は、改行とタブのほかの制御文字と、文字の向きを変える字を落とし、長さを切る", () => {
    assert.deepEqual(
      memoShownText("a\r\nb\rc\td\u0000e\u001b[1mf\u202eg\u2066h"),
      {
        text: "a\nb\nc\tde[1mfgh",
        truncated: false,
      },
    );
    const long = memoShownText("あ".repeat(MAX_MEMO_SHOWN + 5));
    assert.equal(long.truncated, true);
    assert.equal([...long.text].length, MAX_MEMO_SHOWN);
  });

  it("殻の答えは、run（最初の語が絶対パスで、closeOnExit がある）か text だけ", () => {
    assert.deepEqual(memoOpenFrom({ kind: "text", text: "x" }), {
      kind: "text",
      text: "x",
    });
    assert.deepEqual(
      memoOpenFrom({ kind: "run", argv: ["/bin/sh", "-c"], closeOnExit: true }),
      { kind: "run", argv: ["/bin/sh", "-c"], closeOnExit: true },
    );
    assert.deepEqual(
      memoOpenFrom({ kind: "run", argv: ["/bin/sh"], closeOnExit: false }),
      { kind: "run", argv: ["/bin/sh"], closeOnExit: false },
    );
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
      assert.equal(memoOpenFrom(bad), undefined);
  });
});
