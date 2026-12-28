import {
  createEffect,
  createMemo,
  createSignal,
  For,
  on,
  onCleanup,
  onMount,
  Show,
  useContext,
  type JSX,
} from "solid-js";
import { Portal } from "solid-js/web";

import { T } from "../i18n/index.ts";
import { PopupMenu } from "#ui-kit/components/popup-menu/PopupMenu.tsx";
import { planDraw } from "../features/drawPlan.ts";
import { nodeMenu } from "../features/nodeMenu.ts";
import { rowAt } from "../features/rowAt.ts";
import {
  ALIGNED_PX,
  nearestRow,
  stickyRows,
  type Sticky,
} from "../features/sticky.ts";
import type { Slice, Span, TreeNode, TreeView } from "../features/wire.ts";
import { BarView } from "./BarView.tsx";
import { ChunkRows } from "./chunkRows.ts";
import { inCols } from "./cellSize.ts";
import { InSidebar, useEditorUi } from "./context.ts";
import { SIDE_ROW_PX, sideRow } from "./sideRow.ts";
import { Spans } from "./Spans.tsx";
import type { SpanMaker } from "./spans.ts";

/** 木の行の高さ（px）。editor.css の .ed-node と同じ。 */
export const NODE_PX = 18;

/** スクロールが止まったと見るまでの時間（ミリ秒） */
const REST_MS = 120;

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
  step.style.width = inCols(node.depth * 2);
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

/** 入れ子の項目。項目が多くても、見えている所の周りだけを置く。kisui のサイドバーの中では、その見た目で描く。 */
export function TreePane(props: {
  view: TreeView;
  lit?: boolean;
}): JSX.Element {
  const ui = useEditorUi();
  const { key } = props.view;
  let scroll!: HTMLDivElement;
  let body!: HTMLDivElement;
  let selected = -1;
  const inSidebar = useContext(InSidebar);
  const rowPx = inSidebar ? SIDE_ROW_PX : NODE_PX;
  /** 親フォルダを、上に固定して出すか */
  const sticks = () => inSidebar && !!props.view.guides;
  /** 上に固定して出す親フォルダ */
  const [stuck, setStuck] = createSignal<Sticky>(
    { rows: [], push: 0 },
    { equals: (a, b) => a.push === b.push && a.rows.join() === b.rows.join() },
  );
  const build = (n: TreeNode) =>
    (inSidebar ? sideRow : nodeEl)(n, props.view, ui.spans());

  onMount(() => {
    const rows = new ChunkRows<TreeNode, TreeNode>(body, rowPx, {
      row: (i) => ui.store.nodes(key)[i],
      key: (n) => n,
      build,
      blank: () => document.createElement("div"),
    });
    let height = 0;
    let raf = 0;
    let top = 0;
    let down = true;
    const draw = () => {
      const total = ui.store.nodes(key).length;
      if (height === 0 || total === 0) return;
      if (sticks()) setStuck(stickyRows(ui.store.nodes(key), top, rowPx));
      if (rows.arrange(planDraw({ top, height, down }, total, rowPx)))
        raf ||= requestAnimationFrame(() => {
          raf = 0;
          draw();
        });
    };
    /** 選んでいる項目が替わったら、見える所まで動かす。 */
    const reveal = () => {
      const nodes = ui.store.nodes(key);
      const at = nodes.findIndex((n) => n.selected);
      if (at === selected || height === 0) return;
      selected = at;
      if (at < 0) return;
      const y = at * rowPx;
      // 固定して出している親フォルダの下に隠れないようにする
      const over = sticks() ? nodes[at]!.depth * rowPx : 0;
      if (y < top + over) scroll.scrollTop = y - over;
      else if (y + rowPx > top + height)
        scroll.scrollTop = sticks()
          ? Math.ceil((y + rowPx - height) / rowPx) * rowPx
          : y + rowPx - height;
      top = scroll.scrollTop;
    };
    /** 中身の高さを入れる。固定して出す木では、終わりまで動かしても、先頭が行の境目にそろう高さにする。 */
    const fit = () => {
      const all = ui.store.nodes(key).length * rowPx;
      const more = all - height;
      const tall =
        sticks() && height > 0 && more > 0
          ? height + Math.ceil(more / rowPx) * rowPx
          : all;
      body.style.height = `${tall}px`;
    };
    const update = () => {
      fit();
      rows.update(ui.store.nodes(key).length);
      reveal();
      draw();
    };
    /** スクロールが止まったら、先頭を行の境目にそろえる（固定した行のすぐ下で、字が切れたままにならないように）。 */
    let resting: number | undefined;
    const rest = () => {
      window.clearTimeout(resting);
      if (!sticks()) return;
      resting = window.setTimeout(() => {
        const to = nearestRow(top, rowPx);
        if (Math.abs(to - top) <= ALIGNED_PX) return;
        const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
        scroll.scrollTo({ top: to, behavior: still ? "auto" : "smooth" });
      }, REST_MS);
    };
    const onScroll = () => {
      down = scroll.scrollTop > top;
      top = scroll.scrollTop;
      ui.treeTops.set(key, top);
      draw();
      rest();
    };
    scroll.addEventListener("scroll", onScroll, { passive: true });
    const ro = new ResizeObserver(([e]) => {
      // 作り直したときは、前に見ていた所から始める
      const first = height === 0;
      height = e!.contentRect.height;
      fit();
      if (first) scroll.scrollTop = ui.treeTops.get(key) ?? 0;
      top = scroll.scrollTop;
      reveal();
      draw();
    });
    ro.observe(scroll);
    onCleanup(() => {
      scroll.removeEventListener("scroll", onScroll);
      ro.disconnect();
      cancelAnimationFrame(raf);
      window.clearTimeout(resting);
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

  /** 木の 1px が、画面の何 px か（サイドバーは縮めて描く）。 */
  const scale = () =>
    scroll.getBoundingClientRect().height / (scroll.offsetHeight || 1) || 1;
  /** 押した所の項目の番号。項目の無い所なら -1。 */
  const pressed = (e: MouseEvent): number => {
    const fixed = (e.target as HTMLElement).closest<HTMLElement>("[data-row]");
    if (fixed) return Number(fixed.dataset.row);
    return rowAt(
      e.clientY,
      scroll.getBoundingClientRect(),
      body.getBoundingClientRect().top,
      rowPx * scale(),
      ui.store.nodes(key).length,
    );
  };
  const onPress = (e: PointerEvent) => {
    if (e.button !== 0) return;
    ui.send({
      t: "node",
      key,
      row: pressed(e),
      clicks: Math.max(1, e.detail),
    });
  };
  const [menu, setMenu] = createSignal<{
    row: number;
    node: TreeNode;
    x: number;
    y: number;
  }>();
  const onMenu = (e: MouseEvent) => {
    const row = pressed(e);
    const node = ui.store.nodes(key)[row];
    if (!props.view.menu || !node) return;
    e.preventDefault();
    setMenu({ row, node, x: e.clientX, y: e.clientY });
  };
  const empty = () => {
    ui.nodesRev(key);
    return props.view.empty && ui.store.nodes(key).length === 0;
  };
  const stuckNodes = createMemo(() => {
    ui.nodesRev(key);
    return stuck().rows.flatMap((row) => {
      const node = ui.store.nodes(key)[row];
      return node ? [{ row, node }] : [];
    });
  });
  return (
    <div
      class="ed-tree"
      data-focused={props.view.focused ? "" : undefined}
      onContextMenu={onMenu}
    >
      <Show when={props.view.head}>
        {(head) => (
          <Show
            when={inSidebar}
            fallback={<BarView bar={head()} lit={props.lit} />}
          >
            {/* ファイルツリーの見出し（フォルダの名前）は、サイドバーのタブの行にあるので出さない */}
            <Show when={!props.view.menu}>
              <div class="ed-side-head">
                <Spans spans={trimmed(head().left)} />
                <Spans spans={trimmed(head().right)} />
              </div>
            </Show>
          </Show>
        )}
      </Show>
      <Show when={empty()}>
        <div class={inSidebar ? "ed-side-empty" : "ed-node"}>
          {props.view.empty}
        </div>
      </Show>
      <div class="ed-scroll" ref={scroll} onPointerDown={onPress}>
        <div class="ed-body" role="tree" ref={body} />
      </div>
      <Show when={stuckNodes().length > 0}>
        <div
          class="ed-side-stuck"
          aria-hidden="true"
          style={{ "--push": `${stuck().push}px` }}
          onPointerDown={onPress}
          // 固定した行の上でも、木をスクロールできるようにする
          onWheel={(e) => (scroll.scrollTop += e.deltaY / scale())}
        >
          <For each={stuckNodes()}>
            {({ row, node }) => <div data-row={row}>{build(node)}</div>}
          </For>
        </div>
      </Show>
      <Show when={menu()} keyed>
        {(m) => (
          <Portal>
            <PopupMenu
              x={m.x}
              y={m.y}
              label={m.node.label.s}
              items={nodeMenu(m.node).map((act) => ({
                label: T(`treeMenu.${act}`),
                // 開いている間に木が変わっていても、開いたときの項目にする
                run: () =>
                  ui.send({
                    t: "nodeDo",
                    key,
                    row: m.row,
                    id: m.node.id ?? "",
                    do: act,
                  }),
              }))}
              onClose={() => {
                setMenu(undefined);
                ui.focus();
              }}
            />
          </Portal>
        )}
      </Show>
    </div>
  );
}

/** 帯の両端の空白を落とした文字の並び。 */
function trimmed(spans: Slice<Span> | undefined): Span[] {
  return (spans ?? []).map((s) => ({ ...s, s: s.s.trim() }));
}
