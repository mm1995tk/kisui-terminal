// Detached Window に出している Tab の並び（どの中身が、どの場所にあるか）の中継（#753）。設計は docs/design の
// Detached Window の設計の「種類の違う Pane を並べた Tab を移す」。
//
// 並びの持ち主は Main Window の画面（ワークスペースの記録 Gws.mixed と、terminal/layouts.ts）のまま。Detached Window の画面は、
// Main Window の画面が渡す並びのとおりに Pane を置き、そこでした操作を、native 側（native/src/detached_tab.rs）を通して返す。
//
//   Detached Window の画面（detached_tab_screen.ts）──操作──▶ native 側（ラベルを付ける）──▶ Main Window の画面（ここ）
//   Detached Window の画面（detached_tab_screen.ts）◀──並び── native 側（宛先を確かめる）◀── Main Window の画面（ここ）
//
// - 渡すのは、その Window が今持っている中身と、組の木だけ（ほかのタブは渡さない）。ターミナル・DB の中身は、種類ごとの中継
//   （terminal/detached_relay.ts・pane-apps/db-client/ui/features/detached_relay-messages.ts）が渡す。
// - 木を変える操作には、順番（seq）を付ける。Main Window の画面は、受けた最後の seq を付けて並びを返し、Detached Window の画面は、
//   自分の変えた分がまだ届いていない並びを捨てる（動かしている Pane border が、古い並びで戻らない）。
//
// 画面にも Tauri にも触らない。本物の native 側とのやりとりは infrastructure/tauri/detached_tab.ts にある。
import {
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  untrack,
} from "solid-js";

import { layoutPanes, readLayout, type PaneLayout } from "../../panes/tree.ts";
import type { AppContext } from "../apps/context.ts";
import { Batcher } from "../batcher.ts";
import type { PaneMachine } from "../sessions/pane_machine.ts";
import { mixedOf, type MixedTab } from "./mixed.ts";
import { refKey, type Gws, type PageRef, type TabRef } from "./model.ts";

/** 知らせを聞くのをやめる関数。 */
type Off = () => void;

/** Detached Window の画面から、Main Window の画面へ（native 側の detached_tab.rs の OPS と同じ）。client は、その画面（読み込み 1 回分）を見分ける文字。 */
export type FromDetachedTab = { client: string } & (
  | /** 画面が動き出した。並びを送ってほしい */ { kind: "hello" }
  /** 組 id の木を tree にする。seq は、その画面が変えた順（1 から） */
  | { kind: "tree"; seq: number; id: string; tree: PaneLayout }
  /** ページ（ブラウザ・DB）の Pane pane（refKey）を閉じる */
  | { kind: "close"; pane: string }
  /** キーを向けている中身（refKey）が替わった。Main Window に戻したときに、続けてそこへキーを向けるためのもの */
  | { kind: "active"; pane: string }
);

/** Main Window の画面から、Detached Window の画面へ：その Window に出している Tab。 */
export interface DetachedTabState {
  /** 宛先の画面の client */
  client: string;
  /** その画面から受けた、最後の tree の seq（まだ受けていなければ 0） */
  seq: number;
  /** その Window が今持っている中身（並びの順） */
  tabs: TabRef[];
  /** 2 つ以上並べているときの、組の木 */
  mixed?: MixedTab;
  /**
   * Main Window の画面で選んでいる中身（refKey。この Window に無ければ省く）。移したときに、選んでいた Pane へキーを向けるためのもの。
   * どの Pane にキーを向けるかは Window ごとに持つので、移したあとに替わっても、これだけのために渡し直さない
   */
  active?: string;
  /** ブラウザのタブの id → ページの題（ペインの Dialog に出す） */
  titles: Record<string, string>;
  /** 中身のマシンの、名前と色（Pane の上の端の帯に出す）。マシンが「ローカル」だけなら空 */
  machines: Record<string, PaneMachine>;
  /** その Tab のいるワークスペースのコンテキスト（App に渡す） */
  context: AppContext;
}

/** Main Window の画面が、外（Tauri の native 側）に頼むこと。 */
export interface TabRelayOs {
  /** Window label の画面に、そこに出している Tab を渡す。 */
  deliver(label: string, state: DetachedTabState): Promise<void>;
  /** Detached Window の画面でした操作。label は native 側が付けたもの（どの Window から来たか）。 */
  onFromDetached(
    h: (e: { label: string; message: FromDetachedTab }) => void,
  ): Promise<Off>;
}

/** 木 a と b に、同じ Pane が並んでいるか（場所は違ってよい）。 */
function samePanes(a: PaneLayout, b: PaneLayout): boolean {
  const x = layoutPanes(a);
  const y = new Set(layoutPanes(b));
  return x.length === y.size && x.every((p) => y.has(p));
}

/** 1 つの Window が今持っている中身と、その組。g は、中身のあるワークスペース */
interface Held {
  g: Gws;
  tabs: TabRef[];
  mixed?: MixedTab;
}

interface Screen {
  client: string;
  seq: number;
  out: Batcher<DetachedTabState>;
  /** 最後に渡したもの（同じものを渡し直さない） */
  sent?: string;
  /** その画面でキーを向けている中身（refKey。まだ聞いていなければ省く） */
  active?: string;
}

/** createTabRelay が返す持ち物。 */
export type TabRelay = ReturnType<typeof createTabRelay>;

/** Detached Window に出している Tab の並びの中継を始める。Solid の所有者の中で、Main Window の画面で呼ぶ。 */
export function createTabRelay(deps: {
  os: TabRelayOs;
  gws: () => { list: readonly Gws[] };
  /** タブを今持っている Detached Window のラベル（Main Window にあれば undefined）。signal として読める */
  holder: (tab: TabRef) => string | undefined;
  /** ワークスペース g で選んでいる中身（refKey）。signal として読める */
  selected: (g: Gws) => string | undefined;
  /** ブラウザのタブ id のページの題。signal として読める */
  titleOf: (id: string) => string | undefined;
  /** Pane の上の端の帯に出すマシン（出さなければ undefined）。signal として読める */
  machineOf: (target: string) => PaneMachine | undefined;
  /** Tab の中身（refKey）のいるワークスペースのコンテキスト。signal として読める */
  contextOf: (key: string) => AppContext;
  /** 組 id の木を書き換える */
  setTree: (id: string, tree: PaneLayout) => void;
  /** ページのタブを閉じる */
  closePage: (ref: PageRef) => void;
}) {
  const { os } = deps;
  /** 動き出して並びを頼んできた画面（Window のラベル → 画面） */
  const screens = new Map<string, Screen>();
  const [version, setVersion] = createSignal(0);

  /** Window ごとの、今持っている中身と、その組。 */
  function held(): Map<string, Held> {
    const out = new Map<string, Held>();
    for (const g of deps.gws().list)
      for (const r of g.tabs) {
        const label = deps.holder(r);
        if (label === undefined) continue;
        const was = out.get(label);
        if (was) was.tabs.push(r);
        else out.set(label, { g, tabs: [r], mixed: mixedOf(g, refKey(r)) });
      }
    return out;
  }

  createEffect(() => {
    void version();
    const now = held();
    for (const [label, s] of screens) {
      const h = now.get(label);
      if (!h) {
        // もう何も持っていない（Main Window に戻った・閉じた）。持たされる前に動き出した画面は、待つ
        if (s.sent !== undefined) screens.delete(label);
        continue;
      }
      const state: DetachedTabState = {
        client: s.client,
        seq: s.seq,
        tabs: h.tabs,
        ...(h.mixed ? { mixed: h.mixed } : {}),
        titles: Object.fromEntries(
          h.tabs.flatMap((r) =>
            r.kind === "browser" ? [[r.id, deps.titleOf(r.id) ?? ""]] : [],
          ),
        ),
        machines: Object.fromEntries(
          h.tabs.flatMap((r) => {
            if (r.kind !== "term" && r.kind !== "db") return [];
            const m = deps.machineOf(r.target);
            return m ? [[r.target, m]] : [];
          }),
        ),
        context: deps.contextOf(refKey(h.tabs[0]!)),
      };
      const active = deps.selected(h.g);
      const key = JSON.stringify(state);
      if (key === s.sent) continue;
      s.sent = key;
      s.out.push(
        h.tabs.some((r) => refKey(r) === active) ? { ...state, active } : state,
      );
    }
  });

  function receive(label: string, m: FromDetachedTab): void {
    if (m.kind === "hello") {
      screens.set(label, {
        client: m.client,
        seq: 0,
        // 溜まった分は、最後のものだけを渡す
        out: new Batcher((batch) => os.deliver(label, batch.at(-1)!)),
      });
      setVersion((v) => v + 1);
      return;
    }
    const s = screens.get(label);
    // 前の画面の操作（読み込み直す前に送られ、あとで届いたもの）は捨てる
    if (!s || s.client !== m.client) return;
    if (m.kind === "active") {
      s.active = m.pane;
      return;
    }
    const h = untrack(held).get(label);
    if (m.kind === "close") {
      const ref = h?.tabs.find((r) => refKey(r) === m.pane);
      if (ref && ref.kind !== "term") deps.closePage(ref);
      return;
    }
    s.seq = m.seq;
    const tree = readLayout(m.tree);
    // 並んでいる Pane が今の木と違えば（行き違いで Pane が増えた・減った）、書き換えない。画面は、返した並びに戻る
    if (h?.mixed?.id === m.id && tree && samePanes(tree, h.mixed.tree))
      deps.setTree(m.id, tree);
    setVersion((v) => v + 1);
  }

  let disposed = false;
  let off: Off | undefined;
  onCleanup(() => {
    disposed = true;
    off?.();
  });
  onMount(async () => {
    const f = await os.onFromDetached((e) => receive(e.label, e.message));
    if (disposed) f();
    else off = f;
  });

  return {
    /** Window label の画面で、キーを向けている中身（その Window が今持っているものだけ。分からなければ undefined） */
    activeIn(label: string): TabRef | undefined {
      const key = screens.get(label)?.active;
      return untrack(held)
        .get(label)
        ?.tabs.find((r) => refKey(r) === key);
    },
  };
}
