// 自動更新の知らせ（C8）。起動したら 1 度だけ新しい版があるかを native 側に聞き（`kisui update` でも調べ直す。store.ts）、あれば右下の知らせ（views/main-window/notifications/Notices.tsx）に積む。
// 入れ替えは「更新して再起動」を押したときだけ行う（編集中に勝手に起動し直さないため）。
// 自動更新は AppImage と .dmg の版だけが持つ。Nix で作る版では native 側がいつも「無い」と答えるので、何も出ない。
import { T } from "../../../i18n/index.ts";
import { onMount, Show, type JSX } from "solid-js";

import "#ui-kit/components/card/card.css";
import { IS_MAC } from "../../../features/commands/guiKeys.ts";
import { leaderKeyName } from "../../../features/commands/commands.ts";
import type { Updates } from "../../../features/updates/store.ts";
import { Button } from "#ui-kit/components/button/Button.tsx";
import {
  CardBody,
  CardTitle,
  CardText,
  CardError,
  CardActions,
} from "#ui-kit/components/card/Card.tsx";
import { glass } from "#ui-kit/components/glass/Glass.tsx";

export function UpdateBar(props: { updates: Updates }): JSX.Element {
  const u = props.updates;
  onMount(() => u.checkOnStart());

  return (
    <Show when={u.info()}>
      {(info) => (
        <aside
          class="card card-notice"
          {...glass("float")}
          role="status"
          aria-label={T("update.label")}
        >
          <CardBody>
            <CardTitle level={2}>
              {T("update.title", { version: info().version })}
            </CardTitle>
            <CardText>
              {T("update.text", {
                current: info().current,
                leader: leaderKeyName(IS_MAC),
              })}
            </CardText>
            <Show when={u.error()}>
              <CardError role="alert">{u.error()}</CardError>
            </Show>
          </CardBody>
          <CardActions>
            <Button disabled={u.busy()} onClick={() => u.dismiss()}>
              {T("update.later")}
            </Button>
            <Button
              variant="primary"
              busy={u.busy()}
              onClick={() => void u.install()}
            >
              {u.busy() ? T("update.busy") : T("update.install")}
            </Button>
          </CardActions>
        </aside>
      )}
    </Show>
  );
}
