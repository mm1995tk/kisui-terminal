// GUI のワークスペースを閉じる操作。人には先に聞き（askCloseWorkspace）、CLI の `kisui workspace close` は聞かない（closeWorkspaceNow）。
// どれも、閉じる所は closeWorkspaceNow。タブだけを閉じる操作は tabs/closing.ts。
// 画面にも Tauri にも触らない。
import { batch, createEffect, createSignal, untrack } from "solid-js";

import { T } from "../../i18n/index.ts";
import type { PageTabs } from "../apps/pageTabs.ts";
import type { AppStates } from "../apps/states.ts";
import type { ReportProblem } from "../problem.ts";
import {
  closeRefusal,
  type CloseForce,
  type CloseRefusal,
} from "../sessions/closing.ts";
import type { Sessions } from "../sessions/controller.ts";
import {
  CLOSE_CHECK_MS,
  heldIn,
  worstOf,
  type AskPlace,
  type CloseAsk,
} from "./closeAsk.ts";
import {
  browserKey,
  displayName,
  dropTerm,
  gwsOfTerm,
  refKey,
  removeGws,
  removePage,
  termsOf,
  type Gws,
  type GwsState,
} from "./model.ts";
import { rowNear, type Row } from "./rows.ts";
import type { ShownPages } from "./shownPages.ts";

/**
 * 閉じてよいかを人に聞いた中身（TabRef の key）。閉じるのはこれだけ。聞いてから閉じ終えるまでに、別のワークスペースから移ってきた・足された中身は
 * 入っていないので、閉じる前に聞き直す。聞いた中身でも、出ていったものは外す（戻ってきたら、増えたものとして聞き直す）
 */
type Agreed = ReadonlySet<string>;
const contentsOf = (g: Gws): Agreed => new Set(g.tabs.map(refKey));
/** agreed（省くと、今の中身）のうち、今もワークスペース g にあるもの。 */
const stillIn = (g: Gws, agreed = contentsOf(g)): Set<string> =>
  new Set([...contentsOf(g)].filter((key) => agreed.has(key)));

/** ワークスペースを閉じる操作を作る。Solid の所有者の中で呼ぶ。 */
export function createWorkspaceClosing(deps: {
  sessions: Pick<Sessions, "sessions" | "states">;
  gws: () => GwsState;
  setGws: (next: GwsState | ((g: GwsState) => GwsState)) => void;
  /** いま居るワークスペースの id */
  currentId: () => string | null;
  setCurrentId: (id: string | null) => void;
  /** サイドバーの行（閉じたあとに移る隣を決める） */
  rows: () => readonly Row[];
  pageTabs: Pick<PageTabs, "close">;
  shownPages: Pick<ShownPages, "drop">;
  /** Tab に置いた App の知らせ（閉じると失うもの） */
  appStates: Pick<AppStates, "lossOf">;
  setFocusError: ReportProblem;
  focusTerminal: () => void;
}) {
  const { gws, setGws, currentId, setCurrentId, rows } = deps;
  const { pageTabs, shownPages, setFocusError, focusTerminal } = deps;
  const { sessions, states } = deps.sessions;

  /** 中のタブを閉じている途中のワークスペースの id（空の画面を出さない。currentEmpty） */
  const [closing, setClosing] = createSignal<ReadonlySet<string>>(new Set());

  // 閉じてよいかを聞いているワークスペースと、聞いた中身
  const [confirmClose, setConfirmClose] = createSignal<
    (CloseAsk & { agreed: Agreed }) | null
  >(null);
  /** 聞いた回数。失うものを調べている間に、聞くのをやめた・別のものを聞いたら、前の分は捨てる */
  let asks = 0;
  // 聞いているワークスペースが、ほかの理由で無くなったら、聞くのをやめる
  createEffect(() => {
    const c = confirmClose();
    if (!c || gws().list.some((g) => g.id === c.gws)) return;
    cancelClose();
    // 帯の中の問いに向いていたキーを、ペインに戻す
    if (c.place === "sidebar") focusTerminal();
  });
  /** 聞くのをやめる。 */
  function cancelClose() {
    asks++;
    setConfirmClose(null);
  }

  /**
   * ワークスペースを閉じてよいかを place で聞く（帯の ✕・Workspace switcher の x・Command workspace.close）。中に Pane が 1 つでもあれば
   * 聞き、Pane が 1 つも無い（タブが無い・空のタブだけの）ワークスペースは聞かずに閉じる。1 回で済むように、動いているプログラムと保存していないものを先に調べて、
   * 何を失うかも一緒に聞く。答えは answerClose。
   */
  async function askCloseWorkspace(gid: string, place: AskPlace = "dialog") {
    const g = untrack(gws).list.find((x) => x.id === gid);
    if (!g) return;
    cancelClose();
    const agreed = contentsOf(g);
    if (g.tabs.every((r) => r.kind === "empty")) {
      await closeWorkspace(gid, false, place);
      return;
    }
    const turn = asks;
    const checks = termsOf(g).flatMap((r) =>
      states()[r.target]?.kind === "connected"
        ? [sessions()[r.target]!.closeCheck(r.ws)]
        : [],
    );
    let timer: ReturnType<typeof setTimeout> | undefined;
    const lost = worstOf(
      await Promise.race([
        Promise.all(checks),
        new Promise<never[]>((done) => {
          timer = setTimeout(() => done([]), CLOSE_CHECK_MS);
        }),
      ]),
    );
    clearTimeout(timer);
    if (turn !== asks || !untrack(gws).list.some((x) => x.id === gid)) return;
    const held = heldIn(g.tabs, deps.appStates);
    setConfirmClose({
      place,
      gws: gid,
      name: displayName(g),
      loss: lost ?? held,
      agreed,
    });
  }

  /** 閉じてよいかの問い（confirmClose）に答えた。確かめたこと（loss）までは、終わらせて閉じる。 */
  function answerClose(yes: boolean) {
    const c = untrack(confirmClose);
    cancelClose();
    if (!c) return;
    // 帯の中の問いに向いていたキーを、ペインに戻す（ほかの所は、出している画面が戻す）
    if (c.place === "sidebar") focusTerminal();
    if (yes)
      void closeWorkspace(
        c.gws,
        c.loss === "running" || c.loss === "unsaved" ? c.loss : false,
        c.place,
        c.agreed,
      );
  }

  /**
   * GUI のワークスペースを閉じる：中のターミナルのタブ（マシンのワークスペース）のターミナルを全部終わらせ、ブラウザのタブも閉じる。人には先に聞く（askCloseWorkspace）。
   * 聞いていないこと（プログラムが動いている・保存していない App がある）で断られたら、place で聞き直す（force は、聞いたこと。残りのタブは答えの後に続ける）。
   * agreed（省くと、今の中身）に無い中身が増えていたら、前の答えでは閉じずに、失うものを調べ直して聞き直す。
   * マシンにつながっていないタブは、閉じられないので記録から外すだけ（マシンのワークスペースは残り、つながったらまた新しいワークスペースになる）。
   * 中のタブを全部閉じたら、ワークスペースを並びから外す（タブを閉じるだけではワークスペースは残るので。空のワークスペースもこれで閉じる。#307）。
   * 今いるワークスペースを閉じたら、サイドバーの 1 列で隣のワークスペース（マシンが違ってもよい）に移る。
   */
  async function closeWorkspace(
    gid: string,
    force: CloseForce = false,
    place: AskPlace = "dialog",
    agreed?: Agreed,
  ) {
    const g = untrack(gws).list.find((x) => x.id === gid);
    if (!g) return;
    const sure = stillIn(g, agreed);
    setFocusError(null);
    try {
      const done = await closeWorkspaceNow(gid, force, sure);
      if (done === "changed") await askCloseWorkspace(gid, place);
      else if (done === "running" || done === "unsaved") {
        const now = untrack(gws).list.find((x) => x.id === gid);
        if (!now) return;
        setConfirmClose({
          place,
          gws: gid,
          name: displayName(g),
          loss: done,
          // 閉じ終えた・出ていったものは、この問いには入らない
          agreed: stillIn(now, sure),
        });
      }
    } catch (e) {
      setFocusError({
        title: T("err.workspace.close", { name: displayName(g) }),
        error: e instanceof Error ? e.message : String(e),
      });
    }
  }

  /**
   * ワークスペース gid を、人に聞かずに閉じる。閉じる手順の本体で、closeWorkspace（帯の ✕・Command workspace.close）と
   * CLI の `kisui workspace close`（#512）が使う。force で確かめていないことがあれば、閉じずに、その理由を返す（Dialog を出すかは
   * 呼ぶ側が決める）。ほかの失敗は投げる。ワークスペースがもう無ければ "gone"。
   * 閉じるのは、agreed（省くと、今の中身）のうち、閉じる時にもこのワークスペースにあるものだけ。それ以外の中身が増えていたら、そこで止めて
   * "changed" を返す（ワークスペースは残す）。返事を待つ間にも増える・出ていくので、終わらせるたびに確かめる。閉じずに飛ばしたものは
   * sure から外す（後で戻ってきたのに気づかないと、動いているターミナルを残したまま、ワークスペースだけを外してしまう）。
   */
  async function closeWorkspaceNow(
    gid: string,
    force: CloseForce,
    agreed?: Agreed,
  ): Promise<"closed" | CloseRefusal | "gone" | "changed"> {
    const now = () => untrack(gws).list.find((x) => x.id === gid);
    const g = now();
    if (!g) return "gone";
    const sure = stillIn(g, agreed);
    const grown = () => now()?.tabs.some((r) => !sure.has(refKey(r))) ?? false;
    const wasCurrent = untrack(currentId) === gid;
    // 中のタブを閉じている間は、タブが無くなっても「タブがありません」の画面を出さない（閉じ終えたら隣へ移るので）
    setClosing((c) => new Set(c).add(gid));
    try {
      try {
        for (const r of termsOf(g)) {
          if (grown()) return "changed";
          // 待つ間に、ほかのワークスペースへ移った・もう閉じた
          if (gwsOfTerm(untrack(gws), r.target, r.ws)?.id !== gid) {
            sure.delete(refKey(r));
            continue;
          }
          const s = sessions()[r.target];
          if (!s || states()[r.target]?.kind !== "connected") {
            setGws(dropTerm(untrack(gws), r.target, r.ws));
            continue;
          }
          await s.closeWorkspace(r.ws, force);
          // 一覧から消えた知らせが遅れても、途中で止めて続けるときに、もう一度閉じようとしないように、先に記録から外す
          setGws((x) => dropTerm(x, r.target, r.ws));
        }
        if (grown()) return "changed";
        // ブラウザのタブも閉じる（ターミナルのタブが全部閉じたあとに）
        for (const r of now()?.tabs ?? [])
          if (r.kind === "browser") dropBrowserTab(r.id);
        // 最後に、ワークスペースそのものを並びから外す（記録からも消えるので、再起動しても戻らない）。
        // 今いるワークスペースなら、同じ書き換えの中で隣へ移る（今のワークスペースが無い間を作らない）
        const next = rowNear(untrack(gws).list, untrack(rows), gid);
        batch(() => {
          setGws((x) => removeGws(x, gid));
          if (untrack(currentId) === gid) setCurrentId(next?.gws ?? null);
        });
      } catch (e) {
        const refused = closeRefusal(e, force);
        if (refused) return refused;
        throw e;
      }
    } finally {
      // 閉じ終えた・断られた・失敗した（Dialog で続けるときは、また閉じ始める）
      setClosing((c) => {
        const n = new Set(c);
        n.delete(gid);
        return n;
      });
    }
    if (wasCurrent) focusTerminal();
    return "closed";
  }

  /** ブラウザのタブを、ページも記録もまとめて閉じる（出すタブの移り先は決めない）。 */
  function dropBrowserTab(id: string) {
    pageTabs.close(id);
    shownPages.drop(id);
    setGws((x) => removePage(x, browserKey(id)));
  }

  return {
    /** 中のタブを閉じている途中のワークスペースか */
    isClosing: (gid: string) => closing().has(gid),
    ops: {
      /** 閉じてよいかを聞いているワークスペース（無ければ null） */
      confirmClose,
      cancelClose,
      askCloseWorkspace,
      answerClose,
      closeWorkspace,
      closeWorkspaceNow,
      dropBrowserTab,
    },
  };
}
