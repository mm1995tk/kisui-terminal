// 左の一覧（D1）：GUI のワークスペース（features/workspaces/model.ts。#231）のうち、フォーカスしているものだけを出す（#283）。マシンの見出しは無い。
// ほかのワークスペースへ移る・並べ替えるのは、Workspace switcher（リーダーの w・t か、ヘッダーの名前を押す。switcher/）。選んでいる間は、選んでいるワークスペースの Workspace band を出し、
// w では中身（.sidebar-tabs）を右へずらして、空いた所にワークスペースの一覧を出す。
// 一覧の並び順はユーザーが並べた順。ヘッダーの名前の右に切り替えの印（⇄）を出す。
// タブの行に、マシンの名前は書かない（マシンは Pane ごとに決まる）。つながっていないマシンのタブは、最後に分かった名前で薄く出す。
// フォーカスしている帯の下には、Pane の App が出すもの（ファイルの木・スキーマの木など。base/panes/app.ts の PaneSidebar）を出す。無ければ帯だけ。
// スクロールしても、上にフォーカスしている帯を固定する（D3）。
// マシンごとの色（D4）は帯の --machine-color に入れ、フォーカスの輪郭に使う。
// ヘッダーの [×] は、押すと onClose を呼ぶ（ワークスペースを閉じる。中のターミナルのタブも閉じる。確認の Dialog は ui/main-window/workspaces/WorkspaceDialogs.tsx が出す）。
// フォーカスしているワークスペースが無いとき（1 つも無いときなど）は、Workspace switcher を開くボタンと「+ ワークスペースを作る」（onNew。どのマシンに作るかは features/workspaces/controller.ts が決め、Dialog で選ばせる）だけを出す。
// マシンの操作（足す・名前を変える・外す・切る・つなぎ直す）は、サイドバーではなくマシンのダイアログ（リーダーの m）にある。
// ワークスペースのヘッダーの右クリックのメニューの「名前を変える」と、ヘッダーの鉛筆のボタンは、onRenameWorkspace を呼ぶ。
// 呼ぶ側（ui/main-window/page.tsx）が renaming を渡すと、ヘッダーの名前がその場で入力欄になる（Enter で onRenameSubmit、Esc・フォーカスが外れたら onRenameCancel）。
// 帯はヘッダー（名前と切り替え・「+」・鉛筆・✕）とコンテンツ（タブの行。ターミナルのタブも内蔵ブラウザ（#202）のタブも、開いた順に 1 つの並びで）に分ける（#234）。
// タブの行を押すと onTab、行の ✕ で onTabClose、鉛筆で onTabRename。タブを出していれば、その行を光らせる。
// ヘッダーの「+」は onAddTab を呼ぶ（空のタブを作って出す。中に作る Pane の種類とマシンは、そのタブで選ぶ）。
// App が出すものがあるときは、ヘッダーの下を「タブ」と「App が出すもの」の 2 段に分け、段ごとにその中だけでスクロールする（#284）。
// タブの段の高さには上限（設定の [gui.sidebar] tabs-height）があり、タブが少なければ中身の高さまで縮める。境目のドラッグかリサイズモードで動かしたら、その値をタブの段の高さにする（#634）。App が出すものが無ければ、段に分けず、タブがサイドバーの高さを全部使う。
// タブを足した・出しているタブが替わったら、その行が見える所までタブの段をスクロールする。
// 選んでも帯・行の位置と高さが変わらないよう、鉛筆・✕・つかむ所は出ていないときも場所を空けておく（sidebar.css）。
// 組み立ては model.ts、並び順は order.ts、色の決め方は colors.ts、見た目は sidebar.css。
import { T } from "../../../i18n/index.ts";
import { cssToScreen, effectiveZoom } from "../cssZoom.ts";
import {
  createEffect,
  createMemo,
  createSignal,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";

import { focusedRow, type Row } from "../../../features/workspaces/rows.ts";
import { BandItem } from "./workspaces/BandItem.tsx";
import { EmptyHeader } from "./workspaces/BandHeader.tsx";
import { appSideShown, handlers, type Handlers } from "./handlers.ts";
import { PopupMenu } from "../../modules/popup-menu/PopupMenu.tsx";
// CSS は import の順に並ぶ。Workspace switcher（switcher.css）は、サイドバーの見た目に重ねて書くので、後に読む（cssOrder.test.ts）
import "./sidebar.css";
import { SwitcherFooter } from "./switcher/SwitcherFooter.tsx";
import { createSwitcherSlide } from "./switcher/slide.ts";
import { WorkspaceColumn } from "./switcher/WorkspaceColumn.tsx";
import { glass } from "../../components/Glass.tsx";

/**
 * 左の一覧。フォーカスしている Workspace band だけを出し、帯の名前を押すと onSwitch を呼ぶ。
 *
 * 上への固定（D3）は CSS の sticky で、要素の組み方で止まるところを決める:
 * 帯のヘッダーは、タブの行と一緒の要素の中で止まる。
 */
export function Sidebar(
  props: Handlers & {
    rows: Row[];
    /** 一覧の要素（スクロールの位置を覚えて戻すのに使う） */
    ref?: (el: HTMLElement) => void;
    /** フォーカスしているワークスペースが無いときの「+ ワークスペースを作る」 */
    onNew?: () => void;
  },
): JSX.Element {
  // 帯の右クリックのメニュー。出している間は、押す・Esc・スクロール・Dialog の切り替えで閉じる
  const [bandMenu, setBandMenu] = createSignal<{
    gws: string;
    x: number;
    y: number;
  } | null>(null);
  const openBandMenu = props.onRenameWorkspace
    ? (gws: string, x: number, y: number) => setBandMenu({ gws, x, y })
    : undefined;
  const focused = createMemo(() => focusedRow(props.rows));
  // 出す行。サイドバーの中で選んでいる間は、選んでいるワークスペース
  const shownRow = createMemo(() => {
    const s = props.switcher;
    return s ? s.selected() : focused()?.row;
  });
  // App が出すものがある間は、タブとその下の 2 段に分ける（#284・#374）
  const sections = () => focused() !== null && appSideShown(props, true);
  let nav!: HTMLElement;
  let column!: HTMLDivElement;
  let tabs!: HTMLDivElement;
  const slide = createSwitcherSlide({
    switcher: () => props.switcher,
    tabs: () => tabs,
  });
  // 選び始めたら、キーをここに向ける
  createEffect(() => {
    const s = props.switcher;
    if (!s) return;
    s.bindRoot(column);
    s.bindTabs(nav);
    queueMicrotask(() => column.focus({ preventScroll: true }));
  });

  // 固定されているものに data-stuck を付ける（背景と影をモックに合わせる）。
  // 上に固定するものは、sticky の位置（一覧の上端から top）にいて、親の要素の上端より下にずれていれば
  // 固定されている（中身を通り過ぎて押し出された行は sticky の位置より上にいるので外れる）。
  // 影（data-shadow）は、上に固定されたものの一番下に付ける
  onMount(() => {
    let frame = 0;
    const update = () => {
      frame = 0;
      let last: HTMLElement | null = null;
      for (const el of nav.querySelectorAll<HTMLElement>("[data-sticky]")) {
        const parent = el.parentElement;
        const top = el.getBoundingClientRect().top;
        // top（CSS の値）と clientTop は zoom の中の値なので、画面の値に直してから足す（#711）
        const at =
          nav.getBoundingClientRect().top +
          cssToScreen(
            nav.clientTop + (parseFloat(getComputedStyle(el).top) || 0),
            effectiveZoom(el),
          );
        const stuck =
          parent !== null &&
          Math.abs(top - at) < 0.5 &&
          top > parent.getBoundingClientRect().top + 0.5;
        if (stuck) last = el;
        el.toggleAttribute("data-stuck", stuck);
        el.removeAttribute("data-shadow");
      }
      last?.setAttribute("data-shadow", "");
    };
    const schedule = () => {
      if (frame === 0) frame = requestAnimationFrame(update);
    };
    nav.addEventListener("scroll", schedule, { passive: true });
    const resize = new ResizeObserver(schedule);
    resize.observe(nav);
    // 行が増減した（属性は見ない。data-stuck・data-shadow を付けても回らないように）
    const mutation = new MutationObserver(schedule);
    mutation.observe(nav, { childList: true, subtree: true });
    schedule();
    onCleanup(() => {
      nav.removeEventListener("scroll", schedule);
      resize.disconnect();
      mutation.disconnect();
      if (frame !== 0) cancelAnimationFrame(frame);
    });
  });

  return (
    <div
      class="sidebar-column"
      {...glass("on")}
      // 選んでいる間は、グリッドの上に重なる（ずらす .sidebar-tabs も、閉じているサイドバーも）。
      // 内蔵ブラウザのページが隠さないように、両方に印を付ける（apps/browser/ui/overlay.ts）
      data-overlay={slide.phase() && ""}
      // ずれて重なるときは、重なる前から、画面をページより前に出しておいてもらう
      data-overlay-hold={slide.covers() ? "" : undefined}
      data-switching={slide.phase()}
      data-col={props.switcher?.activeCol()}
      tabIndex={props.switcher ? -1 : undefined}
      role={props.switcher ? "group" : undefined}
      aria-label={props.switcher ? T("switcher.label") : undefined}
      aria-activedescendant={props.switcher?.activeId()}
      onKeyDown={(e) => props.switcher?.onKeyDown(e)}
      ref={(el) => (column = el)}
    >
      <div
        class="sidebar-tabs"
        data-overlay={slide.phase() && ""}
        ref={(el) => (tabs = el)}
      >
        <nav
          class="sidebar"
          data-sections={sections() ? "" : undefined}
          aria-label={T("sidebar.workspaces")}
          ref={(el) => {
            nav = el;
            props.ref?.(el);
          }}
        >
          <Show
            when={shownRow()}
            fallback={
              <EmptyHeader
                onSwitch={props.onSwitch}
                onNew={props.onNew}
                total={props.rows.length}
              />
            }
          >
            {(f) => (
              <ul class="bands">
                <BandItem row={f()} {...handlers(props, openBandMenu)} />
              </ul>
            )}
          </Show>
        </nav>
      </div>
      {/* 戻る途中で開き直したら、前の持ち物で描いたものを残さず、作り直す（keyed） */}
      <Show when={slide.shown()} keyed>
        {(s) => (
          <div class="switcher-layer" inert={!props.switcher}>
            <Show when={slide.wsDrawn()}>
              <WorkspaceColumn switcher={s} />
            </Show>
            <SwitcherFooter switcher={s} />
          </div>
        )}
      </Show>
      <Show when={bandMenu()} keyed>
        {(m) => (
          <PopupMenu
            x={m.x}
            y={m.y}
            label={T("sidebar.workspaces")}
            items={[
              {
                label: T("sidebar.rename"),
                run: () => props.onRenameWorkspace?.(m.gws),
              },
            ]}
            onClose={() => setBandMenu(null)}
          />
        )}
      </Show>
    </div>
  );
}
