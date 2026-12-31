// ターミナルのタブへ移る操作。マシンの kisui serve に頼み（workspace.focus）、受け付けられてから、GUI のフォーカスを移す。
//
// 返事を待つ間に、次の操作が来ることがある。待っている移動は 1 つだけ（pending）で、後から頼んだものが前のものに代わる。代わられた移動は、
// 返事が来ても移らず、失敗も知らせない。
// ターミナルのタブを持たないワークスペースへは、頼む相手がいないので、すぐに移る（controller.ts の showGws）。
// 待っている移動があれば、そのときにやめる（cancelSwitch）。今いるワークスペースの中で、人が出すものを選んだとき（controller.ts の chosen）も同じ。
// タブが閉じたあとに出すものを決まりで替えるとき（tabs/controller.ts の putShown）は、待っている移動をやめず、今いるワークスペースも変えない。
// 画面にも Tauri にも触らない。
import { untrack } from "solid-js";

import { T } from "../../i18n/index.ts";
import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { ReportProblem } from "../problem.ts";
import type { Sessions } from "../sessions/controller.ts";
import type { Arrival } from "./controller.ts";
import { focusWorkspaceAndTerminal } from "./focusWorkspaceAndTerminal.ts";
import { gwsOfTerm, termKey, type GwsState } from "./model.ts";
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
}) {
  const { gws, focus, enter, arrive, cannot, setFocusError, focusTerminal } =
    deps;
  const { sessions, states, labelOf } = deps.sessions;

  /** 返事を待っている移動の行き先。移している途中でなければ null。続けて頼むたびに新しい値になる（=== で、自分の番かを見分ける） */
  let pending: WorkspaceFocus | null = null;
  /** キー（goWorkspace）で移っている途中の、向かっている先（返事が返るまで focus() に反映されない）。無ければ null */
  let heading: WorkspaceFocus | null = null;

  /**
   * 人がターミナルのタブを選んで移っている途中の行き先（移ったら、そこにキーを向ける移動だけ。`kisui` のコマンドなどで移るときは入れない）。
   * 無ければ null
   */
  let chosen: WorkspaceFocus | null = null;

  /** 知っている kisui serve のフォーカスが GUI のフォーカスと違えば、GUI のフォーカスを送り直す。 */
  function resyncServeFocus() {
    const f = focus();
    const s = f ? sessions()[f.target] : undefined;
    if (f && s && s.focus !== f.id) void s.focusWorkspace(f.id).catch(() => {});
  }

  /** 帯を押した。前の知らせを消して、ワークスペースに移る（moveFocus）。 */
  async function focusWorkspace(target: string, id: WorkspaceId) {
    if (!sessions()[target]) return;
    setFocusError(null);
    await moveFocus(target, id);
  }

  /**
   * kisui serve に workspace.focus を送り、受け付けられたら GUI のフォーカスも移す。移れなければ、理由を知らせる。
   * 出ている知らせは消さない（ほかの操作の続きで移るときに、その操作が出した知らせを残すため）。
   */
  async function moveFocus(
    target: string,
    id: WorkspaceId,
    by: Arrival["by"] = "user",
  ) {
    const s = sessions()[target];
    if (!s) return;
    if (by === "user") arrive(by);
    const mine: WorkspaceFocus = { target, id };
    // 人が選んだ移動ではない（作ったタブへ移る・kisui のコマンドで移る）ので、待っていた移動のために打たれたキーは届かない
    if (chosen?.target !== target || chosen.id !== id) deps.gaveUp();
    pending = mine; // 続けて押したら、最後に押したものだけを使う
    /** 受け付けられたか（この後の失敗は、代わられた移動の失敗ではないので、知らせる） */
    let accepted = false;
    try {
      await s.focusWorkspace(id);
      if (pending !== mine) return;
      accepted = true;
      pending = null;
      // そのターミナルのタブを持つ GUI のワークスペースに入り、そのタブを出す（右のペインは focus から決まる）
      const g = gwsOfTerm(untrack(gws), target, id);
      if (g) enter(g.id, { target, ws: id }, by);
      else deps.gaveUp();
    } catch (e) {
      if (!accepted && pending !== mine) return;
      pending = null;
      deps.gaveUp();
      // フォーカスしているワークスペースを閉じた返事を待つあいだに押して失敗した、など
      resyncServeFocus();
      setFocusError({
        title: T("err.workspace.focus", { machine: labelOf(target) }),
        error: e instanceof Error ? e.message : String(e),
      });
    }
  }

  /**
   * 帯を押す・キーでワークスペースを移る。移れたら、そこで最後に使っていたペインにキーを向ける（#151）。
   * 帯を押すとキーがサイドバー（WebKit では body）に移るので、向け直さないと戻っても打てない。
   */
  function switchWorkspace(target: string, id: WorkspaceId) {
    // マシンにつながっていないタブは移れない。つなぎ直す案内を出す（タブは並びに残してある）
    if (!sessions()[target] || states()[target]?.kind !== "connected") {
      cannot(
        T("err.workspace.focus", { machine: labelOf(target) }),
        T("cannot.tab.disconnected", { machine: labelOf(target) }),
      );
      return Promise.resolve();
    }
    chosen = { target, id };
    return focusWorkspaceAndTerminal(
      { focusWorkspace, current: focus, focusTerminal },
      target,
      id,
    );
  }

  /**
   * キーでワークスペースを移る（設定の Shortcut の workspace.step）。移ったら、そのワークスペースの欄にキーを向ける
   * （kisui serve が動いているワークスペースなら、kisui serve にキーが届く）。
   */
  async function goWorkspace(target: string, id: WorkspaceId) {
    // 返事を待つあいだに続けて押されたら、ここを起点に次を決める（focus() はまだ前のまま）
    const mine: WorkspaceFocus = { target, id };
    heading = mine;
    try {
      await switchWorkspace(target, id);
    } finally {
      if (heading === mine) heading = null;
    }
  }

  /**
   * GUI のフォーカスが f に変わったので、そのマシンの kisui serve のフォーカスも合わせる。移している途中なら、その返事に任せる。
   */
  function follow(f: WorkspaceFocus | null) {
    if (!f || pending) return;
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
    const dropped = pending;
    if (!dropped) return;
    pending = null;
    heading = null;
    deps.gaveUp();
    const f = focus();
    if (f?.target === dropped.target)
      void sessions()
        [f.target]?.focusWorkspace(f.id)
        .catch(() => {});
  }

  return {
    follow,
    ops: {
      /** ワークスペースを移している途中なら、その行き先のターミナルのタブの key（termKey。途中でなければ undefined） */
      switchingTo: () =>
        pending ? termKey(pending.target, pending.id) : undefined,
      cancelSwitch,
      moveFocus,
      switchWorkspace,
      goWorkspace,
      /** 移ったらそこにキーを向ける移動の途中なら、その行き先のターミナルのタブの key（この間に打ったキーは、行き先のもの） */
      typingTo: () =>
        pending && chosen?.target === pending.target && chosen.id === pending.id
          ? termKey(pending.target, pending.id)
          : undefined,
      /** キーで移っている途中の、向かっている先（無ければ null） */
      heading: () => heading,
    },
  };
}
