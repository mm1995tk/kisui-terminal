import { expect, test } from "vitest";

import { titleParts } from "./titleParts.ts";

const icon = { s: " \u{F0137}", do: "copy-path" };
const name = { s: " a.go ", do: "copy-path" };
const added = { s: " +1" };
const split = { s: " [split]", do: "diff-split" };

test("コピーの印とファイル名は、1 つの押せるものにまとまる", () => {
  expect(titleParts([icon, name, added], 1)).toStrictEqual([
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
  expect(titleParts([name, split], -1).map((p) => p.do)).toStrictEqual([
    "copy-path",
    "diff-split",
  ]);
});

test("字の無いものは並べず、縮めるものの番号もずれない", () => {
  const parts = titleParts([{ s: "  " }, name], 1);
  expect(parts.length).toBe(1);
  expect(parts[0]!.items[0]!.shrinks).toBe(true);
});

test("アイコンの代わりの語（file-icons = false）は、アイコンとして扱わない", () => {
  const parts = titleParts([{ s: " copy ", do: "copy-path" }, name], 1);
  expect(parts[0]!.items.map((i) => i.icon)).toStrictEqual([false, false]);
});
