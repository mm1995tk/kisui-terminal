// Storybook で、ブラウザの部品を、アプリと同じ Pane の枠と帯（app_pane.tsx の AppFrame）の中に出すための枠。
import type { ComponentProps, JSX } from "solid-js";

import "#desktop/panes/pane.css";
import type { PaneView } from "#desktop/panes/app.ts";
import { AppFrame } from "#desktop/views/modules/apps/app_pane.tsx";
import { UrlBar } from "./bar.tsx";

const VIEW: PaneView = {
  active: () => true,
  hidden: () => false,
  behind: () => false,
  leaving: () => false,
  settled: () => true,
  place: () => ({ inset: "0" }),
  onFocus() {},
  focusRef() {},
  onDrawn() {},
};

/** 帯に URL バーを出した、内蔵ブラウザの Pane。children は、帯の下（ページを出す場所）に出す。 */
export function UrlBarPane(
  props: Omit<ComponentProps<typeof UrlBar>, "bar"> & {
    height: number;
    proxied?: boolean;
    children?: JSX.Element;
  },
): JSX.Element {
  return (
    <div style={{ position: "relative", height: `${props.height}px` }}>
      <AppFrame
        kind="browser"
        view={VIEW}
        machine={undefined}
        proxied={props.proxied}
      >
        {(app) => (
          <>
            <UrlBar {...props} bar={app.bar} />
            <div class="browser-area">{props.children}</div>
          </>
        )}
      </AppFrame>
    </div>
  );
}
