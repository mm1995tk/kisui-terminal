// Tab に並べる App（apps/ の browser・db・editor・media・terminal）の、依存の向きの見張り（決まりは docs/design/frontend-structure.md の
// 「App の置き場」）。App は、ほかの App を読まない。Pane の土台（ui/gui/src/panes/）は使ってよい。
// ソースの import の文面を読んで確かめる（ui/gui/src/architecture.test.ts と同じ）。apps/editor は、Window の画面のコード（ui/gui/frontend/）だけを見る（ほかは Go）。
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path/posix";
import { describe, it } from "node:test";

import { APPS, appFiles } from "./testFiles.ts";

/** file（根からの相対）の import の行き先を、根からの相対にする。パッケージの名前はそのまま返す。 */
export function targetsOf(file: string, src: string): string[] {
  const re =
    /\bfrom\s+"([^"]+)"|\bimport\s+"([^"]+)"|\bimport\(\s*"([^"]+)"\s*\)/g;
  return [...src.matchAll(re)]
    .map((m) => (m[1] ?? m[2] ?? m[3])!)
    .map((spec) => {
      if (spec.startsWith("."))
        return path.normalize(path.join(path.dirname(file), spec));
      if (spec.startsWith("#gui/")) return `ui/gui/src/${spec.slice(5)}`;
      return spec.startsWith("#") ? spec.slice(1) : spec;
    });
}

const sources = new Map(
  [...appFiles(/\.tsx?$/)]
    .filter(([f]) => !/\.(test|stories)\.tsx?$/.test(f))
    .map(([f, url]) => [f, readFileSync(url, "utf8")] as const),
);

/** under に当たるファイルの import のうち、bad に当たるものを「ファイル -> 行き先」で返す。 */
function violations(
  under: RegExp,
  bad: (target: string, file: string) => boolean,
): string[] {
  return [...sources]
    .filter(([f]) => under.test(f))
    .flatMap(([f, src]) =>
      targetsOf(f, src)
        .filter((t) => bad(t, f))
        .map((t) => `${f} -> ${t}`),
    );
}

const GUI = "ui/gui/src/";
/** apps/ の App の、画面のコードを置くフォルダの名前（正規表現の部品）。 */
const APP = `(?:${APPS.join("|")})`;
const FEATURES = new RegExp(`^apps/${APP}/features/`);
const UI = new RegExp(`^apps/${APP}/ui/`);
const I18N = new RegExp(`^apps/${APP}/i18n/`);
const KNOWN = new RegExp(`^apps/${APP}/(features|ui|infrastructure|i18n)/`);

describe("apps/ の依存の向き", () => {
  it("どの App も、features/・ui/・infrastructure/・i18n/ だけを持つ", () => {
    for (const app of APPS)
      assert.ok(
        [...sources.keys()].some((f) => f.startsWith(`apps/${app}/`)),
        app,
      );
    assert.deepEqual(
      [...sources.keys()].filter((f) => !KNOWN.test(f)),
      [],
    );
  });

  it("App は、ほかの App を読まない", () => {
    assert.deepEqual(
      violations(/./, (t, f) => {
        const own = f.split("/").slice(0, 2).join("/");
        return t.startsWith("apps/") && !t.startsWith(`${own}/`);
      }),
      [],
    );
  });

  it("App は、画面（ui/main-window・ui/detached-window・ui/utilities）・App の登録表（registry）・起動の index.tsx を読まない（共に使う部品は ui/modules か、根の ui-kit/ に置く）", () => {
    assert.deepEqual(
      violations(
        /./,
        (t) =>
          t === `${GUI}index.tsx` ||
          t.startsWith(`${GUI}registry/`) ||
          t === `${GUI}ui/main-window` ||
          t.startsWith(`${GUI}ui/main-window/`) ||
          t.startsWith(`${GUI}ui/detached-window/`) ||
          t.startsWith(`${GUI}ui/utilities/`),
      ),
      [],
    );
  });

  it("App の features/ と ui/ は、外の実装（infrastructure）と Tauri の API を読まない（受け口で受け取る）", () => {
    assert.deepEqual(
      violations(
        /^(?!apps\/\w+\/infrastructure\/)/,
        (t) =>
          t.startsWith("@tauri-apps/") ||
          /^apps\/\w+\/infrastructure\//.test(t) ||
          (t.startsWith(`${GUI}infrastructure/`) &&
            !t.startsWith(`${GUI}infrastructure/rpc/`)),
      ),
      [],
    );
  });

  it("App の infrastructure/ は、画面（ui/）と、kisui の外の実装を読まない", () => {
    assert.deepEqual(
      violations(
        /^apps\/\w+\/infrastructure\//,
        (t) =>
          UI.test(t) ||
          t.startsWith("ui-kit/") ||
          t.startsWith(`${GUI}ui/`) ||
          (t.startsWith(`${GUI}infrastructure/`) &&
            !t.startsWith(`${GUI}infrastructure/rpc/`)),
      ),
      [],
    );
  });

  it("App の features/ は、画面（ui/）と、Pane の土台の画面の部品を読まない", () => {
    assert.deepEqual(
      violations(
        FEATURES,
        (t) =>
          UI.test(t) ||
          t.startsWith(`${GUI}ui/`) ||
          (t.startsWith("ui-kit/") && t !== "ui-kit/ime.ts") ||
          (t.startsWith(`${GUI}panes/`) &&
            (!t.endsWith(".ts") || t.endsWith("/app.ts"))),
      ),
      [],
    );
  });

  it("App の i18n/ は、kisui の文の表（ui/gui/src/i18n/）のほかを読まない", () => {
    assert.deepEqual(
      violations(
        I18N,
        (t, f) =>
          !t.startsWith(`${GUI}i18n/`) && path.dirname(t) !== path.dirname(f),
      ),
      [],
    );
  });

  it("App は、文を自分の i18n/ から引く（kisui の T を直に使わない。App の表のキーを引けないため）", () => {
    assert.deepEqual(
      [...sources]
        .filter(([f]) => !/\/i18n\//.test(f))
        .filter(([, src]) =>
          /import (type )?\{[^}]*\b(T|Key)\b[^}]*\} from "#gui\/i18n\//.test(
            src,
          ),
        )
        .map(([f]) => f),
      [],
    );
  });

  it("App の features/ は、webview の記録（localStorage）を直に読まず、Detached Window を作る口を持たない", () => {
    const hits = [...sources]
      .filter(([f]) => FEATURES.test(f))
      .filter(([, src]) => {
        const code = src
          .split("\n")
          // コメントの行は見ない（置き場所の説明に localStorage と書いてある）
          .filter((l) => !/^\s*(\/\/|\*|\/\*)/.test(l))
          .map((l) => l.replace(/\/\/.*$/, ""));
        return (
          code.some((l) => /\blocalStorage\b/.test(l)) ||
          /detached[_-]?window/i.test(src)
        );
      })
      .map(([f]) => f);
    assert.deepEqual(hits, []);
  });

  it("import の行き先を、根からの相対にする", () => {
    assert.deepEqual(
      targetsOf(
        "apps/db/ui/A.tsx",
        [
          `import { a } from "../features/a.ts";`,
          `import { T } from "#gui/i18n/index.ts";`,
          `import "#gui/panes/pane.css";`,
          `import type { M } from "#apps/media/features/m.ts";`,
          `import { x } from "solid-js";`,
        ].join("\n"),
      ),
      [
        "apps/db/features/a.ts",
        "ui/gui/src/i18n/index.ts",
        "ui/gui/src/panes/pane.css",
        "apps/media/features/m.ts",
        "solid-js",
      ],
    );
  });
});
