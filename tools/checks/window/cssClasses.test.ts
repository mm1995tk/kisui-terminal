// 同じクラス名を、2 つ以上の CSS ファイルが飾っていないことの検査（#339）。
// CSS は、ビルドすると、部品を import した順に 1 つに並ぶ。同じ強さの規則は後のものが勝つので、同じクラス名を 2 つのファイルが飾ると、
// 読む順で見た目が変わる。#339 では、Workspace switcher の .newtab が、内蔵ブラウザの新しいタブのページの .newtab（position: absolute）と
// 重なり、タブを作る行がつぶれた。CSS Modules（*.module.css）は、クラス名がファイルごとに分かれるので見ない。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { files, read } from "./files.ts";

/**
 * 「このクラスだけ」を相手にする規則（.a、.a:hover、.a[data-x]）のクラス名。
 * 親の文脈つきの規則（.x .a）は、別のファイルの部品を、この場所だけ飾り替える書き方なので、数えない。
 * コメント・@ の規則・括弧の中は見ない。
 */
function baseClasses(css: string): string[] {
  const out: string[] = [];
  const text = css
    .replace(/\/\*[\s\S]*?\*\//g, "")
    .replace(/:(?:has|not|is|where)\([^()]*\)/g, "&")
    .replace(/\([^()]*\)/g, "")
    .replace(/\[[^\]]*\]/g, "");
  for (const m of text.matchAll(/([^{};]+)\{/g)) {
    const prelude = m[1]!.trim();
    if (prelude.startsWith("@")) continue;
    for (const sel of prelude.split(",")) {
      const c = /^\.([A-Za-z_][\w-]*)(?::{1,2}[\w-]+)*$/.exec(sel.trim());
      if (c) out.push(c[1]!);
    }
  }
  return out;
}

/** 2 つ以上のファイルが、規則の単独の相手として書いているクラス名（クラス名 → ファイルの一覧）。 */
function sharedClasses(files: Record<string, string>): Map<string, string[]> {
  const owners = new Map<string, Set<string>>();
  for (const [file, css] of Object.entries(files))
    for (const c of baseClasses(css)) {
      const set = owners.get(c) ?? new Set<string>();
      set.add(file);
      owners.set(c, set);
    }
  const out = new Map<string, string[]>();
  for (const [c, set] of owners) if (set.size > 1) out.set(c, [...set].sort());
  return out;
}

/** 見ない CSS：Main Window の CSS と同時には読まれないもの（Detached Window とクリップボードの履歴の Window の画面と、見本）と、色の値だけを決めるもの（theme.css） */
const SKIP =
  /^ui\/gui\/src\/ui\/(detached-window|clipboard-window)\/|-story\.css$|\/styles\/theme\.css$/;

describe("CSS のクラス名", () => {
  const css = files("css").filter(
    (f) => !f.endsWith(".module.css") && !SKIP.test(f),
  );

  it("同じクラス名を、2 つ以上の CSS ファイルが規則の相手にしていない", () => {
    assert.ok(css.includes("apps/browser/ui/views/browser.css"));
    assert.ok(
      css.includes("desktop/src/views/main-window/sidebar/sidebar.css"),
    );
    assert.deepEqual(
      [...sharedClasses(Object.fromEntries(css.map((f) => [f, read(f)])))],
      [],
    );
  });

  it("2 つのファイルが同じクラス名を飾っていると見つける", () => {
    assert.deepEqual(
      [
        ...sharedClasses({
          "a.css": ".newtab { position: relative; }\n.x .y { color: red; }",
          "b.css":
            "/* .y */\n.newtab,\n.z:hover { inset: 0; }\n@media (a) { .w { top: 0 } }",
        }),
      ],
      [["newtab", ["a.css", "b.css"]]],
    );
  });

  it("属性つき・:hover つきは数え、:has() の中や子孫の規則は数えない", () => {
    assert.deepEqual(
      baseClasses(
        [
          '.c[data-x="1"] { top: 0 }',
          ".h:hover { top: 0 }",
          ".d:has(.e) { top: 0 }",
          ".p .q { top: 0 }",
        ].join("\n"),
      ),
      ["c", "h"],
    );
  });
});
