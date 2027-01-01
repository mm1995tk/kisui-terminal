import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { Health, TabItem } from "./rows.ts";
import { tabMark } from "./tabMark.ts";

const machine = (name: string, color: string, health: Health = "up") => ({
  name,
  color,
  health,
});
const LOCAL = machine("Local", "#58a6ff");
const DEVBOX = machine("devbox", "#d2a8ff");

const item = (more: Partial<TabItem> = {}): TabItem => ({
  key: "k",
  kind: "term",
  title: "t",
  path: "",
  tip: "",
  incognito: false,
  closable: true,
  ...more,
});
const page = item({ kind: "browser", favicon: "data:image/png;base64,AA" });
const split = (...members: TabItem[]) =>
  item({ kind: members[0]!.kind, split: true, members });

describe("tabMark", () => {
  it("Pane が 1 つのタブは、種類のアイコン（ページは favicon）と、マシンの色", () => {
    assert.deepEqual(tabMark(item({ machine: LOCAL })), {
      icon: "term",
      color: LOCAL.color,
    });
    assert.deepEqual(tabMark(page), { icon: "browser", favicon: page.favicon });
  });

  it("2 つ以上の Pane を並べた Tab は、中身の種類と数によらず、分割のアイコン 1 つ", () => {
    const term = item({ machine: LOCAL });
    // 1 台のマシンのターミナルだけを分けた Tab（中身は 1 つ）
    assert.equal(tabMark(item({ machine: LOCAL, split: true })).icon, "split");
    // 先頭がページでも、favicon は出さない
    assert.deepEqual(tabMark(split(page, term)), {
      icon: "split",
      color: LOCAL.color,
    });
    assert.equal(tabMark(split(term, page, term, term)).icon, "split");
  });

  it("色は、中身のマシンが全部同じならその色。違うマシンが混ざる・マシンが無いなら付けない", () => {
    const a = item({ machine: LOCAL });
    const b = item({ machine: DEVBOX });
    assert.equal(tabMark(split(a, page, a)).color, LOCAL.color);
    assert.equal(tabMark(split(a, page, b)).color, undefined);
    assert.equal(tabMark(split(page, page)).color, undefined);
    // 色の候補より多いマシンがあると、違うマシンが同じ色になる
    const c = item({ machine: machine("build", LOCAL.color) });
    assert.equal(tabMark(split(a, c)).color, undefined);
  });

  it("つながっていないマシンがいくつあっても、丸は 1 つ。1 つでも切れていれば down、つなぎ直している途中だけなら pending", () => {
    const up = item({ machine: LOCAL });
    const down = machine("devbox", "#d2a8ff", "down");
    const pending = machine("build", "#7ee787", "pending");
    assert.equal(tabMark(split(up, page)).lost, undefined);
    assert.deepEqual(tabMark(split(up, item({ machine: pending }))).lost, {
      health: "pending",
      machines: [pending],
    });
    assert.deepEqual(
      tabMark(
        split(
          item({ machine: pending }),
          item({ machine: down }),
          item({ kind: "db", machine: down }),
        ),
      ).lost,
      { health: "down", machines: [pending, down] },
    );
  });
});
