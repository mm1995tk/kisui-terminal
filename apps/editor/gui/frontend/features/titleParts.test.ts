import assert from "node:assert/strict";
import { test } from "node:test";

import { titleParts } from "./titleParts.ts";

const icon = { s: " \u{F0137}", do: "copy-path" };
const name = { s: " a.go ", do: "copy-path" };
const added = { s: " +1" };
const split = { s: " [split]", do: "diff-split" };

test("コピーの印とファイル名は、1 つの押せるものにまとまる", () => {
  assert.deepEqual(titleParts([icon, name, added], 1), [
    {
      do: "copy-path",
      items: [
        { s: icon, shrinks: false, icon: true },
        { s: name, shrinks: true, icon: false },
      ],
    },
    { do: undefined, items: [{ s: added, shrinks: false, icon: false }] },
  ]);
});

test("操作が違えば、隣り合っていても分ける", () => {
  assert.deepEqual(
    titleParts([name, split], -1).map((p) => p.do),
    ["copy-path", "diff-split"],
  );
});

test("字の無いものは並べず、縮めるものの番号もずれない", () => {
  const parts = titleParts([{ s: "  " }, name], 1);
  assert.equal(parts.length, 1);
  assert.equal(parts[0]!.items[0]!.shrinks, true);
});

test("アイコンの代わりの語（file-icons = false）は、アイコンとして扱わない", () => {
  const parts = titleParts([{ s: " copy ", do: "copy-path" }, name], 1);
  assert.deepEqual(
    parts[0]!.items.map((i) => i.icon),
    [false, false],
  );
});
