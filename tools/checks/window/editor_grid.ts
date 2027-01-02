// エディタの画面は、行と桁の計算（TypeScript）で置く所と、CSS で描く所が、同じ大きさにそろっていること。
import { expect, it } from "vitest";

import { SIDE_ROW_PX } from "#pane-apps/editor/gui/frontend/views/side_row.ts";
import { files, read } from "./files.ts";

const VIEWS = "pane-apps/editor/gui/frontend/views/";

it("木の行の高さは、CSS と計算で同じ", () => {
  const css = read(`${VIEWS}editor.css`);
  const height = (cls: string) =>
    new RegExp(`\\n\\.${cls} \\{[^}]*?\\n  height: (\\d+)px;`).exec(css)![1];
  const nodePx = /const NODE_PX = (\d+);/.exec(read(`${VIEWS}pane.tsx`));
  expect(height("ed-node")).toBe(nodePx?.[1]);
  expect(height("ed-side-row")).toBe(`${SIDE_ROW_PX}`);
});

// 画面の大きさが等倍でないと、ch に倍率を 2 回掛ける WebKit がある（cell_size.ts）
it("桁の幅に CSS の単位 ch を使わず、測った幅（--ed-ch）で置く", () => {
  const found = ["css", "ts", "tsx"]
    .flatMap(files)
    .filter((f) => f.startsWith(VIEWS))
    .flatMap((f) =>
      read(f)
        .replace(/\/\*[\s\S]*?\*\/|^\s*\/\/.*$/gm, "")
        .split("\n")
        .filter((l) => /[\d}]ch\b/.test(l))
        .map((l) => `${f}: ${l.trim()}`),
    );
  expect(found).toStrictEqual([]);
});

// 幅いっぱいの行は、字の幅の端数の誤差で、わずかにはみ出す。そこで切ると、終わりの字が「…」に替わる（字の幅が 6.6px の Mac で、桁の数が 5 の倍数のとき）
it("桁の数が決まっているポップアップの文章は、CSS で切らない", () => {
  expect(read(`${VIEWS}popups/parts.tsx`)).toMatch(
    /data-fit=\{props\.view\.cols \? "" : undefined\}/,
  );
  expect(read(`${VIEWS}popups/popups.css`)).toMatch(
    /\n\.ed-popup-text\[data-fit\] :is\(\.ed-popup-line, \.ed-row\) \{\n  overflow: visible;\n\}/,
  );
});
