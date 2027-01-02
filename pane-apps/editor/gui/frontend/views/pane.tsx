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
import { PopupMenu } from "#support/ui/components/popup_menu/popup_menu.tsx";
import { planDraw } from "../features/draw_plan.ts";
import { nodeMenu } from "../features/node_menu.ts";
import { rowAt } from "../features/row_at.ts";
import { stickyRows, type Sticky } from "../features/sticky.ts";
import {
  type Border,
  type Slice,
  type Span,
  type SplitView,
  type TextView,
  type TreeNode,
  type TreeView,
  type View,
} from "../../schema/wire.ts";
import { BarView, TitleLine } from "./bar.tsx";
import { ChunkRows } from "./chunk_rows.ts";
import { inCols } from "./cell_size.ts";
import { InSidebar, useEditorUi } from "./context.ts";
import { SIDE_ROW_PX, sideRow } from "./side_row.ts";
import { Spans } from "./spans.tsx";
import type { SpanMaker } from "./spans.ts";
import { halvesOf, headOf } from "../features/heads.ts";
import { never } from "../features/never.ts";
import { TextSurface } from "./text_surface.ts";
import { DEFAULT_SHARE } from "../features/borders.ts";
import { trackPointer } from "./pointer.ts";
import { StartPage } from "./start_page.tsx";

/** 形 view を、その種類の部品で描く。見出しは、置く側が描く。 */
export function Shape(props: {
  view: View;
  ref?: (s: TextSurface | undefined) => void;
  lit?: boolean;
}): JSX.Element {
  // 種類か場所の名前（key）が替わったときだけ、部品を作り直す
  const which = () => {
    const v = props.view;
    switch (v.kind) {
      case "text":
      case "tree":
        return `${v.kind}:${v.key ?? ""}`;
      case "split":
        return `split:${v.border}`;
      case "list":
        // ポップアップの中だけにある
        return undefined;
      default:
        return never(v);
    }
  };
  return (
    <Show when={which()} keyed>
      {(w) =>
        w.startsWith("text:") ? (
          <TextPane view={props.view as TextView} ref={props.ref} />
        ) : w.startsWith("tree:") ? (
          <TreePane view={props.view as TreeView} lit={props.lit} />
        ) : (
          <Halves view={props.view as SplitView} />
        )
      }
    </Show>
  );
}

/** 区画の中を 2 つに分けたもの：本文とプレビュー、差分の左右、ファイルツリーと変更の一覧。 */
function Halves(props: { view: SplitView }): JSX.Element {
  const [first, setFirst] = createSignal<TextSurface>();
  const [second, setSecond] = createSignal<TextSurface>();
  const [held, setHeld] = createSignal(false);
  const diff = createMemo(() => props.view.border === "diff");
  // 差分の左右は、同じ行が横に並んだまま動く
  createEffect(() => {
    const [a, b] = [first(), second()];
    if (diff() && a && b) b.link(a);
  });
  return (
    <SplitPane
      border={props.view.border}
      down={props.view.down}
      onGrab={setHeld}
      first={<Shape view={props.view.first} ref={setFirst} />}
      second={<Shape view={props.view.second} ref={setSecond} lit={held()} />}
    />
  );
}

/** 編集の区画 1 つ：見出しと中身。 */
function Pane(props: {
  view: View;
  active: boolean;
  /** 見出しを、上の端の帯に出しているか */
  onTop?: boolean;
}): JSX.Element {
  const ui = useEditorUi();
  let body!: HTMLDivElement;
  createEffect(() => {
    if (props.active) ui.setRegion(body);
  });
  const head = () => (props.onTop ? undefined : headOf(props.view));
  return (
    <div class="ed-column">
      <Show when={head()}>
        {(h) => (
          <div class="ed-head" data-active={props.active ? "" : undefined}>
            <TitleLine bar={h()} />
          </div>
        )}
      </Show>
      <div
        class="ed-part"
        ref={body}
        style={{ "padding-top": `${props.active ? ui.headRoom() : 0}px` }}
      >
        <Shape view={props.view} />
      </div>
    </div>
  );
}

/** 編集の場所。2 つに分けていれば、区画を 2 つ並べる。 */
export function MainArea(props: {
  view: View;
  /** 1 つだけの区画の見出しを、上の端の帯に出しているか */
  onTop: boolean;
}): JSX.Element {
  return (
    <Show
      when={halvesOf(props.view)}
      fallback={<Pane view={props.view} active onTop={props.onTop} />}
    >
      {(v) => (
        <SplitPane
          border="panes"
          first={<Pane view={v().first} active={v().active === 0} />}
          second={<Pane view={v().second} active={v().active === 1} />}
        />
      )}
    </Show>
  );
}

/** 2 つに分けた場所。境目はドラッグで動き、ダブルクリックで元に戻る。位置は境目の名前ごとに覚える。 */
export function SplitPane(props: {
  border: Border;
  down?: boolean;
  /** 前の部分が無い。後の部分だけを出す（部品は作り直さない） */
  alone?: boolean;
  first: JSX.Element;
  second: JSX.Element;
  /** 境目をつかんでいる間、知らせる */
  onGrab?: (on: boolean) => void;
}): JSX.Element {
  const ui = useEditorUi();
  let host!: HTMLDivElement;
  const [held, setHeld] = createSignal(false);
  const share = () => ui.shares()[props.border];

  const grab = (e: PointerEvent) => {
    if (e.button !== 0) return;
    const bar = e.currentTarget as HTMLElement;
    e.preventDefault();
    e.stopPropagation();
    bar.setPointerCapture(e.pointerId);
    const box = host.getBoundingClientRect();
    const size = props.down ? box.height : box.width;
    const at = (ev: PointerEvent) =>
      props.down ? ev.clientY - box.top : ev.clientX - box.left;
    // 境目のどこをつかんでも、つかんだ所がポインタに付いてくるようにする
    const first = host.firstElementChild!.getBoundingClientRect();
    const off = at(e) - (props.down ? first.height : first.width);
    const hold = (on: boolean) => {
      setHeld(on);
      props.onGrab?.(on);
    };
    hold(true);
    const move = (ev: PointerEvent) => {
      if (size > 0)
        ui.setShare(
          props.border,
          Math.max(0.01, Math.min(0.99, (at(ev) - off) / size)),
        );
    };
    const end = () => {
      hold(false);
      bar.removeEventListener("pointermove", move);
      bar.removeEventListener("pointerup", end);
      bar.removeEventListener("pointercancel", end);
    };
    bar.addEventListener("pointermove", move);
    bar.addEventListener("pointerup", end);
    bar.addEventListener("pointercancel", end);
  };

  const percent = () => (share() ?? DEFAULT_SHARE[props.border]) * 100;
  return (
    <div
      class="ed-split"
      ref={host}
      data-border={props.border}
      data-alone={props.alone ? "" : undefined}
      data-down={props.down ? "" : undefined}
      data-moved={share() === undefined ? undefined : ""}
      style={{ "--ed-share": `${percent()}%` }}
    >
      <div class="ed-part">{props.first}</div>
      <div
        class="ed-border"
        role="separator"
        aria-orientation={props.down ? "horizontal" : "vertical"}
        aria-valuenow={Math.round(percent())}
        data-held={held() ? "" : undefined}
        onPointerDown={grab}
        onDblClick={() => ui.setShare(props.border, undefined)}
      />
      <div class="ed-part">{props.second}</div>
    </div>
  );
}

/** 区画の中の文章。行の描き方とスクロールは TextSurface が受け持つ。view.key は変わらないものとする。 */
function TextPane(props: {
  view: TextView;
  /** 出来た画面を受け取る（差分の左右をつなぐ） */
  ref?: (s: TextSurface | undefined) => void;
}): JSX.Element {
  const ui = useEditorUi();
  const key = props.view.key ?? "";
  let host!: HTMLDivElement;
  let scroll!: HTMLDivElement;
  let body!: HTMLDivElement;
  let gutter!: HTMLDivElement;
  let vbar!: HTMLDivElement;
  let hbar!: HTMLDivElement;

  onMount(() => {
    const surface = new TextSurface({
      key,
      els: { scroll, body, gutter, vbar, hbar },
      cell: ui.cell,
      store: ui.store,
      view: props.view,
      colors: ui.spans().colors,
      send: ui.send,
    });
    surface.linesChanged(false);
    const last = ui.lastPosition(key);
    if (last) surface.startAt(last);
    onCleanup(() => surface.dispose());
    const ro = new ResizeObserver(([e]) => {
      surface.resized(e!.contentRect.width, e!.contentRect.height);
      ui.moved();
    });
    ro.observe(scroll);
    onCleanup(() => ro.disconnect());

    let box: { at: number; box: ReturnType<typeof measure> } | undefined;
    const measure = () => {
      const r = ui.root().getBoundingClientRect();
      const h = host.getBoundingClientRect();
      return {
        left: h.left - r.left,
        top: h.top - r.top,
        right: h.right - r.left,
        bottom: h.bottom - r.top,
      };
    };
    onCleanup(
      ui.place(key, {
        surface,
        box: () => {
          const at = ui.layout();
          if (box?.at !== at) box = { at, box: measure() };
          return box.box;
        },
      }),
    );
    onCleanup(trackPointer(scroll, surface, ui));
    props.ref?.(surface);
    onCleanup(() => props.ref?.(undefined));
    createEffect(
      on(
        () => props.view,
        (v) => surface.setView(v),
        { defer: true },
      ),
    );
    createEffect(
      on(ui.spans, (s) => surface.setColors(s.colors), { defer: true }),
    );
  });

  return (
    <div
      class="ed-text"
      ref={host}
      data-bar={props.view.bar ? "" : undefined}
      data-start={props.view.start ? "" : undefined}
    >
      <div class="ed-scroll" ref={scroll}>
        <div class="ed-body" ref={body}>
          <div class="ed-gutter" ref={gutter} />
        </div>
      </div>
      <Show when={props.view.start}>{(s) => <StartPage start={s()} />}</Show>
      <div class="ed-vbar" ref={vbar} hidden={!props.view.bar} />
      <div class="ed-hbar" ref={hbar} />
    </div>
  );
}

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
function TreePane(props: { view: TreeView; lit?: boolean }): JSX.Element {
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
    const onScroll = () => {
      down = scroll.scrollTop > top;
      top = scroll.scrollTop;
      ui.treeTops.set(key, top);
      draw();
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
