import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { headsOf } from "./heads.ts";
import type { Bar, View } from "../../schema/wire.ts";

const bar = (s: string): Bar => ({ left: [{ s }], bg: "tab.bg", shrink: -1 });
const text = (head: Bar): View => ({
  kind: "text",
  key: head.left![0]!.s,
  id: "a",
  head,
});

describe("headsOf", () => {
  const [a, b] = [text(bar("a.go")), text(bar("b.go"))];

  it("区画が 1 つなら、その見出しを帯に出す", () => {
    const got = headsOf([], a);
    assert.equal(got.top?.left?.[0]?.s, "a.go");
    assert.equal(got.sole, true);
    // 中を 2 つに分けた区画（差分の左右・プレビュー）も、区画としては 1 つ
    const diff = { kind: "split", border: "diff", head: bar("d.go") } as View;
    assert.equal(headsOf([], diff).top?.left?.[0]?.s, "d.go");
  });

  it("左右に分けているときは、帯には出さず、それぞれの区画に任せる", () => {
    const two = {
      kind: "split",
      border: "panes",
      first: a,
      second: b,
    } as View;
    assert.deepEqual(headsOf([], two), {
      top: undefined,
      rest: [],
      sole: false,
    });
  });

  it("差分モードでは、比べているものを帯に出し、注意は下に残す", () => {
    const got = headsOf([bar("DIFF"), bar("⚠")], a);
    assert.equal(got.top?.left?.[0]?.s, "DIFF");
    assert.deepEqual(got.rest, [bar("⚠")]);
    assert.equal(got.sole, false);
  });

  it("何も開いていなければ、何も出さない", () => {
    assert.equal(headsOf([], null).top, undefined);
  });
});
