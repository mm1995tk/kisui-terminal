// サイドバーの、Pane の App が出すもの（ファイルの木など。app/desktop/src/panes/app.ts の PaneSidebar）の置き場。
// 中身は App が描く。ここは、出すものがあるかと、見出しに出すことと、描く場所の要素を持つだけ。
import { createSignal } from "solid-js";

import type { PaneMachine } from "../../../features/sessions/pane_machine.ts";
import type {
  ShownSide,
  SidebarHost,
} from "../../../panes/create_pane_sides.ts";
import type { Rect } from "../../../panes/tree.ts";

/** App が出すものの上の見出し（side_head.tsx）に出すこと。 */
export interface SideHeading {
  /** 出しているものの Pane の id */
  pane: string;
  /** 並んでいる Pane の場所（id → 並びの中の割合。並びの順） */
  rects: ReadonlyMap<string, Rect>;
  /** Pane のマシン。見分ける相手がいなければ undefined */
  machine: PaneMachine | undefined;
  /** App の付けた名前（フォルダ・接続の名前）。無ければ空 */
  name: string;
}

/** createAppSide が返す持ち物。 */
export type AppSide = ReturnType<typeof createAppSide>;

/** 置き場を作る。 */
export function createAppSide(deps: {
  /** サイドバーを開けているか */
  sidebarOpen: () => boolean;
  /** サイドバーを開く */
  openSidebar: () => void;
  /** ワークスペースを続けて移っている間か。この間は出さず、1 つ移るごとにサイドバーが伸び縮みしないようにする（#140） */
  walking: () => boolean;
  /** 今の Pane にキーを戻す */
  focusPane: () => void;
  /** 出している Tab の Pane（id）の、マシン。見分ける相手がいなければ undefined */
  machineOf: (pane: string) => PaneMachine | undefined;
}) {
  const [side, setSide] = createSignal<ShownSide>();
  const [el, setEl] = createSignal<HTMLElement>();
  const open = () => {
    if (!deps.sidebarOpen()) deps.openSidebar();
  };
  const host: SidebarHost = {
    place: () => (deps.sidebarOpen() ? el() : undefined),
    closed: () => !deps.sidebarOpen(),
    open,
    leave: deps.focusPane,
    onSide: (s) => setSide(s),
  };
  return {
    /** PaneGrid に渡す口 */
    host,
    /** App が出すものを出しているか */
    shown: () => side() !== undefined && !deps.walking(),
    /** 見出しに出すこと。どの Pane のものか、見分ける相手がいなければ undefined */
    heading: (): SideHeading | undefined => {
      const s = side();
      return s?.among
        ? {
            pane: s.pane,
            rects: s.among,
            machine: deps.machineOf(s.pane),
            name: s.side.name(),
          }
        : undefined;
    },
    /** 描く場所の要素を受け取る。無くなったら undefined */
    setPlace: (e: HTMLElement | undefined) => setEl(e),
    /** App が出すものに、キーを向ける。閉じているサイドバーは、先に開く。出すものが無ければ何もしない */
    focus() {
      if (!side()) return;
      open();
      // 開いた直後は、まだ描かれていない
      queueMicrotask(() => side()?.side.focus());
    },
  };
}
