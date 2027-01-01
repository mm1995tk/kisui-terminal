// Workspace switcher の Key footer。ワークスペースの一覧の下に、今キーの効く列の操作を出す。
import { Show, type JSX } from "solid-js";

import { CardText } from "#ui-kit/components/card/Card.tsx";
import { KeyFooter } from "#ui-kit/components/key-guide/KeyFooter.tsx";
import { closeLossText } from "../../../modules/closing/closeLossText.ts";
import type { Switcher } from "./createSwitcher.ts";
import { switcherFooter } from "./switcherKey.ts";
import { glass } from "#ui-kit/components/glass/Glass.tsx";
import "./switcher.css";

/** ワークスペースの一覧の下に置く Key footer。 */
export function SwitcherFooter(props: { switcher: Switcher }): JSX.Element {
  const ask = () => props.switcher.asking();
  return (
    <div class="card switcher-footer" {...glass("on")}>
      <KeyFooter
        note={
          // ワークスペースの行には、失うものの文を置く幅が無いので、ここに出す（タブの行は、行のすぐ下に出る）
          <Show when={ask()?.key === undefined && closeLossText(ask()?.losses)}>
            {(n) => (
              <CardText role="alert" class="confirm-note">
                {n()}
              </CardText>
            )}
          </Show>
        }
        rows={switcherFooter(props.switcher.footerState())}
      />
    </div>
  );
}
