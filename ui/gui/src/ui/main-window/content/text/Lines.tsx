import { onCleanup, onMount, type JSX } from "solid-js";

import { planDraw } from "../../../../features/text-view/drawPlan.ts";
import { LineStore } from "../../../../features/text-view/lineStore.ts";
import type {
  TextOpened,
  TextPort,
} from "../../../../features/text-view/port.ts";
import {
  ScrollMeter,
  type ScrollResult,
} from "../../../../features/text-view/scrollMeter.ts";
import { ChunkLayer } from "./chunkLayer.ts";

/** 行の高さ（px）。ターミナルの行と同じ。text.css の line-height・.text-row の height と同じにする。 */
const ROW_PX = 14;

interface LinesProps {
  port: TextPort;
  opened: TextOpened;
  onScrolled: (r: ScrollResult, fetchMs: number) => void;
  onProblem: (text: string | undefined) => void;
  scrollRef: (el: HTMLDivElement) => void;
}

/** 読めたファイルの本文。スクロールは WebView に任せ、位置が動くたびに、周りのかたまりを足して、離れたものを外す。 */
export function Lines(props: LinesProps): JSX.Element {
  let scroll!: HTMLDivElement;
  let body!: HTMLDivElement;
  const { total, cols, colors } = props.opened;
  const digits = String(total).length;
  onMount(() => {
    props.scrollRef(scroll);
    const stop = followScroll(scroll, body, props);
    onCleanup(stop);
  });
  return (
    <div
      class="text-scroll"
      ref={scroll}
      tabindex="0"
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

/** scroll の位置に合わせて、body の行をそろえ続ける。返す関数でやめる。 */
function followScroll(
  scroll: HTMLElement,
  body: HTMLElement,
  props: LinesProps,
): () => void {
  const { total, colors } = props.opened;
  const meter = new ScrollMeter();
  const view = { top: 0, height: 0, down: true };
  let blank = false;
  let raf = 0;
  const store = new LineStore(
    props.port,
    total,
    (chunks) => {
      props.onProblem(undefined);
      layer.refresh(chunks);
      draw();
    },
    (e) => props.onProblem(e instanceof Error ? e.message : String(e)),
  );
  const layer = new ChunkLayer(body, total, ROW_PX, colors, (i) =>
    store.get(i),
  );

  /** 今の位置の周りのかたまりをそろえ、足りない行を頼む。 */
  function draw() {
    const top = scroll.scrollTop;
    if (top !== view.top) view.down = top > view.top;
    view.top = top;
    view.height = scroll.clientHeight;
    if (view.height === 0) return; // 隠れている
    const plan = planDraw(view, total, ROW_PX);
    if (layer.arrange(plan)) schedule();
    blank = layer.blank(plan);
    const row = (px: number) => Math.floor(px / ROW_PX);
    store.look(row(top), row(top + view.height), view.down);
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
    meter.move(performance.now());
    draw();
    schedule();
  };
  scroll.addEventListener("scroll", onScroll);
  const resized = new ResizeObserver(draw);
  resized.observe(scroll);
  const off = props.port.onChanged(() => store.invalidate());
  draw();
  return () => {
    scroll.removeEventListener("scroll", onScroll);
    resized.disconnect();
    off();
    cancelAnimationFrame(raf);
  };
}
