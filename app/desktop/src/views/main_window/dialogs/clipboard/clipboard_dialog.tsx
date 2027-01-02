// ターミナルのプログラムが OS のクリップボードを読もうとしたとき（kitty の OSC 5522）と、`kisui clipboard history` が
// クリップボードの履歴を読もうとしたとき（#517）に、許すかをユーザーに聞く Dialog。
// ssh 先のプログラムが手元のクリップボード（パスワードなど）を読めてしまうので、そのたびに聞く。
import { T } from "../../../../i18n/index.ts";
import { Show, type JSX } from "solid-js";

import { CardText } from "#support/ui/components/card/card.tsx";
import { ConfirmCard } from "#support/ui/components/confirm/confirm.tsx";
import { describeMimes } from "../../../../features/clipboard/clipboard.ts";
import {
  canAllowReadPrompt,
  currentReadPrompt,
  type ReadAsk,
} from "../../../../features/clipboard/clipboard_prompt.ts";

/** 頼みの種類ごとの見出し。 */
const title = (a: ReadAsk) =>
  a.kind === "history"
    ? T("clipboardAsk.history.title")
    : T("clipboardAsk.title");

/** 頼みの種類ごとの本文。 */
function body(a: ReadAsk): JSX.Element {
  if (a.kind === "history")
    return (
      <>
        <CardText>{T("clipboardAsk.history.text", { tab: a.tab })}</CardText>
        <CardText>{T("clipboardAsk.history.range")}</CardText>
      </>
    );
  return (
    <>
      <CardText>{T("clipboardAsk.text")}</CardText>
      <CardText>
        {T("clipboardAsk.kinds", { kinds: describeMimes(a.mimes) })}
      </CardText>
    </>
  );
}

/** 頼みが無ければ何も出さない。 */
export function ClipboardDialog(): JSX.Element {
  return (
    <Show when={currentReadPrompt()} keyed>
      {(ask) => (
        <ConfirmCard
          label={T("clipboardAsk.label")}
          title={title(ask)}
          yes={T("clipboardAsk.allow")}
          no={T("confirm.deny")}
          asked
          canAllow={canAllowReadPrompt()}
          onYes={() => ask.resolve(true)}
          onNo={() => ask.resolve(false)}
        >
          {body(ask)}
        </ConfirmCard>
      )}
    </Show>
  );
}
