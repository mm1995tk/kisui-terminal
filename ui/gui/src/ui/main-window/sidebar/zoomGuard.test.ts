// サイドバーの zoom（sidebar.css の .sidebar の zoom: 0.84）の中で、画面の値と CSS の値を混ぜないための見張り（決まりは cssZoom.ts の頭のコメント）。
// #709・#721 で同じ混ざりを 2 回直したので、3 回目を入れないよう、ソースの文面を読んで確かめる（動かさずに読む。architecture.test.ts と同じ）。
//
// 見る範囲（sidebar/ と、サイドバーに出す DB の木 apps/db/ui/tree/ の下の .ts・.tsx。テストと stories は除く）:
//   A. 画面の値を読む（getBoundingClientRect・clientX/Y・pageX/Y・screenX/Y）ファイルは、cssZoom.ts を import している。
//   B. style に位置・大きさ・transform を書く行（`.style.left = …`・`style={{ top: … }}` など）は、
//      その行に cssZoom.ts の関数があるか、「zoom-outside:」のコメントが同じ行か直前の 6 行以内にある。
//      `.style.transform = ""` のように、値を消すだけの行は見ない。
// 「zoom-outside: 理由」は、zoom の外（body の直下に出すメニューや枠など）に書くので、画面の値のまま書いてよい、という印。理由を書く。
//
// 抜け道（機械では止められないもの）:
//   - 値を変数や関数に通してから style に書くと、その行に関数名が無いので、B に当たらない（当たる側に倒しているので、誤検知はこの逆）。
//     逆に、同じ行に screenToCss があれば、変換が正しい向きか・正しい zoom かは見ない。
//   - A は、ファイルに cssZoom.ts の import が 1 つあれば通る。ファイルの中の読む所が全部変換されているかは見ない。
//   - offsetTop・scrollTop・CSS 変数（`--x: …px`）・setAttribute で書く値、sidebar/ の外（paneResize.ts など）のファイルは見ない。
//   - 「zoom-outside」の印は、書いた人の申告で、本当に zoom の外かは確かめない。
import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { describe, it } from "node:test";

import { appFiles } from "#apps/testFiles.ts";

const root = new URL("./", import.meta.url);

const sources = new Map(
  readdirSync(root, { recursive: true, encoding: "utf8" })
    .map((f) => f.replaceAll("\\", "/"))
    .sort()
    .map((f): [string, URL] => [f, new URL(f, root)])
    .concat([...appFiles(/^ui\/tree\//)])
    .filter(([f]) => /\.tsx?$/.test(f) && !/\.(test|stories)\.tsx?$/.test(f)),
);
const files = [...sources.keys()];

const READS_SCREEN = /\bgetBoundingClientRect\b|\b(?:client|page|screen)[XY]\b/;
const IMPORTS_CSS_ZOOM =
  /\bfrom\s+"(?:(?:\.\.?\/)+|#gui\/ui\/main-window\/sidebar\/|#gui\/ui\/components\/)cssZoom\.ts"/;
const CSS_ZOOM_FN =
  /\b(?:screenToCss|cssToScreen|cssHeight|effectiveZoom|multiplyZooms)\b/;
const OUTSIDE = /zoom-outside:/;
// `.style.left = …`・`style={{ top: … }}`・`style={{ "min-height": … }}` の、位置・大きさ・transform
const PROPS =
  "left|right|top|bottom|width|height|min-?width|min-?height|max-?width|max-?height|transform|translate|inset";
const WRITES_STYLE = new RegExp(
  `\\.style\\.(?:${PROPS.replaceAll("-?", "")})\\s*=(?!=)|(?<![\\w-])["']?(?:${PROPS})["']?\\s*:\\s*\`|\\.style\\.setProperty\\(\\s*["'](?:${PROPS})["']`,
  "i",
);
const CLEARS_ONLY = /=\s*(?:""|''|null)\s*;?\s*$/;

function sourceOf(f: string): string {
  return readFileSync(sources.get(f)!, "utf8");
}

/** B に当たる行（style に位置・大きさ・transform を書いていて、変換も印も無い行）を「ファイル:行」で返す。 */
export function unguardedWrites(src: string): number[] {
  const lines = src.split("\n");
  const out: number[] = [];
  lines.forEach((line, i) => {
    if (/^\s*(?:\/\/|\*|\/\*)/.test(line)) return;
    if (!WRITES_STYLE.test(line) || CLEARS_ONLY.test(line)) return;
    if (CSS_ZOOM_FN.test(line)) return;
    const near = lines.slice(Math.max(0, i - 6), i + 1).join("\n");
    if (OUTSIDE.test(near)) return;
    out.push(i + 1);
  });
  return out;
}

describe("サイドバーの zoom の中で、画面の値と CSS の値を混ぜない", () => {
  it("sidebar/ の .ts・.tsx を読んでいる", () => {
    assert.ok(files.includes("drag.ts"));
    assert.ok(files.includes("Sidebar.tsx"));
    assert.ok(files.includes("apps/db/ui/tree/DbTree.tsx"));
  });

  it("A: 画面の値を読むファイルは cssZoom.ts を import している（zoom の外に出すなら zoom-outside: の印）", () => {
    const bad = files.filter((f) => {
      const src = sourceOf(f);
      return (
        READS_SCREEN.test(src) &&
        !IMPORTS_CSS_ZOOM.test(src) &&
        !OUTSIDE.test(src)
      );
    });
    assert.deepEqual(bad, []);
  });

  it("B: style に位置・大きさ・transform を書く行は、cssZoom.ts の関数を通すか、zoom-outside: の印がある", () => {
    const bad = files.flatMap((f) =>
      unguardedWrites(sourceOf(f)).map((n) => `${f}:${n}`),
    );
    assert.deepEqual(bad, []);
  });

  it("B の見分け方: 変換の無い translateY の行は当たり、screenToCss を通す行・印のある行・値を消す行は当たらない", () => {
    assert.deepEqual(
      unguardedWrites("el.style.transform = `translateY(${y}px)`;"),
      [1],
    );
    assert.deepEqual(unguardedWrites("el.style.top = `${r.bottom}px`;"), [1]);
    assert.deepEqual(
      unguardedWrites(
        "el.style.transform = `translateY(${screenToCss(y, z)}px)`;",
      ),
      [],
    );
    assert.deepEqual(
      unguardedWrites(
        "// zoom-outside: body の直下\nel.style.left = `${x}px`;",
      ),
      [],
    );
    assert.deepEqual(unguardedWrites('el.style.transform = "";'), []);
    assert.deepEqual(
      unguardedWrites("<div style={{ left: `${x}px`, top: `${y}px` }} />"),
      [1],
    );
  });
});
