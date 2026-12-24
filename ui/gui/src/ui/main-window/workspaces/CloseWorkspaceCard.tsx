// ワークスペースを閉じるとき、プログラムが動いているターミナルか、保存していない変更のある App があれば出す確認の Dialog
// （Card.tsx の ModalCard）。閉じると決められるまで何もしない。Esc は「やめる」。
import { T } from "../../../i18n/index.ts";
import type { JSX } from "solid-js";

import type { CloseRefusal } from "../../../features/sessions/closing.ts";
import { Button } from "../../components/Button.tsx";
import {
  ModalCard,
  CardBody,
  CardTitle,
  CardText,
  CardActions,
} from "../../components/Card.tsx";

/**
 * 動いているプログラムを終わらせて（reason が unsaved なら、保存していない変更を捨てて）、ワークスペースを閉じてよいかを聞く Dialog。
 * 閉じるなら onYes、「やめる」と Esc で onNo を呼ぶ。ユーザーの操作で開くが、誤って
 * 打っていた Enter が押さないよう、フォーカスはボタンではなく Dialog そのものに置く。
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
    <ModalCard
      label={T(`${what()}.label`)}
      onCancel={props.onNo}
      focusSelf
      header={
        <CardTitle>
          {T(unsaved() ? "closeUnsaved.title" : `${what()}.title`)}
        </CardTitle>
      }
      footer={
        <CardActions>
          <Button onClick={props.onNo}>{T("button.cancelAlt")}</Button>
          <Button variant="primary" onClick={props.onYes}>
            {T(unsaved() ? "closeUnsaved.yes" : "closeWorkspace.yes")}
          </Button>
        </CardActions>
      }
    >
      <CardBody>
        <CardText>
          {T(`${what()}.${unsaved() ? "unsaved" : "text"}`, {
            name: props.name,
          })}
        </CardText>
      </CardBody>
    </ModalCard>
  );
}
