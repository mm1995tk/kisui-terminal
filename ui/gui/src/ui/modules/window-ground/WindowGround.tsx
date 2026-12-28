// Window の地：後ろに見えるもの（デスクトップか画像）と、その上に敷く、サイドバーのリキッドグラスの面。Pane は、地の上に直接並ぶ。
// デスクトップが透けて見える間は、面（サイドバーと、Pane の上の端の帯）の場所を測って殻に渡し、OS の view がリキッドグラスを描く。
import { createEffect, onCleanup, Show, type JSX } from "solid-js";

import {
  barGrowth,
  settledPlace,
  sideHeadGrowth,
  sidebarGrowth,
  type PlateRect,
} from "../../../features/windowGround.ts";
import { Glass } from "#ui-kit/components/Glass.tsx";
import { glassBars } from "#ui-kit/components/glassBars.ts";
import type { WindowGround as Ground } from "./ground.ts";
import "./window-ground.css";

/** Window の大きさが変わり終わったと見るまでの時間（ミリ秒） */
const SETTLE_MS = 150;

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
  if (bar.closest(".sidebar-column"))
    return sideHeadGrowth(upperShare(bar.closest<HTMLElement>(".app")));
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

/**
 * 帯 bar が見えているか。描けるのを待つ間の Pane は、透明にしてある（ui/gui/src/panes/pane-grid.css）。
 * サイドバーの下の面は、Workspace switcher を開いている間は隠れる（switcher.css）。
 */
function seen(bar: HTMLElement): boolean {
  if (bar.closest(".sidebar-column[data-switching]")) return false;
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
    if (!ground.desktop()) {
      send([], 1);
      return;
    }
    const z = props.zoom?.() ?? 1;
    const plates = [...root.querySelectorAll<HTMLElement>("[data-plate]")];
    const bars = glassBars();
    /** 送ってある面の、Window の大きさだけが変わったときには変わらない数 */
    let settled: number[] = [NaN];
    /** 送ってある場所そのもの */
    let sent = "";
    /** 送ったあとに、Window の大きさが変わったか。殻が置き直しているので、同じ場所に戻っても、落ち着いたら送り直す */
    let moved = false;
    /** 送ったときの、Window の大きさ */
    let sentSize = "";
    let later: number | undefined;
    const rectOf = (el: HTMLElement, top: boolean): PlateRect[] => {
      const r = el.getBoundingClientRect();
      if (r.width <= 0 || r.height <= 0) return [];
      const corner = top ? (el.closest(".pane, .side-panel") ?? el) : el;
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
            : sidebarGrowth(upperShare(root.parentElement)),
        },
      ];
    };
    const measure = () => {
      const list = [
        ...plates.flatMap((el) => rectOf(el, false)),
        ...bars.filter(seen).flatMap((el) => rectOf(el, true)),
      ];
      const [vw, vh] = [window.innerWidth * z, window.innerHeight * z];
      const now = JSON.stringify([list, vw, vh]);
      window.clearTimeout(later);
      if (now === sent && !moved) return;
      const kept = list.flatMap((p) => settledPlace(p, vw, vh));
      const deliver = () => {
        sent = now;
        moved = false;
        sentSize = `${vw} ${vh}`;
        settled = kept;
        send(list, z);
      };
      if (
        kept.length !== settled.length ||
        !kept.every((n, i) => Math.abs(n - settled[i]!) < 1)
      ) {
        // 大きさも変わっているなら、殻は、画面の描き直しを待つ形（はみ出さない広さ）で置く。落ち着いたら、もう 1 回送る
        const resized = sentSize !== `${vw} ${vh}`;
        deliver();
        if (!resized) return;
      }
      // Window の大きさだけが変わった。面は、殻が同じ割合で伸び縮みさせている（page_frame.rs）ので、変わる間は送らず、
      // 落ち着いてから 1 回だけ送る。毎コマ送ると、内蔵ブラウザのページの描き直しが遅れる
      moved = true;
      later = window.setTimeout(deliver, SETTLE_MS);
    };
    // 面の位置が変わるときは、どれかの面の大きさか、Window の大きさか、Pane の場所（style）が変わる
    const sizes = new ResizeObserver(measure);
    const places = new MutationObserver(measure);
    for (const el of [root, ...plates, ...bars]) sizes.observe(el);
    // サイドバーの下の面の帯は、Workspace switcher を開け閉めすると、隠れる・出る
    const column = root.parentElement?.querySelector(".sidebar-column");
    if (column) places.observe(column, { attributeFilter: ["data-switching"] });
    for (const bar of bars) {
      const pane = bar.closest(".pane");
      const grid = bar.closest(".pane-grid");
      if (pane) places.observe(pane, { attributeFilter: ["style", "hidden"] });
      // Tab を切り替えた直後、前の Tab の Pane を残している間（ui/gui/src/panes/createHold.ts）
      if (grid) places.observe(grid, { attributeFilter: ["data-holding"] });
    }
    onCleanup(() => {
      sizes.disconnect();
      places.disconnect();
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
      <Show when={props.sidebar}>
        {/* 画像を敷いているときは、同じ画像をぼかしたものを、面の後ろに重ねる。面に backdrop-filter を使わないのは、WebKitGTK では、
            面より手前にある字まで、ぼかしに写り込むため */}
        <div class="window-ground-blur" data-at="sidebar">
          <div class="window-ground-image" />
        </div>
        <Glass kind="plate" data-at="sidebar" data-plate="" />
      </Show>
    </div>
  );
}
