// タブを閉じる操作。閉じ方は 3 つあり、対象が違う：
// - タブの行の ✕・コマンド tab.close（closeTabRow・closeCurrentTab）：画面に見える Tab 全体。種類の違う Pane を並べた Tab は、中身を全部
// - CLI の `kisui tab close`（closeContent・closeTermTabNow）：中身 1 つ。人に聞かない
// - ペインを閉じる操作でページを閉じたとき（closePage）：中身 1 つ。失うものがあれば聞く
//   （ターミナルの Pane を 1 つだけ閉じるのは、ここを通らない。../tabPanes.ts の close）
// どれも、閉じる所は closeContent（ページ）と closeTermTabNow（ターミナルのタブ）。閉じたあとに何を出すかは ../afterClose.ts。
// 画面にも Tauri にも触らない。
import { createEffect, createSignal, untrack } from "solid-js";

import { T } from "../../../i18n/index.ts";
import type { WorkspaceId } from "../../../infrastructure/rpc/protocol.ts";
import type { PageTabs } from "../../apps/pageTabs.ts";
import type { AppStates } from "../../apps/states.ts";
import type { ReportProblem } from "../../problem.ts";
import {
  closeRefusal,
  type CloseForce,
  type CloseRefusal,
} from "../../sessions/closing.ts";
import type { Sessions } from "../../sessions/controller.ts";
import { tabAfter } from "../afterClose.ts";
import {
  worstOf,
  type AskPlace,
  type CloseAsk,
  type CloseLoss,
} from "../closeAsk.ts";
import {
  createCloseConsents,
  inOneTab,
  type CloseConsent,
  type Losses,
} from "../closeConsent.ts";
import type { Workspaces } from "../controller.ts";
import { dropTab } from "../membership.ts";
import { displayTabOf } from "../mixed.ts";
import {
  gwsOfTab,
  gwsOfTerm,
  refKey,
  termKey,
  termsOf,
  type PageRef,
  type TabRef,
} from "../model.ts";
import type { ShownPages } from "../shownPages.ts";

/** タブを閉じる操作を作る。Solid の所有者の中で呼ぶ。 */
export function createTabClosing(deps: {
  sessions: Pick<Sessions, "sessions" | "states">;
  workspaces: Pick<
    Workspaces,
    | "focus"
    | "gws"
    | "setGws"
    | "currentGws"
    | "shownContent"
    | "rows"
    | "justCreated"
  >;
  pageTabs: Pick<PageTabs, "close">;
  shownPages: Pick<ShownPages, "keyOf" | "drop">;
  /** Tab に置いた App の知らせ（閉じると失うもの） */
  appStates: Pick<AppStates, "lossOf">;
  setFocusError: ReportProblem;
  focusTerminal: () => void;
  /** ワークスペース gid で出すものを、中身 ref に替える。そこへは移らず、キーも動かさない（controller.ts） */
  putShown: (gid: string, ref: TabRef) => void;
  /** 今出しているタブの key。キーで移っている途中なら、向かっている先（controller.ts） */
  currentTabKey: () => string | undefined;
}) {
  const { setFocusError, focusTerminal, putShown, currentTabKey } = deps;
  const { pageTabs, shownPages } = deps;
  const { sessions, states } = deps.sessions;
  const { focus, gws, setGws, currentGws, shownContent, rows, justCreated } =
    deps.workspaces;
  const consents = createCloseConsents({ ...deps, gws });

  /**
   * ページのタブ（ブラウザ・DB・空のタブ）を閉じる。出していたものなら、残った中身から次に出すものを決めて、出す（afterClose.ts の tabAfter。
   * back も同じ）。人が選んだのではないので、今いるワークスペースも、返事を待っている移動も変えない。ワークスペースの最後のタブなら、ワークスペースは空になって残る（#307）。いま居るなら、そこに留まる（タブが無いことを
   * 伝える画面を出す）。DB のタブの書きかけの SQL を捨て、実行中の SQL を取り消すのは、記録から外れたのを見た apps/db/features/controller.ts。
   */
  function removeTab(ref: PageRef, back?: string) {
    const key = refKey(ref);
    const was = gwsOfTab(untrack(gws), key);
    const shown = was && untrack(() => shownPages.keyOf(was)) === key;
    if (ref.kind === "browser") pageTabs.close(ref.id);
    shownPages.drop(ref.id);
    setGws((x) => dropTab(x, key));
    if (!shown) return;
    const left = untrack(gws).list.find((g) => g.id === was.id)?.tabs ?? [];
    const next = tabAfter(was, left, key, back);
    if (next) putShown(was.id, next);
  }

  /**
   * タブの行の ✕・Workspace switcher の x・コマンド tab.close。種類の違う Pane を並べた Tab は、中身を全部閉じる。
   * 閉じる前に聞くことがあれば、place で聞く（AskPlace）。閉じ終えるか、聞いたら済む。
   */
  async function closeTabRow(
    gid: string,
    key: string,
    place: AskPlace = "dialog",
  ) {
    const g = untrack(gws).list.find((x) => x.id === gid);
    const d = g && displayTabOf(g, key);
    if (d) await closeAll(d.refs, { place, gws: gid, key: d.key });
  }

  /**
   * タブの中身 refs を、全部閉じる（種類の違う Pane を並べた Tab なら、その全部。ふつうは 1 つ）。失うものがあれば、そこで止めて
   * at で聞く（confirmCloseTab。答えは answerCloseTab）：書きかけの SQL、保存していない App、動いているプログラム。
   * 先にターミナルのタブを順に閉じ、ページは最後に閉じる。consent は、聞いて閉じると決めたこと（残りを続ける）。聞いたあとに Tab から出た
   * 中身は、閉じずに残す。
   */
  async function closeAll(
    refs: readonly TabRef[],
    at: Pick<CloseAsk, "place" | "gws" | "key">,
    consent?: CloseConsent,
  ) {
    const key = untrack(currentTabKey);
    const shown = refs.some((r) => refKey(r) === key);
    const name = closeName(refs, at);
    cancelCloseTab();
    setFocusError(null);
    const mixed = displayTabOf(
      untrack(gws).list.find((g) => g.id === at.gws) ?? { tabs: [] },
      refKey(refs[0]!),
    )?.mixed?.id;
    const sure = consent ?? consents.open(refs, inOneTab(mixed));
    const left = () => refs.filter((r) => sure.has(refKey(r)));
    let asked = false;
    /** 失うもの losses（無ければ、App が知らせたもの loss）を見せて聞く。答えは、残っている中身にだけ効く */
    const ask = (loss: CloseLoss, losses: Losses = new Map()) => {
      if (!left().length) return; // 待つ間に、全部が Tab から出た
      sure.approve(losses, typeof loss === "object" ? left() : []);
      asked = true;
      setConfirmCloseTab({ ...at, name, loss, refs, consent: sure });
    };
    try {
      const held = sure.unasked(left());
      if (held) {
        ask(held);
        return;
      }
      for (const r of refs) {
        const rk = refKey(r);
        if (r.kind !== "term" || !sure.has(rk)) continue;
        const done = await closeTermTabNow(r.target, r.ws, sure.forceOf(rk));
        if (done === "running" || done === "unsaved") {
          // 残りが失うものも一緒に調べて、1 回で聞く
          const turn = asks;
          const losses = new Map([
            ...(await consents.losses(left())),
            [rk, done] as const,
          ]);
          if (turn === asks) ask(worstOf([...losses.values()]) ?? done, losses);
          return;
        }
      }
      // 待つ間に、書きかけの SQL ができていたら、捨てる前に聞く
      const late = sure.unasked(left());
      if (late) {
        ask(late);
        return;
      }
      for (const r of left()) if (r.kind !== "term") closeContent(r);
      if (shown) focusTerminal();
    } catch (e) {
      setFocusError({
        title: T("err.workspace.close", { name }),
        error: e instanceof Error ? e.message : String(e),
      });
    } finally {
      if (!asked) sure.end();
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

  /** 今いるワークスペースで、ページのタブ ref を出しているか */
  const isShown = (ref: PageRef) => {
    const r = shownContent();
    return r !== undefined && refKey(r) === refKey(ref);
  };

  /** ページのタブ ref を、人に聞かずに閉じる（聞くのは closeAll。CLI の `kisui tab close` も使う）。 */
  function closeContent(ref: PageRef) {
    const shown = isShown(ref);
    removeTab(ref);
    if (shown) focusTerminal();
  }

  // 閉じてよいかを聞いているタブと、閉じる中身・ここまでに承認したこと
  const [confirmCloseTab, setConfirmCloseTab] = createSignal<
    | (CloseAsk & {
        refs: readonly TabRef[];
        consent: CloseConsent;
      })
    | null
  >(null);
  /** 聞いた回数。残りが失うものを調べている間に、聞くのをやめた・別のものを聞いたら、前の分は捨てる */
  let asks = 0;
  // 聞いているタブが、ほかの理由（シェルが終わったなど）で閉じた・中身が Tab から出て、閉じるものが無くなったら、聞くのをやめる
  createEffect(() => {
    const c = confirmCloseTab();
    gws();
    if (!c || c.refs.some((r) => c.consent.has(refKey(r)))) return;
    cancelCloseTab();
    // タブの行の中の問いに向いていたキーを、ペインに戻す
    if (c.place === "sidebar") focusTerminal();
  });
  /** 聞くのをやめる。 */
  function cancelCloseTab() {
    asks++;
    untrack(confirmCloseTab)?.consent.end();
    setConfirmCloseTab(null);
  }
  /** 閉じてよいかの問い（confirmCloseTab）に答えた。閉じるなら、聞いたことまでは終わらせて、残りを続ける。 */
  function answerCloseTab(yes: boolean) {
    const c = untrack(confirmCloseTab);
    if (yes)
      setConfirmCloseTab(null); // 承認は、閉じる手順に渡す
    else cancelCloseTab();
    if (!c) return;
    // タブの行の中の問いに向いていたキーを、ペインに戻す（ほかの所は、出している画面が戻す）
    if (c.place === "sidebar") focusTerminal();
    if (yes) void closeAll(c.refs, c, c.consent);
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
   * 変わらず、出るものは記録から決まる（membership.ts の settle と、model.ts の shownPage）。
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
      setGws(dropTab(untrack(gws), termKey(target, ws)));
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
    setGws((x) => dropTab(x, termKey(target, ws)));
    if (shown) focusTerminal();
    return "closed";
  }

  /**
   * コマンド tab.close。今出しているタブを閉じる。ブラウザのタブはそのページを閉じ、ターミナルのタブはそのターミナルを終わらせる
   * （失うものがあれば Dialog で聞く。closeAll）。ワークスペースの最後のタブを閉じても、ワークスペースは空になって残る（#307）。
   */
  function closeCurrentTab() {
    const g = currentGws();
    const key = currentTabKey();
    if (!g || !key) return;
    void closeTabRow(g.id, key);
  }

  return {
    removeTab,
    closeTabRow,
    closeCurrentTab,
    closeTogether,
    closeContent,
    closePage,
    /** 閉じてよいかを聞いているタブ（無ければ null） */
    confirmCloseTab,
    cancelCloseTab,
    answerCloseTab,
    closeTermTab,
    closeTermTabNow,
  };
}
