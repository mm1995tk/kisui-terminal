// kisui のサイドバーに出すときの、木の項目の DOM。行の高さ・矢印・アイコンは、サイドバーのほかの一覧にそろえる。
// 色は、エディタの Pane と同じく、shj のテーマのもの（editor.css の .ed-outer）。

import { iconFor } from "../features/fileIcons.ts";
import type { TreeNode, TreeView } from "../../schema/wire.ts";
import { colorOf, type SpanMaker } from "./spans.ts";
import { VSCODE_ICONS } from "./vscodeIcons.gen.ts";

/** 行の高さ（px）。editor.css の .ed-side-row と同じ。 */
export const SIDE_ROW_PX = 22;

const el = (cls: string, text = ""): HTMLElement => {
  const e = document.createElement("span");
  e.className = cls;
  e.textContent = text;
  return e;
};

/** 同じ絵は、見本を写して（cloneNode）使う。 */
const samples = new Map<string, SVGSVGElement>();

function svg(cls: string, viewBox: string, body: string): SVGSVGElement {
  let sample = samples.get(body);
  if (!sample) {
    sample = document.createElementNS("http://www.w3.org/2000/svg", "svg");
    sample.setAttribute("class", cls);
    sample.setAttribute("width", "16");
    sample.setAttribute("height", "16");
    sample.setAttribute("viewBox", viewBox);
    sample.setAttribute("aria-hidden", "true");
    sample.innerHTML = body;
    samples.set(body, sample);
  }
  return sample.cloneNode(true) as SVGSVGElement;
}

/** 開閉の矢印。フォルダでなければ、同じ幅を空ける。 */
function chevron(node: TreeNode): Element {
  if (!node.fold) return el("ed-side-chevron");
  const d = node.fold === "open" ? "M4 6l4 4 4-4" : "M6 4l4 4-4 4";
  return svg("ed-side-chevron", "0 0 16 16", `<path d="${d}" />`);
}

function fileIcon(node: TreeNode): Element {
  const { name } = iconFor(node.label.s, !!node.fold, node.fold === "open");
  const icon = VSCODE_ICONS[name] ?? VSCODE_ICONS["default-file"]!;
  return svg("ed-side-icon", icon.viewBox, icon.body);
}

/** 項目 1 つの要素。 */
export function sideRow(
  node: TreeNode,
  view: TreeView,
  spans: SpanMaker,
): HTMLElement {
  const row = document.createElement("div");
  row.className = "ed-side-row";
  row.setAttribute("role", "treeitem");
  row.setAttribute("aria-level", String(node.depth + 1));
  row.setAttribute("aria-selected", String(!!node.selected));
  if (node.fold)
    row.setAttribute("aria-expanded", String(node.fold === "open"));
  if (node.selected) row.dataset.selected = "";
  if (node.current) row.dataset.current = "";
  row.title = node.label.s;
  for (let i = 0; i < node.depth; i++) row.append(el("ed-side-guide"));
  row.append(chevron(node));
  const right = (node.right ?? []).map((s) => ({ ...s, s: s.s.trim() }));
  if (view.menu) {
    // ファイルツリー：名前の色は git の状態
    row.append(fileIcon(node));
    if (node.label.fg === "dim") row.dataset.dim = "";
    else row.style.color = colorOf(spans.colors, node.label.fg) ?? "";
  }
  row.append(el("ed-side-name", node.label.s));
  if (node.mark?.s.trim()) row.append(...spans.all([node.mark]));
  const marks = spans.all(right);
  // ファイルツリーの git の状態と、変更の一覧の種類は、右端にそろえる 1 字
  if (view.menu) for (const m of marks) m.classList.add("ed-side-letter");
  row.append(...marks);
  if (!view.menu && node.icon) {
    for (const letter of spans.all([{ ...node.icon, s: node.icon.s.trim() }])) {
      letter.classList.add("ed-side-letter");
      row.append(letter);
    }
  }
  return row;
}
