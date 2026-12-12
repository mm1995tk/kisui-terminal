// @iconify-json/vscode-icons の icons.json から、ファイルツリーが使う絵だけを抜き出して
// app/src/ui/main-window/sidebar/file-tree/vscodeIcons.gen.ts に書く（scripts/update-vscode-icons.sh が呼ぶ）。
// 1 つの画面に多くの絵を並べるので、絵の中の id（グラデーションなど）は絵の名前を前に付けて、ほかの絵の id とぶつからないようにする。
import { readFileSync, writeFileSync } from "node:fs";

import { allIconNames } from "../app/src/features/file-tree/icons.ts";

interface IconSet {
  width?: number;
  height?: number;
  icons: Record<string, { body: string; width?: number; height?: number }>;
}

const [src, version] = process.argv.slice(2);
if (!src || !version) {
  console.error(
    "usage: node scripts/gen-vscode-icons.ts <icons.json> <version>",
  );
  process.exit(2);
}
const set = JSON.parse(readFileSync(src, "utf8")) as IconSet;
const dest = "app/src/ui/main-window/sidebar/file-tree/vscodeIcons.gen.ts";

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

const missing: string[] = [];
const lines: string[] = [];
for (const name of allIconNames()) {
  const icon = set.icons[name];
  if (!icon) {
    missing.push(name);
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

writeFileSync(
  dest,
  `// 生成物。手で直さない（scripts/update-vscode-icons.sh で作り直す）。
// 絵は vscode-icons（https://github.com/vscode-icons/vscode-icons）のもの。@iconify-json/vscode-icons ${version} から抜き出し、id に前置きを付けた。
// アイコンの絵のライセンスは CC BY-SA 4.0（https://creativecommons.org/licenses/by-sa/4.0/）。app/src/assets/vscode-icons-LICENSE.txt を見ること。

/** vscode-icons の絵 1 つ。<svg> の viewBox と中身を持つ。 */
export interface VscodeIcon {
  viewBox: string;
  /** <svg> の中身 */
  body: string;
}

/**
 * ファイルツリーの絵。キーは app/src/features/file-tree/icons.ts の iconFor が返す絵の名前で、
 * allIconNames() の絵だけを持つ（vscodeIcons.test.ts が確かめる）。
 */
export const VSCODE_ICONS: Record<string, VscodeIcon> = {
${lines.join("\n")}
};
`,
);
console.log(`gen-vscode-icons: ${lines.length} 個の絵を ${dest} に書いた`);
