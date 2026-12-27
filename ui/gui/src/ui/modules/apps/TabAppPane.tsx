import { createSignal, Show, type Component, type JSX } from "solid-js";
import { Dynamic } from "solid-js/web";

import type { PaneView } from "../../../panes/app.ts";
import type { PaneMachine } from "../../../features/sessions/paneMachine.ts";
import { PaneHead } from "../pane-head/PaneHead.tsx";
import type { TabAppKind, TabAppProps } from "./tabApp.ts";
import styles from "./TabAppPane.module.css";

/**
 * Tab に置く App の Pane。kisui が描くのは、枠と、上の端の帯のうち自分の部分だけ。帯の残りと、帯の下と、サイドバーの場所は
 * App に渡し、何が描かれているかは知らない。帯のどこを押しても、この Pane にキーが向く。
 */
export function TabAppPane(props: {
  app: Component<TabAppProps>;
  /** Tab の中身の種類。キーの一覧（`?`）が、どこで押したかを見分けるのに使う */
  kind: TabAppKind;
  id: string;
  view: PaneView;
  /** TabAppProps の context と同じ */
  context: TabAppProps["context"];
  /** 帯に出すマシン。見分ける相手がいなければ undefined */
  machine: PaneMachine | undefined;
}): JSX.Element {
  // Pane が出ている間、口は同じ
  const { view } = props;
  const [bar, setBar] = createSignal<HTMLElement>();
  return (
    <div
      class={`pane ${styles.pane}`}
      style={view.place()}
      hidden={view.hidden()}
      data-active={view.active() ? "" : undefined}
      data-place={props.kind}
      onFocusIn={() => view.onFocus()}
      onMouseDown={() => view.onFocus()}
    >
      <PaneHead machine={props.machine} appRef={setBar} />
      <div class={styles.body}>
        <Show when={bar()} keyed>
          {(el) => (
            <Dynamic
              component={props.app}
              id={props.id}
              bar={el}
              context={props.context}
              sidebar={view.sidebar}
              focusRef={view.focusRef}
            />
          )}
        </Show>
      </div>
    </div>
  );
}
