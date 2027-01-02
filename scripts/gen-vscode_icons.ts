// @iconify-json/vscode-icons の icons.json から、ファイルツリーが使う絵だけを抜き出して
// pane-apps/editor/gui/frontend/views/vscode_icons.gen.ts に書く（scripts/update-vscode-icons.sh が呼ぶ）。
// 1 つの画面に多くの絵を並べるので、絵の中の id（グラデーションなど）は絵の名前を前に付けて、ほかの絵の id とぶつからないようにする。
import { readFileSync, writeFileSync } from "node:fs";

import { allIconNames } from "../pane-apps/editor/gui/frontend/features/file_icons.ts";

interface IconSet {
  width?: number;
  height?: number;
  icons: Record<string, { body: string; width?: number; height?: number }>;
}

const [src, version] = process.argv.slice(2);
if (!src || !version) {
  console.error(
    "usage: node scripts/gen-vscode_icons.ts <icons.json> <version>",
  );
  process.exit(2);
}
const set = JSON.parse(readFileSync(src, "utf8")) as IconSet;
const dest = "pane-apps/editor/gui/frontend/views/vscode_icons.gen.ts";

/** 絵の中の id と、それを指す url(#…)・href="#…" に、前置きを付ける */
function prefixIds(body: string, prefix: string): string {
  const ids = [...body.matchAll(/\sid="([^"]+)"/g)].map((m) => m[1]);
  let out = body;
  for (const id of ids) {
    const esc = id.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    out = out
      .replace(new RegExp(`(\\sid=")${esc}"`, "g"), `$1${prefix}${id}"`)
      .replace(new RegExp(`url\\(#${esc}\\)`, "g"), `url(#${prefix}${id})`)
      .replace(new RegExp(`(href=")#${esc}"`, "g"), `$1#${prefix}${id}"`);
  }
  return out;
}

/** 絵に使ってよい要素。これ以外（<script>・<foreignObject>・<img> など）を含む絵は断る */
const ALLOWED_ELEMENTS = new Set(
  [
    "circle",
    "clipPath",
    "defs",
    "ellipse",
    "feGaussianBlur",
    "filter",
    "g",
    "line",
    "linearGradient",
    "mask",
    "path",
    "polygon",
    "polyline",
    "radialGradient",
    "rect",
    "stop",
    "symbol",
    "use",
  ].map((e) => e.toLowerCase()),
);

/** 絵に使ってよい属性。style のように CSS を書ける属性は入れない（CSS の関数やエスケープで外を指せるので） */
const ALLOWED_ATTRIBUTES = new Set(
  [
    "class",
    "clip-path",
    "clip-rule",
    "color-interpolation-filters",
    "cx",
    "cy",
    "d",
    "fill",
    "fill-opacity",
    "fill-rule",
    "filter",
    "fx",
    "fy",
    "gradientTransform",
    "gradientUnits",
    "height",
    "href",
    "id",
    "mask",
    "offset",
    "opacity",
    "points",
    "r",
    "rx",
    "ry",
    "stdDeviation",
    "stop-color",
    "stop-opacity",
    "stroke",
    "stroke-dasharray",
    "stroke-linecap",
    "stroke-linejoin",
    "stroke-miterlimit",
    "stroke-opacity",
    "stroke-width",
    "transform",
    "viewBox",
    "width",
    "x",
    "x1",
    "x2",
    "y",
    "y1",
    "y2",
  ].map((a) => a.toLowerCase()),
);

/** 絵は TreeIconView で innerHTML に入るので、動くものや外を指すものを含む絵は断る。当たれば理由を返す */
function unsafe(body: string): string | undefined {
  const elements = [...body.matchAll(/<\s*([a-z][\w:-]*)/gi)];
  for (const m of elements)
    if (!ALLOWED_ELEMENTS.has(m[1].toLowerCase())) return `<${m[1]}>`;
  // 引用符の中の > でタグが終わったと見なさないよう、引用符の中は飛ばす
  const tags = [
    ...body.matchAll(/<\s*[a-z][\w:-]*((?:"[^"]*"|'[^']*'|[^"'>])*)>/gi),
  ];
  // 引用符が閉じないタグは上で拾えず、属性を見られないので、要素の数と合わなければ断る
  if (tags.length !== elements.length) return "閉じない引用符";
  for (const tag of tags)
    for (const a of tag[1].matchAll(/([^\s/"'=<>]+)\s*=/g))
      if (!ALLOWED_ATTRIBUTES.has(a[1].toLowerCase())) return `${a[1]}= の属性`;
  // 値の中の CSS のエスケープ（u\72l( で url( になる）と image-set() も、外を指せるので断る
  if (body.includes("\\")) return "\\";
  // innerHTML は値の中の文字参照（&#117; で u）を戻してから CSS に渡すので、& も断る
  if (body.includes("&")) return "&";
  if (/image-set/i.test(body)) return "image-set";
  // 属性の前の区切りは空白のほか、/ や引用符でもよい（HTML の構文）
  if (/[\s/"']on[a-z]+\s*=/i.test(body)) return "on… の属性";
  if (/javascript:/i.test(body)) return "javascript:";
  // 引用符の種類を問わず、href と url() は絵の中（#…）だけを指す
  for (const m of body.matchAll(/href\s*=\s*(["']?)([^"'\s>]*)/gi))
    if (!m[2].startsWith("#")) return `href=${m[2]}`;
  for (const m of body.matchAll(/url\(\s*(["']?)([^"')\s]*)/gi))
    if (!m[2].startsWith("#")) return `url(${m[2]})`;
  return undefined;
}

const missing: string[] = [];
const rejected: string[] = [];
const lines: string[] = [];
for (const name of allIconNames()) {
  const icon = set.icons[name];
  if (!icon) {
    missing.push(name);
    continue;
  }
  const bad = unsafe(icon.body);
  if (bad !== undefined) {
    rejected.push(`${name}（${bad}）`);
    continue;
  }
  const w = icon.width ?? set.width ?? 16;
  const h = icon.height ?? set.height ?? 16;
  const body = prefixIds(icon.body, `vsi-${name}-`);
  lines.push(
    `  ${JSON.stringify(name)}: { viewBox: "0 0 ${w} ${h}", body: ${JSON.stringify(body)} },`,
  );
}
if (missing.length > 0) {
  console.error(`gen-vscode-icons: icons.json にない絵: ${missing.join(", ")}`);
  process.exit(1);
}
if (rejected.length > 0) {
  console.error(`gen-vscode-icons: 危ないものを含む絵: ${rejected.join(", ")}`);
  process.exit(1);
}

writeFileSync(
  dest,
  `// 生成物。手で直さない（scripts/update-vscode-icons.sh で作り直す）。
// 絵は vscode-icons（https://github.com/vscode-icons/vscode-icons）のもの。@iconify-json/vscode-icons ${version} から抜き出し、id に前置きを付けた。
// アイコンの絵のライセンスは CC BY-SA 4.0（https://creativecommons.org/licenses/by-sa/4.0/）。app/desktop/src/assets/vscode-icons-LICENSE.txt を見ること。

import type { TreeIconName } from "../features/file_icons.ts";

/** vscode-icons の絵 1 つ。<svg> の viewBox と中身を持つ。 */
export interface VscodeIcon {
  viewBox: string;
  /** <svg> の中身 */
  body: string;
}

/** ファイルツリーの絵。キーは、pane-apps/editor/gui/frontend/features/file_icons.ts の iconFor が返しうる絵の名前。 */
export const VSCODE_ICONS: Readonly<Record<TreeIconName, VscodeIcon>> = {
${lines.join("\n")}
};
`,
);
console.log(`gen-vscode-icons: ${lines.length} 個の絵を ${dest} に書いた`);
