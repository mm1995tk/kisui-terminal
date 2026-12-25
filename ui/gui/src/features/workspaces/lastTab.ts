// 選んでいるターミナルのタブを覚え、次に起動したとき、そのタブに戻る。
//
// 起動した直後に入る先は、つながったマシンの kisui serve のフォーカスから決まる（controller.ts の adoptServeFocus）。ssh の先のマシンは
// 「ローカル」より後につながるので、ssh の先のタブを選んでいても、先に「ローカル」のタブに入る。入ると、そのワークスペースで最後に
// 使ったターミナルのタブ（Gws.term）も書き換わり、選んでいたタブはどこにも残らない。そこで、選んでいたタブを別に覚えておき、
// そのマシンにつながって一覧に出てから、戻る。
// - 戻るのを待つ間にアプリが自分で入ったタブは、仮に出しているだけなので、覚えない（つながる前に終了しても、次の起動でまた待つ）。
// - 待つ間に、出ているタブを見て人が何か操作した・人が（`kisui` コマンドからでも）タブを選んだ・作ったら、もう戻らない（見ているものを、
//   後から替えない）。そのとき出しているタブを覚える。どのタブもまだ出ていない間に選んだときも同じ。
// - 起動したときは、どのワークスペースもターミナルから始める（apps/browser/features/tabs.ts の views）ので、覚えるのはターミナルのタブだけ。
//   ページのタブを出している間は、起動したときに代わりに出すターミナルのタブを覚える。
import { batch, createEffect } from "solid-js";

import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { KeyLike } from "../commands/guiKeys.ts";
import type { KeyValueStore } from "../keyValueStore.ts";
import type { Arrival } from "./controller.ts";
import { displayTabOf } from "./mixed.ts";
import {
  gwsOfTerm,
  refKey,
  termKey,
  type Gws,
  type GwsState,
  type TabRef,
} from "./model.ts";

/** ターミナルのタブ 1 つ（どのマシンの、どのワークスペースか）。 */
export interface LastTab {
  target: string;
  ws: WorkspaceId;
}

const keyOf = (t: LastTab | undefined): string | undefined =>
  t && termKey(t.target, t.ws);

/** localStorage のキー。値は LastTab の JSON（選んでいるターミナルのタブが無ければ空の文字）。 */
export const LAST_TAB_KEY = "kisui-terminal.lastTab";

/** 記録を読む。無い・壊れている・読めないときは undefined。 */
export function loadLastTab(
  store: KeyValueStore | undefined,
): LastTab | undefined {
  try {
    const raw = store?.getItem(LAST_TAB_KEY);
    if (!raw) return undefined;
    const v = JSON.parse(raw) as Partial<LastTab> | null;
    return typeof v?.target === "string" && typeof v.ws === "string"
      ? { target: v.target, ws: v.ws }
      : undefined;
  } catch {
    return undefined;
  }
}

function saveLastTab(
  store: KeyValueStore | undefined,
  t: LastTab | undefined,
): void {
  try {
    store?.setItem(LAST_TAB_KEY, t ? JSON.stringify(t) : "");
  } catch {
    // 保存できなくても、今回は使える
  }
}

/**
 * ワークスペース g で shown を出しているとき、次の起動で戻るターミナルのタブ。shown がターミナルならそれ。ページなら、同じ Tab に並んでいる
 * ターミナル（mixed.ts）、無ければ、そのワークスペースで最後に使ったターミナル last。ターミナルが無いワークスペースなら undefined。
 */
export function tabToRemember(
  g: Pick<Gws, "tabs" | "mixed">,
  shown: TabRef | undefined,
  last: LastTab | undefined,
): LastTab | undefined {
  if (!shown) return undefined;
  const beside = (displayTabOf(g, refKey(shown))?.refs ?? [shown]).filter(
    (r) => r.kind === "term",
  );
  const t =
    beside.find((r) => refKey(r) === refKey(shown)) ??
    beside.find((r) => r.target === last?.target && r.ws === last.ws) ??
    beside[0] ??
    last;
  return t && { target: t.target, ws: t.ws };
}

/**
 * 打ったキー e が、kisui への操作か。修飾キーだけのキーと、アプリそのものを扱う Mac のキー（Cmd+Q 終了・Cmd+H 隠す・Cmd+M しまう）は、
 * 数えない（WebView は、OS のメニューより先にこれらを画面へ渡す。終了のキーで、覚えたタブを書き換えないように）。
 */
export function isOperationKey(e: KeyLike, mac: boolean): boolean {
  if (["Meta", "Control", "Alt", "Shift"].includes(e.key)) return false;
  return !(mac && e.metaKey && ["q", "h", "m"].includes(e.key.toLowerCase()));
}

/** createLastTab が返す持ち物。 */
export type LastTabKeeper = ReturnType<typeof createLastTab>;

/** 選んでいるターミナルのタブを覚え、起動したときに、覚えていたタブに戻る。Solid の所有者の中で呼ぶ。 */
export function createLastTab(deps: {
  store: KeyValueStore | undefined;
  /** 記録にあるワークスペース。signal として読める（下の関数も、answering のほかはすべて） */
  gws: () => GwsState;
  /** 今いるワークスペース（起動した直後で、まだ無ければ undefined） */
  currentGws: () => Gws | undefined;
  /** 今いる所を最後に決めたのは、人か、アプリか（controller.ts の arrival。決めるたびに新しい値） */
  arrival: () => Arrival | undefined;
  /** 今出しているタブ（無ければ undefined） */
  shown: () => TabRef | undefined;
  /** 今いるワークスペースで最後に使ったターミナルのタブ */
  lastTerm: () => LastTab | undefined;
  /** マシン target につながっていれば、そのマシンのターミナルのタブ（kisui serve のワークスペース）の一覧。まだ分からなければ undefined */
  listOf: (target: string) => readonly WorkspaceId[] | undefined;
  /** マシン target が、起動してからつなぐマシンにあるか（つなぎ始めるまでは、いつも true） */
  known: (target: string) => boolean;
  /** 人が、つなぐための問い（ssh の質問・kisui を入れるか）に答えているところか */
  answering: () => boolean;
  /** ワークスペース gid に入り、そのターミナルのタブを出す */
  show: (gid: string, tab: LastTab) => void;
}) {
  /** 戻るのを待っているタブ（待っていなければ undefined） */
  let wanted = loadLastTab(deps.store);
  /** 待つ間に、仮に出しているタブを指す字（まだ何も出していなければ undefined） */
  let landed: string | undefined;
  /** 仮に出しているタブに、アプリが入ったときの印（deps.arrival の値） */
  let landedBy: Arrival | undefined;

  /** 覚えてあるタブ */
  let saved = keyOf(wanted);
  const save = (t: LastTab | undefined) => {
    if (keyOf(t) === saved) return;
    saved = keyOf(t);
    saveLastTab(deps.store, t);
  };

  /** 今出しているタブを指す字と、覚えるタブ。まだどのワークスペースにも入っていなければ undefined。 */
  const now = () => {
    const g = deps.currentGws();
    if (!g) return undefined;
    const shown = deps.shown();
    return {
      at: `${g.id}\n${shown ? refKey(shown) : ""}`,
      tab: tabToRemember(g, shown, deps.lastTerm()),
    };
  };
  /** 戻るのをやめ、今出しているタブを覚える。 */
  function settle() {
    wanted = undefined;
    const n = now();
    if (n) save(n.tab);
  }

  // 出しているタブが替わったら、覚える
  createEffect(() => {
    const n = now();
    const by = deps.arrival();
    // 人が選んだ。移り終えるのを待たない（返事を待つ間に ssh の先につながっても、戻らない）
    if (by?.by === "user") wanted = undefined;
    if (!n) return;
    if (wanted) {
      const arrived = keyOf(n.tab) === keyOf(wanted);
      // アプリが入った所を仮に出しているだけの間は、覚えない（アプリが入り直したら、そこが新しい仮の所）
      if (!arrived && (by !== landedBy || landed === n.at)) {
        landed = n.at;
        landedBy = by;
        return;
      }
      wanted = undefined;
    }
    save(n.tab);
  });

  // 待っているタブが一覧に出たら、戻る
  createEffect(() => {
    if (!wanted) return;
    const list = deps.listOf(wanted.target);
    if (list ? !list.includes(wanted.ws) : !deps.known(wanted.target)) {
      // タブが閉じられていた・マシンが外されていた
      settle();
      return;
    }
    const g = gwsOfTerm(deps.gws(), wanted.target, wanted.ws);
    if (!list || !g) return;
    const tab = wanted;
    wanted = undefined;
    batch(() => deps.show(g.id, tab));
  });

  return {
    /** 人が何か操作した（キーを打った・画面を押した・スクロールした）。仮に出しているタブを見て操作したのなら、もう戻らない。 */
    touched(): void {
      if (wanted && landed !== undefined && !deps.answering()) settle();
    },
  };
}
