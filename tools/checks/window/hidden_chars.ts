// 画面のソースに、見えない字（文字の向きを変える字・ゼロ幅の字など）をそのまま書かない。見えている文と、動く中身が食い違うことがあり
// （Trojan Source）、レビューでも気づけない。要るときは、エスケープ（"\u202e"）で書く。
import { expect, it } from "vitest";

import { files, read } from "./files.ts";

it("見えない字を、そのまま書いていない", () => {
  expect(
    [...files("ts"), ...files("tsx"), ...files("css")].filter((f) =>
      /[\p{Cf}\p{Zl}\p{Zp}]/u.test(read(f)),
    ),
  ).toStrictEqual([]);
});
