import { T } from "../../../i18n/index.ts";
import {
  createEffect,
  createSignal,
  For,
  Index,
  on,
  onCleanup,
  Show,
  type JSX,
} from "solid-js";
import type { UrlClick } from "coneko-term";

import { IS_MAC } from "../../../features/commands/guiKeys.ts";
import type {
  ExtraPane,
  PaneLayout,
} from "../../../infrastructure/rpc/protocol.ts";
import {
  layoutBars,
  layoutRects,
  reconcileLayout,
  type Bar,
} from "../../../features/terminal/grid.ts";
import type { TermLink } from "../../../features/terminal/link.ts";
import { paneGap } from "../../styles/paneGap.ts";
import { createHold } from "./createHold.ts";
import { TerminalView } from "./TerminalView.tsx";

/**
 * Pane border のつまみの、いちばん狭い幅（px）。すき間がこれより狭いときは、両側のペインの縁に少し重ねる
 * （ペインの内側の余白（terminal.css・overlay.ts の PAGE_INSET）の上だけで、字やページにはかからない）。
 */
const MIN_GRIP = 6;

/** ターミナルでないペイン 1 つを描く部品に渡すもの（升目の中の位置と、ペインの操作）。active・hidden・place は変わるので、関数で読む。 */
export interface ExtraPaneView {
  pane: ExtraPane;
  /** 今キーを向けているペインか */
  active: () => boolean;
  /** 隠すか（ほかのペインを隠しているとき） */
  hidden: () => boolean;
  /** ペインの位置（親の中の left・top・width・height） */
  place: () => Record<string, string>;
  onFocus: () => void;
  onClose: () => void;
  /** ペインから、ターミナルへ戻る（画像のペインの Esc） */
  onLeave: () => void;
  /** このペインにキーを向ける関数を受け取る（ペインが無くなるとき undefined で呼ぶ） */
  focusRef: (focus: (() => void) | undefined) => void;
}

/**
 * ターミナルのカード（F1・F4）。右の欄を全部使い、欄を分割の木（layout。grid.ts）の通りに並べる。
 * フォーカスしている欄だけを出しているときは、キーを向けている欄だけを見せる（ほかも作り直さずに動かし続ける）。
 * タブは作らない。
 */
export function TerminalGrid(props: {
  /** 並べるターミナル（TermGroup の list） */
  links: readonly TermLink[];
  /** 欄の配置（分割の木）。無ければ欄の数から自動で決める */
  layout?: PaneLayout;
  /** 欄の名前（kisui pane title。欄の id -> 名前）。欄の上の細い帯に出す */
  titles?: Readonly<Record<string, string>>;
  /** 欄どうしの Pane border を key の割合 ratio に動かす（ドラッグ。#18）。割合の範囲は呼ぶ側が収める */
  onBorder?: (key: string, ratio: number) => void;
  /** リサイズモードで選んでいる Pane border（key）。光らせる */
  litBorder?: string;
  /** 今使っているターミナル */
  active: TermLink | undefined;
  /** ターミナルでない欄（動画。#555）。ターミナルの後ろに、同じ升目に並べる */
  extras?: readonly ExtraPane[];
  /** キーを向けているターミナルでない欄。ターミナルを使っているときは undefined */
  activeExtra?: ExtraPane;
  /**
   * ターミナルでないペインを描く。ペインの部品（動画・画像・PDF）は画面ごとに違うので、置く画面が渡す（Main Window は
   * ui/main-window/content/media/ の部品）。渡さなければ、そのペインは描かない
   */
  renderExtra?: (view: ExtraPaneView) => JSX.Element;
  onActivateExtra?: (id: string) => void;
  onCloseExtra?: (id: string) => void;
  /** 画像の欄で Esc を押した（ターミナルへ戻る） */
  onLeaveExtra?: () => void;
  /** キーを向けている欄だけを出しているか（隠した欄のターミナルは動かし続ける） */
  zoomed?: boolean;
  /** 画面の URL がクリックされた（#47） */
  onUrl?: (click: UrlClick) => void;
  /** 欄を押した・欄にキーを向けた */
  onActivate: (i: number) => void;
  /** 今使っている欄にキーを向ける関数を受け取る */
  focusRef?: (focusActive: () => void) => void;
}): JSX.Element {
  let el!: HTMLElement;
  // カードの中にキーが向いていたか。終わったシェルの欄が消えるとフォーカスが外れるので、隣の欄に移すため
  let hadFocus = false;
  // 欄ごとの「キーを向ける」関数（coneko-term の focus()）
  const focusers = new Map<TermLink, () => void>();
  const extraFocusers = new Map<string, () => void>();
  const extras = () => props.extras ?? [];
  const total = () => props.links.length + extras().length;
  const focusActive = () => {
    const x = props.activeExtra;
    if (x) {
      extraFocusers.get(x.id)?.();
      return;
    }
    const a = props.active;
    if (a) focusers.get(a)?.();
  };
  props.focusRef?.(focusActive);

  const shown = () => (props.zoomed ? 1 : total());
  // 隠している間に出すのは、キーを向けている欄だけ（ターミナルでも、ターミナルでない欄でも）
  const visible = (i: number) =>
    !props.zoomed ||
    (props.activeExtra === undefined && props.links[i] === props.active);
  const extraVisible = (x: ExtraPane) =>
    !props.zoomed || props.activeExtra?.id === x.id;
  const tree = () =>
    reconcileLayout(props.layout, [
      ...props.links.map((l) => l.id),
      ...extras().map((x) => x.id),
    ]);
  const rects = () => layoutRects(tree());
  const bars = () => (props.zoomed ? [] : layoutBars(tree()));
  // ドラッグしている Pane border（光らせる）
  const [dragKey, setDragKey] = createSignal<string>();
  // 欄は親の中に絶対位置で置く（木が変わっても、欄の要素は作り直さない）
  const place = (id: string): Record<string, string> => {
    if (props.zoomed || rects().size <= 1) return { inset: "0" };
    const r = rects().get(id);
    if (!r) return { display: "none" };
    const pct = (v: number) => `${v * 100}%`;
    // 欄どうしの間はすき間（Pane border のつまみの場所）。外側の縁のすき間は、このカードを置く側が空ける
    const gap = (v: number, edge: number) =>
      Math.abs(v - edge) < 1e-9 ? 0 : paneGap() / 2;
    const l = gap(r.x, 0);
    const t = gap(r.y, 0);
    const rt = gap(r.x + r.w, 1);
    const b = gap(r.y + r.h, 1);
    return {
      left: `calc(${pct(r.x)} + ${l}px)`,
      top: `calc(${pct(r.y)} + ${t}px)`,
      width: `calc(${pct(r.w)} - ${l + rt}px)`,
      height: `calc(${pct(r.h)} - ${t + b}px)`,
    };
  };

  // Pane border のつまみ（欄の間の隙間）をつかんだ。つかんだ位置からの動きを割合にして、Pane border を動かす
  function dragBar(bar: Bar, e: PointerEvent) {
    if (e.button !== 0 || !props.onBorder) return;
    const h = e.currentTarget as HTMLElement;
    e.preventDefault();
    h.setPointerCapture(e.pointerId);
    const horiz = bar.dir === "right";
    const from = horiz ? e.clientX : e.clientY;
    // 節の幅か高さ（px）。カードの内側に対する割合で置いている
    const span =
      (horiz ? el.clientWidth * bar.node.w : el.clientHeight * bar.node.h) || 1;
    setDragKey(bar.key);
    const move = (ev: PointerEvent) =>
      props.onBorder?.(
        bar.key,
        bar.ratio + ((horiz ? ev.clientX : ev.clientY) - from) / span,
      );
    const end = () => {
      setDragKey(undefined);
      h.removeEventListener("pointermove", move);
      h.removeEventListener("pointerup", end);
      h.removeEventListener("pointercancel", end);
    };
    h.addEventListener("pointermove", move);
    h.addEventListener("pointerup", end);
    h.addEventListener("pointercancel", end);
  }

  // タブを切り替えた直後、新しいペインが描けるまで、前のタブのペインを前の位置・見た目のまま残す（createHold.ts）
  const { cells, heldOf, holding, frame, markDrawn } = createHold({
    links: () => props.links,
    view: (l: TermLink, i) => ({
      place: place(l.id),
      hidden: !visible(i),
      active: l === props.active,
    }),
    frame: () => ({ bars: bars(), split: shown() > 1 }),
  });

  createEffect(
    on(total, (n, prev) => {
      if (prev === undefined || n >= prev || !hadFocus) return;
      if (el.contains(document.activeElement)) return;
      queueMicrotask(focusActive);
    }),
  );

  return (
    <section
      class="terminal"
      aria-label={T("terminal.label")}
      data-holding={holding() ? "" : undefined}
      data-split={frame().split ? "" : undefined}
      data-empty={total() === 0 ? "" : undefined}
      ref={el}
      onMouseDown={(e) => {
        // ペインの外（描けるまで隠しているペインと、前のタブから残しているペインは押せないので、そこも含む）を
        // 押しても、キーの行き先を外さず、今のペインに向ける
        if (e.target !== el) return;
        e.preventDefault();
        focusActive();
      }}
      onFocusIn={() => (hadFocus = true)}
      onFocusOut={(e) => {
        const to = e.relatedTarget as Node | null;
        if (to && !el.contains(to)) hadFocus = false;
      }}
    >
      <For each={cells()}>
        {(link, i) => {
          onCleanup(() => markDrawn(link, false));
          return (
            <TerminalView
              link={link}
              active={heldOf(link)?.active ?? link === props.active}
              hidden={heldOf(link)?.hidden ?? !visible(i())}
              leaving={!!heldOf(link)}
              place={heldOf(link)?.place ?? place(link.id)}
              name={props.titles?.[link.id]}
              onFocus={() => {
                if (!heldOf(link)) props.onActivate(i());
              }}
              onUrl={props.onUrl}
              focusRef={(f) =>
                f ? focusers.set(link, f) : focusers.delete(link)
              }
              onDrawn={() => markDrawn(link, true)}
            />
          );
        }}
      </For>
      <For each={extras()}>
        {(x) =>
          props.renderExtra?.({
            pane: x,
            active: () => x.id === props.activeExtra?.id,
            hidden: () => !extraVisible(x),
            place: () => place(x.id),
            onFocus: () => props.onActivateExtra?.(x.id),
            onClose: () => props.onCloseExtra?.(x.id),
            onLeave: () => props.onLeaveExtra?.(),
            focusRef: (f) =>
              f ? extraFocusers.set(x.id, f) : extraFocusers.delete(x.id),
          })
        }
      </For>
      <Index each={frame().bars}>
        {(bar) => {
          const pct = (v: number) => `${v * 100}%`;
          const style = () => {
            const { node: n, ratio, dir } = bar();
            const grip = Math.max(paneGap(), MIN_GRIP);
            return dir === "right"
              ? {
                  left: `calc(${pct(n.x + n.w * ratio)} - ${grip / 2}px)`,
                  top: pct(n.y),
                  width: `${grip}px`,
                  height: pct(n.h),
                }
              : {
                  left: pct(n.x),
                  top: `calc(${pct(n.y + n.h * ratio)} - ${grip / 2}px)`,
                  width: pct(n.w),
                  height: `${grip}px`,
                };
          };
          return (
            <div
              class="terminal-bar"
              data-dir={bar().dir}
              data-leaving={holding() ? "" : undefined}
              data-lit={
                dragKey() === bar().key || props.litBorder === bar().key
                  ? ""
                  : undefined
              }
              style={style()}
              onPointerDown={(e) => dragBar(bar(), e)}
              onDblClick={() => props.onBorder?.(bar().key, 0.5)}
            />
          );
        }}
      </Index>
      <Show when={props.zoomed && total() > 1}>
        <p class="terminal-others" role="status">
          {T("terminal.others", {
            n: total() - 1,
            key: IS_MAC ? "Cmd+Shift+Enter" : "Ctrl+Shift+M",
          })}
        </p>
      </Show>
    </section>
  );
}
