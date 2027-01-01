import type { Component, JSX } from "solid-js";
import { Dynamic } from "solid-js/web";

import type { PaneView } from "../../../panes/app.ts";
import type { PaneMachine } from "../../../features/sessions/paneMachine.ts";
import { AppFrame } from "./AppFrame.tsx";
import type { FileAppProps } from "./fileApp.ts";

/** ファイルのペイン（動画・画像・PDF）。中と、帯のファイルの名前と × は、App の部品が描く。 */
export function FileAppPane(
  props: {
    app: Component<FileAppProps>;
    view: PaneView;
    /** 帯に出すマシン。見分ける相手がいなければ undefined */
    machine: PaneMachine | undefined;
  } & Pick<FileAppProps, "pane" | "read" | "context" | "onClose" | "onLeave">,
): JSX.Element {
  return (
    <AppFrame kind={props.pane.kind} view={props.view} machine={props.machine}>
      {(app) => (
        <Dynamic
          component={props.app}
          pane={props.pane}
          read={props.read}
          bar={app.bar}
          context={props.context}
          hidden={props.view.hidden() || props.view.behind()}
          onClose={props.onClose}
          onLeave={props.onLeave}
          focusRef={app.focusRef}
        />
      )}
    </AppFrame>
  );
}
