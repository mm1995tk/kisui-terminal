// Window の地：後ろに見えるもの（デスクトップか画像）と、その上に敷く、サイドバーのリキッドグラスの面。Pane は、地の上に直接並ぶ。
// デスクトップが透けて見える間は、面（サイドバーと、Pane の上の端の帯）の場所を測って native 側に渡し、OS の view がリキッドグラスを描く。
import { createEffect, For, onCleanup, Show, type JSX } from "solid-js";

import {
  barGrowth,
  createPlateSender,
  sidebarGrowth,
  sidebarLowerGrowth,
  type PlateRect,
} from "../../../features/window_ground.ts";
import { Glass } from "#support/ui/components/glass/glass.tsx";
import { glassBars } from "#support/ui/components/glass/glass_bars.ts";
import type { WindowGround as Ground } from "./ground.ts";
import { tellLowerHeight } from "./lower_height.ts";
import "./window_ground.css";

/**
 * サイドバーを上下 2 枚の面に分けている間、Window の高さの変わった分のうち、上の面が受ける割合。分けていなければ 1。
 * タブの段は、高さを境目で決めているか、上限まで使っていれば、決めた割合で伸び、そうでなければ中身の高さのまま（sidebar.css）。
 */
function upperShare(app: HTMLElement | null): number {
  const rows = app?.querySelector<HTMLElement>(
    ".sidebar-column:not([data-switching]) .band-item[data-sections] > .tab-rows",
  );
  if (!app || !rows) return 1;
  const filled =
    app.dataset.tabsFixed !== undefined ||
    rows.scrollHeight > rows.clientHeight;
  return filled ? Number(app.style.getPropertyValue("--tabs-h")) / 100 : 0;
}

/** 帯 bar の、Window の大きさが変わったときの変わり方。 */
function growthOf(bar: HTMLElement) {
  const pane = bar.closest<HTMLElement>(".pane");
  const grid = bar.closest<HTMLElement>(".pane-grid");
  // プロキシのパネルを開いている間は、パネルの分だけ少ない
  const share =
    (grid?.clientWidth ?? 1) / (grid?.parentElement?.clientWidth || 1);
  return barGrowth(
    pane?.style ?? { left: "", top: "", width: "" },
    Math.min(1, Math.round(share * 100) / 100),
  );
}

/** 帯 bar が見えているか。描けるのを待つ間の Pane は、透明にしてある（app/desktop/src/panes/pane_grid.css）。 */
function seen(bar: HTMLElement): boolean {
  const pane = bar.closest(".pane");
  return (
    getComputedStyle(bar).visibility === "visible" &&
    (!pane || getComputedStyle(pane).opacity !== "0")
  );
}

export function WindowGround(props: {
  /** 地の持ち主（ground.ts）。Tauri の外（Storybook）では渡さない */
  ground?: Ground;
  /** 表示の倍率（CSS ピクセル → Window の論理ピクセル） */
  zoom?: () => number;
  /** サイドバーの面も敷くか（Main Window）。開閉と幅は .app が決める */
  sidebar?: boolean;
  /** 地の要素を受け取る（ページの上に画面を重ねる間、ページの所に穴を空けるため。pane-apps/browser/ui/views/page_views.ts） */
  ref?: (el: HTMLDivElement) => void;
}): JSX.Element {
  let root!: HTMLDivElement;

  createEffect(() => {
    const ground = props.ground;
    if (!ground) return;
    const send = (
      list: Parameters<Ground["plates"]>[0],
      vw: number,
      vh: number,
    ) =>
      void ground
        .plates(list, vw, vh)
        .catch((e) => console.error("could not place the glass", e));
    if (!ground.desktop()) {
      send([], window.innerWidth, window.innerHeight);
      return;
    }
    const plates = [...root.querySelectorAll<HTMLElement>("[data-plate]")];
    const bars = glassBars();
    const sender = createPlateSender(send);
    const rectOf = (el: HTMLElement, top: boolean, z: number): PlateRect[] => {
      const r = el.getBoundingClientRect();
      if (r.width <= 0 || r.height <= 0) return [];
      const corner = top ? (el.closest(".pane") ?? el) : el;
      return [
        {
          x: r.left * z,
          y: r.top * z,
          w: r.width * z,
          h: r.height * z,
          r: parseFloat(getComputedStyle(corner).borderTopLeftRadius) * z,
          top,
          grow: top
            ? growthOf(el)
            : el.dataset.at === "sidebar-lower"
              ? sidebarLowerGrowth(upperShare(root.parentElement))
              : sidebarGrowth(upperShare(root.parentElement)),
        },
      ];
    };
    const measure = () => {
      // 下の面の高さを先に今の値にする。前の高さのまま測ると、Window の大きさが変わる間、測るたびに違う場所を送ることになる
      tellLowerHeight(root.parentElement);
      // 倍率は signal ではないので、測るたびに読む。前の倍率で測ると、面が前の大きさのまま残る（#1068）
      const z = props.zoom?.() ?? 1;
      sender.measured(
        [
          ...plates.flatMap((el) => rectOf(el, false, z)),
          ...bars.filter(seen).flatMap((el) => rectOf(el, true, z)),
        ],
        window.innerWidth * z,
        window.innerHeight * z,
      );
    };
    // 面の位置が変わるときは、どれかの面の大きさか、Window の大きさか、Pane の場所（style）が変わる
    const sizes = new ResizeObserver(measure);
    const places = new MutationObserver(measure);
    for (const el of [root, ...plates, ...bars]) sizes.observe(el);
    for (const bar of bars) {
      const pane = bar.closest(".pane");
      const grid = bar.closest(".pane-grid");
      if (pane) places.observe(pane, { attributeFilter: ["style", "hidden"] });
      // Tab を切り替えた直後、前の Tab の Pane を残している間（app/desktop/src/panes/create_hold.ts）
      if (grid) places.observe(grid, { attributeFilter: ["data-holding"] });
    }
    onCleanup(() => {
      sizes.disconnect();
      places.disconnect();
      sender.stop();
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
      <Show when={props.sidebar}>
        {/* 画像を敷いているときは、同じ画像をぼかしたものを、面の後ろに重ねる。面に backdrop-filter を使わないのは、WebKitGTK では、
            面より手前にある字まで、ぼかしに写り込むため */}
        <For each={["sidebar", "sidebar-lower"]}>
          {(at) => (
            <>
              <div class="window-ground-blur" data-at={at}>
                <div class="window-ground-image" />
              </div>
              <Glass kind="plate" data-at={at} data-plate="" />
            </>
          )}
        </For>
      </Show>
    </div>
  );
}
