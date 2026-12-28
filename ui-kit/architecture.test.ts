// ui-kit/ の依存の向きの見張り（決まりは docs/design/frontend-structure.md の「画面の部品（ui-kit/）」）。
// ui-kit/ は、App（apps/）と Window（ui/gui/）の両方が使う画面の部品と見た目。どちらの状態も文言も知らないので、
// このリポジトリのほかのコードを読まない。見本（stories）とテストは、アプリに入らないので見ない。
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path/posix";
import { describe, it } from "node:test";

import { kitFiles } from "./testFiles.ts";

/** 使ってよいパッケージ */
const PACKAGE = /^(solid-js(\/web)?|@fontsource\/.+)$/;

/** file（根からの相対）の import のうち、ui-kit/ の外のもの。 */
function outside(file: string, src: string): string[] {
  const re =
    /\bfrom\s+"([^"]+)"|\bimport\s+"([^"]+)"|\bimport\(\s*"([^"]+)"\s*\)/g;
  return [...src.matchAll(re)]
    .map((m) => (m[1] ?? m[2] ?? m[3])!)
    .filter((spec) =>
      spec.startsWith(".")
        ? !path.join(path.dirname(file), spec).startsWith("ui-kit/")
        : !PACKAGE.test(spec),
    );
}

describe("ui-kit/ の依存の向き", () => {
  it("ui-kit/ は、ui-kit/ の中と solid-js と字のパッケージだけを読む", () => {
    const files = [...kitFiles(/\.tsx?$/)].filter(
      ([f]) =>
        !/\.(test|stories)\.tsx?$/.test(f) && f !== "ui-kit/testFiles.ts",
    );
    assert.ok(files.some(([f]) => f === "ui-kit/components/card/Card.tsx"));
    assert.deepEqual(
      files.flatMap(([f, url]) =>
        outside(f, readFileSync(url, "utf8")).map((t) => `${f} -> ${t}`),
      ),
      [],
    );
  });

  it("ui-kit/ の外を読む import を見つける", () => {
    assert.deepEqual(
      outside(
        "ui-kit/components/A.tsx",
        `import { a } from "../ime.ts";\nimport { b } from "#gui/i18n/index.ts";\nimport "../../ui/x.css";`,
      ),
      ["#gui/i18n/index.ts", "../../ui/x.css"],
    );
  });
});
