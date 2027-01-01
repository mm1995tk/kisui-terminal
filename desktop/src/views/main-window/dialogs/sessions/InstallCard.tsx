// kisui が無いマシンに入れてよいかを聞く Dialog（C6）。何を・どこから・どこへ入れるかを見せ、
// 入れると決められるまで何もしない（キーは ConfirmCard.tsx）。
import { T } from "../../../../i18n/index.ts";
import { Show, type JSX } from "solid-js";

import type { SessionState } from "../../../../features/sessions/session.ts";
import { CardError, CardText } from "#ui-kit/components/card/Card.tsx";
import { ConfirmCard } from "#ui-kit/components/confirm/ConfirmCard.tsx";

/**
 * kisui が無いマシン（target）に、GUI と同じ版の kisui を入れてよいかを聞く Dialog。
 * 入れる版・取ってくる所・入れる先（state.plan）と、前に失敗した理由（state.error）を見せる。
 * 入れるなら onYes、入れないなら onNo を呼ぶ。起動時の自動接続でも開くので、打つ手が止まるまで y を受けない（asked）。
 */
export function InstallCard(props: {
  /** マシンの表示名 */
  target: string;
  state: Extract<SessionState, { kind: "needs-install" }>;
  onYes: () => void;
  onNo: () => void;
}): JSX.Element {
  return (
    <ConfirmCard
      label={T("installCard.label")}
      title={T("installCard.title", { target: props.target })}
      yes={T("installCard.yes")}
      no={T("installCard.no")}
      asked
      status={
        <Show when={props.state.error}>
          <CardError role="alert">{props.state.error}</CardError>
        </Show>
      }
      onYes={props.onYes}
      onNo={props.onNo}
    >
      <CardText>
        {T("installCard.text", {
          target: props.target,
          version: props.state.plan.version,
          url: props.state.plan.release_url,
          path: props.state.plan.path,
        })}
      </CardText>
      <CardText>{T("installCard.verify")}</CardText>
    </ConfirmCard>
  );
}
