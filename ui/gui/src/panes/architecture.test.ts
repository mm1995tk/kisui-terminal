// panes/ の依存の向きの見張り（決まりは docs/design/panes.md）。panes/ は、Tab に並べる App（ターミナル・ブラウザ・DB…）の
// どれも知らない土台なので、panes/ の外のコードを読まない。
import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import path from "node:path/posix";
import { describe, it } from "node:test";

const root = new URL("./", import.meta.url);

/** panes/ の .ts・.tsx。パスは panes からの相対（区切りは /）。 */
const files = readdirSync(root, { recursive: true, encoding: "utf8" })
  .map((f) => f.replaceAll("\\", "/"))
  .filter((f) => /\.tsx?$/.test(f))
  .sort();

/** 動かすときに panes/ の外から読んでよいパッケージ（テストは node: も読む）。 */
const PACKAGES = ["solid-js"];

/** file の import のうち、panes/ の外のもの。 */
export function outside(file: string, src: string): string[] {
  const re =
    /\bfrom\s+"([^"]+)"|\bimport\s+"([^"]+)"|\bimport\(\s*"([^"]+)"\s*\)/g;
  const test = /\.test\.tsx?$/.test(file);
  return [...src.matchAll(re)]
    .map((m) => (m[1] ?? m[2] ?? m[3])!)
    .filter((spec) => {
      if (spec.startsWith("."))
        return path
          .normalize(path.join(path.dirname(file), spec))
          .startsWith("..");
      if (test && spec.startsWith("node:")) return false;
      return !PACKAGES.includes(spec);
    });
}

describe("panes/ の依存の向き", () => {
  it("panes/ は、panes/ の中と solid-js だけを読む", () => {
    assert.ok(files.includes("PaneGrid.tsx"));
    const hits = files
      .filter((f) => f !== "architecture.test.ts")
      .flatMap((f) =>
        outside(f, readFileSync(new URL(f, root), "utf8")).map(
          (t) => `${f} -> ${t}`,
        ),
      );
    assert.deepEqual(hits, []);
  });

  it("panes/ の外を読む import を見つける", () => {
    assert.deepEqual(
      outside(
        "a.tsx",
        [
          `import { b } from "./b.ts";`,
          `import "./x/c.css";`,
          `import { T } from "../i18n/index.ts";`,
          `import { d } from "coneko-term";`,
          `import { e } from "solid-js";`,
        ].join("\n"),
      ),
      ["../i18n/index.ts", "coneko-term"],
    );
  });
});
