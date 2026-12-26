// Window の地：後ろに見えるもの（デスクトップか画像）と、その上に敷く 2 枚のリキッドグラスの面（サイドバーとグリッド）。
// 画面の中身（サイドバー・Pane）は、この面の上に、同じ余白で置く（ui/main-window/layout.css・ui/detached-window/detached-window.css）。
// デスクトップが透けて見える間は、面の場所を測って殻に渡し、OS の view がリキッドグラスを描く（面の色だけを、ここで重ねる）。
import { createEffect, onCleanup, Show, type JSX } from "solid-js";

import { Glass } from "../../components/Glass.tsx";
import type { WindowGround as Ground } from "./ground.ts";
import "./window-ground.css";

/**
 * 面 1 つ。画像を敷いているときは、同じ画像をぼかしたものを、面の後ろに重ねる。
 * 面に backdrop-filter を使わないのは、WebKitGTK では、面より手前にある字まで、ぼかしに写り込むため。
 */
function Plate(props: { name: "sidebar" | "grid" }): JSX.Element {
  return (
    <>
      <div class="window-ground-blur" data-at={props.name}>
        <div class="window-ground-image" />
      </div>
      <Glass kind="plate" data-at={props.name} data-plate={props.name} />
    </>
  );
}

/** Window の大きさが変わり終わったと見るまでの時間（ミリ秒） */
const SETTLE_MS = 150;

export function WindowGround(props: {
  /** 地の持ち主（ground.ts）。Tauri の外（Storybook）では渡さない */
  ground?: Ground;
  /** 表示の倍率（CSS ピクセル → Window の論理ピクセル） */
  zoom?: () => number;
  /** サイドバーの面も敷くか（Main Window）。開閉と幅は .app が決める */
  sidebar?: boolean;
  /** 面を敷かないか（ページ 1 つを、Window いっぱいに出している Detached Window） */
  bare?: boolean;
  /** 地の要素を受け取る（ページの上に画面を重ねる間、ページの所に穴を空けるため。apps/browser/ui/pageViews.ts） */
  ref?: (el: HTMLDivElement) => void;
}): JSX.Element {
  let root!: HTMLDivElement;

  createEffect(() => {
    const ground = props.ground;
    if (!ground) return;
    const send = (list: Parameters<Ground["plates"]>[0], z: number) =>
      void ground
        .plates(list, window.innerWidth * z, window.innerHeight * z)
        .catch((e) => console.error("could not place the glass", e));
    if (!ground.desktop() || props.bare) {
      send([], 1);
      return;
    }
    const z = props.zoom?.() ?? 1;
    const plates = [...root.querySelectorAll<HTMLElement>("[data-plate]")];
    /** 送ってある面の、Window の 4 辺からの余白 */
    let margins = "";
    /** 送ってある場所そのもの */
    let sent = "";
    let later: number | undefined;
    const measure = () => {
      const list = plates.flatMap((el) => {
        const r = el.getBoundingClientRect();
        if (r.width <= 0 || r.height <= 0) return [];
        return {
          x: r.left * z,
          y: r.top * z,
          w: r.width * z,
          h: r.height * z,
          r: parseFloat(getComputedStyle(el).borderTopLeftRadius) * z,
          fixed: el.dataset.plate === "sidebar",
        };
      });
      const [vw, vh] = [window.innerWidth * z, window.innerHeight * z];
      const now = JSON.stringify([list, vw, vh]);
      window.clearTimeout(later);
      if (now === sent) return;
      const deliver = () => {
        sent = now;
        send(list, z);
      };
      const kept = JSON.stringify(
        list.map((p) =>
          [p.x, p.y, p.fixed ? p.w : vw - p.x - p.w, vh - p.y - p.h, p.r].map(
            Math.round,
          ),
        ),
      );
      if (kept !== margins) {
        margins = kept;
        deliver();
        return;
      }
      // Window の大きさだけが変わった。面は、殻が余白を保って伸び縮みさせている（browser_frame.rs）ので、変わる間は送らず、
      // 落ち着いてから 1 回だけ送る。毎コマ送ると、内蔵ブラウザのページの描き直しが遅れる
      later = window.setTimeout(deliver, SETTLE_MS);
    };
    // 面の位置が変わるときは、いつもどれかの面の大きさか、Window の大きさが変わる
    const watch = new ResizeObserver(measure);
    for (const el of [root, ...plates]) watch.observe(el);
    onCleanup(() => {
      watch.disconnect();
      window.clearTimeout(later);
    });
  });

  return (
    <div
      class="window-ground"
      ref={(el) => {
        root = el;
        props.ref?.(el);
      }}
      aria-hidden="true"
    >
      <div class="window-ground-image" />
      <Show when={!props.bare}>
        <Show when={props.sidebar}>
          <Plate name="sidebar" />
        </Show>
        <Plate name="grid" />
      </Show>
    </div>
  );
}
