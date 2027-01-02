// 画面のコードのファイルとフォルダの名前を、小文字にそろえる（根の AGENTS.md の "File names of TypeScript"）。大文字の混ざった名前と、
// テストだけのファイル（xxx.test.ts）を止める。`_` と `-` のどちらでつなぐかは、意味の区切りなので、ここでは見ない。
import { globSync } from "node:fs";
import { expect, it } from "vitest";

import { files, root } from "./files.ts";

const WORDS = "[a-z0-9]+(?:[_-][a-z0-9]+)*";
const NAME = new RegExp(
  `^(?:${WORDS}/)*${WORDS}(?:\\.(?:stories|module|gen))?\\.(?:ts|tsx|css)$`,
);

it("ファイルとフォルダの名前は小文字で、xxx.test.ts が無い", () => {
  const all = [
    ...files("ts"),
    ...files("tsx"),
    ...files("css"),
    ...globSync(["app/desktop/tests/**/*.ts", "tools/checks/window/*.ts"], {
      cwd: root,
    }),
  ];
  expect(all.length).toBeGreaterThan(0);
  expect(all.filter((f) => !NAME.test(f))).toStrictEqual([]);
});
