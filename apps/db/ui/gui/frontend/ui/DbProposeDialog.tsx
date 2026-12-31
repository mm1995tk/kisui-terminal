// コーディングエージェントが DB のタブの入力欄に SQL を書こうとしたとき（`kisui db propose`。#382）、入力欄に SQL があれば、
// 上書きしてよいかを聞く Dialog（キーは ConfirmCard.tsx）。どちらを選んでも SQL は実行しない。
// 聞く・答えを返すのは apps/db/ui/gui/frontend/features/proposeController.ts。
import { T } from "../i18n/index.ts";
import type { JSX } from "solid-js";

import type { DbProposeAsk } from "../features/proposeController.ts";
import { CardText } from "#ui-kit/components/card/Card.tsx";
import { ConfirmCard } from "#ui-kit/components/confirm/ConfirmCard.tsx";
import styles from "./DbProposeDialog.module.css";

/** 上書きしてよいかを聞く Dialog。答えは onReply に渡す（false はやめた）。上書きすると今の SQL が消えるので、実行のボタンは赤い。 */
export function DbProposeDialog(props: {
  ask: DbProposeAsk;
  onReply: (yes: boolean) => void;
}): JSX.Element {
  return (
    <ConfirmCard
      label={T("db.propose.label")}
      title={T("db.propose.title", { connection: props.ask.connection })}
      width={640}
      yes={T("db.propose.yes")}
      no={T("confirm.no")}
      danger
      asked
      onYes={() => props.onReply(true)}
      onNo={() => props.onReply(false)}
    >
      <CardText>
        {T("db.propose.text", {
          connection: props.ask.connection,
          machine: props.ask.machine,
        })}
      </CardText>
      <CardText>{T("db.propose.new")}</CardText>
      <pre class={styles.sql}>{props.ask.sql}</pre>
      <CardText>{T("db.propose.current")}</CardText>
      <pre class={styles.sql}>{props.ask.current}</pre>
    </ConfirmCard>
  );
}
