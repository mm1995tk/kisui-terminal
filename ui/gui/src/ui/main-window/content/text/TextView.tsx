import {
  createResource,
  createSignal,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";

import { T } from "../../../../i18n/index.ts";
import { baseName } from "../../../../features/terminal/media.ts";
import { CHUNK, LineStore } from "../../../../features/text-view/lineStore.ts";
import type {
  TextOpened,
  TextPort,
} from "../../../../features/text-view/port.ts";
import {
  ScrollMeter,
  type ScrollResult,
} from "../../../../features/text-view/scrollMeter.ts";
import type { ExtraPane } from "../../../../infrastructure/rpc/protocol.ts";
import { buildChunk, SpanMaker } from "./chunk.ts";
import "./text.css";

/** 行の高さ（px）。ターミナルの行と同じ。text.css の line-height・.text-row の height と同じにする。 */
const ROW_PX = 14;
/** 見えている所の外に、進む向きに作っておく高さと、戻る向きに残す高さ（px）。 */
const DRAWN_AHEAD_PX = 2100;
const DRAWN_BEHIND_PX = 700;
/** 1 回の更新で、見えていない所に作るかたまりの数の上限（1 回の更新を長くしないため）。 */
const BUILDS_PER_FRAME = 3;

/** 読めたファイルの本文。スクロールは WebView に任せ、位置が動くたびに、周りのかたまりを足して、離れたものを外す。 */
function Lines(props: {
  port: TextPort;
  opened: TextOpened;
  onScrolled: (r: ScrollResult, fetchMs: number) => void;
  onProblem: (text: string | undefined) => void;
  scrollRef: (el: HTMLDivElement) => void;
}): JSX.Element {
  let scroll!: HTMLDivElement;
  let body!: HTMLDivElement;
  const { total, cols, colors } = props.opened;
  const chunkCount = Math.ceil(total / CHUNK);
  const spans = new SpanMaker(colors);
  const drawn = new Map<number, { el: HTMLElement; filled: boolean }>();
  const meter = new ScrollMeter();
  let lastTop = 0;
  let down = true;
  let blank = false;
  let raf = 0;

  const store = new LineStore(
    props.port,
    total,
    (chunks) => {
      props.onProblem(undefined);
      for (const i of chunks) if (drawn.has(i)) put(i);
      draw();
    },
    (e) => props.onProblem(e instanceof Error ? e.message : String(e)),
  );

  /** かたまり i を作って置く（置いてあれば入れ替える）。 */
  function put(i: number) {
    const lines = store.get(i);
    const first = i * CHUNK;
    const el = buildChunk(
      first,
      Math.min(CHUNK, total - first),
      lines,
      spans,
      ROW_PX,
    );
    const old = drawn.get(i);
    if (old) old.el.replaceWith(el);
    else body.append(el);
    drawn.set(i, { el, filled: lines !== undefined });
  }

  /** 今の位置の周りのかたまりをそろえる。 */
  function draw() {
    const height = scroll.clientHeight;
    if (height === 0) return; // 隠れている
    const top = scroll.scrollTop;
    const chunkPx = CHUNK * ROW_PX;
    const at = (px: number) =>
      Math.max(0, Math.min(chunkCount - 1, Math.floor(px / chunkPx)));
    const first = at(top);
    const last = at(top + height - 1);
    const from = at(top - (down ? DRAWN_BEHIND_PX : DRAWN_AHEAD_PX));
    const to = at(top + height + (down ? DRAWN_AHEAD_PX : DRAWN_BEHIND_PX));
    for (const [i, d] of drawn) {
      if (i >= from && i <= to) continue;
      d.el.remove();
      drawn.delete(i);
    }
    // 見えている所は必ず、その外は近いものから少しずつ作る
    for (let i = first; i <= last; i++) if (!drawn.has(i)) put(i);
    let left = BUILDS_PER_FRAME;
    const order = down
      ? [...range(last + 1, to), ...range(from, first - 1).reverse()]
      : [...range(from, first - 1).reverse(), ...range(last + 1, to)];
    for (const i of order) {
      if (drawn.has(i)) continue;
      if (left-- === 0) {
        schedule();
        break;
      }
      put(i);
    }
    blank = range(first, last).some((i) => !drawn.get(i)?.filled);
    store.look(
      Math.floor(top / ROW_PX),
      Math.floor((top + height) / ROW_PX),
      down,
    );
  }

  /** 次の画面の更新で、残りを作り、なめらかさを数える。 */
  function schedule() {
    if (raf) return;
    raf = requestAnimationFrame((now) => {
      raf = 0;
      const r = meter.frame(now, blank);
      if (r) props.onScrolled(r, store.lastFetchMs);
      draw();
      if (meter.active) schedule();
    });
  }

  const onScroll = () => {
    const top = scroll.scrollTop;
    if (top !== lastTop) down = top > lastTop;
    lastTop = top;
    meter.move(performance.now());
    draw();
    schedule();
  };

  onMount(() => {
    props.scrollRef(scroll);
    const ro = new ResizeObserver(() => draw());
    ro.observe(scroll);
    const off = props.port.onChanged(() => store.invalidate());
    draw();
    onCleanup(() => {
      ro.disconnect();
      off();
      cancelAnimationFrame(raf);
    });
  });

  const digits = String(total).length;
  return (
    <div
      class="text-scroll"
      ref={scroll}
      tabindex="0"
      onScroll={onScroll}
      style={{
        "--text-gutter": `${digits + 4}ch`,
        "--text-bg": colors["editor.bg"],
        "--text-lineno": colors["lineno"],
        "--text-guide": colors["indent.guide"],
        background: colors["editor.bg"],
        color: colors["editor.fg"],
      }}
    >
      <div
        class="text-body"
        ref={body}
        style={{
          height: `${total * ROW_PX}px`,
          width: `${digits + 4 + cols + 2}ch`,
        }}
      />
    </div>
  );
}

/** from から to まで（to を含む）の番号の並び。 */
function range(from: number, to: number): number[] {
  const out: number[] = [];
  for (let i = from; i <= to; i++) out.push(i);
  return out;
}

/**
 * ファイルを読むだけの、文字のペイン（shj を GUI の画面にする計画の、スクロールの試作）。`kisui open --text <ファイル>` で開く。
 * 行と色は、そのマシンの shj が渡す（features/text-view/port.ts）。スクロールの位置はここが持ち、ピクセル単位で動く。
 * 見出しに、最後のスクロールのなめらかさ（1 秒の更新の回数・いちばん長い間隔・行が間に合わなかった回数）を出す。
 */
export function TextView(props: {
  pane: ExtraPane;
  port: TextPort;
  active?: boolean;
  hidden?: boolean;
  /** ペインの位置（分割の木から決めた、親の中の left・top・width・height） */
  place?: Record<string, string>;
  onFocus?: () => void;
  onClose: () => void;
  /** このペインにキーを向ける関数を受け取る（ペインが無くなるとき undefined で呼ぶ） */
  focusRef?: (focus: (() => void) | undefined) => void;
}): JSX.Element {
  let cell!: HTMLDivElement;
  let scroll: HTMLDivElement | undefined;
  // 口はペインごとに 1 つで、替わらない
  const port = props.port;
  const [opened] = createResource(() => port.open());
  const [result, setResult] = createSignal<ScrollResult & { fetch: number }>();
  const [problem, setProblem] = createSignal<string>();
  props.focusRef?.(() => (scroll ?? cell).focus());
  onCleanup(() => props.focusRef?.(undefined));
  return (
    <div
      class="terminal-cell video-cell"
      data-active={props.active ? "" : undefined}
      hidden={props.hidden}
      style={props.place}
      tabindex="-1"
      ref={cell}
      onFocusIn={() => props.onFocus?.()}
      onPointerDown={() => props.onFocus?.()}
    >
      <div class="video-head">
        <span class="video-name" title={props.pane.path}>
          {baseName(props.pane.path)}
        </span>
        <Show
          when={problem()}
          fallback={
            <Show when={result()}>
              {(r) => (
                <span class="text-meter">
                  {T("text.meter", {
                    fps: r().fps,
                    worst: r().worstMs,
                    blank: r().blank,
                    fetch: r().fetch,
                  })}
                </span>
              )}
            </Show>
          }
        >
          <span class="text-meter" role="status">
            {problem()}
          </span>
        </Show>
        <button
          type="button"
          class="video-close"
          aria-label={T("file.closePane", { what: T("file.kind.text") })}
          title={T("button.close")}
          onClick={() => props.onClose()}
        >
          ×
        </button>
      </div>
      <Show
        when={opened.state === "ready" ? opened() : undefined}
        fallback={
          <p class="video-note" role="status">
            {opened.error
              ? T("file.fetchFailed", {
                  what: T("file.kind.text"),
                  reason:
                    opened.error instanceof Error
                      ? opened.error.message
                      : String(opened.error),
                })
              : ""}
          </p>
        }
      >
        {(o) => (
          <Lines
            port={port}
            opened={o()}
            onScrolled={(r, fetchMs) =>
              setResult({ ...r, fetch: Math.round(fetchMs) })
            }
            onProblem={setProblem}
            scrollRef={(el) => {
              scroll = el;
              // ファイルが届くまでペインが受けていたキー（PageDown など）を、本文に向け直す
              if (document.activeElement === cell) el.focus();
            }}
          />
        )}
      </Show>
    </div>
  );
}
