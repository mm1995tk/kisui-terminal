import type { Component, JSX } from "solid-js";
import { Dynamic } from "solid-js/web";

import type { PaneView } from "../../../panes/app.ts";
import type { PaneMachine } from "../../../features/sessions/paneMachine.ts";
import { AppFrame } from "./AppFrame.tsx";
import type { TabAppKind, TabAppProps } from "./tabApp.ts";

/** Tab に置く App の Pane。枠の中の App に、サイドバーの場所も渡す。 */
export function TabAppPane(props: {
  app: Component<TabAppProps>;
  /** Tab の中身の種類 */
  kind: TabAppKind;
  id: string;
  view: PaneView;
  /** TabAppProps の context と同じ */
  context: TabAppProps["context"];
  /** 帯に出すマシン。見分ける相手がいなければ undefined */
  machine: PaneMachine | undefined;
}): JSX.Element {
  return (
    <AppFrame kind={props.kind} view={props.view} machine={props.machine}>
      {(app) => (
        <Dynamic
          component={props.app}
          id={props.id}
          bar={app.bar}
          context={props.context}
          sidebar={props.view.sidebar}
          focusRef={app.focusRef}
        />
      )}
    </AppFrame>
  );
}
