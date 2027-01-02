// 内蔵ブラウザのタブ（#202。設定の [gui.browser] enabled で有効にしたときだけ）の、ページの操作。
// タブは GUI のワークスペースに属し、サイドバーの Workspace band の下に、ターミナルのタブと一緒に並ぶ（#231）。タブを選ぶと、グリッドの場所すべてがそのページになる。
// 今出しているタブ、URL を開く（新しいタブ・URL バー）、リモートの localhost の中継、ページが開いた・閉じた Dialog、ページ内検索、ページの表示の大きさを受け持つ。
// タブの追加・削除・並び順・選択は features/workspaces/tabs/controller.ts。
// 画面にも Tauri にも触らない。native 側への頼みは BrowserOs（os.ts）で受け取る。
import { T } from "../i18n/index.ts";
import type { UrlClick } from "coneko-term";
import {
  batch,
  createEffect,
  createMemo,
  createSignal,
  on,
  onCleanup,
  onMount,
  untrack,
} from "solid-js";

import type { WorkspaceId } from "#desktop/infrastructure/rpc/protocol.ts";
import type { ReportProblem } from "#desktop/features/problem.ts";
import { LOCAL } from "#desktop/features/sessions/native.ts";
import { nextScale, type ScaleAction } from "#desktop/features/scale/scale.ts";
import {
  isOpenableUrl,
  urlClickAction,
  type OpenUrlExternally,
} from "#desktop/features/url_open.ts";
import type { Workspaces } from "#desktop/features/workspaces/controller.ts";
import { addPage } from "#desktop/features/workspaces/membership.ts";
import { gwsOfBrowser, gwsOfTerm } from "#desktop/features/workspaces/model.ts";
import { fromAlias, isLoopback, portOfUrl, toAlias } from "./loopback.ts";
import { toLoadError } from "./load_error.ts";
import {
  hostNames,
  openedAt,
  placeOf,
  shownOn,
  type NamedMachine,
  writtenNames,
} from "./machine_host.ts";
import { createPageWaiters } from "./page_waiters.ts";
import { isNewTab, NEW_TAB_URL } from "./new_tab.ts";
import type { BrowserOs, RefusedMove, TabPopup } from "./os.ts";
import { withOrigin, type PageAnswer, type PageAskEvent } from "./page_ask.ts";
import { addRelayed, relayedOf, unrelay, type Relayed } from "./relay.ts";
import { addTab, newTabId, updateTab, type BrowserTab } from "./tabs.ts";
import type { BrowserTabs } from "./tabs-store.ts";

/** ページを作ってもらうのを待つ時間の上限（#616）。過ぎたら、作れなかったことにする。 */
const PREPARE_TIMEOUT_MS = 30_000;

/**
 * native 側が断ったページの遷移を開き直す回数の上限（1 つのタブで、REOPEN_WINDOW_MS の間）。要求のホストのポート（中継のもの）が違うと言って
 * 自分の URL へ転送するサーバーでは、開き直すたびに同じ転送が返るため。
 */
const MAX_REOPENS = 5;
const REOPEN_WINDOW_MS = 10_000;

/** createPages が返す持ち物。 */
export type Pages = ReturnType<typeof createPages>;

/** ブラウザのタブのページの持ち物を作る。今出しているタブを決め、URL を開く・ページからの知らせをタブに書く・ページ内検索・ページの表示の大きさを受け持つ。 */
export function createPages(deps: {
  os: BrowserOs;
  /** 内蔵ブラウザのタブを使うか（設定の [gui.browser] enabled） */
  browser: boolean;
  /** macOS か（URL のクリックの修飾キーを決める） */
  mac: boolean;
  browserTabs: BrowserTabs;
  workspaces: Workspaces;
  /** 設定に書いたマシン（URL のホストに書く名前を決める。machine_host.ts） */
  machines: () => readonly NamedMachine[];
  /** URL を手元の外部ブラウザで開く */
  openUrlExternally: OpenUrlExternally;
  /** ブラウザのタブを閉じる（出すタブの移り先も決める。features/workspaces/tabs/closing.ts の removeTab） */
  removeTab: (id: string, back?: string) => void;
  /** プロキシの単位 scope に、リモートのマシンのポート port が手元の 127.0.0.1 の local に中継されていることを伝える */
  relayToProxy: (scope: string, port: number, local: number) => Promise<void>;
  setFocusError: ReportProblem;
  /** 今使っているペイン（ブラウザのタブを出していればそのページ）にキーを向ける */
  focusTerminal: () => void;
  /** ページから押したときに覚えた「キーを戻す先」を捨てる */
  forgetPageReturn: () => void;
  /** ページ内検索の欄の入力欄にキーを向ける */
  focusFind: () => void;
  /** 変えた大きさを少しの間見せる */
  showScale: (v: number) => void;
}) {
  const { setFocusError, focusTerminal, removeTab } = deps;
  const {
    resolveTabUrl,
    tellMachineHosts,
    closeTabView,
    goTab,
    navTab,
    stopTab,
    zoomTab,
    onTabPage,
    onTabTitle,
    onTabLoadFailed,
    onTabLoadCleared,
    onTabLoading,
    onTabHistory,
    onTabRefused,
    onTabEscape,
    onTabFavicon,
    onTabPopup,
    onTabClosed,
    onTabDetached,
    onTabAsk,
    answerTab,
  } = deps.os;
  const { tabs, setTabs } = deps.browserTabs;
  const {
    focus,
    gws,
    setGws,
    currentGws,
    shownContent,
    showChosen,
    showByRule,
    cannot,
  } = deps.workspaces;
  /** 今のワークスペースで出しているブラウザのタブ。ターミナルのタブを出していれば undefined。 */
  const shownBrowserTab = createMemo(() => {
    const r = deps.browser ? shownContent() : undefined;
    return r?.kind === "browser"
      ? tabs().tabs.find((t) => t.id === r.id)
      : undefined;
  });
  /**
   * 出していなくても、今ページを作ってほしいタブの id（次の起動で Detached Window に開き直すタブ。#616）。画面（pageViews）が作り、
   * 作り終えた・作れなかったことを pageOpened・pageFailed で知らせる（待つのは、下の waiters）
   */
  const [preparing, setPreparing] = createSignal<readonly string[]>([]);
  const unprepare = (id: string) =>
    setPreparing((p) => (p.includes(id) ? p.filter((x) => x !== id) : p));
  /**
   * 画面に出したことのあるタブの id。ページ（子の webview）は、タブを初めて出すときに作られる（pageViews）ので、まだ出していない
   * タブ（今いない Workspace のタブ・起動し直してからまだ出していないタブ）には、ページが無い。閉じたタブは忘れる。
   */
  const viewed = new Set<string>();
  createEffect(() => {
    const t = shownBrowserTab();
    if (t && !isNewTab(t)) viewed.add(t.id);
  });
  /** ページ（子の webview）ができるのを待つ人の記録（作ったばかりのタブを Detached Window へ移す。#617） */
  const waiters = createPageWaiters();
  createEffect(() => {
    const alive = new Set(tabs().tabs.map((t) => t.id));
    for (const id of [...viewed]) if (!alive.has(id)) viewed.delete(id);
    waiters.forget(alive);
  });
  /** 画面が、タブ id のページを作り終えた（pageViews。出したタブも、prepare で頼んだタブも）。 */
  const pageOpened = (id: string) => {
    viewed.add(id);
    unprepare(id);
    waiters.opened(id);
  };
  /** 画面が、タブ id のページを作れなかった（pageViews。理由は画面が伝える）。 */
  const pageFailed = (id: string) => {
    unprepare(id);
    waiters.failed(id);
  };
  /** タブ id のページができるのを待つ（できたら true。page_waiters.ts。作ったばかりのタブを Detached Window へ移す。detachNew） */
  const whenPage = (id: string): Promise<boolean> =>
    waiters.wait(
      id,
      untrack(tabs).tabs.some((t) => t.id === id),
    );
  /** タブ t に、ページ（子の webview）が今あるか（`kisui browser` が、ページに頼む前に確かめる。#515）。 */
  const hasPage = (t: Pick<BrowserTab, "id" | "made">): boolean =>
    t.made === true || viewed.has(t.id);
  /** タブ id のページを作ってもらう。作り終えたら（もうあれば、すぐ）true、作れなかった・タブが無い・待ちきれなければ false。 */
  function preparePage(id: string): Promise<boolean> {
    const t = untrack(tabs).tabs.find((x) => x.id === id);
    if (!deps.browser || !t || isNewTab(t)) return Promise.resolve(false);
    if (t.made === true) return Promise.resolve(true);
    // 「一度出した」（hasPage）では足りない：出しているタブでも、作っている途中ならページはまだ無い。作り終えたことは waiters が知っている
    const made = waiters.wait(id, true);
    setPreparing((p) => (p.includes(id) ? p : [...p, id]));
    let timer: ReturnType<typeof setTimeout> | undefined;
    const late = new Promise<boolean>((resolve) => {
      timer = setTimeout(() => resolve(false), PREPARE_TIMEOUT_MS);
    });
    return Promise.race([made, late]).then((ok) => {
      clearTimeout(timer);
      unprepare(id);
      return ok;
    });
  }
  /** 出しているタブのうち、ページを開いているもの（URL バーを出す）と、新しいタブのページ（#238。NewTabPage を出す）の id */
  const pageTabId = createMemo(() => {
    const t = shownBrowserTab();
    return t && !isNewTab(t) ? t.id : undefined;
  });
  const newTabPageId = createMemo(() => {
    const t = shownBrowserTab();
    return t && isNewTab(t) ? t.id : undefined;
  });
  /**
   * タブ → これまで使った中継の origin と元の origin（リモートのマシンの localhost 系を `kisui relay` の中継で開いたタブだけ。#203）。
   * タブはマシンの名前の付いた URL（machine_host.ts）を覚えて入力欄に出し、ページから届く中継の URL はそれに戻してから書く（pane-apps/browser/ui/features/relay.ts）。
   * 戻る・進むで前の中継の URL に戻ることもあるので、対応は足すだけにし、捨てるのはタブを閉じたときだけ
   */
  const relays = new Map<string, readonly Relayed[]>();
  /**
   * プロキシ（#409）に通したタブが使った、ループバックの別名（loopback.ts）→ それが指すマシン。通すのをやめたあとに、前のページの
   * 知らせが届くこともあるので、捨てない（通すたびに 1 つ増えるだけ）
   */
  const aliases = new Map<string, string>();
  /** ページから届いた URL を、元の URL に戻す（プロキシの別名と、リモートのマシンの中継）。 */
  function originalUrl(tab: string, url: string): string {
    for (const [base, machine] of aliases) {
      const original = fromAlias(url, [base]);
      if (original !== url)
        return shownOn(machine, original, namesWith(machine));
    }
    return unrelay(url, relays.get(tab));
  }
  const names = createMemo(() => hostNames(deps.machines()));
  /** ホストに書くマシンの名前。設定から外したマシン target のタブでは、target も足す */
  const namesWith = (target: string) => {
    const known = untrack(names);
    return target === LOCAL || known.has(target)
      ? known
      : hostNames([...untrack(deps.machines), { target, label: target }]);
  };
  /** native 側に渡す、マシンの名前と、記録しているタブの別名の土台（変わったときだけ渡すよう、字にして比べる） */
  const machineHosts = createMemo(() => {
    const all = tabs().tabs;
    const removed = [...new Set(all.map((t) => t.target))].map(namesWith);
    const hosts = [names(), ...removed]
      .flatMap(writtenNames)
      .filter((h, i, list) => list.findIndex((x) => x.name === h.name) === i);
    const bases = all.flatMap(({ proxy }) => proxy?.loopback ?? []);
    return JSON.stringify([hosts, [...new Set(bases)]]);
  });
  /** マシン target のタブで url を開くときの、つなぐマシンと、人に見せる URL */
  const place = (target: string, url: string) =>
    placeOf(target, url, namesWith(target));
  /**
   * url が、マシン from の中のプログラムが指してはいけない、ほかのマシンの localhost か。ssh 先のマシンが指せる localhost は、自分のものだけ：
   * ほかのマシンの名前の付いた URL（true を返す）は断り、届かないはずのマシンのサービスに、この PC 越しに頼ませない。
   */
  const isOthers = (from: string, url: string): boolean =>
    from !== LOCAL && place(from, url).target !== from;
  /** タブ tab で url を開くときに、ページに実際に開かせる URL を得て、中継の対応を覚える。 */
  async function resolveFor(
    tab: Pick<BrowserTab, "id" | "target" | "proxy">,
    url: string,
  ): Promise<string> {
    const at = place(tab.target, url);
    const { scope, loopback } = tab.proxy ?? {};
    // プロキシの別名が指すマシンは、通し始めたときに決まっている（proxy.start の loopback）
    if (tab.proxy && isLoopback(url) && at.target !== tab.proxy.machine)
      throw new Error(T("err.url.proxyMachine", { url }));
    const opened = await resolveTabUrl(at.target, at.url);
    if (scope !== undefined && loopback !== undefined) {
      // マシンの名前は付けない。ページの中の `http://localhost:…` も別名に替わる（browser_loopback.js）ので、付けると別の origin になる
      const alias = toAlias(at.url, loopback);
      if (alias !== at.url) {
        // リモートのマシンのものは、中継の待ち受け口をプロキシに教える（プロキシが、別名のポートからそこへつなぐ）
        if (relayedOf(at.url, opened))
          await deps.relayToProxy(scope, portOfUrl(at.url), portOfUrl(opened));
        aliases.set(loopback, at.target);
        return alias;
      }
    }
    if (!relayedOf(at.url, opened)) return opened;
    const local = openedAt(at.shown, opened);
    const r = relayedOf(at.shown, local);
    if (r) relays.set(tab.id, addRelayed(relays.get(tab.id) ?? [], r));
    return local;
  }
  // 閉じたタブの対応を捨てる
  createEffect(() => {
    const alive = new Set(tabs().tabs.map((t) => t.id));
    for (const id of [...relays.keys()]) if (!alive.has(id)) relays.delete(id);
  });
  /**
   * URL をワークスペースの新しいタブで開く（`kisui open`・shj の URL を開く要求・ターミナルの URL のクリック。#203）。
   * リモートのマシンの localhost 系は、先に中継を用意する（そのポートで誰も待っていなければ、タブを作らずにそう出す。外部ブラウザと同じ）。
   * フォーカスしているワークスペースなら、そのページにキーを向ける。ほかのワークスペースなら、そこへは移らない
   * （そのワークスペースに移ると、タブのページが出ている）。中継を用意できなければ、その理由で断る。
   */
  async function openInNewTab(
    target: string,
    ws: WorkspaceId,
    url: string,
  ): Promise<void> {
    const tab: BrowserTab = {
      id: newTabId(),
      target,
      workspace: ws,
      url: place(target, url).shown,
      title: "",
    };
    await resolveFor(tab, url);
    // 持ち主は、そのターミナルのタブがあるワークスペース（無ければ、分かったときに reconcile が入れる）
    const gid = gwsOfTerm(untrack(gws), target, ws)?.id;
    // tabs と gws は batch でまとめて書き換える（#416。openNewTab の注を見る）
    batch(() => {
      setTabs((s) => addTab(s, tab));
      if (gid) {
        showByRule(gid, { kind: "browser", id: tab.id });
        setGws((g) => addPage(g, gid, { kind: "browser", id: tab.id }));
      }
    });
    const f = untrack(focus);
    if (gid && f && gwsOfTerm(untrack(gws), f.target, f.id)?.id === gid)
      focusTerminal();
  }
  /**
   * ワークスペース owner に、ページ url のブラウザのタブ（incognito ならシークレットのタブ）を足して出す（`kisui browser new <url>`。#515）。
   * openInNewTab と同じに、リモートのマシンの localhost 系は先に中継を用意する。用意できなければ、タブを作らずに理由で断る。
   * 作ったタブの id を返す。show は、人が開いたのか（showChosen）、ページが自分で開いたのか（showByRule）。
   */
  async function openUrlTab(
    target: string,
    ws: WorkspaceId,
    url: string,
    incognito: boolean,
    owner: string,
    show = showChosen,
  ): Promise<string> {
    const tab: BrowserTab = {
      id: newTabId(),
      target,
      workspace: ws,
      url: place(target, url).shown,
      title: "",
      ...(incognito ? { incognito: true } : {}),
    };
    await resolveFor(tab, url);
    deps.forgetPageReturn();
    batch(() => {
      setTabs((s) => addTab(s, tab));
      show(owner, { kind: "browser", id: tab.id });
      setGws((g) => addPage(g, owner, { kind: "browser", id: tab.id }));
    });
    return tab.id;
  }
  /**
   * 新しいタブのページのタブを開く（空のタブ（リーダーの n）の「ブラウザ」「シークレット」。#238）。URL は聞かず、URL が空のタブ（new_tab.ts）を
   * 足して出す。検索欄とブックマークの中身は NewTabPage が描く（出たら検索欄にキーがある）。今のタブの URL の書き換えは、ページの上の URL バー（#232）
   */
  function openNewTab(
    target: string,
    ws: WorkspaceId,
    incognito: boolean,
    owner?: string,
  ): string {
    const id = newTabId();
    const gid = owner ?? gwsOfTerm(untrack(gws), target, ws)?.id;
    // ページから押したときに覚えた「戻す先」を捨てる（検索欄にキーを向けるのを、ページに戻させない。openFind と同じ）
    deps.forgetPageReturn();
    // batch で囲む。囲まないと、setTabs の直後に整理（reconcile）の effect が走り、まだどのワークスペースにも入っていないタブを
    // 「持ち主の無いタブ」として新しいワークスペースに入れてしまう（ターミナルのタブが無いワークスペースでは workspace が空。#416）
    batch(() => {
      setTabs((s) =>
        addTab(s, {
          id,
          target,
          workspace: ws,
          url: NEW_TAB_URL,
          title: "",
          ...(incognito ? { incognito: true } : {}),
        }),
      );
      if (gid) {
        showChosen(gid, { kind: "browser", id });
        setGws((g) => addPage(g, gid, { kind: "browser", id: id }));
      }
    });
    return id;
  }
  /**
   * ページが新しい Window（`target=_blank` のリンク・`window.open`）を開いた（#204）。native 側はもう webview を作ってある。
   * 開いた元のタブと同じワークスペースの新しいタブにして出す（元がシークレットならシークレット。データは元と同じ）。
   * 元のタブがもう無ければ、webview を壊す。
   */
  function addPopupTab(e: TabPopup) {
    const from = untrack(tabs).tabs.find((t) => t.id === e.opener);
    // 足す前にページが閉じていた（window.open(...).close()。native 側の知らせは「閉じた」が先に届きうる）なら、足さずに壊す
    if (!from || closedEarly.delete(e.tab)) {
      void closeTabView(e.tab).catch(() => {});
      return;
    }
    // 中継で開いているタブから開いたなら、中継の対応を引き継ぐ（同じ origin のページを開くことが多い）
    const r = relays.get(from.id);
    if (r) relays.set(e.tab, r);
    const tab: BrowserTab = {
      id: e.tab,
      target: from.target,
      workspace: from.workspace,
      url: originalUrl(from.id, e.url),
      title: "",
      incognito: from.incognito,
      // 開いた元と同じデータを使うので、元がプロキシ（#409）に通していれば、同じプロキシに通る
      proxy: from.proxy,
      opener: from.id,
      made: true,
    };
    const gid = gwsOfBrowser(untrack(gws), from.id)?.id;
    batch(() => {
      setTabs((s) => addTab(s, tab));
      if (gid) {
        showByRule(gid, { kind: "browser", id: tab.id });
        setGws((g) => addPage(g, gid, { kind: "browser", id: tab.id }));
      }
    });
    if (gid && untrack(currentGws)?.id === gid) focusTerminal();
  }
  /**
   * まだ足していないタブの「閉じた」（ページが開いた新しい Window が、画面に知らせが届く前に閉じた）。あとで届く「新しいタブ」を足さない。
   * 知らないタブの知らせが積もらないよう、新しい 32 個だけ覚える
   */
  const closedEarly = new Set<string>();
  /** ページが自分を閉じた（`window.close()`。#204）。タブを閉じ、出していたなら開いた元のタブに戻る。 */
  function closedByPage(id: string) {
    const tab = untrack(tabs).tabs.find((t) => t.id === id);
    if (!tab) {
      closedEarly.add(id);
      for (const old of closedEarly) {
        if (closedEarly.size <= 32) break;
        closedEarly.delete(old);
      }
      return;
    }
    const shown = untrack(shownBrowserTab)?.id === id;
    removeTab(id, tab.opener);
    if (shown) focusTerminal();
  }

  // ---- ページの問い（alert()・confirm()・prompt()。page_ask.ts） ----
  /** 問いの帯にキーを向ける関数（タブの id →。画面（BrowserApp）が渡す） */
  const askFocus = new Map<string, () => void>();
  /** 問いが出た・無くなった。 */
  function showAsk(e: PageAskEvent) {
    const ask = e.ask
      ? withOrigin(e.ask, (url) => originalUrl(e.tab, url))
      : undefined;
    setTabs((s) => updateTab(s, e.tab, { ask }));
    if (ask && e.keys) askFocus.get(e.tab)?.();
  }
  /** タブ tab に出している問いに答え、キーをページに戻す（次の問いがあれば、native 側がそれを送り、キーもそこへ向ける）。 */
  function answerAsk(tab: string, answer: PageAnswer) {
    const ask = untrack(tabs).tabs.find((t) => t.id === tab)?.ask;
    if (!ask) return;
    setTabs((s) => updateTab(s, tab, { ask: undefined }));
    void answerTab(tab, ask.id, answer).catch(() => {});
    focusTerminal();
  }

  // ---- 内蔵ブラウザのページ内検索（#205）。出しているタブの下の端に、検索の欄を出す ----
  /** 検索の欄を出しているタブ。無ければ null */
  const [findTab, setFindTab] = createSignal<string | null>(null);
  /** 検索の欄を開く。開いていれば、入力欄にキーを向ける。 */
  function openFind(t: BrowserTab) {
    // ページから押したときに覚えた「戻す先」を捨てる。ページを押した後も画面のキーの行き先は入力欄のまま残るので、
    // 捨てないと「行き先が変わっていない」と見て、キーをページに戻してしまう
    deps.forgetPageReturn();
    if (untrack(findTab) === t.id) deps.focusFind();
    else setFindTab(t.id);
  }
  // ---- 内蔵ブラウザの URL バー（#232）。出しているタブのページの上の端 ----
  /** URL バーで決めた。今のタブで開く。 */
  function submitUrlBar(tab: string, url: string) {
    goTo(tab, url);
    focusTerminal();
  }
  /**
   * 戻る・進む・読み込み直す（ブラウザのタブの Dialog の h・l・r と Cmd+R、URL バーのボタン、失敗の表示の「もう一度開く」）。
   * 読み込みが失敗したままのタブ（#432）の「読み込み直す」は、WebView の読み込み直しでなく、失敗の表示に出している URL を
   * URL バーと同じ道（goTo）で開き直す。WebView は失敗した読み込みを覚えない（履歴にも今の URL にも入らない）ので、
   * 読み込み直すと失敗の前のページを読み直してしまう。開き直す URL は、利用者が見ている失敗の表示のもの（タブの loadError）
   * だけから取り、native 側に別に覚えさせない（2 つの覚えがずれると、見えている URL と違うページを開く）
   */
  function navPage(tab: string, action: "back" | "forward" | "reload") {
    const failed =
      action === "reload"
        ? untrack(tabs).tabs.find((x) => x.id === tab)?.loadError?.url
        : undefined;
    if (failed && isOpenableUrl(failed)) goTo(tab, failed);
    else void navTab(tab, action).catch(() => {});
  }
  /** 読み込みを止める（URL バーの「×」・読み込み中の Esc・ブラウザのタブの Dialog の c）。読み込み中でなければ何もしない。 */
  function stopPage(tab: string) {
    if (!untrack(tabs).tabs.find((x) => x.id === tab)?.loading) return;
    // native 側の知らせを待たずに印を消す（読み込みが終われば、native 側が「読み込み中でない」を知らせる）
    setTabs((s) => updateTab(s, tab, { loading: undefined }));
    void stopTab(tab).catch(() => {});
  }
  /**
   * タブ tab で url を開く（URL バー・「もう一度開く」）。開けなければ（リモートのマシンの localhost 系で、中継を用意できない）、
   * ページも URL も前のままにして、理由を画面に出す。
   */
  function goTo(tab: string, url: string) {
    goToChecked(tab, url).catch((e: unknown) =>
      setFocusError({
        title: T("err.page.open"),
        error: e instanceof Error ? e.message : String(e),
      }),
    );
  }
  /**
   * goTo と同じに開く。開けなければ、画面に出さず、理由で断る（`kisui browser url`。#515）。タブがもう無ければ何もしない。
   * 開くのを頼むところまでで、読み込みは待たない。
   */
  async function goToChecked(tab: string, url: string): Promise<void> {
    // 中継を用意できてから（リモートのマシンの localhost 系）タブの URL を書き換える。用意できなければ、ページも URL も前のまま。
    // まだ作っていない・開けなかったタブは、pageViews が書き換えた URL で作る（goTab は失敗する）
    const t = untrack(tabs).tabs.find((x) => x.id === tab);
    if (!t) return;
    const opened = await resolveFor(t, url);
    setTabs((s) => updateTab(s, tab, { url: place(t.target, url).shown }));
    void goTab(tab, opened).catch(() => {});
  }

  /** タブ → native 側が断った遷移を開き直した時刻（MAX_REOPENS）。新しいタブで開いた分は "" */
  const reopens = new Map<string, readonly number[]>();
  /** id（reopens の）の遷移を、もう 1 回開き直してよいか。よければ数える。 */
  function mayReopen(id: string): boolean {
    const now = Date.now();
    for (const [k, times] of reopens)
      if (now - (times.at(-1) ?? 0) > REOPEN_WINDOW_MS) reopens.delete(k);
    const recent = (reopens.get(id) ?? []).filter(
      (at) => now - at <= REOPEN_WINDOW_MS,
    );
    if (recent.length >= MAX_REOPENS) return false;
    reopens.set(id, [...recent, now]);
    return true;
  }
  /**
   * ページのリンク・転送などが、マシンの名前の付いた localhost を、中継のポートでない URL で指していて、native 側が断った（machine_host.rs）。
   * 出しているページと同じ origin（URL の欄に出ているホストとポート）を指す、ページ全体の移動なら、中継の URL で開き直す。
   * ほかは理由を出す。人が URL バーに打てば開ける。
   */
  function refusedByNative(e: {
    tab: string;
    url: string;
    kind: RefusedMove;
  }): void {
    // 別名だけを戻す。マシンの名前は付けない（ページに書いてある名前を、そのまま読む）
    const url = fromAlias(e.url, aliases.keys());
    const t = untrack(tabs).tabs.find((x) => x.id === e.tab);
    const own =
      t !== undefined &&
      !isNewTab(t) &&
      new URL(place(t.target, url).shown).origin === new URL(t.url).origin;
    const owner = t && gwsOfBrowser(untrack(gws), t.id)?.id;
    // シークレットのタブと記録しているタブからは、同じデータを使う新しいタブを、ここでは作れない
    const canAdd = owner !== undefined && !t?.incognito && !t?.proxy;
    const allowed = e.kind === "page" || (e.kind === "newWindow" && canAdd);
    // 新しいタブは、どのタブから開いたものも合わせて数える（開いたページが、また開くことがある）
    if (!own || !allowed || !mayReopen(e.kind === "page" ? t.id : "")) {
      setFocusError({
        title: T("err.url.open"),
        error: T("err.url.fromPage", { url }),
      });
      return;
    }
    if (e.kind === "page" || owner === undefined) {
      goTo(t.id, url);
      return;
    }
    openUrlTab(t.target, t.workspace, url, false, owner, showByRule).then(
      () => {
        if (untrack(currentGws)?.id === owner) focusTerminal();
      },
      (err: unknown) =>
        setFocusError({
          title: T("err.url.open"),
          error: err instanceof Error ? err.message : String(err),
        }),
    );
  }

  /** 検索の欄を閉じ、キーをページに戻す。 */
  function closeFind() {
    setFindTab(null);
    focusTerminal();
  }
  // 出すタブが替わったら（グリッドに戻った・ほかのタブへ）、検索の欄を閉じる
  createEffect(
    on(shownBrowserTab, (t) => {
      const open = untrack(findTab);
      if (open !== null && t?.id !== open) setFindTab(null);
    }),
  );

  /** ブラウザを出している間の表示の大きさ（リーダーの v のグループ。#205）。ページの表示の大きさを変え、タブに覚える。 */
  function changePageZoom(t: BrowserTab, a: ScaleAction) {
    const z = nextScale(t.zoom ?? 1, a);
    setTabs((s) => updateTab(s, t.id, { zoom: z === 1 ? undefined : z }));
    void zoomTab(t.id, z).catch(() => {});
    deps.showScale(z);
  }

  /**
   * URL を開く。`ws` を渡し、内蔵ブラウザを有効にしていれば（#203）、そのワークスペースの新しいタブで開く。
   * そうでなければ手元の外部ブラウザで開く。どちらも、リモートのマシンの localhost 系は、native 側が `kisui relay` の中継越しに開く（#96・#127）。
   * http と https でない URL では何もしない。開けなければ、理由を画面に出す。
   */
  function openUrlFor(target: string, url: string, ws?: WorkspaceId) {
    if (!isOpenableUrl(url)) return;
    openUrlChecked(target, url, ws).catch((e: unknown) =>
      setFocusError({
        title: T("err.url.open"),
        error: e instanceof Error ? e.message : String(e),
      }),
    );
  }

  /** openUrlFor と同じに開く。開けなければ（http と https でない URL も）、画面に出さず、理由で断る。 */
  async function openUrlChecked(
    target: string,
    url: string,
    ws?: WorkspaceId,
  ): Promise<void> {
    if (!isOpenableUrl(url)) throw new Error(T("err.url.scheme", { url }));
    if (isOthers(target, url))
      throw new Error(T("err.url.otherMachine", { url }));
    await (deps.browser && ws !== undefined
      ? openInNewTab(target, ws, url)
      : openOutside(target, url));
  }

  /** マシン target のタブの url を、手元の外部ブラウザで開く。マシンの名前の付いた localhost は、そのマシンの中継で開く。 */
  const openOutside: OpenUrlExternally = (target, url) => {
    const at = place(target, url);
    return deps.openUrlExternally(at.target, at.url);
  };

  /** 人が、出しているページを手元の外部ブラウザで開く（browser.external）。開けなければ、理由を画面に出す。 */
  function openPageOutside(t: Pick<BrowserTab, "target" | "url">) {
    if (!isOpenableUrl(t.url)) return;
    openOutside(t.target, t.url).catch((e: unknown) =>
      setFocusError({
        title: T("err.url.open"),
        error: e instanceof Error ? e.message : String(e),
      }),
    );
  }

  /**
   * ターミナルの URL がクリックされた（#47）。cmd（macOS 以外は ctrl）を押していなければ何もしない。
   * cmd + クリックは、内蔵ブラウザを有効にしていれば今のワークスペースの新しいタブ、無効なら手元の外部ブラウザで開く（#203）。
   * cmd + option + クリック（macOS 以外は ctrl + alt）は、いつも外部ブラウザで開く。shift は付けても同じ。
   * 開くのは http と https の URL だけ。
   */
  function openUrl(click: UrlClick) {
    const action = urlClickAction(click, deps.mac);
    if (!isOpenableUrl(click.url) || action === null) return;
    const f = focus();
    if (f)
      openUrlFor(f.target, click.url, action === "open" ? f.id : undefined);
  }

  if (deps.browser) {
    createEffect(() => {
      const [hosts, bases] = JSON.parse(machineHosts());
      void tellMachineHosts(hosts, bases).catch(() => {});
    });
    // await の後は Owner が無いので、onCleanup は先に登録する
    const offs: (() => void)[] = [];
    onCleanup(() => offs.forEach((f) => f()));
    onMount(async () => {
      // 覚えていたタブを読むのは、知らせを全部聞き始めてから。読み終えると、前の起動で Detached Window にあったタブを開き直し始める
      // （restore_detached.ts）。聞き始める前にタブが移ると、移ったこと（onTabDetached）が届かず、どちらの Window にもページが出ない
      offs.push(
        ...(await Promise.all([
          onTabPage((e) => {
            // 中継で開いているタブは、元の URL に戻して覚える（入力欄にも元の URL を出す）
            const url = originalUrl(e.tab, e.url);
            // 読み込みが失敗したまま終わった知らせ（Linux の WebKitGTK は、失敗のあとに前のページの URL で「終わった」を知らせる）は、
            // タブの URL を書き換えない
            const failed =
              !e.loading &&
              untrack(tabs).tabs.some((t) => t.id === e.tab && t.loadError);
            if (!failed && isOpenableUrl(url))
              setTabs((t) => updateTab(t, e.tab, { url }));
            // 読み込み中は地球のアイコン（#237。読み込みが終われば、native 側が新しいページの favicon を知らせる）。
            // 前の失敗の表示は、native 側が onTabLoadCleared で片付けさせる（ページが替わったときも、そちらで来る）
            if (e.loading)
              setTabs((t) => updateTab(t, e.tab, { favicon: undefined }));
          }),
          // ページが出る前の読み込みの失敗（証明書・名前・接続、プロキシに通したタブではプロキシが行き先につながらなかった。#432）。
          // そのタブに失敗を持たせ、画面（pageViews）が理由を出す
          onTabLoadFailed((e) =>
            setTabs((t) =>
              updateTab(t, e.tab, {
                loadError: toLoadError(
                  // 中継で開いているタブは、元の URL で出す
                  { ...e, url: originalUrl(e.tab, e.url) },
                  t.tabs.find((x) => x.id === e.tab)?.url ?? "",
                ),
              }),
            ),
          ),
          // 失敗が終わった（次の読み込みを頼んだ・ページが替わった。#432）。失敗の表示を片付け、ページを出す
          onTabLoadCleared((e) =>
            setTabs((t) => updateTab(t, e.tab, { loadError: undefined })),
          ),
          // 読み込み中か・進み具合（#449）。URL バーの線とボタンに出す
          onTabLoading((e) =>
            setTabs((t) =>
              updateTab(t, e.tab, {
                loading: e.loading ? { progress: e.progress } : undefined,
              }),
            ),
          ),
          // 戻る先・進む先があるか（#450）。URL バーの ←・→ の見た目に出す
          onTabHistory((e) =>
            setTabs((t) =>
              updateTab(t, e.tab, {
                history: { back: e.back, forward: e.forward },
              }),
            ),
          ),
          onTabRefused(refusedByNative),
          // ページで Esc が押された（#449）。読み込み中なら止める。読み込み中でなければ、ページが受けるだけ
          onTabEscape((e) => stopPage(e.tab)),
          onTabFavicon((e) =>
            setTabs((t) =>
              updateTab(t, e.tab, { favicon: e.icon || undefined }),
            ),
          ),
          onTabTitle((e) =>
            setTabs((t) => updateTab(t, e.tab, { title: e.title })),
          ),
          onTabPopup(addPopupTab),
          onTabClosed((e) => closedByPage(e.tab)),
          // ページが Detached Window へ移った・Main Window へ戻った（#608）。出す場所（pageViews）が、ページを置くかを決める
          onTabDetached((e) =>
            setTabs((t) =>
              updateTab(t, e.tab, {
                detached: e.label ?? undefined,
                // 問いは、ページを持つ Window が出す。移った先がページを置くと、native 側がそこへ送り直す
                ask: undefined,
              }),
            ),
          ),
          onTabAsk(showAsk),
        ])),
      );
      // 閉じたワークスペースのタブは、reconcile が捨てる（読み終えたあと、一覧が分かっていれば）
      await deps.browserTabs.load();
    });
  }

  /** 今のワークスペースで出しているタブ。無ければ「できない」と知らせて undefined。 */
  function currentTab() {
    const t = shownBrowserTab();
    if (!t)
      cannot(T("cannot.browser.noTab.title"), T("cannot.browser.noTab.text"));
    return t;
  }
  /** 今のタブ。ページを開いていない新しいタブのページ（#238）なら「できない」と知らせて undefined（足す・コピー・検索などページが要る操作用）。 */
  function currentPage() {
    const t = currentTab();
    if (t && isNewTab(t)) {
      cannot(T("cannot.browser.newTab.title"), T("cannot.browser.newTab.text"));
      return undefined;
    }
    return t;
  }

  return {
    shownBrowserTab,
    /** 出しているタブのうち、ページを開いているもの（URL バーを出す）の id */
    pageTabId,
    /** 出しているタブのうち、新しいタブのページ（#238）の id */
    newTabPageId,
    hasPage,
    pageOpened,
    pageFailed,
    whenPage,
    /** 出していなくても、今ページを作ってほしいタブの id（画面 pageViews が作る。#616） */
    preparing,
    preparePage,
    resolveFor,
    openUrlTab,
    openNewTab,
    /** 検索の欄を出しているタブ。無ければ null */
    findTab,
    openFind,
    closeFind,
    submitUrlBar,
    goToChecked,
    navPage,
    stopPage,
    answerAsk,
    /** タブ tab の問いの帯に、キーを向ける関数を渡す（帯が無くなったら undefined） */
    setAskFocus(tab: string, focus: (() => void) | undefined) {
      if (focus) askFocus.set(tab, focus);
      else askFocus.delete(tab);
    },
    /** タブ tab の問いの帯にキーを向ける。帯が無ければ何もしない */
    focusAsk: (tab: string) => askFocus.get(tab)?.(),
    changePageZoom,
    isOthers,
    /** タブ t が今出しているページの、localhost の指すマシン */
    machineOf: (t: Pick<BrowserTab, "target" | "url">) =>
      place(t.target, t.url).target,
    openOutside,
    openPageOutside,
    openUrlFor,
    openUrlChecked,
    openUrl,
    currentTab,
    currentPage,
  };
}
