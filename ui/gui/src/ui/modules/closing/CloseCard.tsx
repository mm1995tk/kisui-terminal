// 閉じてよいかを聞く Dialog（ConfirmCard.tsx）。行の無い操作（コマンド・ペインを閉じる操作・Detached Window）のときに出す。
// 一覧の行の操作は、その行の中で聞く（ConfirmInline.tsx。失うものの文は closeLossText.ts）。閉じると決められるまで何もしない。
import { T } from "../../../i18n/index.ts";
import type { JSX } from "solid-js";

import type { CloseLoss } from "../../../features/workspaces/closeAsk.ts";
import { CardText } from "#ui-kit/components/card/Card.tsx";
import { ConfirmCard } from "#ui-kit/components/confirm/ConfirmCard.tsx";

/** 閉じるもの */
export type CloseWhat = "workspace" | "tab" | "pane";

/**
 * what（名前は name）を閉じてよいかを聞く Dialog。loss は、閉じると一緒に失うもの（見出し・文・主ボタンが変わる）。
 * 閉じるなら onYes、やめるなら onNo を呼ぶ（キーは ConfirmCard）。
 */
export function CloseCard(props: {
  what: CloseWhat;
  /** 表示名（名前の無いペインでは省く） */
  name?: string;
  loss?: CloseLoss;
  onYes: () => void;
  onNo: () => void;
}): JSX.Element {
  const label = () => T(`closeCard.${props.what}`);
  const title = () => {
    const { loss } = props;
    if (!loss) return label();
    return typeof loss === "object"
      ? T("closeCard.held", { what: loss.name })
      : T(`closeCard.${loss}`);
  };
  const yes = () => {
    if (!props.loss) return T("closeCard.yes");
    return T(
      props.loss === "running" ? "closeCard.yes.end" : "closeCard.yes.discard",
    );
  };
  const text = () => {
    const name = props.name ?? "";
    if (!props.loss) return T("closeCard.text", { name });
    // 名前の無いペイン（失うものは、動いているプログラムだけ）
    if (!name && props.loss === "running")
      return T("closeCard.running.unnamed");
    return typeof props.loss === "object"
      ? T("closeCard.held.text", { name, what: props.loss.what })
      : T(`closeCard.${props.loss}.text`, { name });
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
      <CardText>{text()}</CardText>
    </ConfirmCard>
  );
}
