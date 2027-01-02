// タブの名前を変える操作。サイドバーのタブの行の入力欄・Workspace switcher の入力欄・CLI の `kisui tab rename` が使う。
// ページのタブと、種類の違う Pane を並べた Tab の名前は GUI の記録に、ターミナルのタブの名前はマシンの kisui serve にある。
// 画面にも Tauri にも触らない。
import { createSignal, untrack } from "solid-js";

import { T } from "../../../i18n/index.ts";
import type { PageTabs } from "../../apps/page_tabs.ts";
import type { AppStates } from "../../apps/states.ts";
import type { ReportProblem } from "../../problem.ts";
import type { Sessions } from "../../sessions/controller.ts";
import type { Workspaces } from "../controller.ts";
import { displayTabOf, mixedOf, renameMixed } from "../mixed.ts";
import { refKey, renamePage } from "../model.ts";
import { nameErrorText } from "../names.ts";
import { band } from "../machine_bands.ts";

/** タブの名前を変える操作を作る。 */
export function createTabRenaming(deps: {
  sessions: Pick<Sessions, "serveOf" | "workspaces" | "labelOf">;
  workspaces: Pick<Workspaces, "gws" | "setGws" | "rows">;
  pageTabs: Pick<PageTabs, "list">;
  /** Tab に置いた App の知らせ（名前） */
  appStates: Pick<AppStates, "titleOf">;
  setFocusError: ReportProblem;
  focusTerminal: () => void;
  /** 閉じているサイドバーを開ける（タブの名前の入力欄を出す前） */
  revealSidebar: () => void;
}) {
  const { setFocusError, focusTerminal, pageTabs } = deps;
  const { serveOf, workspaces, labelOf } = deps.sessions;
  const { gws, setGws, rows } = deps.workspaces;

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
            ?.tabs.items.find((t) => t.key === d.key)?.members?.[0]?.title ??
          "",
      };
    const ref = untrack(gws)
      .list.find((g) => g.id === gid)
      ?.tabs.find((r) => refKey(r) === key);
    if (!ref) return undefined;
    if (ref.kind === "browser")
      return {
        current: ref.name ?? "",
        auto: untrack(pageTabs.list).find((t) => t.id === ref.id)?.title ?? "",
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
      await serveOf(ref.target)?.renameWorkspace(ref.ws, name.trim());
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

  return {
    setTabName,
    renameTabRow,
    tabRenameInit,
    renameTab,
    /** 名前をその場で変えているタブ（無ければ null） */
    renamingTab,
    tabRenameError,
    submitTabRename,
    cancelTabRename,
  };
}
