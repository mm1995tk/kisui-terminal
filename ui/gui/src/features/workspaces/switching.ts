// ターミナルのタブへ移る操作。マシンの kisui serve に頼み（workspace.focus）、受け付けられてから、GUI のフォーカスを移す。
//
// 返事を待つ間に、次の操作が来ることがある。待っている移動は 1 つだけで、後から頼んだものが前のものに代わる。代わられた移動は、
// 返事が来ても移らず、失敗も知らせない。この状態と変わり方は moving.ts が持ち、ここは kisui serve と画面の側につなぐ。
// ターミナルのタブを持たないワークスペースへは、頼む相手がいないので、すぐに移る（controller.ts の showGws）。
// 待っている移動があれば、そのときにやめる（cancelSwitch）。今いるワークスペースの中で、人が出すものを選んだとき（controller.ts の showChosen）も同じ。
// タブが閉じたあとに出すものを決まりで替えるとき（controller.ts の showByRule）は、待っている移動をやめず、今いるワークスペースも変えない。
// 画面にも Tauri にも触らない。
import { batch, createSignal, untrack } from "solid-js";

import { T } from "../../i18n/index.ts";
import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { ReportProblem } from "../problem.ts";
import type { Sessions } from "../sessions/controller.ts";
import type { Arrival } from "./controller.ts";
import { focusWorkspaceAndTerminal } from "./focusWorkspaceAndTerminal.ts";
import { gwsOfTerm, termKey, type GwsState, type PageRef } from "./model.ts";
import {
  stepMoving,
  type HiddenPage,
  type Move,
  type MoveEvent,
  type MoveStep,
  type Moving,
} from "./moving.ts";
import type { WorkspaceFocus } from "./rows.ts";

/** ターミナルのタブへ移る操作を作る。 */
export function createWorkspaceSwitching(deps: {
  sessions: Pick<Sessions, "sessions" | "states" | "labelOf">;
  gws: () => GwsState;
  /** GUI のフォーカス */
  focus: () => WorkspaceFocus | null;
  /** ワークスペース gid に入り、ターミナルのタブ term を出す */
  enter: (
    gid: string,
    term: { target: string; ws: WorkspaceId },
    by: Arrival["by"],
  ) => void;
  /** 今いる所を決めたのが誰かを覚える（人のときは、返事を待つ前に） */
  arrive: (by: Arrival["by"]) => void;
  /** できないことを知らせる */
  cannot: (title: string, error: string) => void;
  setFocusError: ReportProblem;
  focusTerminal: () => void;
  /** 人が選んだ移動が、移らないまま終わった（断られた・やめた・行き先のタブが無くなった・ほかの移動に代わられた） */
  gaveUp: () => void;
  /** ワークスペース gid で出しているページのタブを隠して、ターミナルを出す。隠したページを返す（出していなければ undefined） */
  hidePage: (gid: string) => PageRef | undefined;
  /** 隠したページを、また出す（待つ間に閉じた・別のページを出していれば、何もしない） */
  showAgain: (hidden: HiddenPage) => void;
}) {
  const { gws, focus, enter, arrive, cannot, setFocusError, focusTerminal } =
    deps;
  const { sessions, states, labelOf } = deps.sessions;

  const [moving, setMoving] = createSignal<Moving>(null);
  /** できごと e を受けて、待っている移動を書き換え、キーを捨てる・ページを戻す。 */
  function happen(e: MoveEvent): MoveStep {
    const step = stepMoving(untrack(moving), e);
    batch(() => {
      setMoving(step.now);
      step.showAgain.forEach(deps.showAgain);
    });
    if (step.dropKeys) deps.gaveUp();
    return step;
  }

  /** 知っている kisui serve のフォーカスが GUI のフォーカスと違えば、GUI のフォーカスを送り直す。 */
  function resyncServeFocus() {
    const f = focus();
    const s = f ? sessions()[f.target] : undefined;
    if (f && s && s.focus !== f.id) void s.focusWorkspace(f.id).catch(() => {});
  }

  /**
   * kisui serve に workspace.focus を送り、受け付けられたら GUI のフォーカスも移す。移れなければ、理由を知らせる。
   * 出ている知らせは消さない（ほかの操作の続きで移るときに、その操作が出した知らせを残すため）。
   */
  async function ask(move: Move, by: Arrival["by"]): Promise<void> {
    const { target, id } = move.to;
    const s = sessions()[target];
    if (!s) return;
    if (by === "user") arrive(by);
    const mine = happen({ kind: "asked", move }).now!;
    /** 受け付けられたか（この後の失敗は、代わられた移動の失敗ではないので、知らせる） */
    let accepted = false;
    try {
      await s.focusWorkspace(id);
      if (untrack(moving) !== mine) return;
      accepted = true;
      // そのターミナルのタブを持つ GUI のワークスペースに入り、そのタブを出す（右のペインは focus から決まる）
      const g = gwsOfTerm(untrack(gws), target, id);
      // batch で囲む（囲まないと、移り終えたのに前の所にいる間ができる）
      batch(() => {
        happen({ kind: g ? "accepted" : "failed", of: mine });
        if (g) enter(g.id, { target, ws: id }, by);
      });
    } catch (e) {
      const { mine: waited } = happen({ kind: "failed", of: mine });
      if (!waited && !accepted) return;
      // フォーカスしているワークスペースを閉じた返事を待つあいだに押して失敗した、など
      resyncServeFocus();
      setFocusError({
        title: T("err.workspace.focus", { machine: labelOf(target) }),
        error: e instanceof Error ? e.message : String(e),
      });
    }
  }

  /** ワークスペース gid で出しているページを隠す。隠したものを返す。 */
  function hideIn(gid: string): HiddenPage[] {
    const page = deps.hidePage(gid);
    return page ? [{ gid, page }] : [];
  }

  /**
   * 作ったばかりのターミナルのタブへ移る。着いてもキーは向けない（向けるのは、作った側）。hides は、出しているページを隠すワークスペース
   * （switchToTerminal と同じに、移れなければ、また出す）。
   */
  const moveFocus = (to: WorkspaceFocus, by: Arrival["by"], hides?: string) =>
    batch(() =>
      ask(
        {
          to,
          takesKeys: false,
          hidden: hides === undefined ? [] : hideIn(hides),
        },
        by,
      ),
    );

  /** マシン target のタブに移れるか。つながっていなければ、つなぎ直す案内を出す（タブは並びに残してある）。 */
  function reachable(target: string): boolean {
    if (sessions()[target] && states()[target]?.kind === "connected")
      return true;
    cannot(
      T("err.workspace.focus", { machine: labelOf(target) }),
      T("cannot.tab.disconnected", { machine: labelOf(target) }),
    );
    return false;
  }

  /** 人が選んだターミナルのタブへ移る。着いたら、そこで最後に使っていたペインにキーを向ける（#151）。 */
  function go(
    to: WorkspaceFocus,
    hidden: readonly HiddenPage[] = [],
  ): Promise<void> {
    setFocusError(null);
    return focusWorkspaceAndTerminal(
      {
        focusWorkspace: () => ask({ to, takesKeys: true, hidden }, "user"),
        current: focus,
        focusTerminal,
      },
      to.target,
      to.id,
    );
  }

  /**
   * 帯を押す・キーでワークスペースを移る。移った先では、そこで出していたもの（ページのタブも）を出す。
   * 帯を押すとキーがサイドバー（WebKit では body）に移るので、向け直さないと戻っても打てない。
   */
  async function switchWorkspace(
    target: string,
    id: WorkspaceId,
  ): Promise<void> {
    if (reachable(target)) await go({ target, id });
  }

  /**
   * ワークスペース gid の、ターミナルのタブそのものを選んだ。gid で出しているページのタブは、返事を待つ前に隠す（出したままだと、
   * 待つ間に打ったキーがページに入る）。移れなければ、また出す。
   */
  async function switchToTerminal(
    gid: string,
    target: string,
    id: WorkspaceId,
  ): Promise<void> {
    if (!reachable(target)) return;
    // 隠すのと移り始めるのを、1 回の書き換えにする
    await batch(() => go({ target, id }, hideIn(gid)));
  }

  /**
   * GUI のフォーカスが f に変わったので、そのマシンの kisui serve のフォーカスも合わせる。移している途中なら、その返事に任せる。
   */
  function follow(f: WorkspaceFocus | null) {
    if (!f || untrack(moving)) return;
    const s = untrack(sessions)[f.target];
    if (!s || untrack(states)[f.target]?.kind !== "connected") return;
    if (s.focus !== f.id) void s.focusWorkspace(f.id).catch(() => {});
  }

  /**
   * 移している途中の移動をやめる（返事は捨て、失敗も知らせない）。待つ間に、人が返事の要らない所（ページのタブ・ターミナルのタブを持たない
   * ワークスペース）を選んだとき・行き先のタブが閉じたとき（メモを書くエディタがすぐ終わった）に使う。
   * 行き先のマシンの kisui serve は、このあとフォーカスをそこへ移す。GUI のフォーカスが同じマシンにあれば、送り直して戻す。
   */
  function cancelSwitch() {
    const dropped = untrack(moving);
    if (!dropped) return;
    happen({ kind: "canceled" });
    const f = focus();
    if (f?.target === dropped.to.target)
      void sessions()
        [f.target]?.focusWorkspace(f.id)
        .catch(() => {});
  }

  return {
    follow,
    ops: {
      /**
       * 移っている途中なら、向かっている先（無ければ undefined）。GUI のフォーカスは、返事が来るまで前のままなので、続けて移るときは
       * ここから数える
       */
      heading: (): WorkspaceFocus | undefined => moving()?.to,
      /** heading のターミナルのタブの key（termKey） */
      switchingTo: () => keyOf(moving()),
      cancelSwitch,
      moveFocus,
      switchWorkspace,
      switchToTerminal,
      /** 移ったらそこにキーを向ける移動の途中なら、その行き先のターミナルのタブの key（この間に打ったキーは、行き先のもの） */
      typingTo: () => {
        const m = moving();
        return m?.takesKeys ? keyOf(m) : undefined;
      },
    },
  };
}

const keyOf = (m: Moving): string | undefined =>
  m ? termKey(m.to.target, m.to.id) : undefined;
