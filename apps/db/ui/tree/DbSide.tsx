// DB の Pane が、サイドバーに出すもの（接続のスキーマとテーブルの木）。
import { onCleanup, onMount, Show, type JSX } from "solid-js";
import { Portal } from "solid-js/web";

import type { PaneSidebar } from "#base/panes/app.ts";
import { DbTree, type DbTreeProps } from "./DbTree.tsx";

/** 接続の木を、サイドバーに出す。 */
export function DbSide(props: {
  sidebar: PaneSidebar;
  tree: DbTreeProps;
}): JSX.Element {
  // Pane が出ている間、口は同じ
  const { sidebar } = props;
  onMount(() =>
    sidebar.offer({
      focus: () =>
        sidebar
          .place()
          ?.querySelector<HTMLElement>('[data-place="dbTree"]')
          ?.focus(),
    }),
  );
  onCleanup(() => sidebar.offer(undefined));
  return (
    <Show when={sidebar.place()} keyed>
      {(place) => (
        <Portal mount={place}>
          <DbTree {...props.tree} />
        </Portal>
      )}
    </Show>
  );
}
