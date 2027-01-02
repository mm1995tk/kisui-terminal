// 内蔵ブラウザのページ（#202）の、子の webview の置き場所の世話。画面の部品ではなく、browser_app.tsx が描く、帯の下の四角に、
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
import {
  nothingFocused,
  pageTookKeys,
  releaseScreenKeys,
} from "./page-keys.ts";
import type { InterceptKey } from "#desktop/features/commands/shortcuts.ts";
import type { BrowserOs } from "../features/os.ts";
import { isNewTab } from "../features/new_tab.ts";
import type { BrowserTab } from "../features/tabs.ts";
import {
  aroundFloat,
  besideRight,
  FLOAT_FRAME,
  floatsOver,
  insidePane,
  mayFocusPage,
  OVERLAY_SELECTORS,
  createLinger,
  noRoom,
  pageBounds,
  pageRadius,
  placeIn,
  rectOf,
  type Bounds,
  type Placement,
} from "./overlay.ts";
import { createPageLayers } from "./page_layers.ts";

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
const AHEAD_MS = 100;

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
  /** Window の地の要素（modules/window_ground/）。画面をページの前に出す間、ページの所だけ穴を空ける */
  ground: () => HTMLElement | undefined;
}) {
  const {
    closeTabView,
    discardTabView,
    focusTab,
    moveTab,
    openTab,
    showTabView,
    zoomTab,
  } = props.os;
  /** 出しているタブの、ページを出す場所の要素（browser_app.tsx） */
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

  // 消えた画面が描かれるまで、ダイアログを、まだ出ているものとして扱う（overlay.ts の PAINT_FRAMES）
  const modalLingers = createLinger();
  const layers = createPageLayers({
    os: props.os,
    ground: props.ground,
    placesOf: (ids) =>
      ids.flatMap((id) => {
        const area = areaOf(id);
        // 浮かべるものでは縮めない（重ねられる OS だけが、地をくり抜く）
        return (area && pageBounds(area, [], false, topOf(id, area))) ?? [];
      }),
    onPagesFront: () => {
      // 画面を前に出した（キーも画面に向いた）あと、ページを前に戻すとき、画面のどこにもキーが無ければ、ページに戻す
      if (wantFocus === null && nothingFocused())
        wantFocus = untrack(props.active) ?? null;
    },
  });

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
    const around = aroundFloat(
      areaRect,
      over.float,
      inFloat(id),
      layers.native(),
    );
    const floats = [...over.others, ...around.floats];
    const b = pageBounds(
      areaRect,
      layers.native() ? [] : floats,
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
        layers.native() &&
        b !== null &&
        (holding() || floatsOver(areaRect, floats)),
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

  function hide(id: string, v: View) {
    if (v.state !== "open" || v.shown === null) return;
    v.shown = null;
    layers.forget(id);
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
    // 作った webview は、画面より前に来る
    layers.raised();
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
        layers.forget(t.id);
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
      layers.forget(t.id);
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
      mayFocusPage(layers.floating(), untrack(props.leaderOpen))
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
      // Detached Window から戻ったページは、画面より前に来ている
      layers.raised();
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
    const tick = () => {
      raf = requestAnimationFrame(tick);
      const shown = props.shown();
      if (shown.length === 0) {
        layers.release();
        return;
      }
      const over = overNow();
      const open = modalOpen();
      const modal = modalLingers(open);
      const pages: string[] = [];
      const hiding = new Map<string, HiddenBy>();
      let floating = false;
      // 見せ直したページがあると、画面を前に出していることを忘れる（raised）ので、先に見ておく
      const uiInFront = layers.uiInFront();
      for (const tab of shown) {
        const r = place(tab, over, modal);
        if (r.page) pages.push(tab.id);
        // ダイアログが閉じたら、ページを見せるのを待つ間に、隠している理由は出さない
        if (r.hiddenBy && (open || !modal || r.hiddenBy === "low"))
          hiding.set(tab.id, r.hiddenBy);
        floating ||= r.floating;
      }
      floating = layers.linger(floating, uiInFront);
      setHidden((was) =>
        was.size === hiding.size &&
        [...hiding].every(([id, by]) => was.get(id) === by)
          ? was
          : hiding,
      );
      if (pages.length === 0) {
        layers.release();
        return;
      }
      layers.apply(pages, floating);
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
      cancelAnimationFrame(raf);
      for (const [id, v] of views)
        if (v.state === "open") void closeTabView(id).catch(() => {});
      views.clear();
    });
  });

  return {
    /** タブ id の、ページを出す場所の要素を渡す（browser_app.tsx。無くなったら undefined） */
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
  const { describe, expect, it } = import.meta.vitest;
  const { createRoot } = await import("solid-js");
  const { fakeArea, fakeScreen } = await import("../tests/support/screen.ts");
  const { insidePane, PAINT_FRAMES } = await import("./overlay.ts");

  const screen = fakeScreen(PAINT_FRAMES);

  /** ページ b1 を出し、開き終えるまで進める。native は、画面をページより前に出せる OS（macOS）か */
  async function setup({ native = false, b2Url = "http://example.com/" } = {}) {
    /** native 側に頼んだこと：キーを向けた、層を替えた（ui は画面を、pages はページを前に）、見せる・隠す、動かした場所 */
    const focused: string[] = [];
    const layers: string[] = [];
    const shows: boolean[] = [];
    const moves: Placement[] = [];
    /** 画面に伝わった、押したページ */
    const pressed: string[] = [];
    /** native 側が、ページを動かし終えるまで待たせるもの */
    const slow = { wait: Promise.resolve() };
    /** b1 のページの枠と、その上の端に置いたもの（URL バー・ページの問いの帯）の高さ */
    const area = { left: 0, top: 0, width: 400, height: 400 };
    const bars: { left: number; top: number; width: number; height: number }[] =
      [];
    /** native 側の知らせ：ページ id にキーが来た・ページの地の色 */
    let tell: (e: { tab: string }) => void = () => {};
    let tellGround: (e: { tab: string; color: string }) => void = () => {};
    const [active, setActive] = createSignal<string | undefined>("b1");
    const [shown, setShown] = createSignal<readonly string[]>(["b1"]);
    /** b1 のページが、問いの答えを待っているか */
    const [asking, setAsking] = createSignal(false);
    const ask = { id: 1, kind: "confirm" } as BrowserTab["ask"];
    const tabs = (): BrowserTab[] =>
      ["b1", "b2"].map((id) => ({
        id,
        target: "local",
        workspace: "w1",
        url: id === "b2" ? b2Url : "http://example.com/",
        title: "",
        ...(id === "b1" && asking() ? { ask } : {}),
      }));
    const done = () => Promise.resolve();
    const { views, dispose } = createRoot((dispose) => ({
      dispose,
      views: createPageViews({
        os: {
          closeTabView: done,
          discardTabView: done,
          enableOverlay: async () => native,
          focusTab: async (id) => void focused.push(id),
          layerTab: async (_id, ui) => void layers.push(ui ? "ui" : "pages"),
          moveTab: (_id, b) => {
            moves.push(b);
            return slow.wait;
          },
          openTab: done,
          showTabView: async (_id, visible) => void shows.push(visible),
          onTabFocus: async (h) => {
            tell = h;
            return () => {};
          },
          onTabGround: async (h) => {
            tellGround = h;
            return () => {};
          },
          zoomTab: done,
        },
        tabs,
        shown: () => tabs().filter((t) => shown().includes(t.id)),
        active,
        onPageFocus: (id) => pressed.push(id),
        zoom: () => 1,
        keys: () => [],
        resolve: async (_t, url) => url,
        onError: () => {},
        onOpened: () => {},
        onFailed: () => {},
        leaderOpen: () => false,
        prepare: () => [],
        ground: () => undefined,
      }),
    }));
    views.setArea("b1", fakeArea(area, { bars }));
    await screen.ticks(2);
    for (const calls of [focused, layers, shows, moves]) calls.length = 0;
    return {
      views,
      focused,
      layers,
      shows,
      moves,
      pressed,
      slow,
      area,
      bars,
      setActive,
      setShown,
      setAsking,
      /** ページ id が押された */
      press: (id: string) => tell({ tab: id }),
      tellGround: (tab: string, color: string) => tellGround({ tab, color }),
      hiddenBy: (id: string) => views.statusOf(id).hiddenBy,
      ground: (id: string) => views.statusOf(id).ground,
      dispose,
    };
  }

  describe("ページを置く", () => {
    it("上の端に置いたもの（URL バーと、その下のページの問いの帯）の、いちばん下まで、上の端を下げる", async () => {
      const s = await setup();
      s.bars.push({ left: 0, top: 0, width: 400, height: 30 });
      await screen.tick();
      s.bars.push({ left: 0, top: 30, width: 400, height: 90 });
      await screen.tick();
      s.bars.pop();
      await screen.tick();
      expect(s.moves.map((b) => b.y)).toStrictEqual([30, 120, 30]);
      s.dispose();
    });

    it("地の色は、ページを見せている間だけ伝える（案内の文の後ろは、いつもの地）", async () => {
      const s = await setup();
      expect(s.ground("b1")).toBeUndefined();
      s.tellGround("b1", "#ffffff");
      s.tellGround("b2", "#112233"); // まだ作っていないページ
      expect(s.ground("b1")).toBe("#ffffff");
      expect(s.ground("b2")).toBeUndefined();
      screen.dialog = true;
      await screen.tick();
      expect(s.ground("b1")).toBeUndefined();
      screen.dialog = false;
      await screen.painted();
      expect(s.ground("b1")).toBe("#ffffff");
      s.dispose();
    });
  });

  describe("画面の並びが変わる前に、ページを先に動かす（moveAhead）", () => {
    /** サイドバーが出て、枠が 300 右へ寄る。並びを変え終えるのを待つものを返す */
    const open = (s: Awaited<ReturnType<typeof setup>>) => {
      const set = (left: number) =>
        Object.assign(s.area, { left, width: 400 - left });
      return s.views.moveAhead(
        () => (set(300), () => set(0)),
        () => set(300),
      );
    };

    it("native 側が動かし終えてから、並びを変える。その間、見回りはページを戻さない", async () => {
      const s = await setup();
      const x = insidePane({ x: 300, y: 0, w: 100, h: 400 }).x;
      let moved = () => {};
      s.slow.wait = new Promise((r) => (moved = r));
      const all = open(s);
      await screen.tick();
      expect(s.area.left).toBe(0);
      moved();
      await all;
      expect(s.area.left).toBe(300);
      await screen.tick();
      expect(s.moves.map((b) => b.x)).toStrictEqual([x]);
      s.dispose();
    });

    it("native 側が答えなくても、並びは変える", async () => {
      const s = await setup();
      s.slow.wait = new Promise(() => {});
      const from = performance.now();
      await open(s);
      expect(performance.now() - from).toBeGreaterThanOrEqual(AHEAD_MS - 5);
      expect(s.area.left).toBe(300);
      s.dispose();
    });

    it("ページを出していなければ、すぐに変える", async () => {
      const s = await setup();
      s.setShown([]);
      await screen.tick();
      void open(s);
      expect(s.area.left).toBe(300);
      expect(s.moves).toStrictEqual([]);
      s.dispose();
    });
  });

  describe("キーの受け渡し", () => {
    it("Dialog の間にページに向けると頼まれたら、閉じてページが出たときに向ける。その前に、キーを向ける Pane がほかへ移ったら、向けない", async () => {
      for (const moved of [false, true]) {
        const s = await setup();
        screen.dialog = true;
        await screen.tick();
        s.views.focusPage("b1");
        expect(s.focused).toStrictEqual([]);
        if (moved) s.setActive(undefined);
        screen.dialog = false;
        await screen.painted();
        expect(s.focused).toStrictEqual(moved ? [] : ["b1"]);
        s.dispose();
      }
    });

    it("ページを押したら、キーを画面の要素から外す（残すと、同じターミナルを押し直しても focusin が来ず、枠がページに残る）", async () => {
      const s = await setup();
      screen.focusSomething(); // ターミナルの入力欄
      screen.hasFocus = false;
      s.press("b1");
      expect(s.pressed).toStrictEqual(["b1"]);
      expect(screen.activeElement).toBe(screen.body);
      expect(s.focused).toStrictEqual([]);
      // 問いの答えを待っているページなら、キーを向け直す（native 側が、問いのほうへ移す）
      s.setAsking(true);
      s.press("b1");
      expect(s.focused).toStrictEqual(["b1"]);
      s.dispose();
    });

    it.each([
      ["届くまでの間に、キーが画面に戻っていた", "b1", true],
      ["出していないページ", "b2", false],
    ])("ページを押した知らせを捨てる：%s", async (_, id, hasFocus) => {
      const s = await setup();
      const terminal = screen.focusSomething();
      screen.hasFocus = hasFocus;
      s.press(id);
      expect(s.pressed).toStrictEqual([]);
      expect(screen.activeElement).toBe(terminal);
      s.dispose();
    });
  });

  describe("上に重なるもの", () => {
    const menu = { left: 100, top: 300, width: 200, height: 80 };

    it("Dialog の間は隠す。閉じても、消えた画面が描かれるまでは見せないが、隠している理由は出さない", async () => {
      const s = await setup();
      screen.dialog = true;
      await screen.tick();
      expect(s.shows).toStrictEqual([false]);
      expect(s.hiddenBy("b1")).toBe("covered");
      screen.dialog = false;
      await screen.ticks(PAINT_FRAMES);
      expect(s.shows).toStrictEqual([false]);
      expect(s.hiddenBy("b1")).toBeUndefined();
      await screen.tick();
      expect(s.shows).toStrictEqual([false, true]);
      s.dispose();
    });

    it("macOS では、浮かべるものが重なるか、これから重なるものがあれば、画面を前に出す。続けて出たら、間でページを前に出さない", async () => {
      const s = await setup({ native: true });
      screen.floats = [menu];
      await screen.ticks(2);
      expect(s.layers).toStrictEqual(["ui"]);
      screen.floats = [];
      screen.hold = true;
      await screen.painted();
      expect(s.layers).toStrictEqual(["ui"]);
      screen.hold = false;
      await screen.painted();
      expect(s.layers).toStrictEqual(["ui", "pages"]);
      s.dispose();
    });

    it("ほかの OS では、まだ重なっていないものでページを動かさない", async () => {
      const s = await setup();
      screen.hold = true;
      await screen.tick();
      expect([s.layers, s.moves, s.shows]).toStrictEqual([[], [], []]);
      s.dispose();
    });

    it("重なるものが消えるのと同時に、隠れていたページを見せ直しても、消えた画面が描かれるまでは前に出さない", async () => {
      const s = await setup({ native: true });
      s.views.setArea("b2", fakeArea({ ...s.area }));
      s.setShown(["b1", "b2"]);
      await screen.ticks(2);
      s.setShown(["b1"]);
      screen.floats = [menu];
      await screen.ticks(2);
      s.layers.length = 0;
      screen.floats = [];
      s.setShown(["b2"]);
      await screen.ticks(PAINT_FRAMES);
      expect(s.layers).not.toContain("pages");
      await screen.painted();
      expect(s.layers.at(-1)).toBe("pages");
      s.dispose();
    });
  });

  describe("Floating Pane と重なるページ（#1013）", () => {
    const pane = { left: 200, top: 100, width: 300, height: 200 };
    /** b1 を出し、Floating Pane を重ねる。b2Url を渡せば、その中身は Browser tab の b2 */
    async function float(b2Url?: string) {
      const s = await setup({ native: true, b2Url });
      if (b2Url !== undefined) {
        s.views.setArea("b2", fakeArea(pane, { floating: true }));
        s.setShown(["b1", "b2"]);
      }
      screen.pane = [pane];
      await screen.painted();
      await screen.painted();
      return s;
    }

    it.each([
      ["ターミナルなど", undefined],
      ["新しいタブのページ（画面が描く）", ""],
    ])(
      "浮いているのが%sなら、画面を前に出して重ね、下のページは隠さない",
      async (_, b2Url) => {
        const s = await float(b2Url);
        expect(s.layers.at(-1)).toBe("ui");
        expect(s.hiddenBy("b1")).toBeUndefined();
        s.dispose();
      },
    );

    it("浮いているのがページなら、下に重なるページを隠し、浮いているページは操作できるままにする", async () => {
      const s = await float("http://example.com/");
      expect(s.hiddenBy("b1")).toBe("under");
      expect(s.hiddenBy("b2")).toBeUndefined();
      expect(s.layers).not.toContain("ui");
      s.dispose();
    });
  });
}
