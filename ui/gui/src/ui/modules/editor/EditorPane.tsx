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

import "#base/panes/pane.css";
import type { PaneContent, PaneView } from "#base/panes/app.ts";
import type { AppPort } from "../../../features/apps/port.ts";
import { IS_MAC } from "../../../features/commands/guiKeys.ts";
import {
  spot,
  type Box,
  type Cell,
} from "../../../features/editor/geometry.ts";
import { onRow, pressesThrough } from "../../../features/editor/popups.ts";
import type { ScrollPos } from "../../../features/editor/scrollEase.ts";
import {
  activePane,
  EditorStore,
  focusedText,
  type Outside,
  type Shapes,
} from "../../../features/editor/store.ts";
import type {
  Border,
  Popup,
  TerminalDo,
  ToEditor,
} from "../../../features/editor/wire.ts";
import { T } from "../../../i18n/index.ts";
import { Button } from "../../components/Button.tsx";
import { monoFontsReady } from "../../styles/fonts.ts";
import { MONO_FONT_FAMILY, TERM_FONT_SIZE } from "../../styles/monoFont.ts";
import { registerPasteTarget } from "../terminal/pasteTarget.ts";
import { throttle } from "../terminal/throttle.ts";
import { BarView } from "./BarView.tsx";
import { EditorUiContext, type EditorUi, type PlacedText } from "./context.ts";
import { InputRow } from "./InputRow.tsx";
import { ListBody } from "./ListBody.tsx";
import { MainArea, SideArea } from "./Panes.tsx";
import { PopupLayer } from "./PopupLayer.tsx";
import { SpanMaker } from "./spans.ts";
import { DEFAULT_SHARE, SplitPane } from "./SplitPane.tsx";
import { NODE_PX } from "./TreePane.tsx";
import { Typing } from "./typing.ts";
import "./editor.css";

/** 文章の行の高さ（px）。ターミナルの行と同じ。editor.css の --ed-row にも渡す。 */
const ROW_PX = 14;
/** 大きさが変わり続けるとき、shj に知らせる間隔（ms）。 */
const SIZE_MS = 80;
/** 最初の画面が届くのをこれ以上待たずに、Pane を見せる（ms）。 */
const DRAWN_TIMEOUT_MS = 1000;
/** スクロールが止まってから、IME の窓を出す所を合わせるまでの時間（ms）。 */
const CARET_SETTLE_MS = 120;

/** エディタの画面が、置かれた画面に頼むこと。 */
export interface EditorOutside {
  /** クリップボードに書く */
  copy(text: string): void;
  /** ブラウザで開く。開けなければ失敗する Promise を返す */
  openUrl(url: string): Promise<void>;
  /** 隣のターミナルを出す・隠す、文字を打つ */
  terminal(act: TerminalDo, text: string): void;
  /** Pane の名前にするもの：編集しているファイルと、保存していない変更があるか */
  title(path: string, dirty: boolean): void;
  /** shj が終わった（Pane を閉じてよい） */
  closed(): void;
}

export interface EditorPaneProps {
  port: AppPort;
  outside: EditorOutside;
  view: PaneView;
  /** 境目の始めの位置（前の部分の割合） */
  shares?: Partial<Record<Border, number>>;
  /** 境目を動かした。次に開いたときのために記録する */
  onShares?: (shares: Partial<Record<Border, number>>) => void;
  /** この Pane を閉じる頼みを受ける関数を渡す（保存していないものがあれば、shj が確かめる）。無くなるとき undefined を渡す */
  closeRef?: (close: (() => void) | undefined) => void;
}

/** App「editor」の Pane。同じ Pane には、いつも同じものを渡すこと（base/panes/app.ts）。 */
export function editorPane(
  id: string,
  o: Omit<EditorPaneProps, "view">,
): PaneContent {
  return {
    id,
    drawsLater: true,
    render: (view) => <EditorPane {...o} view={view} />,
  };
}

/** 画面の、使えない理由。 */
type Problem = { kind: "version" } | { kind: "exit"; error: string };

const EMPTY: Shapes = {
  colors: {},
  head: [],
  foot: [],
  side: null,
  main: null,
  popups: [],
};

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

/** shj の画面を描く Pane。編集の状態とキーの意味は shj が持ち、ここは届いた形を描いて、入力を送る。 */
export function EditorPane(props: EditorPaneProps): JSX.Element {
  let host!: HTMLDivElement;
  const [cell, setCell] = createSignal<Cell>();
  const [problem, setProblem] = createSignal<Problem>();
  const [drawn, setDrawn] = createSignal(false);
  const markDrawn = () => {
    if (drawn()) return;
    setDrawn(true);
    props.view.onDrawn();
  };
  onMount(() => {
    const timer = setTimeout(markDrawn, DRAWN_TIMEOUT_MS);
    onCleanup(() => clearTimeout(timer));
    // 字の幅を測るので、字を読み終えてから始める
    let gone = false;
    onCleanup(() => (gone = true));
    void monoFontsReady.then(() => {
      if (!gone) setCell(measureCell(host));
    });
  });
  let focusEditor: (() => void) | undefined;
  const focus = () => (focusEditor ?? (() => host.focus()))();
  props.view.focusRef(focus);
  onCleanup(() => props.view.focusRef(undefined));

  return (
    <div
      class="pane ed-pane"
      ref={host}
      tabindex="-1"
      data-active={props.view.active() ? "" : undefined}
      data-loading={drawn() ? undefined : ""}
      data-leaving={props.view.leaving() ? "" : undefined}
      hidden={props.view.hidden()}
      style={{
        "--ed-font": MONO_FONT_FAMILY,
        "--ed-font-size": `${TERM_FONT_SIZE}px`,
        "--ed-row": `${ROW_PX}px`,
        ...props.view.place(),
      }}
      onFocusIn={() => props.view.onFocus()}
      onPointerDown={() => props.view.onFocus()}
    >
      <Show when={!problem() && cell()} keyed>
        {(c) => (
          <Screen
            {...props}
            cell={c}
            onDrawn={markDrawn}
            onProblem={(p) => {
              setProblem(p);
              markDrawn();
              // 打っていた入力欄が消えるので、キーを Pane に残す
              if (host.contains(document.activeElement)) host.focus();
            }}
            focusRef={(f) => {
              // 前に置いていた画面にあったフォーカスを、新しい画面に渡す
              focusEditor = f;
              if (f && document.activeElement === host) f();
            }}
          />
        )}
      </Show>
      <Show when={problem()}>
        {(p) => (
          <Stopped
            problem={p()}
            onRestart={() => {
              // 押したボタンが消えるので、キーを新しい画面に渡せるようにする
              host.focus();
              setProblem(undefined);
            }}
          />
        )}
      </Show>
    </div>
  );
}

/** 止まった理由と、始め直すボタン。 */
function Stopped(props: {
  problem: Problem;
  onRestart: () => void;
}): JSX.Element {
  const text = () =>
    props.problem.kind === "version"
      ? T("editor.version")
      : T("editor.stopped");
  const detail = () =>
    props.problem.kind === "exit" ? props.problem.error : "";
  return (
    <div class="ed-stopped" role="alert">
      <p>{text()}</p>
      <Show when={detail()}>
        <pre>{detail()}</pre>
      </Show>
      <Button variant="primary" onClick={() => props.onRestart()}>
        {T("button.restartEditor")}
      </Button>
    </div>
  );
}

/** 動いている shj の画面。置くとつなぎ、外すと切る。 */
function Screen(
  props: EditorPaneProps & {
    cell: Cell;
    onDrawn: () => void;
    onProblem: (p: Problem) => void;
    focusRef: (focus: (() => void) | undefined) => void;
  },
): JSX.Element {
  const { port, cell } = props;
  let root!: HTMLDivElement;
  let mid!: HTMLDivElement;
  let foot!: HTMLDivElement;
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
  const positions = new Map<string, ScrollPos>();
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
  const [shares, setShares] = createSignal(props.shares ?? {});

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

  const openUrl = (url: string) =>
    void props.outside.openUrl(url).then(
      () => send({ t: "opened", error: "" }),
      (e: unknown) =>
        send({
          t: "opened",
          error: e instanceof Error ? e.message : String(e),
        }),
    );

  const ui: EditorUi = {
    store,
    cell,
    send,
    copy: (text) => props.outside.copy(text),
    focus: () => typing?.focus(),
    openUrl,
    spans,
    root: () => root,
    layout,
    moved: () => setLayout((n) => n + 1),
    shares,
    setShare: (b, share) => {
      const next = { ...shares() };
      if (share === undefined) delete next[b];
      else next[b] = share;
      setShares(next);
      props.onShares?.(next);
    },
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
    drawn: props.onDrawn,
    region,
    room,
    setRegion: (el) => setRegion(el),
    imagesRev,
    nodesRev: (key) => nodesRevOf(key)[0]()!,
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
  const sizeNow = (): ToEditor | undefined => {
    const all = root.getBoundingClientRect();
    if (all.width === 0 || all.height === 0) return undefined;
    const middle = mid.getBoundingClientRect();
    const r = region();
    const cols = (px: number) => Math.floor(px / cell.w + 0.01);
    const sideEl = side() ? mid.querySelector(".ed-side") : null;
    const sideW = sideEl?.getBoundingClientRect().width ?? 0;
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
      side: { cols: cols(sideW), rows: Math.floor(middle.height / NODE_PX) },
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
    if (document.activeElement === typingEl) send({ t: "focus", on: true });
  };
  createEffect(on([layout, shares], () => reportSize(), { defer: true }));

  // ---- 届いたものを当てる ----

  let lost = false;
  const onMessages = (ms: readonly unknown[]) => {
    const ch = store.apply(ms);
    if (store.version !== undefined && !store.ready)
      return props.onProblem({ kind: "version" });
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
        ?.surface.scrollTo(
          to.top,
          to.left,
          ch.fresh || ch.texts.get(key) === true,
        );
    if (ch.images.size > 0)
      for (const t of texts.values()) t.surface.imagesChanged();
    for (const o of ch.outside) doOutside(o);
    syncCaret();
  };
  const doOutside = (o: Outside) => {
    switch (o.do) {
      case "copy":
        return props.outside.copy(o.text);
      case "openUrl":
        return openUrl(o.url);
      case "terminal":
        return props.outside.terminal(o.act, o.text);
      case "title":
        return props.outside.title(o.path, o.dirty);
      default:
        return o satisfies never;
    }
  };

  onMount(() => {
    typing = new Typing(typingEl, IS_MAC, send);
    root.addEventListener("pointerdown", beforePress, true);
    onCleanup(registerPasteTarget(root, (text) => send({ t: "paste", text })));
    props.focusRef(() => typing?.focus());
    onCleanup(() => props.focusRef(undefined));
    props.closeRef?.(() => send({ t: "close" }));
    onCleanup(() => props.closeRef?.(undefined));
    const ro = new ResizeObserver(() => ui.moved());
    ro.observe(root);
    onCleanup(() => ro.disconnect());
    createEffect(() => {
      const el = regionEl();
      if (!el) return;
      ro.observe(el);
      onCleanup(() => ro.unobserve(el));
    });
    const stop = port.start({
      onUp: () => {
        setUp(true);
        sentSize = "";
        reportSize();
      },
      onDown: () => setUp(false),
      onMessages,
      onExit: ({ code, error }) => {
        setUp(false);
        if (code === 0 && !error) props.outside.closed();
        else props.onProblem({ kind: "exit", error });
      },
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
            alone={!side()}
            first={<Show when={side()}>{(v) => <SideArea view={v()} />}</Show>}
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
