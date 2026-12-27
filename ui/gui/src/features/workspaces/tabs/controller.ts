// ワークスペースの中のタブ（ターミナル・ブラウザ・DB・空のタブ）の、追加・削除・並び順・選択・名前の変更。
// ターミナルのタブは、マシンの kisui serve のワークスペース 1 つ。ブラウザのタブのページの中身は apps/browser/features/、DB のタブの中身は apps/db/features/ が持つ。空のタブに Pane を作る操作は ../emptyTabs.ts。
// 画面にも Tauri にも触らない。
import { heldIn } from "../closeAsk.ts";
import type { AppStates } from "../../apps/states.ts";
import { T } from "../../../i18n/index.ts";
import {
  batch,
  createEffect,
  createMemo,
  createSignal,
  on,
  untrack,
} from "solid-js";

import type { WorkspaceId } from "../../../infrastructure/rpc/protocol.ts";
import type { Pages } from "#apps/browser/features/pages.ts";
import {
  addTab,
  closeTab,
  dropView,
  moveView,
  newTabId,
  showTab,
  showView,
} from "#apps/browser/features/tabs.ts";
import type { BrowserTabs } from "#apps/browser/features/tabsStore.ts";
import type { DbTabs } from "#apps/db/features/controller.ts";
import type { ReportProblem } from "../../problem.ts";
import type { Sessions } from "../../sessions/controller.ts";
import { LOCAL } from "../../sessions/shell.ts";
import {
  closeRefusal,
  type CloseForce,
  type CloseRefusal,
} from "../../sessions/closing.ts";
import type { AskPlace, CloseAsk, CloseLoss } from "../closeAsk.ts";
import type { Workspaces } from "../controller.ts";
import {
  addBrowser,
  addTerm,
  after,
  browserKey,
  browserOriginOf,
  dbKey,
  dropTerm,
  emptyKey,
  gwsOfBrowser,
  gwsOfDb,
  gwsOfTab,
  gwsOfTerm,
  moveTabStep,
  moveTabTo,
  nameErrorText,
  refKey,
  removeBrowser,
  removeDb,
  removeEmptyTab,
  renamePage,
  repTerm,
  setActiveTerm,
  shownEmpty,
  shownPage,
  shownTabKey,
  steppableTabs,
  termKey,
  termsOf,
  visibleTabs,
  type EmptyRef,
  type Gws,
  type GwsState,
  type PageRef,
  type TabRef,
} from "../model.ts";
import {
  displayTabOf,
  displayTabs,
  mixedOf,
  renameMixed,
  sameTabAfter,
  stepDisplay,
  type DisplayTab,
} from "../mixed.ts";
import { band, type Step } from "../rows.ts";

/** createTabs が返す持ち物。 */
export type Tabs = ReturnType<typeof createTabs>;

/** タブの操作を作る。タブを選ぶ・足す・閉じる・順に回る・並べ替える・名前を変えるを受け持ち、閉じたあとにどのタブ・ワークスペースへ移るかを決める。 */
export function createTabs(deps: {
  sessions: Sessions;
  workspaces: Workspaces;
  browserTabs: BrowserTabs;
  pages: Pick<Pages, "shownBrowserTab" | "openNewTab" | "openUrlTab">;
  /** DB のタブ（#347） */
  db: Pick<DbTabs, "shownDbTab">;
  /** Tab に置いた App の知らせ（名前と、閉じると失うもの） */
  appStates: Pick<AppStates, "titleOf" | "lossOf">;
  setFocusError: ReportProblem;
  /** 今使っているペイン（ブラウザのタブを出していればそのページ）にキーを向ける */
  focusTerminal: () => void;
  /** 閉じているサイドバーを開ける（タブの名前の入力欄を出す前） */
  revealSidebar: () => void;
  /**
   * タブが Detached Window（#606）にあれば、その Window を前に出す（#614）。サイドバーでタブを押したときに呼ぶ
   * （すでに出しているタブをもう一度押したときも、Window を前に出す）。渡さなければ、何もしない
   */
  revealDetached?: (ref: TabRef) => void;
}) {
  const { setFocusError, focusTerminal } = deps;
  const { sessions, states, workspaces, labelOf } = deps.sessions;
  const {
    focus,
    gws,
    setGws,
    currentGws,
    enter,
    rows,
    showGws,
    switchWorkspace,
    goWorkspace,
    createMachineWorkspace,
    justCreated,
    creatable,
    cannot,
    currentTarget,
  } = deps.workspaces;
  const { tabs, setTabs } = deps.browserTabs;
  const { shownBrowserTab, openNewTab } = deps.pages;

  /**
   * ブラウザのタブを閉じる。出していたタブなら、同じワークスペースの次のタブ（無ければ前のタブ）を出す
   * （ふつうのブラウザで、今のタブを閉じたときと同じ。ターミナルのタブも並びの中にある）。
   * back（同じワークスペースのブラウザのタブ）を渡すと、次のタブの代わりにそれを出す（ページが自分を閉じたときに、開いた元のタブへ戻る。#204）。
   */
  function removeTab(id: string, back?: string) {
    const g = gwsOfBrowser(untrack(gws), id);
    const next =
      g && shownIdOf(g) === id ? after(g, browserKey(id), back) : undefined;
    // ワークスペースの最後のタブなら、ワークスペースは空になって残る（#307）。いま居るなら、そこに留まる（タブが無いことを伝える画面を出す）
    setTabs((s) => closeTab(s, id));
    setGws((x) => removeBrowser(x, id));
    if (g && next) activateTab(g.id, next);
  }
  /**
   * DB のタブ（#347）を閉じる。出していたタブなら、ブラウザのタブと同じに、同じワークスペースの次のタブ（無ければ前のタブ）を出す。
   * 書きかけの SQL を捨て、実行中の SQL を取り消すのは、記録から外れたのを見た apps/db/features/controller.ts。
   */
  function removeDbTab(id: string) {
    const g = gwsOfDb(untrack(gws), id);
    const next = g && shownIdOf(g) === id ? after(g, dbKey(id)) : undefined;
    setTabs((s) => dropView(s, id));
    setGws((x) => removeDb(x, id));
    if (g && next) activateTab(g.id, next);
  }
  /** 空のタブを閉じる。出していたタブなら、同じワークスペースの次のタブ（無ければ前のタブ）を出す。 */
  function removeEmpty(id: string) {
    const g = gwsOfTab(untrack(gws), emptyKey(id));
    const next = g && shownIdOf(g) === id ? after(g, emptyKey(id)) : undefined;
    setTabs((s) => dropView(s, id));
    setGws((x) => removeEmptyTab(x, id));
    if (g && next) activateTab(g.id, next);
  }
  /** 今いるワークスペースで出している空のタブ。ほかのタブを出していれば undefined。 */
  const shownEmptyTab = createMemo((): EmptyRef | undefined => {
    const g = currentGws();
    if (!g) return undefined;
    const t = tabs();
    return shownEmpty(g, t.views[g.id], (id) =>
      t.tabs.some((x) => x.id === id),
    );
  });
  /** ワークスペース g が今出しているページのタブ（ブラウザ・DB・空のタブのどれか）の id（ターミナルのタブを出していれば undefined。model.ts の shownPage）。 */
  function shownIdOf(g: Gws): string | undefined {
    const t = untrack(tabs);
    return shownPage(g, t.views[g.id], (id) => t.tabs.some((x) => x.id === id))
      ?.id;
  }

  /**
   * ワークスペース gid のタブ ref を出す。ブラウザのタブならそのページを、ターミナルのタブならそのターミナルのグリッドを。
   * ほかのワークスペースにいれば、そこへ移る（移るのは、そのワークスペースの今のターミナルのタブ。キーはそのタブに向く）。
   */
  function activateTab(gid: string, ref: TabRef) {
    const g = untrack(gws).list.find((x) => x.id === gid);
    if (!g) return;
    const f = untrack(focus);
    const inside = untrack(currentGws)?.id === gid;
    if (ref.kind === "term") {
      toTerminal(gid, () => switchWorkspace(ref.target, ref.ws));
      return;
    }
    setTabs((s) =>
      ref.kind === "browser"
        ? showTab(s, gid, ref.id)
        : showView(s, gid, ref.id),
    );
    if (inside) {
      deps.workspaces.chosen();
      focusTerminal();
    } else {
      const t = repTerm(g, f, (m) => states()[m]?.kind === "connected");
      if (t) void switchWorkspace(t.target, t.ws);
      else showGws(gid);
    }
  }

  /** 種類の違う Pane を並べた Tab（mixed.ts の組）の id → 最後にキーを向けていた中身の key */
  const lastIn = new Map<string, string>();
  // ターミナルのタブへ移っている途中の数。Machine の返事が来るまで、出していたページを隠した Tab に留まるので、そのときのキーの
  // 行き先は lastIn に入れない
  const [heading, setHeading] = createSignal(0);
  /** ワークスペース gid で、出しているページを隠し、go でターミナルのタブへ移る。 */
  function toTerminal(gid: string, go: () => Promise<unknown>) {
    batch(() => {
      setHeading((n) => n + 1);
      setTabs((s) => showTab(s, gid, null));
    });
    void go().finally(() => setHeading((n) => n - 1));
  }
  createEffect(() => {
    if (heading() > 0) return;
    const g = currentGws();
    const key = currentTabKey();
    const m = g && key !== undefined ? mixedOf(g, key) : undefined;
    if (m) lastIn.set(m.id, key!);
  });
  /**
   * Tab d を出すとき、キーを向ける中身：最後にキーを向けていたもの、無ければ最初のもの。つながっていないマシンのターミナルには
   * 移れないので、並べているページがあれば、そちらにする。
   */
  const landIn = (d: DisplayTab): TabRef => {
    const last = d.mixed && lastIn.get(d.mixed.id);
    const want = d.refs.find((r) => refKey(r) === last) ?? d.refs[0];
    const offline = (r: TabRef) =>
      r.kind === "term" && untrack(states)[r.target]?.kind !== "connected";
    return offline(want) ? (d.refs.find((r) => !offline(r)) ?? want) : want;
  };

  /** サイドバーのタブの行を押した。そのワークスペースでそのタブを出し、キーをそのタブに向ける。 */
  function selectTab(gid: string, key: string) {
    const g = gws().list.find((x) => x.id === gid);
    const d = g && displayTabOf(g, key);
    if (!d) return;
    const ref = landIn(d);
    activateTab(gid, ref);
    deps.revealDetached?.(ref);
  }

  /**
   * タブの行の ✕・Workspace switcher の x・コマンド tab.close。種類の違う Pane を並べた Tab は、中身を全部閉じる。
   * 閉じる前に聞くことがあれば、place で聞く（AskPlace）。
   */
  function closeTabRow(gid: string, key: string, place: AskPlace = "dialog") {
    const g = untrack(gws).list.find((x) => x.id === gid);
    const d = g && displayTabOf(g, key);
    if (d) void closeAll(d.refs, { place, gws: gid, key: d.key });
  }

  /**
   * タブの中身 refs を、全部閉じる（種類の違う Pane を並べた Tab なら、その全部。ふつうは 1 つ）。失うものがあれば、そこで止めて
   * at で聞く（confirmCloseTab。答えは answerCloseTab）：書きかけの SQL、保存していない App、動いているプログラム。
   * 先にターミナルのタブを順に閉じ、ページは最後に閉じる。sure は、聞いて閉じると決めたこと（残りを続ける）。
   */
  async function closeAll(
    refs: readonly TabRef[],
    at: Pick<CloseAsk, "place" | "gws" | "key">,
    sure: { force: CloseForce; held: boolean } = { force: false, held: false },
  ) {
    const key = untrack(currentTabKey);
    const shown = refs.some((r) => refKey(r) === key);
    const name = closeName(refs, at);
    const ask = (loss: CloseLoss) =>
      setConfirmCloseTab({ ...at, name, loss, refs, sure });
    setConfirmCloseTab(null);
    setFocusError(null);
    const held = sure.held ? undefined : heldIn(refs, deps.appStates);
    if (held) {
      ask(held);
      return;
    }
    try {
      for (const r of refs) {
        if (r.kind !== "term") continue;
        const done = await closeTermTabNow(r.target, r.ws, sure.force);
        if (done === "running" || done === "unsaved") {
          ask(done);
          return;
        }
      }
      for (const r of refs) if (r.kind !== "term") closeContent(r);
      if (shown) focusTerminal();
    } catch (e) {
      setFocusError({
        title: T("err.workspace.close", { name }),
        error: e instanceof Error ? e.message : String(e),
      });
    }
  }

  /** 1 つの Tab に並べた中身 refs（Detached Window が持っていたもの）を、全部閉じる。1 つだけなら、そのタブの ✕ と同じ。 */
  function closeTogether(refs: readonly TabRef[]) {
    const [first] = refs;
    const g = first && gwsOfTab(untrack(gws), refKey(first));
    const d = g && displayTabOf(g, refKey(first));
    if (refs.length > 1 && g && d)
      void closeAll(refs, { place: "dialog", gws: g.id, key: d.key });
    else if (first) closePage(first);
  }

  /** 人が、行の無い所（ペインを閉じる操作・Detached Window）で中身 ref を閉じた。失うものがあれば、Dialog で聞く。 */
  function closePage(ref: TabRef): Promise<void> {
    const g = gwsOfTab(untrack(gws), refKey(ref));
    return g
      ? closeAll([ref], { place: "dialog", gws: g.id, key: refKey(ref) })
      : Promise.resolve();
  }

  /** 閉じるもの refs の名前：タブの行の名前。並べた中身の 1 つだけなら、その名前。 */
  function closeName(
    refs: readonly TabRef[],
    at: Pick<CloseAsk, "gws" | "key">,
  ): string {
    const items = untrack(rows).find((r) => r.gws === at.gws)?.tabs.items ?? [];
    const row = items.find((t) => t.key === at.key);
    if (row) return row.title;
    const key = refs[0] && refKey(refs[0]);
    return (
      items.flatMap((t) => t.members ?? []).find((m) => m.key === key)?.title ??
      ""
    );
  }

  /** ページのタブ ref を、人に聞かずに閉じる（聞くのは closeAll。CLI の `kisui tab close` も使う）。 */
  function closeContent(ref: PageRef) {
    if (ref.kind === "empty") {
      const shown = shownEmptyTab()?.id === ref.id;
      removeEmpty(ref.id);
      if (shown) focusTerminal();
      return;
    }
    if (ref.kind === "db") {
      const shown = deps.db.shownDbTab()?.id === ref.id;
      removeDbTab(ref.id);
      if (shown) focusTerminal();
      return;
    }
    const shown = shownBrowserTab()?.id === ref.id;
    removeTab(ref.id);
    if (shown) focusTerminal();
  }

  // 閉じてよいかを聞いているタブと、閉じる中身・ここまでに確かめたこと
  const [confirmCloseTab, setConfirmCloseTab] = createSignal<
    | (CloseAsk & {
        refs: readonly TabRef[];
        sure: { force: CloseForce; held: boolean };
      })
    | null
  >(null);
  // 聞いているタブが、ほかの理由（シェルが終わったなど）で閉じたら、聞くのをやめる
  createEffect(() => {
    const c = confirmCloseTab();
    if (!c || c.refs.some((r) => gwsOfTab(gws(), refKey(r)))) return;
    cancelCloseTab();
    // タブの行の中の問いに向いていたキーを、ペインに戻す
    if (c.place === "sidebar") focusTerminal();
  });
  /** 聞くのをやめる。 */
  const cancelCloseTab = () => setConfirmCloseTab(null);
  /** 閉じてよいかの問い（confirmCloseTab）に答えた。閉じるなら、聞いたことまでは終わらせて、残りを続ける。 */
  function answerCloseTab(yes: boolean) {
    const c = untrack(confirmCloseTab);
    cancelCloseTab();
    if (!c) return;
    // タブの行の中の問いに向いていたキーを、ペインに戻す（ほかの所は、出している画面が戻す）
    if (c.place === "sidebar") focusTerminal();
    if (yes)
      void closeAll(
        c.refs,
        c,
        typeof c.loss === "object"
          ? { ...c.sure, held: true }
          : { ...c.sure, force: c.loss ?? c.sure.force },
      );
  }

  /**
   * ターミナルのタブ 1 つを閉じる（Detached Window を閉じたとき）。ワークスペースの最後のターミナルのタブも閉じられる
   * （ワークスペースの最後のタブでも、ワークスペースは空になって残る。#307）。失うものがあれば、Dialog で聞く。
   */
  async function closeTermTab(target: string, ws: WorkspaceId) {
    const g = gwsOfTerm(untrack(gws), target, ws);
    const ref = g && termsOf(g).find((r) => r.target === target && r.ws === ws);
    if (ref) await closePage(ref);
  }

  /**
   * Terminal tab 1 つを、人に聞かずに閉じる。閉じる手順の本体で、closeAll（Sidebar の ✕・Command tab.close）と
   * CLI の `kisui tab close`（#511）が使う。force で確かめていないことがあれば、閉じずに、その理由を返す（Dialog を出すかは
   * 呼ぶ側が決める）。ほかの失敗は投げる。Machine につながっていない Tab は、閉じられないので記録から外すだけ。Tab がもう無ければ "gone"。
   * 出している Tab を閉じたら、閉じたあとに出るもの（隣の Terminal tab・Browser tab・空の画面）にキーを向ける。今いる Workspace は
   * 変わらず、出るものは記録から決まる（model.ts の passActiveTerm と shownBrowserId）。
   */
  async function closeTermTabNow(
    target: string,
    ws: WorkspaceId,
    force: CloseForce,
  ): Promise<"closed" | CloseRefusal | "gone"> {
    if (!gwsOfTerm(untrack(gws), target, ws)) return "gone";
    justCreated.delete(termKey(target, ws)); // 閉じたタブを、整理で守り続けない
    const s = sessions()[target];
    if (!s || states()[target]?.kind !== "connected") {
      setGws(dropTerm(untrack(gws), target, ws));
      return "closed";
    }
    const f = untrack(focus);
    const shown = f?.target === target && f.id === ws;
    try {
      await s.closeWorkspace(ws, force);
    } catch (e) {
      const refused = closeRefusal(e, force);
      if (refused) return refused;
      throw e;
    }
    // Machine の一覧の知らせが遅れても、すぐ隣の Tab を出すように、先に記録から外す
    setGws((x) => dropTerm(x, target, ws));
    if (shown) focusTerminal();
    return "closed";
  }

  // 名前をその場で変えているタブ（サイドバーのタブの行が入力欄になる。current は入力欄の初めの値、auto は空にしたときの名前）と、断られた理由
  const [renamingTab, setRenamingTab] = createSignal<{
    gws: string;
    key: string;
    current: string;
    auto: string;
  } | null>(null);
  const [tabRenameError, setTabRenameError] = createSignal<
    string | undefined
  >();

  /**
   * タブの名前をその場で変え始める（サイドバーのタブの行の鉛筆・tab.rename・browser.rename）。ブラウザのタブもターミナルのタブも同じ。
   * 空にして決めると、自動の名前（ターミナルはフォルダ名、ブラウザはページの題）に戻る。
   */
  function renameTabRow(gid: string, key: string) {
    const init = tabRenameInit(gid, key);
    if (!init) return;
    // 閉じているサイドバーの中には入力欄が見えず、フォーカスも取れないので、先に開ける
    deps.revealSidebar();
    setTabRenameError(undefined);
    setRenamingTab({ gws: gid, key, ...init });
  }

  /**
   * タブの名前の入力欄の初めの値（current）と、空にしたときの名前（auto）。タブが無ければ undefined。
   * サイドバーの入力欄（renameTabRow）も、Workspace switcher の入力欄も、これで開く。
   */
  function tabRenameInit(
    gid: string,
    key: string,
  ): { current: string; auto: string } | undefined {
    const g = untrack(gws).list.find((x) => x.id === gid);
    const d = g && displayTabOf(g, key);
    if (d?.mixed)
      return {
        current: d.mixed.name ?? "",
        auto:
          untrack(rows)
            .find((r) => r.gws === gid)
            ?.tabs.items.find((t) => t.key === d.key)
            ?.members?.map((m) => m.title)
            .join(" + ") ?? "",
      };
    const ref = untrack(gws)
      .list.find((g) => g.id === gid)
      ?.tabs.find((r) => refKey(r) === key);
    if (!ref) return undefined;
    if (ref.kind === "browser")
      return {
        current: ref.name ?? "",
        auto: untrack(tabs).tabs.find((t) => t.id === ref.id)?.title ?? "",
      };
    if (ref.kind === "db")
      return { current: ref.name ?? "", auto: deps.appStates.titleOf(key) };
    if (ref.kind === "empty")
      return { current: ref.name ?? "", auto: T("emptyTab.name") };
    const w = untrack(workspaces)[ref.target]?.find((x) => x.id === ref.ws);
    return {
      current: w?.label ?? "",
      auto: w ? band({ ...w, label: "" }, false).title : "",
    };
  }

  /**
   * タブ key の名前を name にする（ブラウザのタブもターミナルのタブも）。付けられない名前なら、その理由を返して何も変えない。
   * 返ったあとの、ターミナルのタブのマシンへの知らせは待たない（失敗したら、フォーカスのあるペインにエラーを出す）。
   * Workspace switcher の入力欄が使う。サイドバーを開かずに変えられる。
   */
  function renameTab(
    gid: string,
    key: string,
    name: string,
  ): string | undefined {
    const r = tryRenameTab(gid, key, name);
    return typeof r === "string" ? r : undefined;
  }

  /** 名前を検査して、通れば変え始める。断る理由（string）か、変え終わるのを待つ Promise を返す。検査は、ここ 1 か所だけでする。 */
  function tryRenameTab(
    gid: string,
    key: string,
    name: string,
  ): string | Promise<void> {
    return nameErrorText(name) ?? applyTabRename(gid, key, name);
  }

  /** Tab key の名前を name にする。名前の検査は済んでいるものとする。Terminal tab の Machine が断ったら、フォーカスのある Pane にエラーを出す。 */
  async function applyTabRename(gid: string, key: string, name: string) {
    const g = untrack(gws).list.find((x) => x.id === gid);
    const m = g && mixedOf(g, key);
    if (m) {
      setGws((s) => renameMixed(s, m.id, name));
      return;
    }
    const ref = untrack(gws)
      .list.find((g) => g.id === gid)
      ?.tabs.find((x) => refKey(x) === key);
    try {
      await setTabName(gid, key, name);
    } catch (e) {
      setFocusError({
        title: T("err.workspace.rename", {
          machine: ref?.kind === "term" ? labelOf(ref.target) : "",
        }),
        error: e instanceof Error ? e.message : String(e),
      });
    }
  }

  /**
   * Tab key の名前を name にする（空なら自動の名前に戻す）。名前の検査は済んでいるものとする。Terminal tab の名前は、Machine の
   * kisui serve が持つ名前なので、Machine が断ったら投げる（CLI の `kisui tab rename` は、その理由を返す。#511）。
   */
  async function setTabName(gid: string, key: string, name: string) {
    const ref = untrack(gws)
      .list.find((g) => g.id === gid)
      ?.tabs.find((x) => refKey(x) === key);
    if (ref && ref.kind !== "term") setGws((g) => renamePage(g, key, name));
    else if (ref)
      await sessions()[ref.target]?.renameWorkspace(ref.ws, name.trim());
  }

  /** 入力欄の Enter。断られたら入力欄の下に理由を出し、入力欄は開けておく。 */
  async function submitTabRename(name: string) {
    const r = renamingTab();
    if (!r) return;
    const done = tryRenameTab(r.gws, r.key, name);
    if (typeof done === "string") {
      setTabRenameError(done);
      return;
    }
    setRenamingTab(null);
    setTabRenameError(undefined);
    await done;
    focusTerminal();
  }

  /** 入力欄の Esc（byKey）・フォーカスが外れたとき。Esc のときだけ、キーを今のペインに戻す。 */
  function cancelTabRename(byKey?: boolean) {
    if (!renamingTab()) return;
    setRenamingTab(null);
    setTabRenameError(undefined);
    if (byKey) focusTerminal();
  }

  // タブを足すマシンを選んでいる Dialog（コマンド tab.newPick）。足すワークスペースの id
  const [pickingFor, setPickingFor] = createSignal<string | null>(null);

  /**
   * ワークスペース g の今のターミナルのタブと同じマシンに、新しいターミナルのタブを足すときの始め方（ターミナルのタブが無ければ undefined）。
   * 今のタブのフォーカスしているペインのシェルの cwd で始める（serve が from から求める。#550）。
   * from を知らない古い kisui serve は、dir（今のタブのフォルダ。未定なら start_dir）で始める。
   * 入口ごとにこれを書くと漏れるので（#558）、ここに 1 か所だけ置く。
   */
  function startFrom(
    g: Gws,
  ):
    { target: string; dir: string | undefined; from: WorkspaceId } | undefined {
    const up = (m: string) => states()[m]?.kind === "connected";
    const rep = repTerm(g, untrack(focus), up);
    if (!rep) return undefined;
    const folder = untrack(workspaces)[rep.target]?.find(
      (w) => w.id === rep.ws,
    )?.folder;
    return { target: rep.target, dir: folder ?? undefined, from: rep.ws };
  }

  /**
   * コマンド tab.new・tab.newPick：今いるワークスペースに、ターミナルのタブをすぐに足す。pick なら、マシンを選ぶ Dialog を出す。
   * そうでなければ、今のターミナルのタブと同じマシンとフォルダで始める（無ければ、同じマシンにする元のタブが無いので、マシンを選ぶ）。
   */
  async function addTerminalTab(pick: boolean): Promise<void> {
    const g = untrack(currentGws);
    if (!g) return;
    const s = pick ? undefined : startFrom(g);
    if (s) await newTerminalTab(g.id, s.target, s.dir, undefined, s.from);
    else await newTerminalTab(g.id);
  }

  /**
   * ワークスペース gid にターミナルのタブを足す。target があればそのマシンに、無ければマシンを選ぶ Dialog を出して、選んだマシンに。
   * from（今のタブ）があれば、そのフォーカスしているペインの cwd で、無ければ dir のフォルダで始める。どちらも無ければ、マシンの start_dir で始まる（マシンを選ぶときは、別のマシンのフォルダは使えない）。
   * name があれば、その名前にする。place は、足した記録と、そのタブの key を受けて、置く場所を変える（省くと、一番後ろ）。
   * 作ったタブの key を返す（作れなければ undefined）。
   */
  async function newTerminalTab(
    gid: string,
    target?: string,
    dir?: string,
    name?: string,
    from?: WorkspaceId,
    place: (s: GwsState, key: string) => GwsState = (s) => s,
  ): Promise<string | undefined> {
    if (target === undefined) {
      if (creatable().length === 0)
        cannot(T("cannot.workspace.title"), T("cannot.workspace.text"));
      else setPickingFor(gid);
      return undefined;
    }
    if (!canAddTo(target)) return undefined;
    const id = await createMachineWorkspace(
      target,
      "err.tab.add",
      (id) => {
        setGws((x) => place(addTerm(x, gid, target, id), termKey(target, id)));
        setTabs((t) => showTab(t, gid, null));
      },
      dir,
      name,
      from,
    );
    return id === undefined ? undefined : termKey(target, id);
  }

  /**
   * ワークスペース gid に、マシン target のターミナルのタブを足し、place（足した記録と、そのタブの key を受ける）で、出している Tab に並べて
   * 出す（beside.ts。#753）。from は newTerminalTab と同じ。作ったタブの key を返す（作れなければ undefined）。
   */
  async function newTerminalTabBeside(
    gid: string,
    target: string,
    place: (s: GwsState, key: string) => GwsState,
    from?: WorkspaceId,
  ): Promise<string | undefined> {
    if (!canAddTo(target)) return undefined;
    const id = await createMachineWorkspace(
      target,
      "err.tab.add",
      (id) =>
        setGws((x) => place(addTerm(x, gid, target, id), termKey(target, id))),
      undefined,
      undefined,
      from,
    );
    return id === undefined ? undefined : termKey(target, id);
  }

  /** マシン target に、ターミナルのタブを足せるか。つながっていなければ、できないことを伝える。 */
  function canAddTo(target: string): boolean {
    if (sessions()[target] && states()[target]?.kind === "connected")
      return true;
    cannot(
      T("err.tab.add", { machine: labelOf(target) }),
      T("cannot.tab.disconnected", { machine: labelOf(target) }),
    );
    return false;
  }

  /**
   * ワークスペース gid に、マシン target のフォルダ dir でだけ始めるターミナルのタブを足して出す（Workspace context のパスを開く。#607）。
   * dir は絶対パスか ~・~/…（そのマシンの kisui serve がホームに直す）。フォルダでなければ、ほかのフォルダでは始めずに、理由を伝える
   * （今のタブの cwd も、マシンの start_dir も使わない）。つながっていないマシン・古い kisui serve のマシンでも、理由を伝えて作らない。
   * 作ったタブの key を返す（作れなければ undefined）。
   */
  function newTerminalTabAt(
    gid: string,
    target: string,
    dir: string,
  ): Promise<string | undefined> {
    return newTabWith(gid, target, { dir });
  }

  /**
   * ワークスペース gid に、マシン target のターミナルのタブを足し、シェルの代わりに argv（最初の語は絶対パス）を動かして出す
   * （Workspace context のメモを書く・プレビューする。#612）。コマンドが終わっても、ペインは出力と一緒に残る（kisui pane open と同じ）。
   * closeOnExit（メモを書くエディタ）なら、コマンドが終わればタブを閉じ、閉じたときにそのタブを出していれば、タブを足す前に
   * gid で出していたタブへ戻る（returnOnClose）。閉じる印を受けない古い kisui serve では、今までどおり残る。
   * つながっていないマシン・古い kisui serve のマシンでは、理由を伝えて作らない。作ったタブの key を返す（作れなければ undefined）。
   */
  function newCommandTabAt(
    gid: string,
    target: string,
    argv: string[],
    closeOnExit = false,
  ): Promise<string | undefined> {
    return newTabWith(gid, target, { argv, closeOnExit });
  }

  /**
   * 終われば閉じるコマンドのタブ（メモを書くエディタ）の key → タブを足したワークスペースと、足す前にそこで出していたタブの key。
   * タブが閉じたら外し、閉じたときにそのタブを出していれば、前のタブへ戻る（下の createEffect）。
   */
  const returnOnClose = new Map<string, { gid: string; back: string }>();
  createEffect(
    on(
      gws,
      (now, before) => {
        if (!before || returnOnClose.size === 0) return;
        for (const [key, r] of [...returnOnClose]) {
          // ほかのワークスペースへ移したタブも、まだあるうちは待つ
          if (gwsOfTab(now, key)) continue;
          returnOnClose.delete(key);
          const was = before.list.find((x) => x.id === r.gid);
          const g = now.list.find((x) => x.id === r.gid);
          // 閉じる前に、ほかのタブに移っていたら、そのまま（ユーザーが選んだものを替えない）
          if (!was || !g || shownKeyOf(was) !== key) continue;
          const back = g.tabs.find((x) => refKey(x) === r.back);
          if (back) returnTo(g.id, back, key);
        }
      },
      { defer: true },
    ),
  );
  // 種類の違う Pane を並べた Tab で、キーを向けていた中身が、マシンの側で無くなった（シェルが終わった、など）ら、同じ Tab に残っている
  // 中身を出し続ける（隣の Tab へ移らない）
  createEffect(
    on(
      gws,
      (now, before) => {
        if (!before) return;
        for (const g of now.list) {
          const was = before.list.find((x) => x.id === g.id);
          if (!was?.mixed || was === g) continue;
          const key = shownKeyOf(was);
          const d = key === undefined ? undefined : displayTabOf(was, key);
          if (!d?.mixed || gwsOfTab(now, key!)) continue;
          const back = sameTabAfter(
            {
              ...was,
              tabs: was.tabs.filter(
                (r) =>
                  refKey(r) === key ||
                  g.tabs.some((x) => refKey(x) === refKey(r)),
              ),
            },
            key!,
          );
          if (back && shownKeyOf(g) !== refKey(back)) {
            if (back.kind === "term") {
              setGws((x) => setActiveTerm(x, back.target, back.ws));
              setTabs((s) => showTab(s, g.id, null));
            } else setTabs((s) => showView(s, g.id, back.id));
          }
          if (back && untrack(currentGws)?.id === g.id) focusTerminal();
        }
      },
      { defer: true },
    ),
  );
  /** ワークスペース g が出しているタブの key（model.ts の shownTabKey）。 */
  function shownKeyOf(g: Gws): string | undefined {
    const t = untrack(tabs);
    return shownTabKey(g, t.views[g.id], (id) =>
      t.tabs.some((x) => x.id === id),
    );
  }
  /**
   * 閉じたコマンドのタブの前に出していたタブ ref へ戻る。今いるワークスペースなら、そのタブを出してキーを向ける（activateTab）。
   * ほかのワークスペースなら、移らずに、そのワークスペースで出すものだけ戻す。閉じたタブ closed のほかへ移している途中なら、何もしない。
   */
  function returnTo(gid: string, ref: TabRef, closed: string) {
    // ユーザーが選んだ移動の返事を待っている間は、戻らない（ここで移ると、その移動が捨てられる）。
    // 閉じたタブそのものへ移る途中（タブを足した直後のフォーカスの返事待ち）なら、その移動は捨ててよいので戻る
    const to = deps.workspaces.switchingTo();
    if (to !== undefined && to !== closed) return;
    // 閉じたタブへの移動は、返事を捨てる（ページのタブへ戻るときは新しく移らないので、閉じたタブへの失敗が知らされてしまう）
    if (to === closed) deps.workspaces.cancelSwitch();
    if (untrack(currentGws)?.id === gid) {
      activateTab(gid, ref);
      return;
    }
    if (ref.kind === "term") {
      setGws((x) => setActiveTerm(x, ref.target, ref.ws));
      setTabs((s) => showTab(s, gid, null));
    } else setTabs((s) => showView(s, gid, ref.id));
  }

  /** newTerminalTabAt・newCommandTabAt の共通の部分。 */
  async function newTabWith(
    gid: string,
    target: string,
    start: { dir: string } | { argv: string[]; closeOnExit: boolean },
  ): Promise<string | undefined> {
    const s = sessions()[target];
    if (!s || states()[target]?.kind !== "connected") {
      cannot(
        T("err.tab.add", { machine: labelOf(target) }),
        T("cannot.tab.disconnected", { machine: labelOf(target) }),
      );
      return undefined;
    }
    const home = untrack(gws).list.find((x) => x.id === gid);
    const back =
      "argv" in start && start.closeOnExit && home
        ? shownKeyOf(home)
        : undefined;
    const id = await createMachineWorkspace(
      target,
      "err.tab.add",
      (id) => {
        // 戻る先は、タブを入れるときに覚える（入れたあと、フォーカスの返事を待つ間にコマンドが終わっても戻れるように）
        if (back !== undefined)
          returnOnClose.set(termKey(target, id), { gid, back });
        setGws((x) => addTerm(x, gid, target, id));
        setTabs((t) => showTab(t, gid, null));
      },
      undefined,
      undefined,
      undefined,
      "dir" in start ? start.dir : undefined,
      "argv" in start ? start.argv : undefined,
      "argv" in start ? start.closeOnExit : undefined,
    );
    return id === undefined ? undefined : termKey(target, id);
  }

  /**
   * ワークスペース gid に、マシン machine のターミナルのタブを足す（空のタブで「ターミナル」を選んだとき）。name と place は
   * newTerminalTab と同じ。今のターミナルのタブと同じマシンなら、フォーカスしているペインの cwd で始める（#558）。別のマシンのフォルダは
   * 使えない。
   */
  function newTerminalTabOn(
    gid: string,
    machine: string,
    name?: string,
    place?: (s: GwsState, key: string) => GwsState,
  ): Promise<string | undefined> {
    const g = untrack(gws).list.find((x) => x.id === gid);
    const st = g ? startFrom(g) : undefined;
    return st && st.target === machine
      ? newTerminalTab(gid, machine, st.dir, name, st.from, place)
      : newTerminalTab(gid, machine, undefined, name, undefined, place);
  }

  /** ワークスペース g にブラウザのタブを足す（新しいタブのページを出す。incognito ならシークレットのタブ。browser.new・browser.incognito と同じ）。 */
  function newBrowserTab(
    g: Gws,
    incognito = false,
    origin?: { target: string; ws: WorkspaceId },
  ): string {
    const o = origin ?? browserOrigin(g);
    return openNewTab(o.target, o.ws, incognito, g.id);
  }

  /**
   * ワークスペース g に、ページ url のブラウザのタブ（incognito ならシークレットのタブ）を足して出す（`kisui browser new <url>`。#515）。
   * 開いたところ（localhost 系の URL を、どの Machine の中継で開くか）は origin（`kisui browser new` は、頼んだ Pane の Machine と Terminal tab）。
   * 省けば browserOrigin。作れなければ（リモートのマシンの localhost 系の中継を用意できない）理由で断る。作ったタブの id を返す。
   */
  function newBrowserTabAt(
    g: Gws,
    url: string,
    incognito = false,
    origin?: { target: string; ws: WorkspaceId },
  ): Promise<string> {
    const o = origin ?? browserOrigin(g);
    return deps.pages.openUrlTab(o.target, o.ws, url, incognito, g.id);
  }

  /** ワークスペース g に足すブラウザのタブの「開いたところ」（model.ts の browserOriginOf）。 */
  function browserOrigin(g: Gws): { target: string; ws: WorkspaceId } {
    return browserOriginOf(
      g,
      untrack(tabs).tabs,
      untrack(currentTarget) ?? LOCAL,
    );
  }

  /**
   * 今いるワークスペースに、ページ url のブラウザのタブを足して出す（ブックマークの一覧で開く）。
   * 開いたところは browserOrigin（ターミナルのタブが無いワークスペースでも、ほかのワークスペースのタブを元にしない）。
   * 今いるワークスペースが無ければ、開かずに false。
   */
  function openBrowserTab(url: string, title: string): boolean {
    const g = untrack(currentGws);
    if (!g) return false;
    const o = browserOrigin(g);
    const id = newTabId();
    batch(() => {
      setTabs((s) =>
        addTab(s, { id, target: o.target, workspace: o.ws, url, title }, g.id),
      );
      setGws((x) => addBrowser(x, g.id, id));
    });
    return true;
  }

  /** ブラウザのタブ id のタブがまだあるか（サイドバーに出るか）。 */
  const hasBrowserTab = (id: string) => tabs().tabs.some((t) => t.id === id);

  /** 今出しているタブの key（refKey）。ページのタブを出していればそれ、そうでなければフォーカスしているターミナルのタブ。無ければ undefined。 */
  function currentTabKey(): string | undefined {
    const b = shownBrowserTab();
    if (b) return browserKey(b.id);
    const d = deps.db.shownDbTab();
    if (d) return dbKey(d.id);
    const e = shownEmptyTab();
    if (e) return emptyKey(e.id);
    // キーで移っている途中（返事が返るまで focus() が前のまま）は、向かっている先から数える（続けて押せるように）
    const f = deps.workspaces.heading() ?? untrack(focus);
    return f ? termKey(f.target, f.id) : undefined;
  }

  /** コマンド tab.step。今のワークスペースのタブ（ターミナルのタブもブラウザのタブも、並びの順）を順に回る。端では反対の端へ回る。 */
  function stepTab(step: Step) {
    const g = currentGws();
    const key = currentTabKey();
    if (!g || !key) return;
    // サイドバーに出ていないタブと、つながっていないマシンのタブでは止まるので、飛ばす
    const list = displayTabs(
      g,
      steppableTabs(
        visibleTabs(g, hasBrowserTab),
        (m) => states()[m]?.kind === "connected",
        key,
      ),
    );
    const to = stepDisplay(list, key, step);
    const next = to && landIn(to);
    if (!next) focusTerminal();
    else if (next.kind === "term")
      toTerminal(g.id, () => goWorkspace(next.target, next.ws));
    else activateTab(g.id, next);
  }

  /**
   * コマンド tab.close。今出しているタブを閉じる。ブラウザのタブはそのページを閉じ、ターミナルのタブはそのターミナルを終わらせる
   * （失うものがあれば Dialog で聞く。closeAll）。ワークスペースの最後のタブを閉じても、ワークスペースは空になって残る（#307）。
   */
  function closeCurrentTab() {
    const g = currentGws();
    const key = currentTabKey();
    if (!g || !key) return;
    closeTabRow(g.id, key);
  }

  /**
   * タブ key（refKey）を、ワークスペース to の before のタブの前へ移す（before が null なら一番後ろ）。別のワークスペースへも移せる（#308）。
   * 書き換えるのは、記録の所属と並び（model.ts の moveTabTo）と、ワークスペースごとに出しているタブだけで、1 回の書き換えにまとめる
   * （途中の状態を画面に出さない）。タブを閉じたり作り直したりしない：ターミナルのタブはマシンの同じワークスペースのまま、
   * ブラウザのタブは同じ id のページのまま（開いたときのマシンとワークスペースも書き換えないので、リモートの localhost の中継元も変わらない）。
   * mode が "go"（キーで移動先を選んだ）なら、移動先のワークスペースへ移って、移したタブを出す。
   * "stay"（ドラッグ）なら、今いるワークスペースは変えない。移動元で出していたタブを移したときだけ、移動先でもそのタブを出す。
   * それ以外では、移動先が出しているタブは変えない。
   * 移動元は、出していたターミナルのタブを移したら、閉じたときと同じに隣のターミナルのタブを出す（model.ts の passActiveTerm。無ければブラウザのタブ）。
   * 出していたブラウザのタブを移したら、ターミナルのタブを出す（無ければ、残りの最初のブラウザのタブ）。閉じたとき（並びの次のタブを出す。
   * model.ts の after）とは違う：移したあとは移動先を見ることが多いので、移動元は、覚えた表示を外すだけにしている。
   * 動かせなかった（タブか移動先が無い・もうそこにある）ら false。
   */
  function moveTab(
    key: string,
    to: string,
    before: string | null,
    mode: "go" | "stay",
  ): boolean {
    const s = untrack(gws);
    const from = gwsOfTab(s, key);
    const dest = s.list.find((g) => g.id === to);
    const next = moveTabTo(s, key, to, before);
    const d = from && displayTabOf(from, key);
    if (!from || !dest || !d || !next) return false;
    if (from.id === to) {
      setGws(next);
      return true;
    }
    const t = untrack(tabs);
    const has = (id: string) => t.tabs.some((x) => x.id === id);
    // 種類の違う Pane を並べた Tab は、中身ごと移す。移動先では、最後にキーを向けていた中身にキーを向ける
    const was = shownTabKey(from, t.views[from.id], has);
    const shownIn = d.refs.find((r) => refKey(r) === was);
    const show = mode === "go" || shownIn !== undefined;
    const ref = shownIn ?? landIn(d);
    // 移動先が出していたページのタブ（ターミナルのタブが無くて、覚えずに出していたものも）。移したタブを出さないなら、これを出し続ける
    const destPage = shownPage(dest, t.views[to], has)?.id;
    batch(() => {
      setGws(
        show && ref.kind === "term"
          ? setActiveTerm(next, ref.target, ref.ws)
          : next,
      );
      setTabs((v) =>
        moveView(v, {
          tab: ref.kind === "term" ? null : ref.id,
          from: from.id,
          to,
          show,
          destShown: destPage,
        }),
      );
      if (mode === "go")
        enter(
          to,
          ref.kind === "term" ? { target: ref.target, ws: ref.ws } : undefined,
        );
    });
    if (mode === "go") focusTerminal();
    return true;
  }

  // 別のワークスペースへ移すタブ（移動先を選ぶ Dialog を出している。コマンド tab.moveTo）。key は refKey、from は今のワークスペースの id
  const [movingTab, setMovingTab] = createSignal<{
    key: string;
    from: string;
  } | null>(null);

  /** tab.moveTo：今出しているタブを移す先のワークスペースを選ぶ Dialog を出す。タブが無い・ほかのワークスペースが無いときは、できないことを伝える。 */
  function openTabMove() {
    const g = currentGws();
    const key = currentTabKey();
    if (!g || !key || gwsOfTab(untrack(gws), key)?.id !== g.id) {
      cannot(T("cannot.tabMove.title"), T("cannot.tabMove.noTab"));
      return;
    }
    if (!untrack(rows).some((r) => r.gws !== g.id)) {
      cannot(T("cannot.tabMove.title"), T("cannot.tabMove.noWorkspace"));
      return;
    }
    setMovingTab({ key: displayTabOf(g, key)?.key ?? key, from: g.id });
  }

  /**
   * ワークスペース gid のタブ key を 1 つ下・上へ動かす（コマンド tab.move・Workspace switcher の J K）。端では動かさない。数えるのはサイドバーに出ているタブだけ。
   * 動かしたら true。
   */
  function moveTabByStep(
    gid: string,
    key: string,
    dir: "up" | "down",
  ): boolean {
    const g = untrack(gws).list.find((x) => x.id === gid);
    if (!g) return false;
    const next = moveTabStep(
      untrack(gws),
      gid,
      key,
      dir,
      visibleTabs(g, hasBrowserTab),
    );
    if (next) setGws(next);
    return next !== null;
  }

  return {
    /** 今いるワークスペースで出している空のタブ（出していなければ undefined） */
    shownEmptyTab,
    removeTab,
    activateTab,
    selectTab,
    closeTabRow,
    closeTogether,
    closeContent,
    closePage,
    /** 閉じてよいかを聞いているタブ（無ければ null） */
    confirmCloseTab,
    cancelCloseTab,
    answerCloseTab,
    closeTermTab,
    closeTermTabNow,
    setTabName,
    renameTabRow,
    tabRenameInit,
    renameTab,
    /** 名前をその場で変えているタブ（無ければ null） */
    renamingTab,
    tabRenameError,
    submitTabRename,
    cancelTabRename,
    /** タブを足すマシンを選んでいる途中の、足す先のワークスペースの id（無ければ null） */
    pickingFor,
    closeTabMachinePicker: () => setPickingFor(null),
    addTerminalTab,
    newTerminalTab,
    newTerminalTabAt,
    newTerminalTabBeside,
    newCommandTabAt,
    newTerminalTabOn,
    newBrowserTab,
    newBrowserTabAt,
    browserOrigin,
    openBrowserTab,
    currentTabKey,
    stepTab,
    closeCurrentTab,
    /** タブ key を、ワークスペース gid の before の前へ動かす（ドラッグ。before が null なら最後へ）。今いるワークスペースは変えない */
    moveTabBefore(gid: string, key: string, before: string | null) {
      moveTab(key, gid, before, "stay");
    },
    /** 別のワークスペースへ移すタブ（移動先を選ぶ Dialog を出している。無ければ null） */
    movingTab,
    openTabMove,
    /** 移動先を選ぶ Dialog をやめる（キーをターミナルに戻す） */
    cancelTabMove() {
      setMovingTab(null);
      focusTerminal();
    },
    /**
     * Tab key を、Workspace gid の一番後ろへ移し、そこへ移って、その Tab を表示する（移動先を選ぶ Dialog で決めたときと同じ。
     * CLI の `kisui tab move --workspace`。#511）。動かせなかった（Tab か移動先が無い・もうそこにある）ら false
     */
    moveTabToWorkspace: (key: string, gid: string) =>
      moveTab(key, gid, null, "go"),
    /** 移動先を選ぶ Dialog で決めた。タブ key を、ワークスペース gid の一番後ろへ移し、そこへ移って、そのタブを出す */
    submitTabMove(key: string, gid: string) {
      setMovingTab(null);
      if (!moveTab(key, gid, null, "go")) focusTerminal();
    },
    /** tab.move：今出しているタブを 1 つ下・上へ動かす。端では動かさない */
    moveCurrentTab(dir: "up" | "down") {
      const g = currentGws();
      const key = currentTabKey();
      if (g && key) moveTabByStep(g.id, key, dir);
    },
    moveTabByStep,
    /** tab.nth：サイドバーの上から n 番目（0 始まり。出ているタブだけを数える）のタブを出す */
    goNthTab(n: number) {
      const g = currentGws();
      const d = g
        ? displayTabs(g, visibleTabs(g, hasBrowserTab))[n]
        : undefined;
      if (g && d) activateTab(g.id, landIn(d));
    },
    /** tab.rename：今出しているタブの名前を変える */
    renameCurrentTab() {
      const g = currentGws();
      const key = currentTabKey();
      if (g && key) renameTabRow(g.id, key);
    },
  };
}
