// タブを Detached Window（タブを 1 つ表示する別の Window。#606）へ移す・戻す、利用者に見える操作（#614）。
// 設計は docs/design の Detached Window の設計。タブの種類ごとの中身（Browser tab のページ・Terminal tab の中継・Database tab の中継）は
// 土台（#608・#609・#611）が持ち、ここはそれを 1 つの操作にまとめる：
// - 移す・戻すを、同じ 1 つの操作で行き来する（toggle）。
// - Main Window でタブを選んだとき、そのタブが Detached Window にあれば、その Window を前に出す。
// - Detached Window の画面からの頼み（タブを戻す・ワークスペースやタブを切り替える）を、Main Window で行う。
// 画面にも Tauri にも触らない。殻とのやりとりは受け取った DetachOs で行い、本物は infrastructure/tauri/detach.ts にある。
import { T } from "../../i18n/index.ts";
import { createEffect, on, onCleanup, onMount, untrack } from "solid-js";

import type { SwitcherStart } from "../commands/run.ts";
import type { Problem } from "../problem.ts";
import { refKey, type BrowserRef, type TabRef } from "./model.ts";

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

/** Detached Window の画面が Main Window に頼めること（殻の REQUESTS と同じ）。 */
export type DetachedRequest = "attach" | "workspace" | "tab" | "newTab";

/** 殻とのやりとり（本物は infrastructure/tauri/detach.ts）。 */
export interface DetachOs {
  /** タブを、新しい Detached Window へ移す。できなければ（ページがまだ無い Browser tab など）理由を付けて失敗する。 */
  detach(tab: TabRef): Promise<void>;
  /** タブを Main Window へ戻す（Detached Window は閉じる）。 */
  attach(tab: TabRef): Promise<void>;
  /** Detached Window（label）を前に出す。 */
  focusWindow(label: string): Promise<void>;
  /** Detached Window の画面の頼み。label は殻が付けたもの（どの Window から来たか）。 */
  onRequest(
    h: (e: { label: string; op: DetachedRequest }) => void,
  ): Promise<Off>;
}

/**
 * 出しているタブと、それを持つ Window（`<refKey>\n<ラベル>`。Main Window にあればラベルは空）が was から now に替わったとき、
 * 前に出す Detached Window のラベル（出さなければ undefined）。quiet は開き直しで移したタブの refKey（#616）：そのタブが、出している
 * タブのまま Window だけが替わったなら、前に出さない。答えるだけで、印は変えない（外すのは呼ぶ側）。
 */
export function windowToRaise(
  now: string,
  was: string | undefined,
  quiet: ReadonlySet<string>,
): string | undefined {
  if (now === was) return undefined;
  const [key, label] = now.split("\n");
  if (quiet.has(key) && key === was?.split("\n")[0]) return undefined;
  return label || undefined;
}

/** createDetach が返す持ち物。 */
export type Detach = ReturnType<typeof createDetach>;

/** タブを Detached Window へ移す・戻す操作を作る。Solid の所有者の中で呼ぶ。 */
export function createDetach(deps: {
  os: DetachOs;
  /** タブを今持っている Detached Window のラベル（Main Window にあれば undefined）。signal として読める */
  holder: (tab: TabRef) => string | undefined;
  /** Detached Window（label）が今持っているタブ（無ければ undefined）。signal として読める */
  tabOf: (label: string) => TabRef | undefined;
  /** 今出しているタブ（無ければ undefined）。signal として読める */
  shown: () => TabRef | undefined;
  /** タブがあるマシンにつながっているか（Terminal tab・Database tab。つながっていないタブは、移しても描けない） */
  connected: (tab: TabRef) => boolean;
  /** タブを選んで出す（Detached Window から戻したタブを、Main Window で見られるようにする） */
  activate: (tab: TabRef) => void;
  /** Workspace switcher を出す（Detached Window で、ワークスペースやタブを切り替える操作をした） */
  openSwitcher: (start: SwitcherStart) => void;
  /** できなかったことの知らせ（見出しと本文） */
  report: (p: Problem) => void;
  /**
   * Browser tab のページ（子の webview）ができるのを待つ（作ったばかりのタブを移すため）。できたら true、
   * できなかった（その理由は、ページを作る側が伝える）・待つ間にタブが閉じられたら false
   */
  pageReady: (tab: BrowserRef) => Promise<boolean>;
  /** できないことを伝える（見出しと本文） */
  cannot: (title: string, text: string) => void;
}) {
  const { os, holder } = deps;

  const fail = (title: string) => (e: unknown) =>
    deps.report({
      title,
      error: e instanceof Error ? e.message : String(e),
    });

  /** タブ tab を Detached Window へ移す。 */
  function detach(tab: TabRef): void {
    if (tab.kind !== "browser" && !deps.connected(tab)) {
      deps.cannot(T("cannot.detach.title"), T("cannot.detach.offline"));
      return;
    }
    os.detach(tab).catch(fail(T("err.detach")));
  }

  /**
   * 作ったばかりの Browser tab を Detached Window へ移す（Workspace context の URL を別の Window で開く。#617）。
   * ページ（子の webview）は、タブを出してから画面が作るので、できたという知らせ（pageReady）を待ってから移す。
   * ページができなかった・待つ間にタブが閉じられたときは、黙ってやめる。移せなければ理由を断る。
   */
  async function detachNew(tab: BrowserRef): Promise<void> {
    if (await deps.pageReady(tab)) await os.detach(tab);
  }

  /** タブ tab を Main Window へ戻す。 */
  function attach(tab: TabRef): void {
    os.attach(tab).catch(fail(T("err.attach")));
  }

  /**
   * 開き直しで移したタブ（refKey）。次の起動で Detached Window に開き直すとき（#616）は、そのタブが Main Window で出しているタブでも、
   * Window を前に出さない（起動の直後は Main Window のターミナルがキーを受ける。#601）。下の createEffect が、そのタブの Window が
   * 替わったのを見たら外す。利用者がそのタブを選び直したとき（出しているタブが替わった）は、今までどおり前に出す
   */
  const quiet = new Set<string>();

  /** タブ tab を、Window を前に出さずに Detached Window へ移す（次の起動で開き直す。#616）。できなければ失敗する。 */
  async function restore(tab: TabRef): Promise<void> {
    const key = refKey(tab);
    quiet.add(key);
    try {
      await os.detach(tab);
    } catch (e) {
      quiet.delete(key);
      throw e;
    }
    // Window が替わったことが、もう届いている（出しているタブなら、下の createEffect がもう外した）。まだ届いていなければ、
    // 届いたときに createEffect が外す（出していないタブなら、利用者がそのタブを選んだときに外す）
    if (untrack(() => holder(tab)) !== undefined) quiet.delete(key);
  }

  /** 移す・戻す（同じ操作で行き来する）。Detached Window にあれば戻し、Main Window にあれば移す。 */
  function toggle(tab: TabRef): void {
    if (holder(tab) !== undefined) attach(tab);
    else detach(tab);
  }

  /**
   * タブ tab が Detached Window にあれば、その Window を前に出す。Main Window でそのタブを選んだとき（サイドバー・Workspace switcher・
   * 順に回る・番号・`kisui tab show` など）に、画面が呼ぶ。Main Window にあれば何もしない（false）。
   */
  function reveal(tab: TabRef): boolean {
    const label = untrack(() => holder(tab));
    if (label === undefined) return false;
    os.focusWindow(label).catch(() => {});
    return true;
  }

  // 出しているタブが替わって、それが Detached Window にあるタブなら、その Window を前に出す（どの道で選んでも）。
  // タブを選び直した（同じタブをもう一度押した）ときは、画面が reveal を呼ぶ
  createEffect(
    on(
      // タブの種類・id と、それを持つ Window を、字にして比べる（タブの記録は作り直されることがあるので、値そのものでは比べない）
      () => {
        const t = deps.shown();
        return t ? `${refKey(t)}\n${holder(t) ?? ""}` : "";
      },
      (now, was) => {
        const label = windowToRaise(now, was, quiet);
        // 開き直しの印は、出しているタブとして 1 度見たら外す（あとで Window が替わったとき・選び直したときは、前に出す）
        if (now !== was) quiet.delete(now.split("\n")[0]);
        if (label) os.focusWindow(label).catch(() => {});
      },
    ),
  );

  // Detached Window の画面の頼み
  const offs: Off[] = [];
  let disposed = false;
  onCleanup(() => {
    disposed = true;
    offs.forEach((f) => f());
  });
  onMount(async () => {
    const off = await os.onRequest(({ label, op }) => {
      switch (op) {
        case "attach": {
          // どのタブかは、頼んだ Window が持っているタブで決まる（画面の言い分ではない）。戻したタブは、Main Window で見られるように出す
          const tab = untrack(() => deps.tabOf(label));
          if (!tab) return;
          os.attach(tab).then(() => deps.activate(tab), fail(T("err.attach")));
          return;
        }
        case "workspace":
          deps.openSwitcher("ws");
          return;
        case "tab":
          deps.openSwitcher("tab");
          return;
        case "newTab":
          deps.openSwitcher("newTab");
          return;
      }
    });
    if (disposed) off();
    else offs.push(off);
  });

  return {
    holder,
    /** タブが Detached Window にあるか（タブの一覧の印） */
    isDetached: (tab: TabRef): boolean => holder(tab) !== undefined,
    detach,
    detachNew,
    restore,
    attach,
    toggle,
    reveal,
    /** 今出しているタブ（無ければ undefined） */
    shown: deps.shown,
  };
}
