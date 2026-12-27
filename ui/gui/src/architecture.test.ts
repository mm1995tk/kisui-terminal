// ui/gui/src の配置と依存の向きの見張り（#313。決まりは docs/design/frontend-structure.md）。
// ファイルを足したり移したりした人が、機能（features/）に画面や Tauri を持ち込んだり、
// 画面（ui/）から外の実装（infrastructure/）を直に読んだりしないようにする。
// ソースの import の文面を読んで確かめる（node --test は JSX を読めないので、動かさずに読む）。
import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import path from "node:path/posix";
import { describe, it } from "node:test";

const root = new URL("./", import.meta.url);

/** ui/gui/src の .ts・.tsx（テストは除く）。パスは ui/gui/src からの相対（区切りは /）。 */
const files = readdirSync(root, { recursive: true, encoding: "utf8" })
  .map((f) => f.replaceAll("\\", "/"))
  .filter((f) => /\.tsx?$/.test(f) && !/\.test\.tsx?$/.test(f))
  .sort();

/** ソースの中の import の行き先（`from "…"`・`import "…"`・`import("…")`）。型だけの import も含む。 */
export function importsOf(src: string): string[] {
  const out: string[] = [];
  const re =
    /\bfrom\s+"([^"]+)"|\bimport\s+"([^"]+)"|\bimport\(\s*"([^"]+)"\s*\)/g;
  for (const m of src.matchAll(re)) out.push((m[1] ?? m[2] ?? m[3])!);
  return out;
}

/** file（ui/gui/src からの相対）の中の import を、ui/gui/src からの相対のパスにする。パッケージの名前はそのまま返す。 */
function resolved(file: string, spec: string): string {
  if (!spec.startsWith(".")) return spec;
  return path.normalize(path.join(path.dirname(file), spec));
}

const imports = new Map(
  files.map((f) => [
    f,
    importsOf(readFileSync(new URL(f, root), "utf8")).map((s) =>
      resolved(f, s),
    ),
  ]),
);

/** dir の下のファイルのうち、bad に当たる import を持つものを「ファイル -> 行き先」で返す。 */
function violations(
  under: (file: string) => boolean,
  bad: (target: string, file: string) => boolean,
): string[] {
  const out: string[] = [];
  for (const [f, targets] of imports) {
    if (!under(f)) continue;
    for (const t of targets) if (bad(t, f)) out.push(`${f} -> ${t}`);
  }
  return out;
}

const inDir = (dir: string) => (f: string) => f.startsWith(`${dir}/`);

describe("ui/gui/src の配置と依存の向き", () => {
  it("ui/gui/src の .ts・.tsx を読んでいる", () => {
    assert.ok(files.includes("index.tsx"));
    assert.ok(files.includes("ui/main-window/page.tsx"));
    assert.ok(files.includes("features/sessions/controller.ts"));
    assert.ok(files.includes("infrastructure/tauri/shell.ts"));
    assert.ok(
      imports.get("ui/main-window/page.tsx")!.includes("features/compose.ts"),
    );
  });

  it("import の文面から行き先を取り出す", () => {
    assert.deepEqual(
      importsOf(
        [
          `import { a } from "./a.ts";`,
          `import type {\n  B,\n} from "../b.ts";`,
          `import "./c.css";`,
          `const { D } = await import("./d.tsx");`,
          `export { e } from "pkg/e";`,
        ].join("\n"),
      ),
      ["./a.ts", "../b.ts", "./c.css", "./d.tsx", "pkg/e"],
    );
  });

  it("ui/gui/src の直下に置くのは、起動の index.tsx だけ（ほかは ui・features・registry・infrastructure・panes・i18n・assets のどれかに置く）", () => {
    const top = new Set(files.map((f) => f.split("/")[0]));
    assert.deepEqual(
      [...top].sort(),
      [
        "features",
        "i18n",
        "index.tsx",
        "infrastructure",
        "panes",
        "registry",
        "ui",
      ].sort(),
    );
  });

  it("Tauri の API（@tauri-apps/*）を読むのは infrastructure/tauri だけ（App の分は apps/<名前>/infrastructure）", () => {
    assert.deepEqual(
      violations(
        (f) => !f.startsWith("infrastructure/tauri/"),
        (t) => t.startsWith("@tauri-apps/"),
      ),
      [],
    );
  });

  it("features は、画面（ui/）にも、App の登録表（registry/）にも、外の実装（infrastructure/tauri・infrastructure/storage）にも依存しない", () => {
    // kisui serve との取り決め（infrastructure/rpc。型・エラーコードと、輸送路を受け取って動くクライアント）だけは使ってよい
    assert.deepEqual(
      violations(
        inDir("features"),
        (t) =>
          t.startsWith("ui/") ||
          t.startsWith("registry/") ||
          t === "index.tsx" ||
          (t.startsWith("infrastructure/") &&
            !t.startsWith("infrastructure/rpc/")),
      ),
      [],
    );
  });

  it("features は、Pane の土台（panes/）の画面の部品（.tsx・.css と、部品の取り決め app.ts）を読まない（規則の .ts だけ）", () => {
    assert.deepEqual(
      violations(
        inDir("features"),
        (t) =>
          t.startsWith("panes/") &&
          (!t.endsWith(".ts") || t.endsWith("/app.ts")),
      ),
      [],
    );
  });

  it("App（apps/）を読むのは、App の登録表（registry/）だけ（見本の *.stories.tsx は除く）", () => {
    assert.deepEqual(
      violations(
        (f) => !inDir("registry")(f) && !f.endsWith(".stories.tsx"),
        (t) => t.startsWith("#apps/"),
      ),
      [],
    );
  });

  it("features は、ブラウザの記録（localStorage）を直に読まない（KeyValueStore で受け取る）", () => {
    const hits: string[] = [];
    for (const f of files.filter(inDir("features"))) {
      const code = readFileSync(new URL(f, root), "utf8")
        .split("\n")
        // コメントの行は見ない（置き場所の説明に localStorage と書いてある）
        .filter((l) => !/^\s*(\/\/|\*|\/\*)/.test(l));
      if (code.some((l) => /\blocalStorage\b/.test(l.replace(/\/\/.*$/, ""))))
        hits.push(f);
    }
    assert.deepEqual(hits, []);
  });

  it("ui は、外の実装（infrastructure/tauri・infrastructure/storage）を直に読まない（Ports で受け取る。本物を渡すのは index.tsx）", () => {
    assert.deepEqual(
      violations(
        inDir("ui"),
        (t) =>
          t.startsWith("infrastructure/tauri/") ||
          t.startsWith("infrastructure/storage/") ||
          t === "index.tsx",
      ),
      [],
    );
  });

  it("infrastructure は、画面（ui/）に依存しない", () => {
    assert.deepEqual(
      violations(
        inDir("infrastructure"),
        (t) => t.startsWith("ui/") || t === "index.tsx",
      ),
      [],
    );
  });

  it("メインウィンドウ（ui/main-window）・Detached Window（ui/detached-window）・常駐ツール（ui/utilities）は、互いを読まない（共に使う部品は ui/modules か、根の ui-kit/ に置く）", () => {
    assert.ok(files.includes("ui/detached-window/page.tsx"));
    const screens = ["ui/main-window", "ui/detached-window", "ui/utilities"];
    assert.deepEqual(
      screens.flatMap((own) =>
        violations(inDir(own), (t) =>
          screens.some((other) => other !== own && t.startsWith(`${other}/`)),
        ),
      ),
      [],
    );
  });

  it("共有の部品（ui/modules）は、画面（ui/main-window・ui/detached-window・ui/utilities）を読まない", () => {
    assert.deepEqual(
      violations(
        inDir("ui/modules"),
        (t) =>
          t.startsWith("ui/main-window/") ||
          t.startsWith("ui/detached-window/") ||
          t.startsWith("ui/utilities/"),
      ),
      [],
    );
  });

  it("Detached Window の画面（ui/detached-window）は、webview の記録（localStorage など）に触らない（状態を書くのは Main Window の画面だけ）", () => {
    const hits: string[] = [];
    for (const f of files.filter(inDir("ui/detached-window"))) {
      const code = readFileSync(new URL(f, root), "utf8")
        .split("\n")
        // コメントの行は見ない（決まりの説明に localStorage と書いてある）
        .filter((l) => !/^\s*(\/\/|\*|\/\*)/.test(l));
      if (
        code.some((l) =>
          /\b(localStorage|sessionStorage|indexedDB)\b/.test(
            l.replace(/\/\/.*$/, ""),
          ),
        )
      )
        hits.push(f);
    }
    assert.deepEqual(hits, []);
  });

  it("Detached Window を作る・閉じる・前に出す命令（detached_window_…）を、Pane の中のコマンド（window.run の受け持ち）から呼べない", () => {
    // 命令を呼ぶのは infrastructure/tauri だけ（上のテスト）で、機能はそれを受け口（Ports）で受け取る。
    // window.run の受け持ちは features/ にあるので、features/ のどこにも Detached Window を作る口が無ければ、
    // `kisui` コマンド（ペインのプログラム）から Detached Window を開けない。利用者に見える操作を足すときも、
    // window.run の受け持ち（…Commands.ts・windowRun.ts）には足さない（#606）
    const hits: string[] = [];
    for (const f of files.filter(inDir("features"))) {
      if (f === "features/workspaces/detachedWindow.ts") continue;
      const src = readFileSync(new URL(f, root), "utf8");
      if (/detached[_-]?window/i.test(src)) hits.push(f);
    }
    assert.deepEqual(hits, []);
    assert.doesNotMatch(
      readFileSync(
        new URL("features/workspaces/detachedWindow.ts", root),
        "utf8",
      ),
      /detached_window_|invoke|WindowCommand/,
    );
  });

  it("features と infrastructure は、画面の部品（ui-kit/ の components・styles）を読まない（キーの見分け方 ime.ts だけ）", () => {
    assert.deepEqual(
      violations(
        (f) => f.startsWith("features/") || f.startsWith("infrastructure/"),
        (t) => t.startsWith("#ui-kit/") && t !== "#ui-kit/ime.ts",
      ),
      [],
    );
  });

  it("App の、外への頼みの本物（apps/<名前>/infrastructure）を読むのは registry/os.ts だけ", () => {
    assert.deepEqual(
      violations(
        (f) => f !== "registry/os.ts",
        (t) => /^#apps\/[^/]+\/infrastructure\//.test(t),
      ),
      [],
    );
  });

  it("外への頼みの本物（infrastructure/tauri・infrastructure/storage）を組み立てるのは index.tsx", () => {
    const users = [...imports]
      .filter(
        ([f, targets]) =>
          !f.startsWith("infrastructure/") &&
          targets.some(
            (t) =>
              t.startsWith("infrastructure/tauri/") ||
              t.startsWith("infrastructure/storage/"),
          ),
      )
      .map(([f]) => f);
    assert.deepEqual(users, ["index.tsx"]);
  });
});
