import { createEffect, createMemo, Show, type JSX } from "solid-js";

import { leftOf } from "../features/popups.ts";
import type { Line, TextView } from "../features/wire.ts";
import { BarView } from "./BarView.tsx";
import { inCols } from "./cellSize.ts";
import { useEditorUi } from "./context.ts";
import { rowEl, underEl, type RowLook } from "./rowDom.ts";
import { imageEl } from "./textSurface.ts";

/** 行の差分の印。行に付いていなければ、地の色から決める。 */
function signOf(line: Line): string {
  if (line.sign) return line.sign.s;
  if (line.bg === "diff.add.bg") return "+";
  return line.bg === "diff.del.bg" ? "-" : "";
}

/** ポップアップの中の文章。届いた行をそのまま並べる（スクロールは shj が持つ）。 */
export function PopupText(props: { view: TextView }): JSX.Element {
  const ui = useEditorUi();
  let host!: HTMLDivElement;
  const lines = createMemo(() => props.view.lines ?? []);

  createEffect(() => {
    const { view } = props;
    const look: RowLook = {
      spans: ui.spans(),
      cell: ui.cell,
      edit: undefined,
      side: view.side ?? "",
    };
    const digits = view.edit
      ? Math.max(3, String(view.edit.numbers).length)
      : 0;
    // 検索に合った所が見えるように、行をそろえてずらす
    const cols = Math.floor(host.clientWidth / ui.cell.w) - digits - 3;
    const left = view.edit
      ? Math.max(0, ...lines().map((l) => leftOf(l.t ?? [], cols)))
      : 0;
    host.replaceChildren(
      ...lines().map((line) => {
        const el = document.createElement("div");
        el.className = "ed-popup-row";
        const under = underEl(line, look);
        const text = rowEl(line, look);
        if (line.rule) el.dataset.rule = "";
        if (view.edit || (view.side === "unified" && line.no >= 0)) {
          const sign = signOf(line);
          const lead = document.createElement("span");
          lead.className = "ed-lead";
          lead.textContent = view.edit
            ? `${(sign ? "" : String(line.no + 1)).padStart(digits)} ${sign || "│"} `
            : `${sign || " "} `;
          el.append(lead);
        }
        if (left > 0) text.style.marginLeft = inCols(-left);
        const clip = document.createElement("div");
        clip.className = "ed-popup-line";
        clip.append(text);
        el.append(...(under ? [under] : []), clip);
        // 右端に押せる印のある行（ホバーの見出し）では、残りの全部が先頭の印になる
        const first = line.right?.length && line.t?.[0]?.do;
        if (first) el.dataset.do = first;
        return el;
      }),
      ...(view.images ?? []).flatMap((im) => {
        ui.imagesRev();
        if (ui.store.wantsImage(im.blob)) ui.send({ t: "blob", blob: im.blob });
        const src = ui.store.image(im.blob);
        const row = im.row - (view.top ?? 0);
        return src ? [imageEl({ ...im, row }, src, ui.cell)] : [];
      }),
    );
  });

  return (
    <div
      class="ed-popup-text"
      data-fit={props.view.cols ? "" : undefined}
      // 左右に 1 桁ずつ空ける
      style={{
        width: props.view.cols ? inCols(props.view.cols + 2) : undefined,
      }}
    >
      <Show when={props.view.head}>{(h) => <BarView bar={h()} />}</Show>
      <div class="ed-popup-rows" ref={host} />
    </div>
  );
}
