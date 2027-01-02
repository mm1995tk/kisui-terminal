// 閉じてよいかを聞く Dialog（confirm.tsx の ConfirmCard）。行の無い操作（コマンド・ペインを閉じる操作・Detached Window）のときに出す。
// 一覧の行の操作は、その行の中で聞く（同じファイルの ConfirmInline。失うものの文は close_loss_text.ts）。閉じると決められるまで何もしない。
import { T } from "../../../i18n/index.ts";
import { For, Show, type JSX } from "solid-js";

import type { CloseLoss } from "../../../features/workspaces/close_ask.ts";
import { CardText } from "#support/ui/components/card/card.tsx";
import { ConfirmCard } from "#support/ui/components/confirm/confirm.tsx";

/** 閉じるもの */
export type CloseWhat = "workspace" | "tab" | "pane";

/**
 * what（名前は name）を閉じてよいかを聞く Dialog。losses は、閉じると一緒に失うもの（見出し・文・主ボタンが変わる。
 * 文は 1 つに 1 段）。
 * 閉じるなら onYes、やめるなら onNo を呼ぶ（キーは ConfirmCard）。
 */
export function CloseCard(props: {
  what: CloseWhat;
  /** 表示名（名前の無いペインでは省く） */
  name?: string;
  losses?: readonly CloseLoss[];
  onYes: () => void;
  onNo: () => void;
}): JSX.Element {
  const label = () => T(`closeCard.${props.what}`);
  const losses = () => props.losses ?? [];
  const title = () => {
    const [loss, ...more] = losses();
    // いくつも失うなら、見出しで 1 つだけを言わない（文に全部出す）
    if (!loss || more.length) return label();
    return typeof loss === "object"
      ? T("closeCard.held", { what: loss.name })
      : T(`closeCard.${loss}`);
  };
  const yes = () => {
    if (!losses().length) return T("closeCard.yes");
    return T(
      losses().every((loss) => loss === "running")
        ? "closeCard.yes.end"
        : "closeCard.yes.discard",
    );
  };
  const text = (loss: CloseLoss) => {
    const name = props.name ?? "";
    // 名前の無いペイン（失うものは、動いているプログラムだけ）
    if (!name && loss === "running") return T("closeCard.running.unnamed");
    return typeof loss === "object"
      ? T("closeCard.held.text", { name, what: loss.what })
      : T(`closeCard.${loss}.text`, { name });
  };
  return (
    <ConfirmCard
      label={label()}
      title={title()}
      yes={yes()}
      no={T("confirm.no")}
      danger
      onYes={props.onYes}
      onNo={props.onNo}
    >
      <Show
        when={losses().length}
        fallback={
          <CardText>{T("closeCard.text", { name: props.name ?? "" })}</CardText>
        }
      >
        <For each={losses()}>{(loss) => <CardText>{text(loss)}</CardText>}</For>
      </Show>
    </ConfirmCard>
  );
}
