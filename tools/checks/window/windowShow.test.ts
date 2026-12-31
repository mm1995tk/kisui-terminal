// Dialog（ユーザーの答えを待つダイアログ）とメニューの <Show> は keyed にそろえる（#272）。
// keyed でない <Show> の子が受け取るのはアクセサで、Dialog を閉じた（when を偽にした）あとに読むと
// Solid が「Stale read from <Show>.」を投げる。Dialog を閉じてから値を使う操作（選ぶ・閉じる・名前を変える）で
// この順番を Dialog ごとに手で守る作りは、#162 と #272 で 2 回壊れた。
// keyed なら子が受け取るのは値そのもので、閉じたあとでも読める。
//
// この検査は、画面の .tsx の <Show when={x()}> のうち、子が関数で、setX(null)
// （その signal を空にして閉じる操作）があるものが、すべて keyed であることを確かめる。
// 閉じる操作は、同じファイルにあるものと、機能の持ち物（features/ の .ts）にあるものの両方を見る
// （Dialog を出しているかは features/ の controller が持ち、画面はその名前のまま取り出して使う。例：
// features/workspaces/controller.ts の confirmClose を、ui/main-window/dialogs/workspaces/WorkspaceDialogs.tsx が出す）。
// 画面で別の名前に付け替えると見つけられないので、付け替えない。
// 出している間に値が変わる表示（リーダーのメニューの道筋、マスコットの絵など）は、閉じる操作を
// 持たないので当たらない。そうした表示は keyed にすると変わるたびに作り直すので、keyed にしない。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { files, read } from "./files.ts";

/** src の中の、子が関数の <Show> の開きタグ（`<Show` から `>` まで）を返す */
function functionChildShows(src: string): string[] {
  const out: string[] = [];
  let from = 0;
  for (;;) {
    const start = src.indexOf("<Show", from);
    if (start < 0) return out;
    // 開きタグの終わりの `>` を、{ } の中を飛ばして探す
    let depth = 0;
    let i = start + "<Show".length;
    for (; i < src.length; i++) {
      const c = src[i];
      if (c === "{") depth++;
      else if (c === "}") depth--;
      else if (c === ">" && depth === 0) break;
    }
    const tag = src.slice(start, i + 1);
    if (/^\s*\{\s*\(/.test(src.slice(i + 1))) out.push(tag);
    from = i + 1;
  }
}

/** 開きタグの when={...} の中身（空白をつめたもの） */
function whenOf(tag: string): string {
  const at = tag.indexOf("when={");
  if (at < 0) return "";
  let depth = 0;
  for (let i = at + "when=".length; i < tag.length; i++) {
    if (tag[i] === "{") depth++;
    else if (tag[i] === "}" && --depth === 0)
      return tag
        .slice(at + "when={".length, i)
        .replace(/\s+/g, " ")
        .trim();
  }
  return "";
}

/**
 * Dialog の形に当たるが、Dialog ではないもの（ファイル → when の式 → 理由）。
 * 出している間に値が変わり続ける表示で、keyed にすると変わるたびに作り直してしまう。
 */
const NOT_WINDOWS: Record<string, Record<string, string>> = {
  "ui/gui/src/ui/main-window/mascot/MascotCarrier.tsx": {
    "frame()": "マスコットの絵のこま。動いている間、絵が替わるたびに値が変わる",
  },
};

/**
 * src の中の、Dialog の形（when={x()} で、setX(null) で閉じる）なのに keyed でない <Show> の開きタグ。
 * 閉じる操作は src と、closers（機能の持ち物のソース）の中から探す。
 */
function unkeyedWindows(
  src: string,
  notWindows: Record<string, string> = {},
  closers = "",
): string[] {
  return functionChildShows(src).filter((tag) => {
    if (/\bkeyed\b/.test(tag) || whenOf(tag) in notWindows) return false;
    const name = /^(\w+)\(\)$/.exec(whenOf(tag))?.[1];
    if (!name) return false;
    const setter = `set${name[0].toUpperCase()}${name.slice(1)}`;
    return (
      src.includes(`${setter}(null)`) || closers.includes(`${setter}(null)`)
    );
  });
}

describe("Dialog の <Show>", () => {
  it("開きタグを、when の中の > に惑わされずに切り出す", () => {
    const tags = functionChildShows(
      `<Show when={a() > 0} keyed>{(v) => v}</Show><Show when={b()}><p /></Show>`,
    );
    assert.deepEqual(tags, ["<Show when={a() > 0} keyed>"]);
  });

  it("setX(null) で閉じる <Show when={x()}> を、keyed でなければ見つける", () => {
    const src = [
      `<Show when={menu()}>{(m) => <Menu onClose={() => setMenu(null)} />}</Show>`,
      `<Show when={done()} keyed>{(d) => <Card onNo={() => setDone(null)} />}</Show>`,
      `<Show when={frame()}>{(f) => <img src={f()} />}</Show>`,
    ].join("\n");
    assert.deepEqual(unkeyedWindows(src), ["<Show when={menu()}>"]);
  });

  it("閉じる操作が機能の持ち物にある <Show when={x()}> も、keyed でなければ見つける", () => {
    const controller = `const [confirmClose, setConfirmClose] = createSignal(null); const cancelClose = () => setConfirmClose(null);`;
    const src = [
      `<Show when={confirmClose()}>{(c) => <Card onNo={cancelClose} />}</Show>`,
      `<Show when={renaming()} keyed>{(t) => <Rename />}</Show>`,
      `<Show when={frame()}>{(f) => <img src={f()} />}</Show>`,
    ].join("\n");
    assert.deepEqual(unkeyedWindows(src, {}, controller), [
      "<Show when={confirmClose()}>",
    ]);
  });

  // Dialog を出しているかを持つ、機能の持ち物（ui/gui/src/features/ と apps/*/ui/gui/frontend/features/ の .ts。テストは除く）
  const features = files("ts").filter(
    (f) => /\/features\//.test(f) && !f.endsWith(".test.ts"),
  );
  const closers = features.map(read).join("\n");
  const screens = files("tsx");

  it("画面の .tsx と、features/ の持ち物を読んでいる", () => {
    for (const f of [
      "ui/gui/src/ui/main-window/page.tsx",
      "ui/gui/src/ui/main-window/dialogs/workspaces/WorkspaceDialogs.tsx",
      "apps/db/ui/gui/frontend/ui/DbDialogs.tsx",
      ...Object.keys(NOT_WINDOWS),
    ])
      assert.ok(screens.includes(f), f);
    assert.ok(
      features.includes("ui/gui/src/features/workspaces/controller.ts"),
    );
    assert.match(closers, /setConfirmClose\(null\)/);
  });

  for (const file of screens)
    it(`${file} の、Dialog の <Show> は keyed`, () => {
      assert.deepEqual(
        unkeyedWindows(read(file), NOT_WINDOWS[file], closers),
        [],
      );
    });
});
