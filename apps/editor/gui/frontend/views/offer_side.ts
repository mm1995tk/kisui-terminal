import {
  createEffect,
  createMemo,
  on,
  onCleanup,
  type Accessor,
} from "solid-js";

import type { PaneSidebar } from "#desktop/panes/app.ts";
import { firstTree } from "../features/view_tree.ts";
import type { View } from "../../schema/wire.ts";
import type { EditorUi } from "./context.ts";

/**
 * shj のサイドバーの中身 side を、kisui のサイドバーに出すと申し出る。folder は、そのフォルダの名前。サイドバーの開け閉めは、
 * shj に知らせる。
 */
export function offerSide(
  sidebar: PaneSidebar,
  side: Accessor<View | null>,
  folder: Accessor<string>,
  ui: Pick<EditorUi, "focus" | "send">,
): void {
  createEffect(
    on(sidebar.closed, (c) => ui.send({ t: "sideOpen", on: !c }), {
      defer: true,
    }),
  );
  // 項目が替わるたびに渡し直さない
  const has = createMemo(() => side() !== null);
  const focus = () => {
    ui.focus();
    const key = firstTree(side());
    if (key !== undefined) ui.send({ t: "node", key, row: -1, clicks: 1 });
  };
  createEffect(() =>
    sidebar.offer(has() ? { name: folder, focus } : undefined),
  );
  onCleanup(() => sidebar.offer(undefined));
}
