// ssh 先のターミナルのプログラム（Claude Code の /voice）が、このコンピュータのマイクで録りたいときに、許すかを聞く Dialog（#717）。
// 決まりは features/mic/mic.ts と mic_prompt.ts。選ぶのは「Do not allow」「Allow once」「Always allow on <Machine>」。
// 今回だけ許すのは y、いつも許すのは a（confirm.tsx）。
// プログラムの名前は ssh 先が決めた字なので、どのマシンかとは別の所（括弧の中）に出す。
import { Show, type JSX } from "solid-js";

import { T } from "../../../../i18n/index.ts";
import {
  canAllowMic,
  currentMicPrompt,
} from "../../../../features/mic/mic_prompt.ts";
import { CardText } from "#support/ui/components/card/card.tsx";
import { ConfirmCard } from "#support/ui/components/confirm/confirm.tsx";

/** 頼みが無ければ何も出さない。 */
export function MicDialog(): JSX.Element {
  return (
    <Show when={currentMicPrompt()} keyed>
      {(ask) => {
        const { machine, tab, program } = ask.info;
        return (
          <ConfirmCard
            label={T("mic.label")}
            title={T("mic.title")}
            yes={T("mic.once")}
            no={T("confirm.deny")}
            always={T("mic.always", { machine })}
            asked
            canAllow={canAllowMic()}
            onYes={() => ask.resolve(true)}
            onAlways={() => {
              ask.always();
              ask.resolve(true);
            }}
            onNo={() => ask.resolve(false)}
          >
            <CardText>
              {T("mic.ask", {
                machine,
                tab,
                program: program ? T("mic.program", { name: program }) : "",
              })}
            </CardText>
            <CardText>{T("mic.send", { machine })}</CardText>
            <CardText>{T("mic.alwaysNote", { machine })}</CardText>
          </ConfirmCard>
        );
      }}
    </Show>
  );
}
