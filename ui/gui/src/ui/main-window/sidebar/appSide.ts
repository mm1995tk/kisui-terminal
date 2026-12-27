// サイドバーの、Pane の App が出すもの（ファイルの木など。ui/gui/src/panes/app.ts の PaneSidebar）の置き場。
// 中身は App が描く。ここは、出すものがあるかと、描く場所の要素を持つだけ。
import { createSignal } from "solid-js";

import type { PaneSide } from "../../../panes/app.ts";
import type { SidebarHost } from "../../../panes/createPaneSides.ts";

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
}) {
  const [side, setSide] = createSignal<PaneSide>();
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
    /** 描く場所の要素を受け取る。無くなったら undefined */
    setPlace: (e: HTMLElement | undefined) => setEl(e),
    /** App が出すものに、キーを向ける。閉じているサイドバーは、先に開く。出すものが無ければ何もしない */
    focus() {
      if (!side()) return;
      open();
      // 開いた直後は、まだ描かれていない
      queueMicrotask(() => side()?.focus());
    },
  };
}
