// ssh 先のターミナルのプログラム（Claude Code の /voice）が、このコンピュータのマイクで録りたいときに、許すかを聞く Dialog（#717）。
// 決まりは features/mic/mic.ts と micPrompt.ts。選ぶのは「Do not allow」「Allow once」「Always allow on <Machine>」。
// 「Do not allow」を最初のボタンにして、開いたときのフォーカスを置く（急いで Enter を押しても、何も許さない）。Esc も断り。
// プログラムの名前は ssh 先が決めた字なので、どのマシンかとは別の所（括弧の中）に出す。
import { Show, type JSX } from "solid-js";

import { T } from "../../../i18n/index.ts";
import {
  canAllowMic,
  currentMicPrompt,
} from "../../../features/mic/micPrompt.ts";
import { Button } from "../../components/Button.tsx";
import {
  ModalCard,
  CardBody,
  CardTitle,
  CardText,
  CardActions,
} from "../../components/Card.tsx";

/** 頼みが無ければ何も出さない。 */
export function MicDialog(): JSX.Element {
  return (
    <Show when={currentMicPrompt()} keyed>
      {(ask) => {
        const { machine, tab, program } = ask.info;
        const deny = () => ask.resolve(false);
        return (
          <ModalCard
            label={T("mic.label")}
            onCancel={deny}
            header={<CardTitle>{T("mic.title")}</CardTitle>}
            footer={
              <CardActions>
                {/* 最初のボタン（開いたときにフォーカスが来る）は「Do not allow」 */}
                <Button onClick={deny}>{T("mic.deny")}</Button>
                <Button
                  disabled={!canAllowMic()}
                  onClick={() => ask.resolve(true)}
                >
                  {T("mic.once")}
                </Button>
                <Button
                  variant="primary"
                  disabled={!canAllowMic()}
                  onClick={() => {
                    ask.always();
                    ask.resolve(true);
                  }}
                >
                  {T("mic.always", { machine })}
                </Button>
              </CardActions>
            }
          >
            <CardBody>
              <CardText>
                {T("mic.ask", {
                  machine,
                  tab,
                  program: program ? T("mic.program", { name: program }) : "",
                })}
              </CardText>
              <CardText>{T("mic.send", { machine })}</CardText>
              <CardText>{T("mic.alwaysNote", { machine })}</CardText>
            </CardBody>
          </ModalCard>
        );
      }}
    </Show>
  );
}
