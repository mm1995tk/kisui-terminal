// ワークスペースを閉じるとき、プログラムが動いているターミナルか、保存していない変更のある App があれば出す確認の Dialog
// （ConfirmCard.tsx）。閉じると決められるまで何もしない。
import { T } from "../../../i18n/index.ts";
import type { JSX } from "solid-js";

import type { CloseRefusal } from "../../../features/sessions/closing.ts";
import { CardText } from "../../components/Card.tsx";
import { ConfirmCard } from "../../components/ConfirmCard.tsx";

/**
 * 動いているプログラムを終わらせて（reason が unsaved なら、保存していない変更を捨てて）、ワークスペースを閉じてよいかを聞く Dialog。
 * 閉じるなら onYes、やめるなら onNo を呼ぶ（キーは ConfirmCard）。
 */
export function CloseWorkspaceCard(props: {
  /** ワークスペース（tab なら、ターミナルのタブ）の表示名 */
  name: string;
  /** 閉じるのがターミナルのタブ 1 つのとき "tab"（文が変わる）。省くとワークスペース */
  kind?: "workspace" | "tab";
  /** 確かめる理由 */
  reason: CloseRefusal;
  onYes: () => void;
  onNo: () => void;
}): JSX.Element {
  const unsaved = () => props.reason === "unsaved";
  const what = () => (props.kind === "tab" ? "closeTab" : "closeWorkspace");
  return (
    <ConfirmCard
      label={T(`${what()}.label`)}
      title={T(unsaved() ? "closeUnsaved.title" : `${what()}.title`)}
      yes={T(unsaved() ? "closeUnsaved.yes" : "closeWorkspace.yes")}
      no={T("confirm.no")}
      danger
      onYes={props.onYes}
      onNo={props.onNo}
    >
      <CardText>
        {T(`${what()}.${unsaved() ? "unsaved" : "text"}`, {
          name: props.name,
        })}
      </CardText>
    </ConfirmCard>
  );
}
