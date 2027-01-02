// メインウィンドウの中で、キーの行き先を移す（表示用の状態）。
// - 今使っているペイン（ターミナル。内蔵ブラウザのタブを出していればそのページ、DB のタブなら SQL の入力欄）へ。
// - 内蔵ブラウザのページにキーがあるときに押したリーダー・Shortcut のあと、ページへ戻す。
// 向ける先の要素は、描いた部品（PaneGrid・UrlBar・FindBar）が渡す関数で受け取る。
import { createEffect, on, onCleanup, untrack, type Accessor } from "solid-js";

import type { Typeahead } from "../../features/workspaces/typeahead.ts";
import type { WorkspaceFocus } from "../../features/workspaces/rows.ts";
import type { Workspace } from "../../infrastructure/rpc/protocol.ts";
import type { WindowEls } from "./els.ts";
import { startPaneFocus } from "../modules/start_pane_focus.ts";
import { refocusAfterGone, type KeyPlace } from "./gone_tab_focus.ts";

/** 取っておいたキーを渡すために、移った先がキーを受けるのを待つ、いちばん長いフレームの数（約 1 秒） */
const REACH_FRAMES = 60;

/** createFocus が返す、キーの行き先を移す操作。 */
export type FocusUi = ReturnType<typeof createFocus>;

/** キーの行き先を移す操作を作る。向ける先の要素は、描いた部品が set…Focus で渡す。 */
export function createFocus(deps: {
  els: WindowEls;
  /** 内蔵ブラウザのタブを使うか（設定の [gui.browser] enabled） */
  browser: boolean;
  focus: Accessor<WorkspaceFocus | null>;
  /** いま居るワークスペースの id（無ければ null）。起動して最初に入ったときに、ターミナルにキーを向ける（#596） */
  currentId: Accessor<string | null>;
  workspaces: Accessor<Record<string, Workspace[]>>;
  /** 今のワークスペースで出しているブラウザのタブ（ターミナルのタブを出していれば undefined） */
  shownBrowserTab: Accessor<{ id: string } | undefined>;
  /** 出しているブラウザのタブが、新しいタブのページ（#238。子の webview は無く、検索欄を画面が描く）か */
  newTabShown: Accessor<boolean>;
  /** 今のワークスペースで出している DB のタブ（#347。出していなければ undefined） */
  shownDbTab: Accessor<unknown>;
  /** 今のワークスペースで出している空のタブ（出していなければ undefined） */
  shownEmptyTab: Accessor<unknown>;
  /** 空のワークスペース（#307）を選んでいて、タブが無いことを伝える画面を出しているか */
  emptyShown: Accessor<boolean>;
  resizeMode: Accessor<boolean>;
  /** リーダーに入っているか */
  inLeader: () => boolean;
  /** Workspace switcher を開いているか */
  switcherOpen: () => boolean;
  /** 移っている間に打たれたキー。ターミナルにキーを向け始めたときと、向け終えたときに知らせる */
  typeahead: Pick<Typeahead<unknown>, "focusing" | "waiting" | "focused">;
  /** 出しているタブを Detached Window に出していれば、その Window を前に出す */
  revealDetached: () => void;
}) {
  const { els, focus, workspaces, shownBrowserTab, resizeMode } = deps;
  // キーを向ける関数。描いた部品が渡す（無くなったら undefined）
  let focusActivePane: (() => void) | undefined;
  let focusFind: (() => void) | undefined;
  /** ブラウザのタブの id → URL バー（新しいタブのページなら検索欄）にキーを向ける関数 */
  const urlBars = new Map<string, () => void>();
  let focusEmpty: (() => void) | undefined;
  let focusProxy: (() => void) | undefined;

  /** 利用者のキー・ポインタの入力を見張る（起動の直後の自動のフォーカスを、入力で取り消すため）。返す関数でやめる。 */
  function watchUserInput(cb: () => void): () => void {
    window.addEventListener("keydown", cb, true);
    window.addEventListener("pointerdown", cb, true);
    return () => {
      window.removeEventListener("keydown", cb, true);
      window.removeEventListener("pointerdown", cb, true);
    };
  }

  /** focusWhenDrawn を呼んだ回数。後から呼ばれたら、前の呼び出しの待ちをやめるため */
  let turn = 0;
  /**
   * 描かれるのを待って向ける（待つ間に利用者が Workspace switcher を開いたら、やめる。キーを取ると閉じてしまう）。まず microtask で向け、キーが届かなかったら、2 フレーム後にもう一度向ける。それでも届かず、
   * 取っておいたキーがあれば、キーがほかへ移らない限り、REACH_FRAMES まで 1 フレームごとに向ける（エディタは、開くまでに少しかかる）。
   */
  function focusWhenDrawn(go: () => void, reached: () => boolean) {
    const mine = ++turn;
    const { typeahead } = deps;
    const done = () => typeahead.focused(reached());
    typeahead.focusing();
    queueMicrotask(() => {
      if (mine !== turn) return;
      go();
      if (reached()) return done();
      const retry = (left: number) => {
        if (mine !== turn) return;
        if (deps.switcherOpen()) return done();
        go();
        if (reached() || left === 0 || !typeahead.waiting()) return done();
        const at = document.activeElement;
        requestAnimationFrame(() => {
          const now = document.activeElement;
          // 待つ間に、キーがほかへ移った（人が名前の欄を押したなど）
          if (mine === turn && now !== at && now !== document.body) done();
          else retry(left - 1);
        });
      };
      requestAnimationFrame(() =>
        requestAnimationFrame(() => retry(REACH_FRAMES)),
      );
    });
  }

  /** 今使っている Pane（ターミナル・ブラウザのページ・DB の SQL の入力欄など）にキーを向ける。 */
  function focusTerminal() {
    // 空のワークスペース（#307）には、キーを向ける Pane が無い。タブが無いことを伝える画面に置く
    // （描かれるのを待つ。移った直後は、まだ画面が出ていない）
    if (untrack(deps.emptyShown)) {
      queueMicrotask(() => focusEmpty?.());
      return;
    }
    // ブラウザのページは、子の webview にキーを向ける。出るのを待つのも、向け直すのも page_views.ts がする
    if (untrack(shownBrowserTab) && !untrack(deps.newTabShown)) {
      // Tab を替えた直後は、Pane がまだ描かれていないので、描かれるのを待つ
      queueMicrotask(() => focusActivePane?.());
      return;
    }
    // 足した Pane が開くのを待つ（作ったばかりのワークスペースは、描かれるまでもう少しかかる。新しいタブのページは、
    // Dialog が閉じるのも待つ）
    const reached = () => {
      // 前の Tab の Pane に残っているキーは、まだ届いていないものとする
      const pane = document.activeElement?.closest(".pane[data-active]");
      return !!pane && !pane.hasAttribute("data-leaving");
    };
    focusWhenDrawn(() => focusActivePane?.(), reached);
  }

  /**
   * ページにキーがあるときにリーダーか Shortcut を押した（native 側がキーをこの画面に移してから届く）。そのときの画面のキーの行き先。
   * 押した操作が終わって（リーダーなら出て）も、キーの行き先がそのままなら、ページにキーを戻す
   */
  let pageReturn: Element | null | undefined;
  function returnToPageLater() {
    setTimeout(() =>
      requestAnimationFrame(() => {
        if (pageReturn === undefined || deps.inLeader()) return;
        const was = pageReturn;
        pageReturn = undefined;
        if (
          !untrack(shownBrowserTab) ||
          untrack(resizeMode) ||
          document.querySelector("dialog[open]")
        )
          return;
        // 押した操作がキーをほかへ向けた（名前の入力欄・サイドバーなど）ときは、戻さない
        if (document.activeElement !== was) return;
        focusTerminal();
      }),
    );
  }

  if (deps.browser) {
    // リサイズモードを出たら、ページにキーを戻す
    createEffect(
      on(resizeMode, (m, prev) => {
        if (prev && !m && untrack(shownBrowserTab)) focusTerminal();
      }),
    );
  }

  // 今のターミナルのタブがマシンの側で閉じられた（シェルで exit・Ctrl+D）ら、閉じたあとに出るタブにキーを向ける
  // （消えた欄が持っていたキーが body に落ちたままにしない。gone_tab_focus.ts）。
  // キーが最後に入ったのがターミナルの欄か（欄が消えても focusin は来ないので、body に落ちてもこれが残る）。
  // 内蔵ブラウザのページ（子の webview）に移ると、この画面の window に blur が来る
  const inTerminal = (el: Element) => !!el.closest("[data-program]");
  let keyInTerminal = false;
  const onFocusIn = (e: FocusEvent) => {
    keyInTerminal = e.target instanceof Element && inTerminal(e.target);
  };
  const onBlur = () => (keyInTerminal = false);
  document.addEventListener("focusin", onFocusIn);
  window.addEventListener("blur", onBlur);
  onCleanup(() => {
    document.removeEventListener("focusin", onFocusIn);
    window.removeEventListener("blur", onBlur);
  });
  createEffect(
    on(
      focus,
      (next, prev) => {
        const keyPlace = (): KeyPlace => {
          if (document.querySelector("dialog[open]")) return "other";
          const a = document.activeElement;
          if (!a || a === document.body)
            return keyInTerminal ? "terminal" : "other";
          return inTerminal(a) ? "terminal" : "other";
        };
        const alive = (f: WorkspaceFocus) =>
          !!untrack(workspaces)[f.target]?.some((w) => w.id === f.id);
        if (refocusAfterGone(prev, next, alive, keyPlace())) focusTerminal();
      },
      { defer: true },
    ),
  );

  // 起動した直後、最初にワークスペースに入ったときの 1 回だけ、そのワークスペースのターミナルにキーを向ける（#596）。
  // ターミナルが開く（term.open）まで 1 フレームごとに試し、利用者が先に押した・打ったら、あとから横取りしない
  let startTermFocusDone = false;
  let stopStartTermFocus: (() => void) | undefined;
  createEffect(
    on(deps.currentId, (id) => {
      if (id === null || startTermFocusDone) return;
      startTermFocusDone = true;
      stopStartTermFocus = startPaneFocus({
        nextFrame: (cb) => {
          const h = requestAnimationFrame(cb);
          return () => cancelAnimationFrame(h);
        },
        onUserInput: watchUserInput,
        tryFocus: () => {
          // キーが body にある（誰も向けていない）あいだだけ向ける。マシンにつながる前に、利用者が Workspace switcher を開いた・
          // ほかの自動のフォーカスが先に向けたなら、取り返さない
          const a = document.activeElement;
          if (a && a !== document.body) return "done";
          // ブラウザのタブ・DB のタブ・空のタブ・空のワークスペースは、focusTerminal が向け先を決める（待ちも持つ）
          if (
            untrack(shownBrowserTab) ||
            untrack(deps.shownDbTab) ||
            untrack(deps.shownEmptyTab) ||
            untrack(deps.emptyShown)
          ) {
            focusTerminal();
            return "done";
          }
          focusActivePane?.();
          return els.main?.contains(document.activeElement) ? "done" : "retry";
        },
      });
    }),
  );
  onCleanup(() => stopStartTermFocus?.());

  /** キーがペインにあるか（どこにも無いときも含む）。Dialog・リーダー・リサイズモード・サイドバーなどを使っていれば false */
  function keyInPane(): boolean {
    if (
      deps.inLeader() ||
      untrack(resizeMode) ||
      document.querySelector("dialog[open]")
    )
      return false;
    const at = document.activeElement;
    return !at || at === document.body || !!els.main?.contains(at);
  }

  return {
    focusTerminal,
    keyInPane,
    /**
     * 利用者がペインを押した・キーをペインに戻したときに呼ぶ。そのタブを Detached Window に出していれば、この Window のペインには案内しか
     * 無く、打った字が消えるので、その Window を前に出してキーを渡す
     */
    passToDetached: deps.revealDetached,
    /** ページから押したときに覚えた「キーを戻す先」を捨てる（押した操作がキーをほかへ向けるとき） */
    forgetPageReturn() {
      pageReturn = undefined;
    },
    /** ページにキーがあるときに押された。まだ覚えていなければ、今の画面のキーの行き先を「戻す先」として覚える */
    markPageReturn() {
      if (pageReturn === undefined) pageReturn = document.activeElement;
    },
    /** 「キーを戻す先」を覚えているか */
    hasPageReturn: () => pageReturn !== undefined,
    returnToPageLater,
    /** 今使っている Pane にキーを向ける関数を受け取る（PaneGrid） */
    setPaneFocus(f: () => void) {
      focusActivePane = f;
    },
    /** ページ内検索の欄の入力欄にキーを向ける関数を受け取る（FindBar） */
    setFindFocus(f: () => void) {
      focusFind = f;
    },
    /** 空のワークスペースの画面にキーを向ける関数を受け取る（EmptyWorkspace。消えるときは undefined） */
    setEmptyFocus(f: (() => void) | undefined) {
      focusEmpty = f;
    },
    /** プロキシのパネル（#409）にキーを向ける関数を受け取る（ProxyPanel。消えるときは undefined） */
    setProxyFocus(f: (() => void) | undefined) {
      focusProxy = f;
    },
    /** プロキシのパネルにキーを向ける（開いた直後は、まだ描かれていないので、描かれるのを待つ） */
    focusProxyPanel() {
      queueMicrotask(() => {
        if (focusProxy) focusProxy();
        else requestAnimationFrame(() => focusProxy?.());
      });
    },
    /** ブラウザのタブ id の URL バー（新しいタブのページなら検索欄）にキーを向ける関数を受け取る（BrowserApp。消えるときは undefined） */
    setUrlBarFocus(id: string, f: (() => void) | undefined) {
      if (f) urlBars.set(id, f);
      else urlBars.delete(id);
    },
    focusFind: () => focusFind?.(),
    /** キーを向けているブラウザのタブの URL バーにキーを向ける */
    focusUrlBar() {
      const t = untrack(shownBrowserTab);
      if (t) urlBars.get(t.id)?.();
    },
  };
}
