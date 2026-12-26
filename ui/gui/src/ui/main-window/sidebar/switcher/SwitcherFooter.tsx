// Workspace switcher の Key footer。サイドバーの下の端（いつも同じ所）に、今キーの効く列の操作を出す。
import { Show, type JSX } from "solid-js";

import { CardText } from "../../../components/Card.tsx";
import { KeyFooter } from "../../../components/KeyFooter.tsx";
import { closeLossText } from "../../../modules/closing/closeLossText.ts";
import type { Switcher } from "./createSwitcher.ts";
import { switcherFooter } from "./switcherKey.ts";
import { glass } from "../../../components/Glass.tsx";
import "./switcher.css";

/** サイドバーの下の端に重ねる Key footer。 */
export function SwitcherFooter(props: { switcher: Switcher }): JSX.Element {
  const ask = () => props.switcher.asking();
  return (
    <div class="card switcher-footer" {...glass("on")}>
      <KeyFooter
        note={
          // ワークスペースの行には、失うものの文を置く幅が無いので、ここに出す（タブの行は、行のすぐ下に出る）
          <Show when={ask()?.key === undefined && closeLossText(ask()?.loss)}>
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
