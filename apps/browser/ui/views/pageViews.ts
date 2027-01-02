// 内蔵ブラウザのページ（#202）の、子の webview の置き場所の世話。画面の部品ではなく、BrowserApp.tsx が描く、帯の下の四角に、
// ページそのもの（Tauri の子の webview。browser.rs。外のサイトの多くは iframe に出せないため）を重ねて置く。
// 1 つの Tab に、ページを 2 つ以上並べて出せる（1 ページ = 1 Pane）。
// 子の webview は画面（DOM）より上に重なるので、ダイアログを出している間は隠し、ほかの重なるものは、それぞれが自分に付けた印
// （data-overlay・data-overlay-top。overlay.ts の OVERLAY_SELECTORS）のとおりに避ける。
// macOS は、浮かべるもの（Notice・リーダーの案内・メニュー・ページ内検索の欄・トースト。data-overlay）をページを縮めずに重ねる
// （画面をページより前に出し、ページはすりガラス越しに見える。操作はできない。native 側の browser_layer）。どれか 1 つのページに重なれば、
// 出しているページのどれもが、画面の後ろに回る（画面は 1 枚なので）。
// 子の webview はタブごとに 1 つで、初めて出すときに作る。ほかのワークスペースに移る・ほかの Tab に替えるときは隠すだけで、
// ページはそのまま残す（戻ったときに、読んでいた所から続けられる）。タブを閉じたら壊す。
// Detached Window へ移したタブ（#608。tab.detached）は、ページがこの Window に無い。その間は置かない・見せない・隠さない・
// キーを向けない（native 側も断る）。戻ってきたら、置き直して見せる。
import {
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  untrack,
} from "solid-js";

import { T } from "../i18n/index.ts";
import { samePlace } from "../features/placement.ts";
import { nothingFocused, pageTookKeys, releaseScreenKeys } from "./pageKeys.ts";
import type { InterceptKey } from "#desktop/features/commands/commands.ts";
import type { BrowserOs } from "../features/os.ts";
import { isNewTab } from "../features/newTab.ts";
import type { BrowserTab } from "../features/tabs.ts";
import {
  aroundFloat,
  besideRight,
  FLOAT_FRAME,
  floatsOver,
  groundPath,
  insidePane,
  mayFocusPage,
  OVERLAY_SELECTORS,
  createLinger,
  noRoom,
  pageBounds,
  pageRadius,
  placeIn,
  type Bounds,
  type Placement,
} from "./overlay.ts";

/** 子の webview 1 つの様子。 */
interface View {
  state: "opening" | "open" | "failed";
  /** 作ったときの URL（開けなかったタブは、URL が変わったら作り直す） */
  url: string;
  /** 今見せている場所（native 側に渡したもの）。隠していれば null */
  shown: Placement | null;
  /** 作ったときのプロキシの待ち受け口（#409。通していなければ undefined）。タブのものと違ったら、作り直す */
  proxy: number | undefined;
}

/** native 側が「まだ前の webview が残っている」と断ったときに、待って作り直す回数と間隔（プロキシを替えて作り直すとき）。 */
const REOPEN_TRIES = 20;
const REOPEN_WAIT_MS = 50;

/** ページの上に浮かんでいるもの。Floating Pane だけは、中のページと外のページで避け方が違うので、分けて持つ */
interface Over {
  others: readonly Bounds[];
  float: { pane: Bounds | undefined; holdsPage: boolean };
}

const rectsOf = (selector: string): Bounds[] =>
  [...document.querySelectorAll(selector)].map(rectOf);

function rectOf(el: Element): Bounds {
  const r = el.getBoundingClientRect();
  return { x: r.left, y: r.top, w: r.width, h: r.height };
}

/** 四角（rectOf で測ったもの）を、native 側に渡す場所にする。四角を数えた viewport の、今の大きさを添える */
function placeOf(b: Bounds, zoom: number): Placement {
  return placeIn(
    b,
    { w: window.innerWidth, h: window.innerHeight },
    zoom,
    pageRadius(),
  );
}

/** ページを隠している理由。covered は、Dialog などを上に出している。under は、中身がページの Floating Pane の下に重なっている。low は、Pane が低くて、URL バーの下にページの入る高さが無い */
export type HiddenBy = "covered" | "under" | "low";

/** ページ 1 つの、画面に伝える様子。 */
export interface PageStatus {
  /** 子の webview の様子（まだ作り始めていなければ undefined） */
  view: View["state"] | undefined;
  /** ページを隠している理由（隠していなければ undefined） */
  hiddenBy: HiddenBy | undefined;
  /** ページの地の色（CSS の色）。ページを見せていない間と、まだ分からない間は undefined */
  ground: string | undefined;
}

/** 画面の並びが変わるのを、ページが先に動くまで待つ長さの上限（ミリ秒）。native 側が答えなくても、画面は変える */
export const AHEAD_MS = 100;

/** createPageViews が返す持ち物。 */
export type PageViews = ReturnType<typeof createPageViews>;

/**
 * 出しているタブのページを、それぞれの枠の四角に置く（子の webview を重ねる）。
 * タブごとの子の webview を、初めて出すときに作り、出さないときは隠し、閉じたタブのものは壊す。
 * Solid の所有者の中で 1 回だけ呼ぶ。
 */
export function createPageViews(props: {
  os: Pick<
    BrowserOs,
    | "closeTabView"
    | "discardTabView"
    | "enableOverlay"
    | "focusTab"
    | "layerTab"
    | "moveTab"
    | "openTab"
    | "showTabView"
    | "onTabFocus"
    | "onTabGround"
    | "zoomTab"
  >;
  /** 開いているタブ全部（無くなったタブの webview を壊すため） */
  tabs: () => readonly BrowserTab[];
  /** 今出しているタブ（今の Tab に並んでいるページ。出していなければ空） */
  shown: () => readonly BrowserTab[];
  /** shown のうち、キーを向けているタブの id（ページのほかの Pane にキーがあれば undefined） */
  active: () => string | undefined;
  /** 出しているタブ id のページに、キーが来た（ページを押した） */
  onPageFocus: (id: string) => void;
  /** 画面全体の大きさ（webview の zoom。CSS ピクセルを論理ピクセルにする） */
  zoom: () => number;
  /** ページにキーがあっても受けるキー（リーダーと Shortcut） */
  keys: () => InterceptKey[];
  /**
   * タブの URL（元の URL）から、ページに実際に開かせる URL を得る（リモートのマシンの localhost 系は `kisui relay` の中継の URL。#203）
   */
  resolve: (tab: BrowserTab, url: string) => Promise<string>;
  /** ページを開けなかった */
  onError: (title: string, error: string) => void;
  /** タブ id のページ（子の webview）を作り終えた・作れなかった（作れなかった理由は onError で伝える） */
  onOpened: (tab: string) => void;
  onFailed: (tab: string) => void;
  /** リーダーに入っているか。入っている間は、ページにキーを向けない（向けると画面がキーを失い、リーダーが閉じる。#256）。出たら向ける */
  leaderOpen: () => boolean;
  /**
   * 出していなくても、今ページ（子の webview）を作っておくタブの id（次の起動で Detached Window に開き直すタブ。#616）。
   * 作ったら隠す。作り終えた・作れなかったことは、出したタブと同じく onOpened・onFailed で知らせる
   */
  prepare: () => readonly string[];
  /** Window の地の要素（modules/window-ground/）。画面をページの前に出す間、ページの所だけ穴を空ける */
  ground: () => HTMLElement | undefined;
}) {
  const {
    closeTabView,
    discardTabView,
    enableOverlay,
    focusTab,
    layerTab,
    moveTab,
    openTab,
    showTabView,
    zoomTab,
  } = props.os;
  /** 出しているタブの、ページを出す場所の要素（BrowserApp.tsx） */
  const areas = new Map<string, HTMLElement>();
  const views = new Map<string, View>();
  /** 隠しているページと、その理由 */
  const [hidden, setHidden] = createSignal<ReadonlyMap<string, HiddenBy>>(
    new Map(),
  );
  // webview の様子が変わるたびに進める（views は signal ではない。案内の文に使う）
  const [viewsVersion, setViewsVersion] = createSignal(0);
  const refreshStatus = () => setViewsVersion((v) => v + 1);
  /** ページの地の色（タブの id → 色） */
  const [grounds, setGrounds] = createSignal<ReadonlyMap<string, string>>(
    new Map(),
  );
  const isShown = (id: string) =>
    untrack(() => props.shown().some((t) => t.id === id));
  /** 出したらキーを向けるタブ（作っている途中・隠している間に頼まれた） */
  let wantFocus: string | null = null;
  let disposed = false;
  /** 画面の並びが変わる前に、ページだけを先に動かしているか（moveAhead）。その間、見回りはページを動かさない */
  let ahead = false;

  /** ページの上に浮かべるものを、縮めずに重ねられるか（macOS。native 側が答える）。分かるまでは false（縮めて避ける） */
  let native = false;
  /** 今、前に出している層。native 側に頼んでいない・ページを出していなければ null */
  let front: "ui" | "pages" | null = null;
  /** 画面より前に出してあるページ */
  const inFront = new Set<string>();
  /** 見回り（tick）が最後に見た、浮かべるものがページに重なっているか（重なっている間は、ページにキーを向けない） */
  let floatingNow = false;
  let layerBusy = false;
  // 消えた画面が描かれるまで、ダイアログと浮かべるものを、まだ出ているものとして扱う（overlay.ts の PAINT_FRAMES）
  const modalLingers = createLinger();
  const floatLingers = createLinger();
  /** releaseLayer のたびに増やす（頼んでいる間に放した古い答えを捨てる） */
  let layerGen = 0;

  /** 出しているタブ id のページを置ける四角（枠の中。CSS ピクセル）。枠がまだ無ければ undefined */
  const areaOf = (id: string): Bounds | undefined => {
    const el = areas.get(id);
    return (
      el &&
      besideRight(insidePane(rectOf(el)), rectsOf(OVERLAY_SELECTORS.right))
    );
  };

  /** タブ id の Pane の、上の端に置いたもの（ページの問いの帯）の分だけ、ページの上の端を下げる高さ */
  function topOf(id: string, area: Bounds): number {
    const bars = areas.get(id)?.querySelectorAll(OVERLAY_SELECTORS.top) ?? [];
    return Math.max(0, ...[...bars].map(rectOf).map((r) => r.y + r.h - area.y));
  }

  /**
   * 今の様子で、タブ id のページを置く場所（native 側に渡す形。隠すなら null）と、浮かべるもの over がページに重なっているか
   * （これから重なるもの（data-overlay-hold）があるときも、重なっているものとする）。隠すなら、その理由も返す。
   * 重ねられる OS では、浮かべるものでページを縮めない（重なっているかだけ返す）。
   */
  function bounds(
    id: string,
    over: Over,
    modal: boolean,
  ): { b: Placement | null; floating: boolean; hiddenBy?: HiddenBy } {
    const areaRect = areaOf(id);
    if (!areaRect) return { b: null, floating: false };
    const top = topOf(id, areaRect);
    const around = aroundFloat(areaRect, over.float, inFloat(id), native);
    const floats = [...over.others, ...around.floats];
    const b = pageBounds(
      areaRect,
      native ? [] : floats,
      modal || around.under,
      top,
    );
    const hiddenBy = (): HiddenBy => {
      if (noRoom(areaRect, top)) return "low";
      return around.under && !modal ? "under" : "covered";
    };
    return {
      b: b && placeOf(b, props.zoom()),
      floating:
        native && b !== null && (holding() || floatsOver(areaRect, floats)),
      hiddenBy: b ? undefined : hiddenBy(),
    };
  }

  /** タブ id のページが、Floating Pane の中にあるか */
  const inFloat = (id: string) => !!areas.get(id)?.closest(FLOAT_FRAME);
  /** 今、ページの上に浮かんでいるもの */
  function overNow(): Over {
    const { float, pane } = OVERLAY_SELECTORS;
    return {
      others: rectsOf(`${float}:not(${pane})`),
      float: {
        pane: rectsOf(pane)[0],
        // 新しいタブのページと、開けなかった理由は、画面が描くので、ページとしない
        holdsPage: untrack(props.shown).some(
          (t) =>
            inFloat(t.id) &&
            !isNewTab(t) &&
            !t.detached &&
            !t.loadError &&
            views.get(t.id)?.state !== "failed",
        ),
      },
    };
  }
  const holding = () =>
    document.querySelectorAll(OVERLAY_SELECTORS.hold).length > 0;
  const modalOpen = () => document.querySelector("dialog[open]") !== null;

  /** 画面を前に出している間だけ、ページの場所を透かして、すりガラスの色をかぶせる（browser.css） */
  function setFrost(on: boolean) {
    const root = document.documentElement;
    if (on) root.dataset.pageOverlay = "";
    else {
      delete root.dataset.pageOverlay;
      // 地に空けた穴を、ふさぐ
      props.ground()?.style.removeProperty("clip-path");
    }
  }

  /**
   * ページが画面より前にある間、印を付ける。ページの上へ動かすものは、これが消えてから動かし始める
   * （Workspace switcher。views/main-window/sidebar/switcher/slide.ts）
   */
  function setPagesFront(on: boolean) {
    const root = document.documentElement;
    if (on) root.dataset.pagesFront = "";
    else delete root.dataset.pagesFront;
  }

  const frosted = () =>
    document.documentElement.dataset.pageOverlay !== undefined;

  /** 透かしている間、ページのまわりの地に、ページ ids の所だけ穴を空ける */
  function cutGround(ids: readonly string[]) {
    const el = props.ground();
    if (!el || !frosted()) return;
    const path = groundPath(
      rectOf(el),
      ids.flatMap((id) => {
        const area = areaOf(id);
        // 浮かべるものでは縮めない（重ねられる OS だけが、地をくり抜く）
        return (area && pageBounds(area, [], false, topOf(id, area))) ?? [];
      }),
      pageRadius(),
    );
    if (el.style.clipPath !== path) el.style.clipPath = path;
  }

  /**
   * 前に出す層を、floating に合わせる。ids は、今見せているページ（1 つ以上）。画面が前にある間は、
   * いつも透かしておく（透かしていない画面が前にあると、その間、ページの場所が空いて見える）。画面を前に出すときは、透かして
   * から次のフレームで native 側に頼み、ページを前に戻すときは、native 側の切り替えが済んでから透かしをやめる。
   */
  function setLayer(ids: readonly string[], floating: boolean) {
    if (!native || layerBusy) return;
    // 画面を前に出すのは 1 回でよい（どのページよりも前に出る）。ページは 1 つずつ前に出す
    const todo = floating
      ? front === "ui"
        ? []
        : ids.slice(0, 1)
      : ids.filter((id) => !inFront.has(id));
    if (todo.length === 0) {
      // 透かしただけで、画面を前に出す前に、重なるものが無くなった
      if (!floating) setFrost(false);
      return;
    }
    if (floating && !frosted()) {
      setFrost(true);
      cutGround(ids);
      return;
    }
    layerBusy = true;
    const gen = layerGen;
    // 前に戻すと頼んだら、済む前から印を付ける（済むまでの間に動かし始めると、途中でページが上に出る）
    if (!floating) setPagesFront(true);
    Promise.all(todo.map((id) => layerTab(id, floating)))
      .then(() => {
        if (gen !== layerGen) return;
        if (floating) {
          front = "ui";
          inFront.clear();
        } else {
          front = "pages";
          for (const id of todo) inFront.add(id);
        }
        setFrost(floating);
        if (floating) setPagesFront(false);
        cutGround(ids);
        // 画面を前に出した（キーも画面に向いた）あと、ページを前に戻すとき、画面のどこにもキーが無ければ、ページに戻す
        if (!floating && wantFocus === null && nothingFocused())
          wantFocus = untrack(props.active) ?? null;
      })
      .catch(() => {})
      .finally(() => (layerBusy = false));
  }

  /** ページを 1 つも出さない間（ターミナルだけの Tab・新しいタブのページ・隠している間）は、透かしをやめる。次に出すとき、層を決め直す */
  function releaseLayer() {
    if (!native) return;
    front = null;
    inFront.clear();
    floatingNow = false;
    layerGen++;
    setFrost(false);
    setPagesFront(false);
  }

  function hide(id: string, v: View) {
    if (v.state !== "open" || v.shown === null) return;
    v.shown = null;
    inFront.delete(id);
    void showTabView(id, false).catch(() => {});
  }

  function focusNow(id: string) {
    releaseScreenKeys();
    void focusTab(id).catch(() => {});
  }

  async function create(tab: BrowserTab, b: Placement | null, reopen = false) {
    const proxy = tab.proxy?.port;
    const v: View = { state: "opening", url: tab.url, shown: null, proxy };
    views.set(tab.id, v);
    refreshStatus();
    // 隠すときも、いったん枠の四角で作る（次の見回りで隠す）。枠の無いタブ（出していない・Detached Window にある。後のものは、
    // native 側がその Window の中に隠して作り、置くのはその Window の画面）は、場所は仮のもの（隅の小さな四角）でよい
    const area = tab.detached ? undefined : areaOf(tab.id);
    const at = b ?? placeOf(area ?? { x: 0, y: 0, w: 1, h: 1 }, props.zoom());
    try {
      const url = await props.resolve(tab, tab.url);
      if (disposed || views.get(tab.id) !== v) {
        if (reopen) closeIfRemoved(tab.id);
        return;
      }
      for (let tries = 1; ; tries++) {
        try {
          await openTab(
            tab.id,
            url,
            props.keys(),
            !!tab.incognito,
            at,
            proxy,
            tab.proxy?.ca,
            tab.proxy?.loopback,
          );
          break;
        } catch (e) {
          // 作り直すとき、native 側が前の webview を壊し終えるまで少しかかる。その間は「もう開いている」と断られるので、待って試し直す
          if (!reopen || tries >= REOPEN_TRIES) throw e;
          await new Promise((r) => setTimeout(r, REOPEN_WAIT_MS));
          if (disposed || views.get(tab.id) !== v) {
            closeIfRemoved(tab.id);
            return;
          }
        }
      }
    } catch (e) {
      if (views.get(tab.id) !== v) {
        if (reopen) closeIfRemoved(tab.id);
        return;
      }
      v.state = "failed";
      refreshStatus();
      props.onFailed(tab.id);
      props.onError(
        T("err.page.open"),
        e instanceof Error ? e.message : String(e),
      );
      return;
    }
    if (disposed || views.get(tab.id) !== v) {
      void closeTabView(tab.id).catch(() => {});
      return;
    }
    v.state = "open";
    props.onOpened(tab.id);
    // 作った webview は、画面より前に来る。画面を前に出していたなら、出し直させる
    if (front === "ui") front = null;
    // 作っている間にタブが Detached Window に移った（戻った）なら、native 側が置いた先と画面の思い込みが違うことがあるが、
    // 移すとき・戻すときの知らせ（browser-detached）と見回りが、置き直す
    const heldElsewhere = untrack(
      () => !!props.tabs().find((t) => t.id === tab.id)?.detached,
    );
    v.shown = heldElsewhere ? null : at;
    // 覚えていた表示の大きさ（#205）。作っている間に変えたものも、ここで当てる
    const zoom = untrack(() => props.tabs().find((t) => t.id === tab.id)?.zoom);
    if (zoom !== undefined && zoom !== 1)
      void zoomTab(tab.id, zoom).catch(() => {});
    // 作っている間に出すタブが替わった（t j で先へ進んだ・グリッドに戻った）なら、隠す。
    // 子の webview は見える状態で作られ、見回り（tick）は今出しているタブしか見ないので、ここで隠さないとグリッドを覆ったまま残る
    if (!heldElsewhere && !isShown(tab.id)) hide(tab.id, v);
    refreshStatus();
    // 作っている間に、タブのプロキシ（#409）が替わった（通すのをやめた・kisui serve が止まった）。下の作り直しの
    // createEffect は、作っている途中のタブを飛ばすので、ここで作り直す
    const now = untrack(() => props.tabs().find((t) => t.id === tab.id));
    if (now && now.proxy?.port !== proxy) void recreate(now, v.shown);
  }

  /**
   * タブのプロキシ（#409）が替わった（通し始めた・やめた）。webview を壊して、新しいプロキシで作り直す（ページを読み直す）。
   * プロキシは webview を作るときにしか決められない。
   * 壊すのはページだけで、タブは閉じない。Detached Window にあるタブは、その Window を残したまま、中にページを作り直す
   * （#614。置き場所と大きさは、その Window の画面が測る）。
   */
  async function recreate(tab: BrowserTab, b: Placement | null) {
    // 壊している間、見回り（tick）が触らないよう、先に「開いている途中」にする（create が自分の View に置き換える）
    const closing: View = {
      state: "opening",
      url: tab.url,
      shown: null,
      proxy: tab.proxy?.port,
    };
    views.set(tab.id, closing);
    refreshStatus();
    await discardTabView(tab.id).catch(() => {});
    if (disposed || views.get(tab.id) !== closing) {
      closeIfRemoved(tab.id);
      return;
    }
    await create(tab, b, true);
  }

  /**
   * 作り直しを途中でやめたとき、タブがもう無ければ（作り直している間に閉じられた）、残っている Detached Window ごと閉じる。
   * 作り直しは Window を残してページだけを壊す（#614）ので、閉じたタブの webview を壊す下の effect は、作っている途中のタブには
   * 何もせず、Window が中身の無いまま残る。別の作り直しに置き換わっただけ（タブはある）なら、何もしない
   */
  function closeIfRemoved(id: string) {
    if (untrack(() => props.tabs().some((t) => t.id === id))) return;
    void closeTabView(id).catch(() => {});
  }

  // 閉じたタブの webview を壊す。native 側がもう作ってあるタブ（ページが開いた新しい Window。#204）は、作らずにそのまま使う
  // （native 側は隠して渡すので、出すタブなら見回り（tick）が置いて見せる）
  createEffect(() => {
    for (const t of props.tabs())
      if (t.made && !views.has(t.id))
        views.set(t.id, {
          state: "open",
          url: t.url,
          shown: null,
          proxy: t.proxy?.port,
        });
    refreshStatus();
    const alive = new Set(props.tabs().map((t) => t.id));
    for (const [id, v] of [...views]) {
      if (alive.has(id)) continue;
      views.delete(id);
      setGrounds((was) => {
        const now = new Map(was);
        now.delete(id);
        return now;
      });
      if (v.state === "open") void closeTabView(id).catch(() => {});
      if (wantFocus === id) wantFocus = null;
    }
  });

  // タブのプロキシ（#409）が替わった（通し始めた・やめた・kisui serve が止まった）ら、すぐに作り直す（ページを読み直す）。
  // 出していないタブも作り直す（作ったあと隠す）。見回り（tick）に任せると、作り直すのは今出しているタブだけで、しかも
  // Window が隠れている間は WebView が requestAnimationFrame を止めて、見回りが動かない
  createEffect(() => {
    for (const t of props.tabs()) {
      const v = views.get(t.id);
      if (v?.state !== "open" || v.proxy === t.proxy?.port) continue;
      untrack(() => {
        const b = isShown(t.id) ? bounds(t.id, overNow(), modalOpen()).b : null;
        inFront.delete(t.id);
        void recreate(t, b);
      });
    }
  });

  // 次の起動で Detached Window に開き直すタブ（#616）。出していなくても、ページを作っておく（作ったあと隠す）。
  // 隅の小さな四角で作る（見える状態で作られるので、隠すまでの間に画面を覆わないように）。Detached Window へ移すと、そこで置き直す
  createEffect(() => {
    for (const id of props.prepare()) {
      const t = props.tabs().find((x) => x.id === id);
      if (!t || t.detached || isNewTab(t) || views.has(id)) continue;
      untrack(
        () => void create(t, placeOf({ x: 0, y: 0, w: 1, h: 1 }, props.zoom())),
      );
    }
  });

  // Detached Window へ移したタブ（#608）。native 側は、移すとき・戻すときにページを隠すので、「隠している」ことにしておく
  // （戻ってきて、出すタブなら、見回り（tick）が置き直して見せる）
  createEffect(() => {
    for (const t of props.tabs()) {
      if (!t.detached) continue;
      const v = views.get(t.id);
      if (v) v.shown = null;
      if (wantFocus === t.id) wantFocus = null;
      inFront.delete(t.id);
    }
  });

  // 出すタブが替わったら、出さなくなったタブは隠す
  createEffect((prev: readonly string[]) => {
    const ids = props.shown().map((t) => t.id);
    for (const id of prev) {
      if (ids.includes(id)) continue;
      const v = views.get(id);
      if (v) hide(id, v);
      if (wantFocus === id) wantFocus = null;
    }
    return ids;
  }, []);

  // ページが出るのを待つ間に、キーを向ける Pane がほかへ移ったら、待つのをやめる。待ったままだと、出たときに、移った先（ターミナルなど）から
  // キーを取る
  createEffect(() => {
    if (props.active() !== wantFocus) wantFocus = null;
  });

  /** 出しているタブ id のページにキーを向ける（作っている途中・隠している間なら、出たときに向ける）。 */
  function focusPage(id: string) {
    const tab = untrack(() => props.shown().find((t) => t.id === id));
    // Detached Window にあるページには、この Window からキーを向けない
    if (!tab || tab.detached) return;
    const v = views.get(id);
    if (
      v?.state === "open" &&
      v.shown !== null &&
      mayFocusPage(floatingNow, untrack(props.leaderOpen))
    ) {
      wantFocus = null;
      focusNow(id);
    } else wantFocus = id; // 重ねている間とリーダーの間は、重なりが消える・リーダーを出るのを待ち、見回りが向けられるようになってから向ける
  }

  /** 見回りの 1 つ分：タブ tab のページを、枠に合わせて置く。page は置いて見せているか、floating は浮かべるものが重なっているか、hiddenBy は隠している理由。 */
  function place(
    tab: BrowserTab,
    over: Over,
    modal: boolean,
  ): { page: boolean; floating: boolean; hiddenBy?: HiddenBy } {
    const none = { page: false, floating: false };
    // 新しいタブのページ（URL が空。#238）は、画面（NewTabPage）が描く。webview は、何かを開いて URL が決まってから作る。
    // Detached Window にあるタブ（#608）は、ページがこの Window に無い。案内だけ出す。
    // 枠がまだ描かれていなければ、次の見回りで置く
    if (isNewTab(tab) || tab.detached || !areas.has(tab.id)) return none;
    const { b, floating, hiddenBy } = bounds(tab.id, over, modal);
    const hiding = { ...none, hiddenBy };
    const v = views.get(tab.id);
    // 開けなかったタブは、URL を書き換えたら（URL バー）・プロキシを替えたら、作り直す
    if (
      !v ||
      (v.state === "failed" &&
        (v.url !== tab.url || v.proxy !== tab.proxy?.port))
    ) {
      void create(tab, b);
      return hiding;
    }
    if (v.state !== "open") return hiding;
    // 読み込みが、ページが出る前に失敗したタブ（#432）は、ページを隠して、失敗の表示を見せる。前のページが残って見えない
    if (tab.loadError || b === null) {
      hide(tab.id, v);
      return hiding;
    }
    const wasHidden = v.shown === null;
    if (!ahead && !samePlace(v.shown, b)) {
      void moveTab(tab.id, b).catch(() => {});
      v.shown = b;
    }
    if (wasHidden) {
      void showTabView(tab.id, true).catch(() => {});
      // Detached Window から戻ったページは、画面より前に来ている。画面を前に出していたなら、出し直させる
      if (front === "ui") front = null;
      // ダイアログを閉じたあと、画面のどこにもキーが無ければ、ページに戻す
      if (
        wantFocus === null &&
        nothingFocused() &&
        untrack(props.active) === tab.id
      )
        wantFocus = tab.id;
    }
    return { page: true, floating };
  }

  /**
   * 画面の並びを、change で変える。その前に、出しているページを、変えた後の場所へ動かしておく。ページは画面とは別の webview で、
   * 動かすのは native 側に頼むので、並びが変わってから頼むと、済むまでの 1〜3 コマ、出てきたもの（サイドバー）にページが重なる。
   * preview は、変えた後の並びにして、元に戻す関数を返す（描かれる前に戻す）。
   */
  async function moveAhead(preview: () => () => void, change: () => void) {
    const opened = untrack(props.shown).filter((t) => {
      const v = views.get(t.id);
      return !t.detached && v?.state === "open" && v.shown !== null;
    });
    if (ahead || opened.length === 0) {
      change();
      return;
    }
    const undo = preview();
    const places = opened.map((t) => bounds(t.id, overNow(), modalOpen()).b);
    undo();
    ahead = true;
    const moves = opened.flatMap((t, i) => {
      const v = views.get(t.id);
      const b = places[i];
      if (!v || !b || samePlace(v.shown, b)) return [];
      v.shown = b;
      return moveTab(t.id, b).catch(() => {});
    });
    await Promise.race([
      Promise.all(moves),
      new Promise((r) => setTimeout(r, AHEAD_MS)),
    ]);
    ahead = false;
    if (!disposed) change();
  }

  // 位置が変わるのは、大きさの変化のほかに、サイドバーの幅の変更・Notice の出し入れなどもある。
  // 出している間は毎フレーム見て、変わったときだけ native 側に送る。Window の形だけが変わったとき（測った場所は同じ）は、
  // native 側（macOS）が自分でページを追従させるので、送り直さない（#442。native/src/page_frame.rs）
  onMount(() => {
    let raf = 0;
    // 浮かべるものを縮めずに重ねられるか。答えが来るまで、また重ねられない OS では、これまでどおり縮めて避ける
    void enableOverlay()
      .then((ok) => (native = ok && !disposed))
      .catch(() => {});
    const tick = () => {
      raf = requestAnimationFrame(tick);
      const shown = props.shown();
      if (shown.length === 0) {
        releaseLayer();
        return;
      }
      const over = overNow();
      const open = modalOpen();
      const modal = modalLingers(open);
      const pages: string[] = [];
      const hiding = new Map<string, HiddenBy>();
      let floating = false;
      // 見せ直したページがあると、place が front を忘れるので、先に見ておく
      const uiInFront = front === "ui";
      for (const tab of shown) {
        const r = place(tab, over, modal);
        if (r.page) pages.push(tab.id);
        // ダイアログが閉じたら、ページを見せるのを待つ間に、隠している理由は出さない
        if (r.hiddenBy && (open || !modal || r.hiddenBy === "low"))
          hiding.set(tab.id, r.hiddenBy);
        floating ||= r.floating;
      }
      // 画面を前に出している間に重なるものが消えたら、消えた画面が描かれるまで待ってから、ページを前に戻す
      const lingering = floatLingers(floating);
      if (uiInFront) floating = lingering;
      floatingNow = floating;
      setHidden((was) =>
        was.size === hiding.size &&
        [...hiding].every(([id, by]) => was.get(id) === by)
          ? was
          : hiding,
      );
      if (pages.length === 0) {
        releaseLayer();
        return;
      }
      cutGround(pages);
      setLayer(pages, floating);
      if (
        wantFocus !== null &&
        pages.includes(wantFocus) &&
        mayFocusPage(floating, props.leaderOpen())
      ) {
        const id = wantFocus;
        wantFocus = null;
        focusNow(id);
      }
    };
    raf = requestAnimationFrame(tick);
    // ページを押すと、キーは OS がページに移し、画面には何も届かない。native 側の知らせで、キーを向けている Pane を合わせる
    const offs: (() => void)[] = [];
    const keep = (off: () => void) => (disposed ? off() : void offs.push(off));
    void props.os
      .onTabFocus(({ tab }) => {
        if (!isShown(tab) || !pageTookKeys()) return;
        props.onPageFocus(tab);
        // 問いの答えを待っているページは動かないので、キーは問いに向ける（native 側が、問いを出している画面に移す）
        if (props.shown().some((t) => t.id === tab && t.ask)) focusPage(tab);
      })
      .then(keep);
    void props.os
      .onTabGround(({ tab, color }) =>
        setGrounds((was) =>
          was.get(tab) === color ? was : new Map(was).set(tab, color),
        ),
      )
      .then(keep);
    onCleanup(() => {
      offs.forEach((off) => off());
      disposed = true;
      native = false;
      setFrost(false);
      setPagesFront(false);
      cancelAnimationFrame(raf);
      for (const [id, v] of views)
        if (v.state === "open") void closeTabView(id).catch(() => {});
      views.clear();
    });
  });

  return {
    /** タブ id の、ページを出す場所の要素を渡す（BrowserApp.tsx。無くなったら undefined） */
    setArea(id: string, el: HTMLElement | undefined) {
      if (el) areas.set(id, el);
      else areas.delete(id);
    },
    focusPage,
    moveAhead,
    /** タブ id のページの様子（案内の文に使う） */
    statusOf(id: string): PageStatus {
      viewsVersion();
      const view = views.get(id)?.state;
      const hiddenBy = hidden().get(id);
      const ground =
        view === "open" && !hiddenBy ? grounds().get(id) : undefined;
      return { view, hiddenBy, ground };
    },
  };
}

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it } = import.meta.vitest;
  const { createRoot } = await import("solid-js");
  const { PAINT_FRAMES } = await import("./overlay.ts");

  class El {
    blur() {
      page.activeElement = body;
    }
  }
  const body = new El();
  /** 画面の代わり。dialog は、Dialog が出ているか。hasFocus は、キーが（ページでなく）画面にあるか */
  const page = {
    body,
    activeElement: body,
    dialog: false,
    hasFocus: true,
    /** 浮かべるもの（data-overlay）の四角と、これから重なるもの（data-overlay-hold）があるか */
    floats: [] as {
      left: number;
      top: number;
      width: number;
      height: number;
    }[],
    hold: false,
    /** Floating Pane（data-overlay-pane）と、右の端のもの（data-overlay-right）の四角 */
    pane: [] as { left: number; top: number; width: number; height: number }[],
    right: [] as { left: number; top: number; width: number; height: number }[],
  };
  let dataset: Record<string, string> = {};
  let frames: (() => void)[] = [];

  beforeEach(() => {
    frames = [];
    page.dialog = false;
    page.floats = [];
    page.pane = [];
    page.right = [];
    page.hold = false;
    dataset = {};
    page.hasFocus = true;
    page.activeElement = body;
    Object.assign(globalThis, {
      HTMLElement: El,
      window: { innerWidth: 1000, innerHeight: 800 },
      document: {
        body,
        get activeElement() {
          return page.activeElement;
        },
        hasFocus: () => page.hasFocus,
        documentElement: { dataset },
        querySelector: () => (page.dialog ? new El() : null),
        querySelectorAll: (sel: string) => {
          const at = (rs: readonly object[]) =>
            rs.map((r) => ({ getBoundingClientRect: () => r }));
          switch (sel) {
            case "[data-overlay-hold]":
              return page.hold ? [new El()] : [];
            case "[data-overlay-pane]":
              return at(page.pane);
            case "[data-overlay-right]":
              return at(page.right);
            default:
              return at(page.floats);
          }
        },
      },
      requestAnimationFrame: (f: () => void) => frames.push(f),
      cancelAnimationFrame: () => {},
    });
  });
  afterEach(() => {
    for (const k of [
      "HTMLElement",
      "window",
      "document",
      "requestAnimationFrame",
      "cancelAnimationFrame",
    ])
      delete (globalThis as Record<string, unknown>)[k];
  });

  /** ページ b1 を出し、開き終えるまで進める。native は、画面をページより前に出せる OS（macOS）か */
  async function setup({ native = false, b2Url = "http://example.com/" } = {}) {
    /** native 側に頼んだ層の切り替え（ui は画面を、pages はページを前に） */
    const layers: string[] = [];
    /** native 側に頼んだ、ページの見せる・隠す */
    const shows: boolean[] = [];
    const focused: string[] = [];
    /** 画面に伝わった、押したページ */
    const pressed: string[] = [];
    /** native 側に頼んだ、ページの左の端 */
    const moves: number[] = [];
    /** native 側が、ページを動かし終えるまで待たせるもの */
    const slow = { wait: Promise.resolve() };
    /** ページの枠の左の端と幅 */
    const area = { left: 0, width: 400 };
    /** ページの枠の上の端に置いたもの（URL バー・ページの問いの帯）の四角 */
    const bars: { left: number; top: number; width: number; height: number }[] =
      [];
    /** native 側に頼んだ、ページの上の端 */
    const tops: number[] = [];
    /** b1 のページが、問いの答えを待っているか */
    const [asking, setAsking] = createSignal(false);
    /** native 側から、ページ id にキーが来たと知らせる */
    let tell: (id: string) => void = () => {};
    /** native 側から、ページの地の色を知らせる */
    let tellGround: (e: { tab: string; color: string }) => void = () => {};
    const [active, setActive] = createSignal<string | undefined>("b1");
    const [shown, setShown] = createSignal<readonly string[]>(["b1"]);
    const tab: BrowserTab = {
      id: "b1",
      target: "local",
      workspace: "w1" as BrowserTab["workspace"],
      url: "http://example.com/",
      title: "",
    };
    const tabs = [tab, { ...tab, id: "b2", url: b2Url }];
    const ask: BrowserTab["ask"] = {
      id: 1,
      kind: "confirm",
      origin: "http://example.com",
      message: "消しますか？",
      text: "",
      again: false,
    };
    const done = () => Promise.resolve();
    const { views, dispose } = createRoot((dispose) => ({
      dispose,
      views: createPageViews({
        os: {
          closeTabView: done,
          discardTabView: done,
          enableOverlay: () => Promise.resolve(native),
          focusTab: (id) => {
            focused.push(id);
            return done();
          },
          layerTab: (_id, overlay) => {
            layers.push(overlay ? "ui" : "pages");
            return done();
          },
          moveTab: (_id, b) => {
            moves.push(b.x);
            tops.push(b.y);
            return slow.wait;
          },
          openTab: done,
          showTabView: (_id, visible) => {
            shows.push(visible);
            return done();
          },
          onTabFocus: (h) => {
            tell = (tab) => h({ tab });
            return Promise.resolve(() => {});
          },
          onTabGround: (h) => {
            tellGround = h;
            return Promise.resolve(() => {});
          },
          zoomTab: done,
        },
        tabs: () => tabs,
        shown: () =>
          tabs
            .filter((t) => shown().includes(t.id))
            .map((t) => (t.id === "b1" && asking() ? { ...t, ask } : t)),
        active,
        onPageFocus: (id) => pressed.push(id),
        zoom: () => 1,
        keys: () => [],
        resolve: (_t, url) => Promise.resolve(url),
        onError: () => {},
        onOpened: () => {},
        onFailed: () => {},
        leaderOpen: () => false,
        prepare: () => [],
        ground: () => undefined,
      }),
    }));
    views.setArea("b1", {
      getBoundingClientRect: () => ({ ...area, top: 0, height: 400 }),
      closest: () => null,
      querySelectorAll: () =>
        bars.map((el) => ({ getBoundingClientRect: () => el })),
    } as unknown as HTMLElement);
    /** 見回りを 1 回進める。 */
    const tick = async () => {
      frames.splice(0).forEach((f) => f());
      await new Promise((r) => setTimeout(r));
    };
    /** 消えたものが描かれるまで待ち、その次の見回りまで進める。 */
    const painted = async () => {
      for (let i = 0; i <= PAINT_FRAMES; i++) await tick();
    };
    await tick();
    await tick();
    focused.length = 0;
    layers.length = 0;
    shows.length = 0;
    moves.length = 0;
    tops.length = 0;
    return {
      views,
      moves,
      slow,
      area,
      bars,
      tops,
      setAsking,
      layers,
      focused,
      pressed,
      tell: (id: string) => tell(id),
      tellGround: (tab: string, color: string) => tellGround({ tab, color }),
      setActive,
      setShown,
      tick,
      painted,
      shows,
      dispose,
    };
  }

  describe("ページの地の色", () => {
    it("ページを見せている間だけ伝える。Dialog で隠している間は伝えない（案内の文の後ろは、いつもの地）", async () => {
      const s = await setup();
      expect(s.views.statusOf("b1").ground).toBeUndefined();
      s.tellGround("b1", "#ffffff");
      expect(s.views.statusOf("b1").ground).toBe("#ffffff");
      page.dialog = true;
      await s.tick();
      expect(s.views.statusOf("b1").ground).toBeUndefined();
      page.dialog = false;
      await s.painted();
      expect(s.views.statusOf("b1").ground).toBe("#ffffff");
      s.dispose();
    });

    it("まだ作っていないページの色は伝えない", async () => {
      const s = await setup();
      s.tellGround("b2", "#112233");
      expect(s.views.statusOf("b2").ground).toBeUndefined();
      s.dispose();
    });
  });

  describe("ページにキーを向ける", () => {
    it("Dialog の間に頼まれたら、閉じてページが出たときに向ける", async () => {
      const s = await setup();
      page.dialog = true;
      await s.tick();
      s.views.focusPage("b1");
      expect(s.focused).toStrictEqual([]);
      page.dialog = false;
      await s.painted();
      expect(s.focused).toStrictEqual(["b1"]);
      s.dispose();
    });

    it("待つ間に、キーを向ける Pane がほかへ移ったら、出ても向けない", async () => {
      const s = await setup();
      page.dialog = true;
      await s.tick();
      s.views.focusPage("b1");
      s.setActive(undefined);
      page.dialog = false;
      await s.tick();
      await s.tick();
      expect(s.focused).toStrictEqual([]);
      s.dispose();
    });
  });

  describe("ページを押した知らせ", () => {
    it("キーを画面の要素から外す（残すと、同じターミナルを押し直しても focusin が来ず、枠がページに残る）", async () => {
      const s = await setup();
      page.activeElement = new El(); // ターミナルの入力欄
      page.hasFocus = false;
      s.tell("b1");
      expect(s.pressed).toStrictEqual(["b1"]);
      expect(page.activeElement).toBe(body);
      s.dispose();
    });

    it("ページが問いの答えを待っていれば、キーを向け直す（native 側が、問いのほうへ移す）", async () => {
      const s = await setup();
      page.hasFocus = false;
      s.tell("b1");
      expect(s.focused).toStrictEqual([]);
      s.setAsking(true);
      s.tell("b1");
      expect(s.focused).toStrictEqual(["b1"]);
      s.dispose();
    });

    it("届くまでの間に、キーが画面に戻っていたら捨てる", async () => {
      const s = await setup();
      const terminal = new El();
      page.activeElement = terminal;
      s.tell("b1");
      expect(s.pressed).toStrictEqual([]);
      expect(page.activeElement).toBe(terminal);
      s.dispose();
    });

    it("出していないページの知らせでは、キーを外さない", async () => {
      const s = await setup();
      const terminal = new El();
      page.activeElement = terminal;
      page.hasFocus = false;
      s.tell("b2");
      expect(s.pressed).toStrictEqual([]);
      expect(page.activeElement).toBe(terminal);
      s.dispose();
    });
  });

  describe("ページの上の端", () => {
    it("上の端に置いたもの（URL バーと、その下のページの問いの帯）の、いちばん下まで下げる", async () => {
      const s = await setup();
      s.bars.push({ left: 0, top: 0, width: 400, height: 30 });
      await s.tick();
      s.bars.push({ left: 0, top: 30, width: 400, height: 90 });
      await s.tick();
      s.bars.pop();
      await s.tick();
      expect(s.tops).toStrictEqual([30, 120, 30]);
      s.dispose();
    });
  });

  describe("画面の並びが変わる前に、ページを先に動かす", () => {
    /** サイドバーが出て、枠が 300 右へ寄る */
    const opening = (area: { left: number; width: number }) => {
      const set = (left: number) =>
        Object.assign(area, { left, width: 400 - left });
      return {
        preview: () => (set(300), () => set(0)),
        change: () => set(300),
      };
    };

    it("native 側が動かし終えてから、並びを変える。その間、見回りはページを戻さない", async () => {
      const s = await setup();
      const inset = insidePane({ x: 0, y: 0, w: 400, h: 400 }).x;
      let moved = () => {};
      s.slow.wait = new Promise((r) => (moved = r));
      const { preview, change } = opening(s.area);
      const all = s.views.moveAhead(preview, change);
      expect(s.moves).toStrictEqual([300 + inset]);
      expect(s.area.left).toBe(0);
      await s.tick();
      expect(s.moves).toStrictEqual([300 + inset]);
      moved();
      await all;
      expect(s.area.left).toBe(300);
      await s.tick();
      expect(s.moves).toStrictEqual([300 + inset]);
      s.dispose();
    });

    it("native 側が答えなくても、並びは変える", async () => {
      const s = await setup();
      s.slow.wait = new Promise(() => {});
      const { preview, change } = opening(s.area);
      const from = performance.now();
      await s.views.moveAhead(preview, change);
      expect(performance.now() - from >= AHEAD_MS - 5).toBeTruthy();
      expect(s.area.left).toBe(300);
      s.dispose();
    });

    it("ページを出していなければ、すぐに変える", async () => {
      const s = await setup();
      s.setShown([]);
      await s.tick();
      const { preview, change } = opening(s.area);
      void s.views.moveAhead(preview, change);
      expect(s.area.left).toBe(300);
      expect(s.moves).toStrictEqual([]);
      s.dispose();
    });
  });

  describe("ページの上に重ねる（画面をページより前に出す OS）", () => {
    const menu = { left: 100, top: 300, width: 200, height: 80 };

    it("これから重なるものがあれば、重なる前から画面を前に出し、無くなったらページを前に戻す", async () => {
      const s = await setup({ native: true });
      expect(dataset.pagesFront).toBe("");
      page.hold = true;
      // 先に透かす（透かしていない画面が前に出ると、ページの場所が空いて見える）
      await s.tick();
      expect(s.layers).toStrictEqual([]);
      expect(dataset.pageOverlay).toBe("");
      expect(dataset.pagesFront).toBe("");
      await s.tick();
      expect(s.layers).toStrictEqual(["ui"]);
      expect(dataset.pagesFront).toBeUndefined();
      expect(dataset.pageOverlay).toBe("");
      page.hold = false;
      await s.painted();
      expect(s.layers).toStrictEqual(["ui", "pages"]);
      expect(dataset.pagesFront).toBe("");
      expect(dataset.pageOverlay).toBeUndefined();
      s.dispose();
    });

    it("透かしただけで重なるものが無くなったら、画面を前に出さずに透かしをやめる", async () => {
      const s = await setup({ native: true });
      page.floats = [menu];
      await s.tick();
      page.floats = [];
      await s.tick();
      expect(s.layers).toStrictEqual([]);
      expect(dataset.pageOverlay).toBeUndefined();
      s.dispose();
    });

    it("リーダーの案内が消えるのと同時に、これから重なるものが出たら、間でページを前に出さない", async () => {
      const s = await setup({ native: true });
      page.floats = [menu];
      await s.tick();
      await s.tick();
      page.floats = [];
      page.hold = true;
      await s.tick();
      await s.tick();
      expect(s.layers).toStrictEqual(["ui"]);
      s.dispose();
    });

    it("ほかの OS では、まだ重なっていないものでページを動かさない", async () => {
      const s = await setup();
      page.hold = true;
      await s.tick();
      expect(s.layers).toStrictEqual([]);
      expect(s.views.statusOf("b1").hiddenBy).toBeUndefined();
      s.dispose();
    });

    it("隠している理由を伝える：Dialog の間は covered", async () => {
      const s = await setup();
      page.dialog = true;
      await s.tick();
      expect(s.views.statusOf("b1").hiddenBy).toBe("covered");
      s.dispose();
    });

    it("重なるものが消えても、消えた画面が描かれるまでは、ページを前に戻さない", async () => {
      const s = await setup({ native: true });
      page.floats = [menu];
      await s.tick();
      await s.tick();
      expect(s.layers).toStrictEqual(["ui"]);
      page.floats = [];
      for (let i = 0; i < PAINT_FRAMES; i++) await s.tick();
      expect(s.layers).toStrictEqual(["ui"]);
      expect(dataset.pageOverlay).toBe("");
      await s.tick();
      expect(s.layers).toStrictEqual(["ui", "pages"]);
      s.dispose();
    });

    it("描かれるのを待つ間に、また重なるものが出たら、画面を前に出したままにする", async () => {
      const s = await setup({ native: true });
      page.floats = [menu];
      await s.tick();
      await s.tick();
      page.floats = [];
      await s.tick();
      page.floats = [menu];
      await s.painted();
      expect(s.layers).toStrictEqual(["ui"]);
      s.dispose();
    });

    it("Dialog を閉じても、消えた画面が描かれるまでは、ページを見せない。隠している理由も出さない", async () => {
      const s = await setup({ native: true });
      page.dialog = true;
      await s.tick();
      expect(s.shows).toStrictEqual([false]);
      page.dialog = false;
      for (let i = 0; i < PAINT_FRAMES; i++) await s.tick();
      expect(s.shows).toStrictEqual([false]);
      expect(s.views.statusOf("b1").hiddenBy).toBeUndefined();
      await s.tick();
      expect(s.shows).toStrictEqual([false, true]);
      s.dispose();
    });

    it("重なるものが消えるのと同時に、隠れていたページを見せ直しても、描かれるまでは前に出さない", async () => {
      const s = await setup({ native: true });
      page.floats = [menu];
      await s.tick();
      await s.tick();
      // 隠れたページを、画面を前に出したまま、すぐに見せ直す
      s.views.setArea("b2", {
        getBoundingClientRect: () => ({
          left: 0,
          top: 0,
          width: 400,
          height: 400,
        }),
        closest: () => null,
        querySelectorAll: () => [],
      } as unknown as HTMLElement);
      s.setShown(["b1", "b2"]);
      await s.tick();
      await s.tick();
      s.setShown(["b1"]);
      await s.tick();
      s.layers.length = 0;
      page.floats = [];
      s.setShown(["b2"]);
      for (let i = 0; i < PAINT_FRAMES; i++) await s.tick();
      expect(s.layers.includes("pages")).toBe(false);
      await s.painted();
      expect(s.layers.at(-1)).toBe("pages");
      s.dispose();
    });
  });

  describe("Floating Pane と重なるページ（#1013）", () => {
    const pane = { left: 200, top: 100, width: 300, height: 200 };

    it("ターミナルなどが浮いていれば、画面を前に出して重ねる。ページは隠さない", async () => {
      const s = await setup({ native: true });
      page.pane = [pane];
      await s.tick();
      await s.tick();
      expect(s.layers).toStrictEqual(["ui"]);
      expect(s.shows).toStrictEqual([]);
      s.dispose();
    });

    it("浮いているのが新しいタブのページ（画面が描く）なら、下に重なるページを隠さない", async () => {
      const s = await setup({ native: true, b2Url: "" });
      s.views.setArea("b2", {
        getBoundingClientRect: () => pane,
        closest: () => ({}),
        querySelectorAll: () => [],
      } as unknown as HTMLElement);
      s.setShown(["b1", "b2"]);
      page.pane = [pane];
      await s.painted();
      expect(s.views.statusOf("b1").hiddenBy).toBeUndefined();
      expect(s.layers.at(-1)).toBe("ui");
      s.dispose();
    });

    it("浮いているのがページなら、下に重なるページを隠し、浮いているページは操作できるままにする", async () => {
      const s = await setup({ native: true });
      s.views.setArea("b2", {
        getBoundingClientRect: () => pane,
        closest: () => ({}),
        querySelectorAll: () => [],
      } as unknown as HTMLElement);
      s.setShown(["b1", "b2"]);
      page.pane = [pane];
      await s.painted();
      await s.painted();
      expect(s.views.statusOf("b1").hiddenBy).toBe("under");
      expect(s.views.statusOf("b2").hiddenBy).toBeUndefined();
      expect(s.layers.includes("ui")).toBe(false);
      s.dispose();
    });
  });
}
