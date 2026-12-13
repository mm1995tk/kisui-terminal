// Workspace context（#607）の項目の決まりと、一覧の Dialog のキーの判定。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { KeyLike } from "../commands/guiKeys.ts";
import {
  addItem,
  cannotDo,
  contextConfirmKey,
  contextEntryKey,
  contextKey,
  fromLoaded,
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
  titleProblem,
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

describe("登録してよい URL（http と https だけ）", () => {
  it("http と https の URL は登録できる", () => {
    for (const u of [
      "https://example.com/",
      "http://localhost:3000/a?b=1#c",
      "https://例え.テスト/パス",
    ])
      assert.equal(urlProblem(u), undefined, u);
  });

  it("http・https 以外と、URL でないものは断る", () => {
    for (const u of [
      "javascript:alert(1)",
      "file:///etc/passwd",
      "ftp://example.com/",
      "data:text/html,x",
      "example.com",
      "https://",
      "",
    ])
      assert.notEqual(urlProblem(u), undefined, u);
  });

  it("制御文字入り・ユーザー名とパスワード入り・長すぎるものは断る", () => {
    assert.notEqual(urlProblem("https://example.com/\n"), undefined);
    assert.notEqual(urlProblem("https://example.com/\u0007x"), undefined);
    assert.notEqual(urlProblem("https://user:pw@example.com/"), undefined);
    assert.notEqual(urlProblem("https://user@example.com/"), undefined);
    assert.equal(
      urlProblem(`https://example.com/${"x".repeat(4096 - 20)}`),
      undefined,
    );
    assert.notEqual(
      urlProblem(`https://example.com/${"x".repeat(4096)}`),
      undefined,
    );
  });
});

describe("登録してよいパス（絶対パスか、~・~/…）", () => {
  it("絶対パスと、~・~/… は登録できる", () => {
    for (const p of ["/", "/srv/data", "~", "~/work/a b", "/日本語/パス"])
      assert.equal(pathProblem(p), undefined, p);
  });

  it("相対パス・~user の形・制御文字入り・長すぎるものは断る", () => {
    for (const p of [
      "work",
      "./work",
      "../work",
      "~root",
      "~root/work",
      "/a\nb",
      `/${"x".repeat(4096)}`,
    ])
      assert.notEqual(pathProblem(p), undefined, p);
  });
});

describe("題", () => {
  it("制御文字入りと、長すぎるものは断る", () => {
    assert.equal(titleProblem(""), undefined);
    assert.equal(titleProblem("設計の資料"), undefined);
    assert.equal(titleProblem("あ".repeat(MAX_TITLE)), undefined);
    assert.notEqual(titleProblem("あ".repeat(MAX_TITLE + 1)), undefined);
    assert.notEqual(titleProblem("a\tb"), undefined);
  });
});

describe("見えない字と、文字の向きを変える字", () => {
  it("URL・パス・題のどれにも書けない（入力欄からも、`kisui workspace context add` からも）", () => {
    for (const c of [
      // 文字の向きを変える字
      "\u202a",
      "\u202e",
      "\u2066",
      "\u2069",
      // 向きの印
      "\u200e",
      "\u200f",
      "\u061c",
      // ゼロ幅の字
      "\u200b",
      "\u200c",
      "\u2060",
      "\ufeff",
      // 行と段落の区切り
      "\u2028",
      "\u2029",
      // タグ文字（見えない英字を並べられる）
      "\u{e0001}",
      "\u{e0041}",
      "\u{e007f}",
      // 既定で表示しない字（異体字セレクタ・結合書記素結合子・モンゴル文字の自由字形選択子・ハングルのフィラー・
      // タグ文字の面の未割り当ての字）
      "\ufe00",
      "\ufe0d",
      "\u{e0100}",
      "\u{e01ef}",
      "\u034f",
      "\u180b",
      "\u180f",
      "\u115f",
      "\u1160",
      "\u3164",
      "\uffa0",
      "\u{e0000}",
      "\u{e0080}",
      "\u{e0fff}",
    ]) {
      assert.notEqual(urlProblem(`https://example.com/${c}`), undefined);
      assert.notEqual(urlProblem(`https://example.com/#a${c}`), undefined);
      assert.notEqual(pathProblem(`/srv/${c}a`), undefined);
      assert.notEqual(titleProblem(`moc.live${c}`), undefined);
    }
  });

  it("絵文字に要る字（U+FE0E・U+FE0F・U+200D）は、見える字の直後に 1 つだけ書ける", () => {
    for (const ok of [
      "👩\u200d💻 の資料",
      "❤\ufe0f",
      "☎\ufe0e",
      "1\ufe0f\u20e3",
      // U+FE0F のあとの U+200D（その前は見える字）
      "👨\u200d❤\ufe0f\u200d👨",
    ])
      assert.equal(titleProblem(ok), undefined, JSON.stringify(ok));
    for (const bad of [
      "\u200da",
      "\ufe0fa",
      "a\u200d\u200d",
      "a\ufe0f\ufe0f",
      "a\u200d\ufe0f",
      "a\ufe0f\u200d\u200d",
      "\ufe0f\u200da",
      "a\u200b\u200d",
    ])
      assert.notEqual(titleProblem(bad), undefined, JSON.stringify(bad));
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

  it("前後の空白を除いて、URL の項目・パスの項目にする", () => {
    assert.deepEqual(itemFromEntry(" https://example.com/ ", " Docs ", "m"), {
      item: url("https://example.com/", "Docs"),
    });
    assert.deepEqual(itemFromEntry("~/work", "", "dev"), {
      item: dir("dev", "~/work"),
    });
  });

  it("登録できないものは、理由を返す", () => {
    for (const [text, title, machine] of [
      ["", "", "m"],
      ["javascript:alert(1)", "", "m"],
      ["work/relative", "", "m"],
      ["~root/x", "", "m"],
      ["https://example.com/", "a\nb", "m"],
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

  it("メモの題を直す（e）のは、足すときと同じ検査に通す。どの種類も、題のほかは変えない", () => {
    const memo: ContextItem = {
      kind: "memo",
      id: "m0123456789abcdef",
      title: "てじゅん",
    };
    assert.deepEqual(retitled(memo, "  手順 "), {
      item: { ...memo, title: "手順" },
    });
    assert.deepEqual(retitled(b, ""), { item: b });
    for (const bad of ["a\u0007b", "a\u202eb", "x".repeat(MAX_TITLE + 1)])
      assert.ok("error" in retitled(a, bad), JSON.stringify(bad));
  });
});

describe("殻が読んだものの形を確かめる", () => {
  it("形の違うもの・同じものの 2 つ目は捨てる", () => {
    assert.deepEqual(
      fromLoaded({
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
    for (const v of [undefined, null, "x", 1, []])
      assert.deepEqual(fromLoaded(v), {});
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
    assert.deepEqual(contextKey(key("a")), { kind: "add" });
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
    assert.deepEqual(retitled(seen, " Docs "), { item: seen });
    assert.deepEqual(retitled(seen, "Mine"), {
      item: url("https://example.com/", "Mine"),
    });
  });

  it('殻が読んだ項目の、ページから取った題の印を受ける（題のある "page" だけ。ほかの印の付いた題は捨てる）', () => {
    assert.deepEqual(
      fromLoaded({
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

  it("ページの URL は、入力欄から足すときと同じ検査に通す（http・https だけ、制御文字・長さ・ユーザー名とパスワード）", () => {
    for (const u of [
      "about:blank",
      "file:///etc/passwd",
      "javascript:alert(1)",
      "data:text/html,x",
      "https://user:pw@example.com/",
      "https://example.com/\u0000",
      `https://example.com/${"a".repeat(5000)}`,
    ])
      assert.ok("error" in itemFromSeen(page(u, "t")), u);
  });

  it("まだページを開いていないタブ（URL が空）・シークレットのタブは登録しない", () => {
    assert.ok("error" in itemFromSeen(page("", "New tab")));
    assert.ok("error" in itemFromSeen(page("https://example.com/", "t", true)));
  });

  it("検査に通らない題（制御文字・長すぎる）は付けない（URL は登録する）", () => {
    for (const t of ["a\u0007b", "x".repeat(MAX_TITLE + 1)])
      assert.deepEqual(itemFromSeen(page("https://example.com/", t)), {
        item: url("https://example.com/"),
      });
  });

  it("ペインの作業ディレクトリは、マシンと一緒に、題なしで項目にする", () => {
    assert.deepEqual(itemFromSeen(pane("dev", "/srv/app")), {
      item: dir("dev", "/srv/app"),
    });
  });

  it("作業ディレクトリは絶対パスだけ（~ で始まる答え・相対パス・制御文字・長すぎるものは登録しない）", () => {
    for (const p of [
      "",
      "srv/app",
      "~",
      "~/work",
      "/srv/\napp",
      `/${"a".repeat(5000)}`,
    ])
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

  it("題から作る。題が使えなければ理由", () => {
    assert.deepEqual(memoFromEntry("  手順 ", ID), { item: memo });
    assert.deepEqual(memoFromEntry("", ID), {
      item: { kind: "memo", id: ID, title: "" },
    });
    assert.ok("error" in memoFromEntry("a\nb", ID));
  });

  it("殻が読んだもののうち、id の形が違うメモは捨てる。同じ id は 1 つ", () => {
    assert.deepEqual(
      fromLoaded({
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
    assert.deepEqual(contextKey(key("m")), { kind: "addMemo" });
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
    assert.deepEqual(memoShownText("a\r\nb\rc\td\u0000e\u001b[1mf‮g⁦h"), {
      text: "a\nb\nc\tde[1mfgh",
      truncated: false,
    });
    const long = memoShownText("あ".repeat(MAX_MEMO_SHOWN + 5));
    assert.equal(long.truncated, true);
    assert.equal([...long.text].length, MAX_MEMO_SHOWN);
  });

  it("殻の答えは、run（最初の語が絶対パス）か text だけ", () => {
    assert.deepEqual(memoOpenFrom({ kind: "text", text: "x" }), {
      kind: "text",
      text: "x",
    });
    assert.deepEqual(memoOpenFrom({ kind: "run", argv: ["/bin/sh", "-c"] }), {
      kind: "run",
      argv: ["/bin/sh", "-c"],
    });
    for (const bad of [
      { kind: "run", argv: ["sh"] },
      { kind: "run", argv: [] },
      { kind: "run", argv: "/bin/sh" },
      { kind: "text" },
      "x",
      null,
    ])
      assert.equal(memoOpenFrom(bad), undefined);
  });
});
