// タブを Detached Window（タブを 1 つ表示する別の Window。#606）へ移す・戻す、利用者に見える操作（#614）。
// 設計は docs/design の Detached Window の設計。タブの種類ごとの中身（Browser tab のページ・Terminal tab の中継・Database tab の中継）は
// 土台（#608・#609・#611）が持ち、ここはそれを 1 つの操作にまとめる：
// - 移す・戻すを、同じ 1 つの操作で行き来する（toggle）。
// - Main Window でタブを選んだとき、そのタブが Detached Window にあれば、その Window を前に出す（いつ出すかは raise_detached.ts）。
// - Detached Window の画面からの頼み（タブを戻す・ワークスペースやタブを切り替える）を、Main Window で行う。
// - 1 つの Tab に、種類やマシンの違う Pane を並べているとき（#753）は、並べた中身を全部、1 つの Window へ移す・戻す。native 側の命令は中身
//   1 つずつなので、最初の中身で作った Window に、残りを足していく。途中で移せなければ、移した分を戻す。
// 画面にも Tauri にも触らない。native 側とのやりとりは受け取った DetachOs で行い、本物は infrastructure/tauri/detach.ts にある。
import { T } from "../../i18n/index.ts";
import {
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  untrack,
} from "solid-js";

import type { SwitcherStart } from "../commands/run.ts";
import type { Problem } from "../problem.ts";
import { refKey, type BrowserRef, type TabRef } from "./model.ts";
import { createRaiseDetached, type RaiseOs } from "./raise_detached.ts";
import type { SavedTab } from "./restore_detached.ts";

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
export interface DetachOs extends RaiseOs {
  /**
   * タブを、新しい Detached Window（into があれば、その Window）へ移し、その Window のラベルを返す。できなければ（ページがまだ無い
   * Browser tab など）理由を付けて失敗する。
   */
  detach(tab: TabRef, into?: string): Promise<string>;
  /** タブを Main Window へ戻す（Detached Window は、持っているタブが無くなったら閉じる）。 */
  attach(tab: TabRef): Promise<void>;
  /** Browser tab のページ（子の webview）を閉じ、持っている Detached Window からも外す。もう無ければ何もしない。 */
  closePage(tab: BrowserRef): Promise<void>;
  /** Detached Window の画面の頼み。 */
  onRequest(h: (e: DetachedAskEvent) => void): Promise<Off>;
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

  const raising = createRaiseDetached({
    os,
    holder,
    windowOf,
    shown: deps.shown,
    keyInPane: deps.keyInPane,
  });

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

  /** タブ tab を、次の起動で Detached Window に開き直す（#616）。その Window を前に出すかは、raising が決める。できなければ失敗する。 */
  const restore = (tab: TabRef): Promise<void> =>
    raising.restoring(
      untrack(() => deps.members(tab)),
      () => move(tab),
    );

  /** 移す・戻す（同じ操作で行き来する）。Detached Window にあれば戻し、Main Window にあれば移す。 */
  function toggle(tab: TabRef): void {
    if (untrack(() => windowOf(tab)) !== undefined) attach(tab);
    else detach(tab);
  }

  /**
   * Detached Window（label）の画面の頼みで、その Tab を Main Window へ戻し、出す。その画面でキーを向けていた中身に、続けてキーを向ける。
   *
   * Main Window でもう出している Tab なら、戻す前に、向ける中身を決めておく。ページは、戻って見えたときに、自分が向ける中身なら、自分に
   * キーを向ける（page_views.ts）。前に選んでいたページのまま戻すと、あとでターミナルを選んでも、キーはページに残る
   * （画面の中の要素を選んでも、OS はページの webview からキーを移さない）
   */
  async function returnFrom(label: string): Promise<void> {
    const tab = untrack(() => deps.activeIn(label) ?? deps.tabOf(label));
    if (!tab) return;
    const shown = untrack(deps.shown);
    const here = untrack(() => deps.members(tab)).some(
      (r) => shown && refKey(r) === refKey(shown),
    );
    await raising.returning(label, async () => {
      if (here) deps.activate(tab);
      await moveBack(tab);
    });
    deps.activate(tab);
  }

  // 閉じようとしている Window が持っていたタブのうち、まだ記録にあるもの。記録から無くなったら、Window から外す。つながっていない
  // マシンのターミナルのタブは、閉じても記録から外れるだけで、中継（TermRelay）は Window から外さない。確認の Dialog で「終わらせて閉じる」を
  // 押したあとも、ここで外れる。ページは、外すと Main Window に残るので、閉じる：タブの記録に合わせてページを閉じる側（page_views.ts）は、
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
        case "ready":
          raising.ready(label);
          return;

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
    reveal: raising.reveal,
    leaderLeft: raising.leaderLeft,
    takeBack: raising.takeBack,
    /** 今出しているタブ（無ければ undefined） */
    shown: deps.shown,
  };
}

if (import.meta.vitest) {
  const { describe, expect, it, onTestFinished } = import.meta.vitest;
  const { createRoot } = await import("solid-js");

  const TERM: TabRef = { kind: "term", target: "dev", ws: "1", title: "" };
  const TERM2: TabRef = { kind: "term", target: "dev", ws: "2", title: "" };
  const DB: TabRef = { kind: "db", id: "d1", target: "dev", connection: "c" };
  const PAGE: TabRef = { kind: "browser", id: "b1" };
  const OTHER: TabRef = { kind: "browser", id: "b2" };
  /** calls に書くタブの名前 */
  const nameOf = (t: TabRef) => (t.kind === "term" ? `term${t.ws}` : t.id);

  /** native 側の代わりにつないで作る。calls は、native 側と画面に頼んだこと（頼んだ順） */
  function setup({
    held: heldAtFirst = [],
    together = [],
    ...o
  }: {
    /** detached-1 が持つタブ */
    held?: TabRef[];
    /** 1 つの Tab に並べている中身 */
    together?: TabRef[];
    /** 移せないタブ */
    fails?: TabRef;
    /** Main Window で出しているタブ */
    shown?: TabRef;
    /** detached-1 の画面で、キーを向けている中身 */
    active?: TabRef;
    offline?: boolean;
    pageReady?: () => Promise<boolean>;
    keyInPane?: boolean;
  } = {}) {
    const calls: string[] = [];
    const [held, setHeld] = createSignal<ReadonlyMap<TabRef, string>>(
      new Map(heldAtFirst.map((t) => [t, "detached-1"])),
    );
    const [shown, setShown] = createSignal(o.shown);
    const [record, setRecord] = createSignal<readonly TabRef[]>([]);
    let request!: (e: DetachedAskEvent) => void;
    const { d, dispose } = createRoot((dispose) => {
      onTestFinished(dispose);
      const d = createDetach({
        os: {
          detach: async (t, into) => {
            calls.push(`detach ${nameOf(t)}${into ? ` into ${into}` : ""}`);
            if (t === o.fails) throw new Error("no page");
            const label = into ?? "detached-9";
            setHeld((m) => new Map(m).set(t, label));
            return label;
          },
          attach: async (t) => {
            calls.push(`attach ${nameOf(t)}`);
            setHeld((m) => new Map([...m].filter(([r]) => r !== t)));
          },
          closePage: async (t) => void calls.push(`page ${t.id}`),
          focusWindow: async (l) => void calls.push(`focus ${l}`),
          focusMain: async () => void calls.push("main"),
          onRequest: async (h) => {
            request = h;
            return () => void calls.push("off");
          },
        },
        holder: (t) => held().get(t),
        members: (t) => (together.includes(t) ? together : [t]),
        tabs: record,
        closeTabs: (refs) =>
          void calls.push(`close ${refs.map(nameOf).join(" ")}`),
        tabOf: () => [...held().keys()][0],
        activeIn: () => o.active,
        shown,
        connected: () => !o.offline,
        activate: (t) => {
          calls.push(`activate ${nameOf(t)}`);
          setShown(t);
        },
        openSwitcher: (start) => void calls.push(`switcher ${start}`),
        newTab: () => void calls.push("new tab"),
        keyInPane: () => o.keyInPane ?? true,
        report: () => void calls.push("report"),
        cannot: () => void calls.push("cannot"),
        pageReady: o.pageReady ?? (async () => true),
      });
      return { d, dispose };
    });
    /** Detached Window detached-1 の画面が頼む */
    const ask = async (e: Omit<DetachedAskEvent, "label">) => {
      request({ label: "detached-1", ...e });
      await settle();
    };
    return { d, calls, ask, setRecord, dispose };
  }
  const settle = () => new Promise((r) => setImmediate(r));

  describe("移す・戻す（#614）", () => {
    it.each<[string, Parameters<typeof setup>[0], TabRef, string[]]>([
      ["Main Window にあるタブは移す", {}, PAGE, ["detach b1"]],
      [
        "Detached Window にあるタブは戻す",
        { held: [TERM] },
        TERM,
        ["attach term1"],
      ],
      [
        "つながっていないマシンのターミナルのタブは、移さずに理由を伝える",
        { offline: true },
        TERM,
        ["cannot"],
      ],
      // 1 つの Tab に並べた中身（#753）。移せないことのあるブラウザのページから移す
      [
        "並べた Tab は、最初の中身で作った Window に、残りも入れる",
        { together: [TERM, DB, PAGE] },
        TERM,
        [
          "detach b1",
          "detach term1 into detached-9",
          "detach d1 into detached-9",
        ],
      ],
      [
        "途中で移せなければ、移した分を戻して理由を伝える",
        { together: [TERM, DB, PAGE], fails: DB },
        TERM,
        [
          "detach b1",
          "detach term1 into detached-9",
          "detach d1 into detached-9",
          "attach b1",
          "attach term1",
          "report",
        ],
      ],
      [
        "並べた Tab のどれを選んでいても、全部を戻す",
        { together: [TERM, DB, PAGE], held: [TERM, DB, PAGE] },
        DB,
        ["attach term1", "attach d1", "attach b1"],
      ],
      [
        "一部だけが Detached Window にある（マシンの接続を外した）ときは、持たれていない中身を選んでいても、残りを戻す",
        { together: [TERM, PAGE], held: [PAGE] },
        TERM,
        ["attach b1"],
      ],
    ])("%s", async (_, opts, tab, calls) => {
      const x = setup(opts);
      x.d.toggle(tab);
      await settle();
      expect(x.calls).toStrictEqual(calls);
    });

    it("Detached Window にあるタブは、選ぶとその Window を前に出す。並べた中身の一部だけでも同じ。Main Window にあれば何もしない", () => {
      const { d, calls } = setup({ together: [TERM, PAGE], held: [PAGE] });
      for (const t of [PAGE, TERM]) {
        expect(d.isDetached(t)).toBe(true);
        expect(d.reveal(t)).toBe(true);
      }
      expect(d.isDetached(DB)).toBe(false);
      expect(d.reveal(DB)).toBe(false);
      expect(calls).toStrictEqual(Array(2).fill("focus detached-1"));
    });

    it("次の起動で開き直すとき、利用者がペインのほかを使っていれば、その Window を前に出さない（#616）", async () => {
      const { d, calls } = setup({ shown: PAGE, keyInPane: false });
      await d.restore(PAGE);
      expect(calls).toStrictEqual(["detach b1"]);
    });

    it("作ったばかりの Browser tab は、ページができたという知らせを待ってから移す。できなければ、黙ってやめる（#617）", async () => {
      for (const ok of [true, false]) {
        let ready!: (ok: boolean) => void;
        const { d, calls } = setup({
          pageReady: () => new Promise((r) => (ready = r)),
        });
        const done = d.detachNew(PAGE);
        await settle();
        expect(calls).toStrictEqual([]);
        ready(ok);
        await done;
        expect(calls).toStrictEqual(ok ? ["detach b1"] : []);
      }
    });
  });

  describe("Detached Window の画面の頼み", () => {
    // ページは、戻ったときに自分が向ける中身なら、自分にキーを向ける。出している Tab なら、戻す前に、向ける中身を決めておく
    const mixed = { together: [TERM, PAGE], held: [TERM, PAGE] };
    it.each<[string, TabRef, TabRef | undefined, string[]]>([
      [
        "ページを使っていたら、ページにキーを向けて戻す",
        PAGE,
        PAGE,
        ["activate b1", "attach term1", "attach b1", "activate b1"],
      ],
      [
        "Main Window ではページを選んでいても、ターミナルを使っていたら、ページが戻る前にターミナルを選ぶ。Window は前に出さない",
        PAGE,
        TERM,
        ["activate term1", "attach term1", "attach b1", "activate term1"],
      ],
      [
        "Main Window でほかの Tab を出していたら、戻し終えてから出す",
        OTHER,
        PAGE,
        ["attach term1", "attach b1", "activate b1"],
      ],
      [
        "使っていた中身が分からなければ、Window が持つ最初のタブを出す",
        OTHER,
        undefined,
        ["attach term1", "attach b1", "activate term1"],
      ],
    ])(
      "ターミナルとページを並べた Tab を戻す：%s",
      async (_, shown, active, calls) => {
        const x = setup({ ...mixed, shown, ...(active ? { active } : {}) });
        await settle();
        x.calls.length = 0;
        await x.ask({ op: "attach" });
        expect(x.calls).toStrictEqual(calls);
      },
    );

    const close: Omit<DetachedAskEvent, "label"> = {
      op: "close",
      tabs: [
        { kind: "term", machine: "dev", workspace: "1" },
        { kind: "term", machine: "dev", workspace: "2" },
        { kind: "browser", id: "b1" },
      ],
    };

    it("閉じる：native 側の並びのタブを全部閉じ、記録から無くなったものから、Window から外す（#753）", async () => {
      const { calls, ask, setRecord } = setup();
      setRecord([TERM, TERM2, PAGE]);
      await settle();
      await ask(close);
      expect(calls.splice(0)).toStrictEqual(["close term1 term2 b1"]);
      // 確認の Dialog で答えるまで、残るものがある
      setRecord([TERM2, PAGE]);
      expect(calls.splice(0)).toStrictEqual(["attach term1"]);
      setRecord([]);
      expect(calls).toStrictEqual(["attach term2", "page b1"]);
    });

    it("閉じる：もう記録に無いタブは、Window から外し、ページは native 側に閉じさせる（接続が切れている間に閉じた・画面を読み込み直した）", async () => {
      const { calls, ask } = setup();
      await settle();
      await ask(close);
      expect(calls).toStrictEqual(["attach term1", "attach term2", "page b1"]);
    });

    it("ワークスペース・タブを切り替える・空のタブを作るのは、Main Window でする", async () => {
      const { calls, ask } = setup();
      await settle();
      for (const op of ["workspace", "tab", "newTab"] as const)
        await ask({ op });
      expect(calls).toStrictEqual(["switcher ws", "switcher tab", "new tab"]);
    });

    it("画面を片付けたら、聞くのをやめる。聞き始めるのを待つ間に片付けても同じ", async () => {
      for (const early of [true, false]) {
        const { calls, dispose } = setup();
        if (!early) await settle();
        dispose();
        await settle();
        expect(calls).toStrictEqual(["off"]);
      }
    });

    it("開き直した Window がキーを受けられるようになったら（ready）、キーがペインにあれば前に出す", async () => {
      const { calls, ask } = setup({ held: [PAGE], shown: PAGE });
      await settle();
      calls.length = 0;
      await ask({ op: "ready" });
      expect(calls).toStrictEqual(["focus detached-1"]);
    });
  });
}
