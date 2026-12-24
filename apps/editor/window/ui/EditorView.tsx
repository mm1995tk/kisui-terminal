import {
  batch,
  createEffect,
  createMemo,
  createSignal,
  For,
  on,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";

import { IS_MAC } from "#gui/features/commands/guiKeys.ts";
import { spot, type Box, type Cell } from "../features/geometry.ts";
import { onRow, pressesThrough } from "../features/popups.ts";
import {
  activePane,
  EditorStore,
  firstTree,
  focusedText,
  type Outside,
  type Shapes,
} from "../features/store.ts";
import type { SavedScroll } from "../features/textScroll.ts";
import type { Border, Popup, ToEditor } from "../features/wire.ts";
import { T } from "#gui/i18n/index.ts";
import { monoFontsReady } from "#gui/ui/styles/fonts.ts";
import { MONO_FONT_FAMILY, TERM_FONT_SIZE } from "#gui/ui/styles/monoFont.ts";
import type { AppViewProps } from "#gui/ui/modules/apps/view.ts";
import { registerPasteTarget } from "#gui/ui/modules/clipboard-history/pasteTarget.ts";
import { throttle } from "#gui/ui/components/throttle.ts";
import { BarView } from "./BarView.tsx";
import { EditorUiContext, type EditorUi, type PlacedText } from "./context.ts";
import { InputRow } from "./InputRow.tsx";
import { ListBody } from "./ListBody.tsx";
import { MainArea } from "./Panes.tsx";
import { PopupLayer } from "./PopupLayer.tsx";
import { OuterSide, SideArea } from "./SideArea.tsx";
import { SIDE_ROW_PX } from "./sideRow.ts";
import { SpanMaker } from "./spans.ts";
import { DEFAULT_SHARE, SplitPane } from "./SplitPane.tsx";
import { NODE_PX } from "./TreePane.tsx";
import { Typing } from "./typing.ts";
import "./editor.css";

/** 文章の行の高さ（px）。ターミナルの行と同じ。editor.css の --ed-row にも渡す。 */
const ROW_PX = 14;
/** 大きさが変わり続けるとき、shj に知らせる間隔（ms）。 */
const SIZE_MS = 80;
/** スクロールが止まってから、IME の窓を出す所を合わせるまでの時間（ms）。 */
const CARET_SETTLE_MS = 120;
/** 閉じるように頼んでから、返事が無いと見るまでの時間（ms）。 */
const CLOSE_WAIT_MS = 2000;

/** 動かした境目の位置（前の部分の割合）を記録する名前。 */
const SHARES_KEY = "editor.borders";
type Shares = Partial<Record<Border, number>>;

/** 記録してある境目の位置。読めなければ、動かしていないものとする。 */
function loadShares(store: AppViewProps["outside"]["store"]): Shares {
  try {
    const v: unknown = JSON.parse(store?.getItem(SHARES_KEY) ?? "{}");
    return Object.fromEntries(
      Object.entries(v ?? {}).filter(
        ([k, n]) =>
          k in DEFAULT_SHARE && typeof n === "number" && n > 0 && n < 1,
      ),
    );
  } catch {
    return {};
  }
}

const EMPTY: Shapes = {
  colors: {},
  head: [],
  foot: [],
  side: null,
  main: null,
  popups: [],
};

/** Window が描かれていない（隠れている）ときに、次の描画を待つのをやめるまでの時間（ms）。 */
const FRAME_WAIT_MS = 100;

/** 次の描画のときに f を呼ぶ。描画が来なければ、少し待って呼ぶ。返す関数で取り消す。 */
function onNextFrame(f: () => void): () => void {
  const cancel = () => {
    cancelAnimationFrame(frame);
    clearTimeout(timer);
  };
  const run = () => {
    cancel();
    f();
  };
  const frame = requestAnimationFrame(run);
  const timer = setTimeout(run, FRAME_WAIT_MS);
  return cancel;
}

/** 等幅の字の、半角 1 文字の幅（px）を測る。 */
function measureCell(host: HTMLElement): Cell {
  const el = document.createElement("span");
  el.className = "ed-probe";
  el.textContent = "0".repeat(100);
  host.append(el);
  const w = el.getBoundingClientRect().width / 100;
  el.remove();
  return { w: w || TERM_FONT_SIZE * 0.6, h: ROW_PX };
}

/** App「editor」の画面。編集の状態とキーの意味は shj が持ち、ここは届いた形を描いて、入力を送る。 */
export function EditorView(props: AppViewProps): JSX.Element {
  let host!: HTMLDivElement;
  const [cell, setCell] = createSignal<Cell>();
  /** shj の版が、この画面と違う */
  const [mismatch, setMismatch] = createSignal(false);
  onMount(() => {
    // 字の幅を測るので、字を読み終えてから始める
    let gone = false;
    onCleanup(() => (gone = true));
    void monoFontsReady.then(() => {
      if (!gone) setCell(measureCell(host));
    });
  });
  return (
    <div
      class="ed-view"
      ref={host}
      style={{
        "--ed-font": MONO_FONT_FAMILY,
        "--ed-font-size": `${TERM_FONT_SIZE}px`,
        "--ed-row": `${ROW_PX}px`,
      }}
    >
      <Show
        when={!mismatch()}
        fallback={
          <p class="ed-stopped" role="alert">
            {T("editor.version")}
          </p>
        }
      >
        <Show when={cell()} keyed>
          {(c) => (
            <Screen {...props} cell={c} onMismatch={() => setMismatch(true)} />
          )}
        </Show>
      </Show>
    </div>
  );
}

/** 動いている shj の画面。置くとつなぎ、外すと切る。 */
function Screen(
  props: AppViewProps & { cell: Cell; onMismatch: () => void },
): JSX.Element {
  const { port, cell, outside, sidebar } = props;
  let root!: HTMLDivElement;
  let mid!: HTMLDivElement;
  let foot!: HTMLDivElement;
  /** kisui のサイドバーに出しているもの */
  let outer: HTMLElement | undefined;
  let typingEl!: HTMLTextAreaElement;
  let typing: Typing | undefined;
  const store = new EditorStore();

  // ---- shj に送る ----

  const [up, setUp] = createSignal(false);
  let queue: ToEditor[] = [];
  /** 続けて送るものは、1 回にまとめる。つながっていない間は捨てる（つながったら、最初から全部をもらう） */
  const send = (m: ToEditor) => {
    if (!up()) return;
    if (queue.length === 0)
      queueMicrotask(() => {
        const ms = queue;
        queue = [];
        if (up()) port.send(ms);
      });
    queue.push(m);
  };

  // ---- 届いた形 ----

  const [colors, setColors] = createSignal(EMPTY.colors);
  const [head, setHead] = createSignal(EMPTY.head);
  const [footBars, setFoot] = createSignal(EMPTY.foot);
  const [side, setSide] = createSignal(EMPTY.side);
  const [main, setMain] = createSignal(EMPTY.main);
  const [popups, setPopups] = createSignal(EMPTY.popups);
  const setShapes = (s: Partial<Shapes>) => {
    if (s.colors) setColors(s.colors);
    if (s.head) setHead(s.head);
    if (s.foot) setFoot(s.foot);
    if (s.side !== undefined) setSide(s.side);
    if (s.main !== undefined) setMain(s.main);
    if (s.popups) setPopups(s.popups);
  };
  const spans = createMemo(() => new SpanMaker(colors()));
  const [imagesRev, setImagesRev] = createSignal(0);
  const nodesRevs = new Map<string, ReturnType<typeof createSignal<number>>>();
  const nodesRevOf = (key: string) => {
    let s = nodesRevs.get(key);
    if (!s) nodesRevs.set(key, (s = createSignal(0)));
    return s;
  };

  // ---- 置いてある部品と、その場所 ----

  const [layout, setLayout] = createSignal(0);
  const texts = new Map<string, PlacedText>();
  const [textsRev, setTextsRev] = createSignal(0);
  const positions = new Map<string, SavedScroll>();
  const [regionEl, setRegion] = createSignal<HTMLElement>();
  const boxOf = (el: HTMLElement | undefined): Box => {
    if (!el) return { left: 0, top: 0, right: 0, bottom: 0 };
    const o = root.getBoundingClientRect();
    const r = el.getBoundingClientRect();
    return {
      left: r.left - o.left,
      top: r.top - o.top,
      right: r.right - o.left,
      bottom: r.bottom - o.top,
    };
  };
  const region = createMemo(() => (layout(), boxOf(regionEl())));
  const room = createMemo((): Box => {
    layout();
    const { right, bottom } = boxOf(root);
    return {
      left: 0,
      top: 0,
      right,
      bottom: bottom - (foot?.offsetHeight ?? 0),
    };
  });
  const [shares, setShares] = createSignal<Shares>(loadShares(outside.store));

  // ---- 打つ所 ----

  const carets: HTMLElement[] = [];
  let caretFrame = 0;
  /** 打ちかけの字と IME の窓を出す所を、キーを受けているカーソルに合わせる。描き終えた後に測る。 */
  const syncCaret = () => {
    caretFrame ||= requestAnimationFrame(() => {
      caretFrame = 0;
      const field = carets.at(-1);
      if (field) {
        const b = boxOf(field);
        typing?.moveTo(b.left, b.top);
        return;
      }
      const v = focusedText(activePane(main()));
      const t = v?.key === undefined ? undefined : texts.get(v.key);
      const at = v?.edit?.cursors?.[0];
      if (!t || !at) return;
      const b = t.box();
      const p = spot(at.row, at.col, t.surface.seen, cell);
      const inside = (x: number, most: number) =>
        Math.max(0, Math.min(x, most));
      typing?.moveTo(
        b.left + inside(p.x, b.right - b.left - cell.w),
        b.top + inside(p.y, b.bottom - b.top - cell.h),
      );
    });
  };
  let caretTimer: ReturnType<typeof setTimeout> | undefined;
  /** スクロールの間は測らず、止まってから合わせる。 */
  const syncCaretLater = () => {
    clearTimeout(caretTimer);
    caretTimer = setTimeout(syncCaret, CARET_SETTLE_MS);
  };
  onCleanup(() => {
    cancelAnimationFrame(caretFrame);
    clearTimeout(caretTimer);
  });

  /** 境目を動かす。割合が 0 のものは、動かす前の所に戻す。 */
  const moveBorders = (to: Shares) => {
    const next = { ...shares() };
    for (const [b, share] of Object.entries(to) as [Border, number][])
      if (share > 0) next[b] = share;
      else delete next[b];
    setShares(next);
    outside.store?.setItem(SHARES_KEY, JSON.stringify(next));
  };

  const reason = (e: unknown) => (e instanceof Error ? e.message : String(e));
  /** shj に頼まれた URL を開き、結果を知らせる。 */
  const openAsked = (url: string) =>
    void outside.openUrl(url, "app").then(
      () => send({ t: "opened", error: "" }),
      (e: unknown) => send({ t: "opened", error: reason(e) }),
    );

  const ui: EditorUi = {
    store,
    cell,
    send,
    copy: (text) => {
      outside.copy(text);
      outside.copied();
    },
    focus: () => typing?.focus(),
    openUrl: (url) => void outside.openUrl(url, "user").catch(() => {}),
    spans,
    root: () => root,
    layout,
    moved: () => setLayout((n) => n + 1),
    shares,
    setShare: (b, share) => moveBorders({ [b]: share ?? 0 }),
    text: (key) => (textsRev(), texts.get(key)),
    place: (key, t) => {
      texts.set(key, t);
      setTextsRev((n) => n + 1);
      const off = t.surface.follow(syncCaretLater);
      return () => {
        off();
        positions.set(key, t.surface.position);
        // 同じ名前の場所を、もう新しい部品が使っていることがある
        if (texts.get(key) === t) texts.delete(key);
        setTextsRev((n) => n + 1);
      };
    },
    lastPosition: (key) => positions.get(key),
    region,
    room,
    setRegion: (el) => setRegion(el),
    imagesRev,
    nodesRev: (key) => nodesRevOf(key)[0]()!,
    treeTops: new Map(),
    setCaret: (el, on) => {
      const at = carets.indexOf(el);
      if (at >= 0) carets.splice(at, 1);
      if (on) carets.push(el);
      syncCaret();
    },
  };

  // ---- 大きさを知らせる ----

  let sentSize = "";
  /** 今の大きさ（桁と行）。隠れている間は undefined。 */
  const sizeNow = (): Extract<ToEditor, { t: "size" }> | undefined => {
    const all = root.getBoundingClientRect();
    if (all.width === 0 || all.height === 0) return undefined;
    const middle = mid.getBoundingClientRect();
    const r = region();
    const cols = (px: number) => Math.floor(px / cell.w + 0.01);
    const sideEl = side() ? mid.querySelector(".ed-side") : null;
    const sideW = sideEl?.getBoundingClientRect().width ?? 0;
    // kisui のサイドバーに出していれば、そこの大きさ（offset… は、サイドバーを縮めて描く前の値）
    const placed = outer?.isConnected ? outer : undefined;
    const part = (b: Border) => shares()[b] ?? DEFAULT_SHARE[b];
    return {
      t: "size",
      cols: cols(all.width),
      rows: Math.floor(all.height / cell.h),
      main: {
        // 境目の線（1px）は数えない
        cols: cols(middle.width - (sideW && sideW + 1)),
        // まだ何も出していなければ、見出しの帯 1 つ分を引いて見積もる
        rows: Math.floor(
          (r.bottom - r.top || middle.height - cell.h * 1.5) / cell.h,
        ),
      },
      side: placed
        ? {
            cols: cols(placed.offsetWidth),
            rows: Math.floor(placed.offsetHeight / SIDE_ROW_PX),
          }
        : { cols: cols(sideW), rows: Math.floor(middle.height / NODE_PX) },
      cellW: cell.w,
      cellH: cell.h,
      borders: {
        side: sideW ? sideW / middle.width : part("side"),
        tree: part("tree"),
        panes: part("panes"),
        preview: part("preview"),
        diff: part("diff"),
      },
    };
  };
  const reportSize = throttle(() => {
    const size = sizeNow();
    const key = JSON.stringify(size);
    if (!size || key === sentSize || !up()) return;
    // つながった後、まだ最初の大きさを知らせていなければ、始まりを頼む
    const first = sentSize === "";
    sentSize = key;
    send(size);
    if (first) attach();
  }, SIZE_MS);
  onCleanup(() => reportSize.cancel());
  const attach = () => {
    send({ t: "attach" });
    // shj は、始まりではキーを受けていると思っている
    send({ t: "focus", on: document.activeElement === typingEl });
    if (sidebar) send({ t: "sideOpen", on: !sidebar.closed() });
  };
  if (sidebar)
    createEffect(
      on(sidebar.closed, (c) => send({ t: "sideOpen", on: !c }), {
        defer: true,
      }),
    );
  createEffect(on([layout, shares], () => reportSize(), { defer: true }));

  // ---- 届いたものを当てる ----

  /** 閉じるように頼んだ時刻。頼んだ後に何か届いたら 0 に戻す */
  let asked = 0;
  /** 閉じるように頼む。前に頼んだきり返事が無ければ（止まっている）、頼まずに閉じてもらう。 */
  const askClose = (): boolean => {
    if (!up() || !store.ready) return false;
    if (asked > 0 && performance.now() - asked > CLOSE_WAIT_MS) return false;
    asked ||= performance.now();
    send({ t: "close" });
    return true;
  };

  /** 前に当ててから、まだ画面が描かれていない間に届いたもの */
  let waiting: unknown[] = [];
  let painted: (() => void) | undefined;
  /**
   * 届いたものは、すぐに当てる。ただし、当てるのは 1 回の描画につき 1 回にして、その間に届いたものは次の描画でまとめて当てる
   * （キーを押し続けてスクロールする間は、描ける回数より多く届き、当てるたびに並べ直しが起きるため）。
   */
  const onMessages = (ms: readonly unknown[]) => {
    if (painted) {
      waiting.push(...ms);
      return;
    }
    take(ms);
    painted = onNextFrame(() => {
      painted = undefined;
      if (waiting.length === 0) return;
      const rest = waiting;
      waiting = [];
      onMessages(rest);
    });
  };
  onCleanup(() => painted?.());

  let lost = false;
  const take = (ms: readonly unknown[]) => {
    asked = 0;
    const ch = store.apply(ms);
    if (store.version !== undefined && !store.ready) return props.onMismatch();
    if (ch.fresh) lost = false;
    if (ch.lost && !lost) {
      lost = true;
      attach();
    }
    batch(() => {
      setShapes(ch.shapes);
      for (const key of ch.trees) nodesRevOf(key)[1]((n) => (n ?? 0) + 1);
      if (ch.images.size > 0) setImagesRev((n) => n + 1);
    });
    if (ch.fresh) for (const t of texts.values()) t.surface.renew();
    for (const [key, other] of ch.texts)
      texts.get(key)?.surface.linesChanged(other || ch.fresh);
    for (const [key, to] of ch.scrolls)
      texts
        .get(key)
        ?.surface.scrollTo(to, ch.fresh || ch.texts.get(key) === true);
    if (ch.images.size > 0)
      for (const t of texts.values()) t.surface.imagesChanged();
    for (const o of ch.outside) doOutside(o);
    syncCaret();
  };
  const doOutside = (o: Outside) => {
    switch (o.do) {
      case "copy":
        return outside.copy(o.text);
      case "openUrl":
        return openAsked(o.url);
      case "terminal":
        return void outside
          .terminal(o.act, o.text, o.env)
          .catch((e) => send({ t: "terminalFailed", error: reason(e) }));
      case "title":
        return props.onTitle(`${o.path}${o.dirty ? " ●" : ""}`);
      case "copied":
        return outside.copied();
      case "showSide":
        return sidebar?.open();
      case "borders": {
        // shj は全部の境目を送る。知らせた割合と同じものは、動かしていない
        const now = sizeNow()?.borders ?? {};
        return moveBorders(
          Object.fromEntries(
            (Object.entries(o.shares) as [Border, number][]).filter(
              ([b, n]) => n === 0 || Math.abs(n - (now[b] ?? 0)) > 1e-4,
            ),
          ),
        );
      }
      default:
        return o satisfies never;
    }
  };

  onMount(() => {
    typing = new Typing(typingEl, IS_MAC, send);
    root.addEventListener("pointerdown", beforePress, true);
    onCleanup(registerPasteTarget(root, (text) => typing?.paste(text)));
    props.focusRef(() => typing?.focus());
    onCleanup(() => props.focusRef(undefined));
    props.closeRef(askClose);
    onCleanup(() => props.closeRef(undefined));
    const ro = new ResizeObserver(() => ui.moved());
    ro.observe(root);
    onCleanup(() => ro.disconnect());
    createEffect(() => {
      const el = regionEl();
      if (!el) return;
      ro.observe(el);
      onCleanup(() => ro.unobserve(el));
    });
    if (sidebar) {
      // 項目が替わるたびに渡し直さない
      const has = createMemo(() => side() !== null);
      const focusSide = () => {
        typing?.focus();
        const key = firstTree(side());
        if (key !== undefined) send({ t: "node", key, row: -1, clicks: 1 });
      };
      createEffect(() =>
        sidebar.offer(has() ? { focus: focusSide } : undefined),
      );
      onCleanup(() => sidebar.offer(undefined));
    }
    const stop = port.start({
      onUp: () => {
        setUp(true);
        sentSize = "";
        reportSize();
      },
      onDown: () => setUp(false),
      onMessages,
      onExit: () => setUp(false),
    });
    onCleanup(stop);
  });

  // ---- 押したとき ----

  /** 中の部品が押したことを受ける前に、キーを受け直し、開いているポップアップを閉じる頼みを送る。 */
  const beforePress = (e: PointerEvent) => {
    const target = e.target as HTMLElement;
    if (!target.closest(".ed-popup-text")) typing?.focus();
    const open = popups().filter((p) => !onRow(p.name) && p.name !== "point");
    const top = open.at(-1);
    if (!top || !pressesThrough(top.name)) return;
    if (target.closest(".ed-popup")) return;
    send({ t: "dismiss", name: top.name });
  };
  const onMouseDown = (e: MouseEvent) => {
    // ポップアップの中の文章だけは、WebView の選択で選べる
    if ((e.target as HTMLElement).closest(".ed-popup-text")) return;
    e.preventDefault();
  };

  const row = (name: "find" | "cmdline" | "confirm") =>
    popups().find((p) => p.name === name);
  const status = () => footBars().at(-1);
  const vars = createMemo(() =>
    Object.fromEntries(
      Object.entries(colors()).map(([k, v]) => [
        `--ed-${k.replaceAll(".", "-")}`,
        v,
      ]),
    ),
  );
  /** 編集の場所の隣に出すもの。kisui のサイドバーがあれば、そちらに出す */
  const inPane = () => (sidebar ? null : side());
  return (
    <EditorUiContext.Provider value={ui}>
      <div
        class="ed-root"
        role="group"
        aria-label={T("editor.label")}
        ref={root}
        style={vars()}
        onMouseDown={onMouseDown}
      >
        <For each={head()}>{(b) => <BarView bar={b} />}</For>
        <div class="ed-mid" ref={mid}>
          <SplitPane
            border="side"
            alone={!inPane()}
            first={
              <Show when={inPane()}>{(v) => <SideArea view={v()} />}</Show>
            }
            second={
              <Show when={main()}>
                {(v) => <MainArea view={v()} find={row("find")} />}
              </Show>
            }
          />
        </div>
        <div class="ed-foot" ref={foot}>
          <For each={footBars().slice(0, -1)}>{(b) => <BarView bar={b} />}</For>
          <Show
            when={row("cmdline")}
            fallback={
              <Show when={status()}>{(b) => <BarView bar={b()} />}</Show>
            }
          >
            {(p) => <InputRow popup={p()} />}
          </Show>
          <Show when={row("confirm")}>{(p) => <Confirm popup={p()} />}</Show>
        </div>
        <PopupLayer popups={popups()} />
        <Show when={sidebar?.place()} keyed>
          {(place) => (
            <OuterSide
              place={place}
              view={side()}
              vars={vars()}
              onPress={beforePress}
              ref={(el) => {
                outer = el;
                const ro = new ResizeObserver(() => ui.moved());
                ro.observe(el);
                onCleanup(() => ro.disconnect());
              }}
            />
          )}
        </Show>
        <textarea
          class="ed-typing"
          ref={typingEl}
          aria-label={T("editor.label")}
          rows="1"
          autocomplete="off"
          autocapitalize="off"
          spellcheck={false}
          {...{ autocorrect: "off" }}
          onFocus={() => send({ t: "focus", on: true })}
          onBlur={() => send({ t: "focus", on: false })}
        />
        <Show when={!up() && main()}>
          <div class="ed-down" role="status">
            {T("editor.reconnecting")}
          </div>
        </Show>
      </div>
    </EditorUiContext.Provider>
  );
}

/** 状態行での確認の答え（y・n）。問いの文は、状態行が出している。押しても答えられる。 */
function Confirm(props: { popup: Popup }): JSX.Element {
  return (
    <For each={props.popup.body}>
      {(v, i) =>
        v.kind === "list" ? (
          <div class="ed-popup ed-confirm">
            <ListBody view={v} name="confirm" index={i()} />
          </div>
        ) : null
      }
    </For>
  );
}
