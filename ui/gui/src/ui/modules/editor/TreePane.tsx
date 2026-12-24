import { createEffect, on, onCleanup, onMount, Show, type JSX } from "solid-js";

import { planDraw } from "../../../features/editor/drawPlan.ts";
import type { TreeNode, TreeView } from "../../../features/editor/wire.ts";
import { BarView } from "./BarView.tsx";
import { ChunkRows } from "./chunkRows.ts";
import { useEditorUi } from "./context.ts";
import type { SpanMaker } from "./spans.ts";

/** 木の行の高さ（px）。editor.css の .ed-node と同じ。 */
export const NODE_PX = 18;

const span = (cls: string, ...children: Node[]) => {
  const el = document.createElement("span");
  el.className = cls;
  el.append(...children);
  return el;
};

/** 名前の前の、開閉の印。 */
function foldMark(node: TreeNode, view: TreeView): string {
  switch (node.fold) {
    case "open":
      return view.glyphs ? "\ueab4 " : "▾ ";
    case "closed":
      return view.glyphs ? "\ueab6 " : "▸ ";
    default:
      // 線を引く木では、印の無い項目も、その幅を空ける
      return view.guides ? "  " : "";
  }
}

function nodeEl(node: TreeNode, view: TreeView, spans: SpanMaker) {
  const el = document.createElement("div");
  el.className = "ed-node";
  el.setAttribute("role", "treeitem");
  el.setAttribute("aria-level", String(node.depth + 1));
  el.setAttribute("aria-selected", String(!!node.selected));
  if (node.fold) el.setAttribute("aria-expanded", String(node.fold === "open"));
  if (node.selected) el.dataset.selected = "";
  if (node.current) el.dataset.current = "";
  if (view.give === "cut") el.dataset.cut = "";
  // 開閉の印とアイコンは、色が無ければ名前の色になる（線を引く木の印は、行の色）
  const label = node.label.fg;
  const fold = foldMark(node, view);
  const step = span("ed-step");
  step.style.width = `${node.depth * 2}ch`;
  if (view.guides) step.dataset.guides = "";
  el.append(
    span("ed-node-mark", ...spans.all([node.mark ?? { s: " " }])),
    step,
    ...spans.all([
      { s: fold, b: node.label.b, fg: view.guides ? undefined : label },
      ...(node.icon ? [{ ...node.icon, fg: node.icon.fg || label }] : []),
    ]),
    span("ed-node-label", ...spans.all([node.label])),
  );
  if (node.right?.length)
    el.append(span("ed-node-right", ...spans.all(node.right)));
  return el;
}

/** 入れ子の項目。項目が多くても、見えている所の周りだけを置く。 */
export function TreePane(props: {
  view: TreeView;
  lit?: boolean;
}): JSX.Element {
  const ui = useEditorUi();
  const { key } = props.view;
  let scroll!: HTMLDivElement;
  let body!: HTMLDivElement;
  let selected = -1;

  onMount(() => {
    const rows = new ChunkRows<TreeNode, TreeNode>(body, NODE_PX, {
      row: (i) => ui.store.nodes(key)[i],
      key: (n) => n,
      build: (n) => nodeEl(n, props.view, ui.spans()),
      blank: () => document.createElement("div"),
    });
    let height = 0;
    let raf = 0;
    let top = 0;
    let down = true;
    const draw = () => {
      const total = ui.store.nodes(key).length;
      if (height === 0 || total === 0) return;
      if (rows.arrange(planDraw({ top, height, down }, total, NODE_PX)))
        raf ||= requestAnimationFrame(() => {
          raf = 0;
          draw();
        });
    };
    /** 選んでいる項目が替わったら、見える所まで動かす。 */
    const reveal = () => {
      const at = ui.store.nodes(key).findIndex((n) => n.selected);
      if (at === selected || height === 0) return;
      selected = at;
      if (at < 0) return;
      const y = at * NODE_PX;
      if (y < top) scroll.scrollTop = y;
      else if (y + NODE_PX > top + height)
        scroll.scrollTop = y + NODE_PX - height;
    };
    const update = () => {
      const total = ui.store.nodes(key).length;
      body.style.height = `${total * NODE_PX}px`;
      rows.update(total);
      reveal();
      draw();
    };
    const onScroll = () => {
      down = scroll.scrollTop > top;
      top = scroll.scrollTop;
      draw();
    };
    scroll.addEventListener("scroll", onScroll, { passive: true });
    const ro = new ResizeObserver(([e]) => {
      height = e!.contentRect.height;
      reveal();
      draw();
    });
    ro.observe(scroll);
    onCleanup(() => {
      scroll.removeEventListener("scroll", onScroll);
      ro.disconnect();
      cancelAnimationFrame(raf);
    });
    createEffect(on(() => ui.nodesRev(key), update));
    // 項目の描き方に関わるものが変わったら、作り直す
    createEffect(
      on(
        () => [
          props.view.guides,
          props.view.glyphs,
          props.view.give,
          ui.spans(),
        ],
        () => {
          rows.clear();
          draw();
        },
        { defer: true },
      ),
    );
  });

  const onPress = (e: PointerEvent) => {
    if (e.button !== 0) return;
    const y = e.clientY - body.getBoundingClientRect().top;
    const row = Math.floor(y / NODE_PX);
    if (row >= 0 && row < ui.store.nodes(key).length)
      ui.send({ t: "node", key, row, clicks: Math.max(1, e.detail) });
  };
  const empty = () => {
    ui.nodesRev(key);
    return props.view.empty && ui.store.nodes(key).length === 0;
  };
  return (
    <div class="ed-tree" data-focused={props.view.focused ? "" : undefined}>
      <Show when={props.view.head}>
        {(head) => <BarView bar={head()} lit={props.lit} />}
      </Show>
      <Show when={empty()}>
        <div class="ed-node">{props.view.empty}</div>
      </Show>
      <div class="ed-scroll" ref={scroll} onPointerDown={onPress}>
        <div class="ed-body" role="tree" ref={body} />
      </div>
    </div>
  );
}
