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
import { heldIn, worstOf, type AskPlace, type CloseAsk } from "./closeAsk.ts";
import {
  createCloseConsents,
  inWorkspace,
  type CloseConsent,
  type Losses,
} from "./closeConsent.ts";
import { dropTab } from "./membership.ts";
import {
  browserKey,
  displayName,
  gwsOfTerm,
  refKey,
  removeGws,
  termKey,
  termsOf,
  type GwsState,
} from "./model.ts";
import { rowNear, type Row } from "./rows.ts";
import type { ShownPages } from "./shownPages.ts";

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
  const consents = createCloseConsents(deps);

  /** 中のタブを閉じている途中のワークスペースの id（空の画面を出さない。currentEmpty） */
  const [closing, setClosing] = createSignal<ReadonlySet<string>>(new Set());

  // 閉じてよいかを聞いているワークスペース
  const [confirmClose, setConfirmClose] = createSignal<CloseAsk | null>(null);
  /** 聞いている（失うものを調べている間も）問いの承認。閉じると答えたら、閉じる手順に渡す */
  let asking: CloseConsent | undefined;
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
    asking?.end();
    asking = undefined;
    setConfirmClose(null);
  }

  /**
   * ワークスペースを閉じてよいかを place で聞く（帯の ✕・Workspace switcher の x・Command workspace.close）。中に Pane が 1 つでもあれば
   * 聞き、Pane が 1 つも無い（タブが無い・空のタブだけの）ワークスペースは聞かずに閉じる。1 回で済むように、動いているプログラムと保存していないものを先に調べて、
   * 何を失うかも一緒に聞く。答えは answerClose。refused は、閉じようとして断られて、もう分かっている失うもの。
   */
  async function askCloseWorkspace(
    gid: string,
    place: AskPlace = "dialog",
    refused?: Losses,
  ) {
    const g = untrack(gws).list.find((x) => x.id === gid);
    if (!g) return;
    cancelClose();
    if (g.tabs.every((r) => r.kind === "empty")) {
      await closeWorkspace(gid, false, place);
      return;
    }
    const turn = asks;
    // 調べる前から見る（調べている間に出て、戻ってきた中身も、承認に入れない）
    const consent = consents.open(g.tabs, inWorkspace(gid));
    asking = consent;
    const got = [...(await consents.losses(g.tabs)), ...(refused ?? [])];
    if (turn !== asks || !untrack(gws).list.some((x) => x.id === gid)) return;
    // 調べている間に出た中身は、問いにも入れない
    const tabs = g.tabs.filter((r) => consent.has(refKey(r)));
    const losses = new Map(got.filter(([key]) => consent.has(key)));
    consent.approve(losses, tabs);
    setConfirmClose({
      place,
      gws: gid,
      name: displayName(g),
      loss: worstOf([...losses.values()]) ?? heldIn(tabs, deps.appStates),
    });
  }

  /** 閉じてよいかの問い（confirmClose）に答えた。確かめたこと（loss）までは、終わらせて閉じる。 */
  function answerClose(yes: boolean) {
    const c = untrack(confirmClose);
    const consent = asking;
    if (c && yes) asking = undefined; // 閉じる手順に渡す（聞くのをやめても、終わらせない）
    cancelClose();
    if (!c) return;
    // 帯の中の問いに向いていたキーを、ペインに戻す（ほかの所は、出している画面が戻す）
    if (c.place === "sidebar") focusTerminal();
    if (yes) void closeWorkspace(c.gws, false, c.place, consent);
  }

  /**
   * GUI のワークスペースを閉じる：中のターミナルのタブ（マシンのワークスペース）のターミナルを全部終わらせ、ブラウザのタブも閉じる。人には先に聞く（askCloseWorkspace）。
   * 承認 consent（省くと、今の中身を force まで）に無いこと（中身が増えた・プログラムが動いている・保存していない App がある）があれば、
   * 前の答えでは閉じずに、残っている中身の失うものを調べ直して、place で聞き直す。
   * マシンにつながっていないタブは、閉じられないので記録から外すだけ（マシンのワークスペースは残り、つながったらまた新しいワークスペースになる）。
   * 中のタブを全部閉じたら、ワークスペースを並びから外す（タブを閉じるだけではワークスペースは残るので。空のワークスペースもこれで閉じる。#307）。
   * 今いるワークスペースを閉じたら、サイドバーの 1 列で隣のワークスペース（マシンが違ってもよい）に移る。
   */
  async function closeWorkspace(
    gid: string,
    force: CloseForce = false,
    place: AskPlace = "dialog",
    consent?: CloseConsent,
  ) {
    const g = untrack(gws).list.find((x) => x.id === gid);
    if (!g) {
      consent?.end();
      return;
    }
    setFocusError(null);
    try {
      const refused = new Map<string, CloseRefusal>();
      const done = await closeWorkspaceNow(gid, force, consent, (key, why) =>
        refused.set(key, why),
      );
      if (done !== "closed" && done !== "gone")
        await askCloseWorkspace(gid, place, refused);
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
   * 閉じるのは、承認 consent（省くと、今の中身を force まで）のある中身だけ。承認の無い中身が増えていた・Tab に置いた App が、聞いていない
   * 失うものを知らせていたら、そこで止めて "changed" を返す（ワークスペースは残す）。返事を待つ間にも変わるので、終わらせるたびに確かめる。
   * 断られたら、どの中身が何で断られたかを onRefused に渡す。
   */
  async function closeWorkspaceNow(
    gid: string,
    force: CloseForce,
    consent?: CloseConsent,
    onRefused?: (key: string, why: CloseRefusal) => void,
  ): Promise<"closed" | CloseRefusal | "gone" | "changed"> {
    const now = () => untrack(gws).list.find((x) => x.id === gid);
    const g = now();
    if (!g) return "gone";
    const sure =
      consent ??
      consents.open(g.tabs, inWorkspace(gid), {
        force,
        held: force === "unsaved",
      });
    /** 聞いていない中身・聞いていない失うものがあるか */
    const changed = () => {
      const tabs = now()?.tabs ?? [];
      return tabs.some((r) => !sure.has(refKey(r))) || !!sure.unasked(tabs);
    };
    const wasCurrent = untrack(currentId) === gid;
    // 中のタブを閉じている間は、タブが無くなっても「タブがありません」の画面を出さない（閉じ終えたら隣へ移るので）
    setClosing((c) => new Set(c).add(gid));
    try {
      for (const r of termsOf(g)) {
        if (changed()) return "changed";
        // 待つ間に、ほかのワークスペースへ移った・もう閉じた
        if (gwsOfTerm(untrack(gws), r.target, r.ws)?.id !== gid) continue;
        const s = sessions()[r.target];
        if (!s || states()[r.target]?.kind !== "connected") {
          setGws(dropTab(untrack(gws), termKey(r.target, r.ws)));
          continue;
        }
        const allowed = sure.forceOf(refKey(r));
        try {
          await s.closeWorkspace(r.ws, allowed);
        } catch (e) {
          const refused = closeRefusal(e, allowed);
          if (!refused) throw e;
          onRefused?.(refKey(r), refused);
          return refused;
        }
        // 一覧から消えた知らせが遅れても、途中で止めて続けるときに、もう一度閉じようとしないように、先に記録から外す
        setGws((x) => dropTab(x, termKey(r.target, r.ws)));
      }
      if (changed()) return "changed";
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
    } finally {
      sure.end();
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
    setGws((x) => dropTab(x, browserKey(id)));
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
