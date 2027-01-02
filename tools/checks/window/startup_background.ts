// 起動時の背景色は、描画の前から効かせるため複数の場所に同じ値がある。ずれたらここで落とす。
import { assert, describe, expect, it } from "vitest";

import { read } from "./files.ts";

describe("起動時の背景色", () => {
  it("theme.css の --gh-bg・tauri.conf.json の backgroundColor・index.html・pane-apps/terminal/ui/views/theme.ts が同じ値", () => {
    const css = read("support/ui/styles/theme.css").match(
      /--gh-bg:\s*light-dark\(\s*(#[0-9a-fA-F]{6}),\s*(#[0-9a-fA-F]{6})\s*\)/,
    );
    assert(css, "theme.css に --gh-bg が無い");
    const light = css[1]!.toLowerCase();
    const want = css[2]!.toLowerCase();

    const conf = JSON.parse(read("app/desktop/src-tauri/tauri.conf.json"));
    expect(conf.app.windows[0].backgroundColor.toLowerCase()).toBe(want);

    const html = read("app/desktop/index.html");
    const inline = [
      ...html.matchAll(
        /<(?:html|body)[^>]*style="[^"]*background:\s*light-dark\((#[0-9a-fA-F]{6}), (#[0-9a-fA-F]{6})\)/g,
      ),
    ];
    expect(inline.length, "html と body の両方にインラインの背景が要る").toBe(
      2,
    );
    for (const m of inline) {
      expect(m[1]!.toLowerCase()).toBe(light);
      expect(m[2]!.toLowerCase()).toBe(want);
    }

    const term = read("pane-apps/terminal/ui/views/theme.ts").match(
      /background:\s*"(#[0-9a-fA-F]{6})"/,
    )?.[1];
    expect(term?.toLowerCase()).toBe(want);
  });
});

describe("ページの上に重ねる間（data-page-overlay。#255）", () => {
  it("html と body のインラインの背景を !important で透かす（無いと、ページの場所が塗られてページが見えない）", () => {
    const css = read("pane-apps/browser/ui/views/browser.css");
    const rule = css.match(
      /html\[data-page-overlay\],\s*html\[data-page-overlay\] body\s*\{([^}]*)\}/,
    );
    assert(rule, "html と body の両方を透かす規則が無い");
    expect(rule[1]).toMatch(/background:\s*transparent\s*!important/);
  });
});
