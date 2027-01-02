// タブを Detached Window（タブを 1 つ表示する別の Window。#606）へ移す・戻す、利用者に見える操作（#614）。
// 設計は docs/design の Detached Window の設計。タブの種類ごとの中身（Browser tab のページ・Terminal tab の中継・Database tab の中継）は
// 土台（#608・#609・#611）が持ち、ここはそれを 1 つの操作にまとめる：
// - 移す・戻すを、同じ 1 つの操作で行き来する（toggle）。
// - Main Window でタブを選んだとき、そのタブが Detached Window にあれば、その Window を前に出す。
// - Detached Window の画面からの頼み（タブを戻す・ワークスペースやタブを切り替える）を、Main Window で行う。
// - 1 つの Tab に、種類やマシンの違う Pane を並べているとき（#753）は、並べた中身を全部、1 つの Window へ移す・戻す。native 側の命令は中身
//   1 つずつなので、最初の中身で作った Window に、残りを足していく。途中で移せなければ、移した分を戻す。
// 画面にも Tauri にも触らない。native 側とのやりとりは受け取った DetachOs で行い、本物は infrastructure/tauri/detach.ts にある。
import { T } from "../../i18n/index.ts";
import {
  createEffect,
  createSignal,
  on,
  onCleanup,
  onMount,
  untrack,
} from "solid-js";

import type { SwitcherStart } from "../commands/run.ts";
import type { Problem } from "../problem.ts";
import { refKey, type BrowserRef, type TabRef } from "./model.ts";
import type { SavedTab } from "./restoreDetached.ts";

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

/** Detached Window の画面が Main Window に頼めること（native 側の REQUESTS と同じ）。 */
export type DetachedRequest = "attach" | "workspace" | "tab" | "newTab";

/**
 * native 側から Main Window の画面に届く頼み。あとの 2 つは native 側だけが送る。close は、利用者が、中身を並べた Window を閉じようと
 * したとき。ready は、開き直した Window の画面がキーを受けられるようになり、キーが Main Window にあるとき（キーを渡すかは、画面が決める）
 */
export type DetachedAsk = DetachedRequest | "close" | "ready";

/** native 側から届く頼み 1 つ。label は native 側が付けたもの（どの Window から来たか）。tabs は、close のとき、その Window が持っているタブ全部。 */
export interface DetachedAskEvent {
  label: string;
  op: DetachedAsk;
  tabs?: readonly SavedTab[];
}

/** native 側とのやりとり（本物は infrastructure/tauri/detach.ts）。 */
export interface DetachOs {
  /**
   * タブを、新しい Detached Window（into があれば、その Window）へ移し、その Window のラベルを返す。できなければ（ページがまだ無い
   * Browser tab など）理由を付けて失敗する。
   */
  detach(tab: TabRef, into?: string): Promise<string>;
  /** タブを Main Window へ戻す（Detached Window は、持っているタブが無くなったら閉じる）。 */
  attach(tab: TabRef): Promise<void>;
  /** Browser tab のページ（子の webview）を閉じ、持っている Detached Window からも外す。もう無ければ何もしない。 */
  closePage(tab: BrowserRef): Promise<void>;
  /** Detached Window（label）を前に出す。開き直して、まだキーを受けられない Window なら、何もしない（受けられるようになったら ready が届く）。 */
  focusWindow(label: string): Promise<void>;
  /** Main Window を前に出す。 */
  focusMain(): Promise<void>;
  /** Detached Window の画面の頼み。 */
  onRequest(h: (e: DetachedAskEvent) => void): Promise<Off>;
}

/**
 * 出しているタブと、それを持つ Window（`<refKey>\n<ラベル>`。Main Window にあればラベルは空）が was から now に替わったとき、
 * 前に出す Detached Window のラベル（出さなければ undefined）。quiet は、前に出さないタブの refKey（開き直しで移したタブのうち、キーが
 * ほかの所にあるもの。#616）：そのタブが、出しているタブのまま Window だけが替わったなら、前に出さない。答えるだけで、印は変えない
 * （外すのは呼ぶ側）。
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

/** native 側の並びのタブを、記録のタブと同じ refKey の TabRef にする（題・接続は分からないので空）。 */
function refOfSaved(t: SavedTab): TabRef {
  switch (t.kind) {
    case "term":
      return { kind: "term", target: t.machine, ws: t.workspace, title: "" };
    case "db":
      return { kind: "db", id: t.id, target: "", connection: "" };
    case "browser":
      return t;
  }
}

/** Detached Window を前に出すよう頼んでから、実際に前に出るまでにかかるとみなす時間（ミリ秒） */
const RAISE_MS = 300;

/** createDetach が返す持ち物。 */
export type Detach = ReturnType<typeof createDetach>;

/** タブを Detached Window へ移す・戻す操作を作る。Solid の所有者の中で呼ぶ。 */
export function createDetach(deps: {
  os: DetachOs;
  /** タブを今持っている Detached Window のラベル（Main Window にあれば undefined）。signal として読める */
  holder: (tab: TabRef) => string | undefined;
  /** tab と 1 つの Tab に並べている中身（tab も入る。並べていなければ tab だけ）。signal として読める */
  members: (tab: TabRef) => readonly TabRef[];
  /** Detached Window（label）が今持っているタブ（2 つ以上なら最初のもの。無ければ undefined）。signal として読める */
  tabOf: (label: string) => TabRef | undefined;
  /** Detached Window（label）の画面で、キーを向けているタブ（分からなければ undefined） */
  activeIn: (label: string) => TabRef | undefined;
  /** 今出しているタブ（無ければ undefined）。signal として読める */
  shown: () => TabRef | undefined;
  /** タブがあるマシンにつながっているか（Terminal tab・Database tab。つながっていないタブは、移しても描けない） */
  connected: (tab: TabRef) => boolean;
  /** タブを選んで出す（Detached Window から戻したタブを、Main Window で見られるようにする） */
  activate: (tab: TabRef) => void;
  /** 記録にあるタブ全部。signal として読める */
  tabs: () => readonly TabRef[];
  /** タブ refs を全部閉じる（プログラムが動いていれば、確認の Dialog を出す） */
  closeTabs: (refs: readonly TabRef[]) => void;
  /** Workspace switcher を出す（Detached Window で、ワークスペースやタブを切り替える操作をした） */
  openSwitcher: (start: SwitcherStart) => void;
  /** 今いるワークスペースに空のタブを作って出す（Detached Window で、タブを作る操作をした） */
  newTab: () => void;
  /** Main Window の画面のキーが、ペインにあるか（Dialog・サイドバーなど、ほかの所を使っていれば false） */
  keyInPane: () => boolean;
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

  /**
   * タブ tab か、一緒に並べている中身のどれかを持っている Detached Window のラベル（どれも Main Window にあれば undefined）。
   * 一部だけが Window にあることがある（マシンの Dialog で接続を外すと、そのマシンのターミナルだけが Window から外れる）。Main Window は
   * その Tab 全体を「Detached Window に出している」と扱うので、戻す・前に出すも、Tab 全体で決める。signal として読める
   */
  const windowOf = (tab: TabRef): string | undefined =>
    holder(tab) ??
    deps
      .members(tab)
      .map(holder)
      .find((l) => l !== undefined);

  /** タブ tab と、一緒に並べている中身を全部、1 つの新しい Detached Window へ移す。移せないものがあれば、移した分を戻して失敗する。 */
  async function move(tab: TabRef): Promise<void> {
    // 移せないことがあるのは、ページがまだ無い Browser tab なので、先に移す
    const refs = [...untrack(() => deps.members(tab))].sort(
      (a, b) => Number(b.kind === "browser") - Number(a.kind === "browser"),
    );
    const moved: TabRef[] = [];
    let label: string | undefined;
    try {
      for (const r of refs) {
        label = await os.detach(r, label);
        moved.push(r);
      }
    } catch (e) {
      for (const r of moved) await os.attach(r).catch(() => {});
      throw e;
    }
  }

  /** タブ tab と、一緒に並べている中身を全部、Main Window へ戻す。 */
  async function moveBack(tab: TabRef): Promise<void> {
    const refs = untrack(() =>
      deps.members(tab).filter((r) => holder(r) !== undefined),
    );
    for (const r of refs) await os.attach(r);
  }

  /** タブ tab を Detached Window へ移す。 */
  function detach(tab: TabRef): void {
    if (tab.kind === "empty") {
      deps.cannot(T("cannot.detach.title"), T("cannot.pane.emptyTab"));
      return;
    }
    if (
      deps.members(tab).some((r) => r.kind !== "browser" && !deps.connected(r))
    ) {
      deps.cannot(T("cannot.detach.title"), T("cannot.detach.offline"));
      return;
    }
    move(tab).catch(fail(T("err.detach")));
  }

  /**
   * 作ったばかりの Browser tab を Detached Window へ移す（Workspace context の URL を別の Window で開く。#617）。
   * ページ（子の webview）は、タブを出してから画面が作るので、できたという知らせ（pageReady）を待ってから移す。
   * ページができなかった・待つ間にタブが閉じられたときは、黙ってやめる。移せなければ理由を断る。
   */
  async function detachNew(tab: BrowserRef): Promise<void> {
    if (await deps.pageReady(tab)) await move(tab);
  }

  /** タブ tab を Main Window へ戻す。 */
  function attach(tab: TabRef): void {
    moveBack(tab).catch(fail(T("err.attach")));
  }

  /**
   * 開き直しで移したタブ（refKey）。次の起動で Detached Window に開き直すとき（#616）、そのタブが Main Window で出しているタブなら、
   * Main Window のペインにはもう何も無く、打った字が消えるので、その Window を前に出してキーを渡す。ただし、利用者がペインのほか（Dialog・
   * サイドバーなど）を使っていれば、キーを取らない。下の createEffect が、そのタブの Window が替わったのを見たら外す。利用者が
   * そのタブを選び直したとき（出しているタブが替わった）は、いつも前に出す
   */
  const quiet = new Set<string>();

  /** タブ tab を、次の起動で Detached Window に開き直す（#616）。前に出すかは、上の quiet のとおり。できなければ失敗する。 */
  async function restore(tab: TabRef): Promise<void> {
    const refs = untrack(() => deps.members(tab));
    for (const r of refs) quiet.add(refKey(r));
    try {
      await move(tab);
    } catch (e) {
      for (const r of refs) quiet.delete(refKey(r));
      throw e;
    }
    // Window が替わったことが、もう届いている（出しているタブなら、下の createEffect がもう外した）。まだ届いていなければ、
    // 届いたときに createEffect が外す（出していないタブなら、利用者がそのタブを選んだときに外す）
    for (const r of refs)
      if (untrack(() => holder(r)) !== undefined) quiet.delete(refKey(r));
  }

  /** 移す・戻す（同じ操作で行き来する）。Detached Window にあれば戻し、Main Window にあれば移す。 */
  function toggle(tab: TabRef): void {
    if (untrack(() => windowOf(tab)) !== undefined) attach(tab);
    else detach(tab);
  }

  /** 画面の頼みで、中身を Main Window へ戻している途中の Window。出しているタブが替わっても、前に出さない */
  const returning = new Set<string>();

  /**
   * Detached Window（label）の画面の頼みで、その Tab を Main Window へ戻し、出す。その画面でキーを向けていた中身に、続けてキーを向ける。
   *
   * Main Window でもう出している Tab なら、戻す前に、向ける中身を決めておく。ページは、戻って見えたときに、自分が向ける中身なら、自分に
   * キーを向ける（pageViews.ts）。前に選んでいたページのまま戻すと、あとでターミナルを選んでも、キーはページに残る
   * （画面の中の要素を選んでも、OS はページの webview からキーを移さない）
   */
  async function returnFrom(label: string): Promise<void> {
    const tab = untrack(() => deps.activeIn(label) ?? deps.tabOf(label));
    if (!tab) return;
    const shown = untrack(deps.shown);
    const here = untrack(() => deps.members(tab)).some(
      (r) => shown && refKey(r) === refKey(shown),
    );
    returning.add(label);
    try {
      if (here) deps.activate(tab);
      await moveBack(tab);
    } finally {
      returning.delete(label);
    }
    deps.activate(tab);
  }

  /** Detached Window を前に出すのを見送ったか（リーダーを閉じたときに、決め直す） */
  let putOff = false;
  /** 出しているタブの Window（label を渡せば、それに限る）を、キーがペインにあれば、前に出して true */
  function raiseShown(label?: string): boolean {
    const t = untrack(deps.shown);
    const at = t && untrack(() => windowOf(t));
    if (!at || (label && at !== label) || !deps.keyInPane()) return false;
    raise(at);
    return true;
  }

  /** 最後に、Detached Window を前に出すよう頼んだ時刻 */
  let raisedAt = -Infinity;
  function raise(label: string) {
    raisedAt = Date.now();
    os.focusWindow(label).catch(() => {});
  }

  /**
   * タブ tab が Detached Window にあれば、その Window を前に出す。Main Window でそのタブを選んだとき（サイドバー・Workspace switcher・
   * 順に回る・番号・`kisui tab show` など）に、画面が呼ぶ。Main Window にあれば何もしない（false）。
   */
  function reveal(tab: TabRef): boolean {
    const label = untrack(() => windowOf(tab));
    if (label === undefined) return false;
    raise(label);
    return true;
  }

  // 出しているタブが替わって、それが Detached Window にあるタブなら、その Window を前に出す（どの道で選んでも）。
  // タブを選び直した（同じタブをもう一度押した）ときは、画面が reveal を呼ぶ
  createEffect(
    on(
      // タブの種類・id と、それを持つ Window を、字にして比べる（タブの記録は作り直されることがあるので、値そのものでは比べない）
      () => {
        const t = deps.shown();
        return t ? `${refKey(t)}\n${windowOf(t) ?? ""}` : "";
      },
      (now, was) => {
        const label = windowToRaise(
          now,
          was,
          untrack(deps.keyInPane) ? new Set() : quiet,
        );
        // 開き直しの印は、出しているタブの Window として 1 度見たら外す（あとで Window が替わったとき・選び直したときは、前に出す）。
        // まだ Window が無いうちは残す：起動したときに選んでいたタブに戻る（lastTab.ts）のが、開き直しの途中になることがある
        const [key, held] = now.split("\n");
        if (now !== was && held) quiet.delete(key);
        if (label && !returning.has(label)) raise(label);
      },
    ),
  );

  // 閉じようとしている Window が持っていたタブのうち、まだ記録にあるもの。記録から無くなったら、Window から外す。つながっていない
  // マシンのターミナルのタブは、閉じても記録から外れるだけで、中継（TermRelay）は Window から外さない。確認の Dialog で「終わらせて閉じる」を
  // 押したあとも、ここで外れる。ページは、外すと Main Window に残るので、閉じる：タブの記録に合わせてページを閉じる側（pageViews.ts）は、
  // 画面を読み込み直す前に作ったページを知らない。もう外れているタブをもう一度外しても、何も起きない（native 側が断るので、失敗は捨てる）
  const [closing, setClosing] = createSignal<readonly TabRef[]>([]);
  createEffect(() => {
    const wait = closing();
    if (wait.length === 0) return;
    const keys = new Set(deps.tabs().map(refKey));
    const gone = wait.filter((r) => !keys.has(refKey(r)));
    if (gone.length === 0) return;
    setClosing((all) => all.filter((r) => !gone.includes(r)));
    for (const r of gone)
      (r.kind === "browser" ? os.closePage(r) : os.attach(r)).catch(() => {});
  });

  /** Window が持っているタブ held を全部閉じ、Window から外す（最後の 1 つが外れると、native 側が Window を閉じる）。 */
  function closeWindow(held: readonly SavedTab[]) {
    const all = new Map(untrack(deps.tabs).map((r) => [refKey(r), r]));
    const refs = held.map(refOfSaved);
    setClosing((was) => {
      const now = new Set(refs.map(refKey));
      return [...was.filter((r) => !now.has(refKey(r))), ...refs];
    });
    const here = refs.flatMap((r) => all.get(refKey(r)) ?? []);
    if (here.length > 0) deps.closeTabs(here);
  }

  // Detached Window の画面の頼み
  const offs: Off[] = [];
  let disposed = false;
  onCleanup(() => {
    disposed = true;
    offs.forEach((f) => f());
  });
  onMount(async () => {
    const off = await os.onRequest(({ label, op, tabs }) => {
      switch (op) {
        case "attach":
          // どの Tab かは、頼んだ Window が持っているタブで決まる（画面の言い分ではない）
          returnFrom(label).catch(fail(T("err.attach")));
          return;
        case "close":
          // どのタブを閉じるかは、native 側の並びで決める（この画面は、読み込み直すと、どのタブがどの Window にあるかを忘れている）
          closeWindow(tabs ?? []);
          return;
        case "ready": {
          // 待つ間に、利用者が Dialog を開いた・ほかのタブへ移ったかもしれないので、今の様子で決める
          if (!raiseShown(label)) putOff = true;
          return;
        }
        case "workspace":
          deps.openSwitcher("ws");
          return;
        case "tab":
          deps.openSwitcher("tab");
          return;
        case "newTab":
          deps.newTab();
          return;
      }
    });
    if (disposed) off();
    else offs.push(off);
  });

  return {
    holder,
    /** タブ（種類の違う Pane を並べた Tab なら、並べている中身のどれか）が Detached Window にあるか */
    isDetached: (tab: TabRef): boolean => windowOf(tab) !== undefined,
    detach,
    detachNew,
    restore,
    attach,
    toggle,
    reveal,
    /**
     * Main Window でリーダーを閉じたときに呼ぶ。リーダーの途中に Detached Window を前に出すのを見送っていれば、今の様子で決め直す（1 回だけ）。
     * 決め直さないと、打った字が、案内しか無い Main Window のペインで消える
     */
    leaderLeft(): void {
      const again = putOff;
      putOff = false;
      if (again) raiseShown();
    },
    /**
     * Main Window からキーが離れたとき、利用者がリーダーの途中なら呼ぶ。直前に Detached Window を前に出すよう頼んでいて、前に出るまでの間に
     * リーダーに入ったのなら、Main Window を前に戻して true（リーダーを続けてよい）。利用者がほかの Window へ移ったのなら false
     */
    takeBack(): boolean {
      if (Date.now() - raisedAt > RAISE_MS) return false;
      raisedAt = -Infinity;
      putOff = true;
      os.focusMain().catch(() => {});
      return true;
    },
    /** 今出しているタブ（無ければ undefined） */
    shown: deps.shown,
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { createRoot } = await import("solid-js");

  const BROWSER: TabRef = { kind: "browser", id: "b1" };
  const TERM: TabRef = { kind: "term", target: "@local", ws: "1", title: "t" };

  function setup(
    held: Record<string, string>,
    connected = true,
    pageReady: () => Promise<boolean> = async () => true,
    members: (t: TabRef) => TabRef[] = (t) => [t],
    fails?: TabRef["kind"],
  ) {
    const calls: string[] = [];
    const cannot: string[] = [];
    const os: DetachOs = {
      detach: async (t, into) => {
        calls.push(`detach ${t.kind}${into ? ` into ${into}` : ""}`);
        if (t.kind === fails) throw new Error("no page");
        return into ?? "detached-9";
      },
      attach: async (t) => void calls.push(`attach ${t.kind}`),
      closePage: async (t) => void calls.push(`page ${t.id}`),
      focusWindow: async (l) => void calls.push(`focus ${l}`),
      focusMain: async () => {},
      onRequest: async () => () => {},
    };
    const d = createRoot(() =>
      createDetach({
        os,
        holder: (t) => held[t.kind],
        members,
        tabs: () => [],
        closeTabs: () => {},
        tabOf: () => undefined,
        activeIn: () => undefined,
        shown: () => undefined,
        connected: () => connected,
        activate: () => {},
        openSwitcher: () => {},
        newTab: () => {},
        keyInPane: () => true,
        report: () => {},
        cannot: (title) => void cannot.push(title),
        pageReady,
      }),
    );
    return { d, calls, cannot };
  }

  describe("タブを Detached Window へ移す・戻す（#614）", () => {
    it("Main Window にあるタブは移し、Detached Window にあるタブは戻す", () => {
      const { d, calls } = setup({ term: "detached-1" });
      d.toggle(BROWSER);
      d.toggle(TERM);
      expect(calls).toStrictEqual(["detach browser", "attach term"]);
    });

    it("つながっていないマシンのターミナルのタブは、移さずに理由を伝える", () => {
      const { d, calls, cannot } = setup({}, false);
      d.toggle(TERM);
      expect(calls).toStrictEqual([]);
      expect(cannot.length).toBe(1);
    });

    it("Detached Window にあるタブは、選ぶとその Window を前に出す。Main Window にあれば何もしない", () => {
      const { d, calls } = setup({ term: "detached-1" });
      expect(d.reveal(TERM)).toBe(true);
      expect(d.reveal(BROWSER)).toBe(false);
      expect(calls).toStrictEqual(["focus detached-1"]);
      expect(d.isDetached(TERM)).toBe(true);
      expect(d.isDetached(BROWSER)).toBe(false);
    });
  });

  describe("種類の違う Pane を並べた Tab を移す・戻す（#753）", () => {
    const DB: TabRef = {
      kind: "db",
      id: "d1",
      target: "@local",
      connection: "c",
    };
    const together = () => [TERM, DB, BROWSER];
    const settle = () => new Promise((r) => setTimeout(r, 0));

    it("最初の中身で作った Window に、残りも入れる。移せないことのあるブラウザのページから移す", async () => {
      const { d, calls } = setup({}, true, undefined, together);
      d.toggle(TERM);
      await settle();
      expect(calls).toStrictEqual([
        "detach browser",
        "detach term into detached-9",
        "detach db into detached-9",
      ]);
    });

    it("途中で移せなければ、移した分を戻す", async () => {
      const { d, calls } = setup({}, true, undefined, together, "db");
      d.toggle(TERM);
      await settle();
      expect(calls).toStrictEqual([
        "detach browser",
        "detach term into detached-9",
        "detach db into detached-9",
        "attach browser",
        "attach term",
      ]);
    });

    it("どれを選んでいても、全部を戻す", async () => {
      const all = {
        term: "detached-1",
        db: "detached-1",
        browser: "detached-1",
      };
      const { d, calls } = setup(all, true, undefined, together);
      d.toggle(DB);
      await settle();
      expect(calls).toStrictEqual([
        "attach term",
        "attach db",
        "attach browser",
      ]);
    });
  });

  describe("中身の一部だけが Detached Window にある Tab（マシンの接続を外した。#753）", () => {
    const together = () => [TERM, BROWSER];

    it("持たれていない中身を選んでいても、残りを戻す・Window を前に出す", async () => {
      const { d, calls } = setup(
        { browser: "detached-1" },
        true,
        undefined,
        together,
      );
      expect(d.isDetached(TERM)).toBe(true);
      expect(d.reveal(TERM)).toBe(true);
      d.toggle(TERM);
      await new Promise((r) => setTimeout(r, 0));
      expect(calls).toStrictEqual(["focus detached-1", "attach browser"]);
    });
  });

  describe("作ったばかりの Browser tab を Detached Window へ移す（#617）", () => {
    const NEW_TAB = { kind: "browser", id: "b2" } as const;

    it("ページができたという知らせを待ってから移す", async () => {
      let ready!: (ok: boolean) => void;
      const { d, calls } = setup(
        {},
        true,
        () => new Promise((r) => (ready = r)),
      );
      const done = d.detachNew(NEW_TAB);
      await Promise.resolve();
      expect(calls).toStrictEqual([]);
      ready(true);
      await done;
      expect(calls).toStrictEqual(["detach browser"]);
    });

    it("ページができなかった・待つ間にタブが閉じられたら、移さずに黙ってやめる", async () => {
      const { d, calls } = setup({}, true, async () => false);
      await d.detachNew(NEW_TAB);
      expect(calls).toStrictEqual([]);
    });
  });

  describe("次の起動で開き直したタブの Window を、前に出すか（#616）", () => {
    const key = refKey(BROWSER);
    const shown = (label = "") => `${key}\n${label}`;

    it("前に出さないと決めたタブは、出しているタブでも、その Window を前に出さない（答えるだけで、印は変えない）", () => {
      const quiet = new Set([key]);
      expect(
        windowToRaise(shown("detached-1"), shown(), quiet),
      ).toBeUndefined();
      expect(quiet.size).toBe(1);
    });

    it("d で移したとき（開き直しでない）は、今までどおり前に出す", () => {
      expect(windowToRaise(shown("detached-1"), shown(), new Set())).toBe(
        "detached-1",
      );
    });

    it("開き直したタブを、利用者があとで選んだときは前に出す", () => {
      const quiet = new Set([key]);
      expect(
        windowToRaise(shown("detached-1"), `${refKey(TERM)}\n`, quiet),
      ).toBe("detached-1");
    });

    it("開き直しは、native 側の「移す」を呼ぶ", async () => {
      const { d, calls } = setup({});
      await d.restore(BROWSER);
      expect(calls).toStrictEqual(["detach browser"]);
    });
  });
}
