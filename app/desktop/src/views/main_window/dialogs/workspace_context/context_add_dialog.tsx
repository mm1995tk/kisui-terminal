// `kisui workspace context add` が Workspace context に、`kisui global-context add` が Global context（#736）に足そうとしたとき、許すかを人に聞く Dialog。決まりは
// features/workspace_context/add_prompt.ts と context-commands.ts。毎回聞き、答えを覚えない。
// 頼んだ Machine と Terminal tab の名前、足す先のワークスペース、足すもの（題・URL、または Machine とパス）を、省かずに全部出す
// （等幅で折り返す。足すものの字の検査は聞く前に済んでいて、Machine・Terminal tab・ワークスペースの名前は、出してはいけない字を含めば id に代えてある。context-commands.ts）。頼みが重なったら 1 つずつ出し、後ろで待っている数を出す。
// 答えるキーは confirm.tsx。
import { T } from "../../../../i18n/index.ts";
import { Show, type JSX } from "solid-js";

import { CardText } from "#support/ui/components/card/card.tsx";
import { ConfirmCard } from "#support/ui/components/confirm/confirm.tsx";
import {
  canAllowContextAdd,
  currentContextAdd,
  waitingContextAdds,
  type ContextAddAsk,
} from "../../../../features/workspace_context/add_prompt.ts";

/** 見出しと中身の 1 組（中身は等幅で、折り返して全部出す）。 */
function Item(props: { label: string; value: string }): JSX.Element {
  return (
    <>
      <dt>{props.label}</dt>
      <dd>{props.value}</dd>
    </>
  );
}

/** 頼んだところと、足すものの欄。 */
function Fields(props: { ask: ContextAddAsk }): JSX.Element {
  const a = () => props.ask;
  const item = () => a().item;
  return (
    <dl class="approval-items">
      <Item label={T("contextAsk.field.machine")} value={a().machine} />
      <Item label={T("contextAsk.field.tab")} value={a().tab} />
      {/* Global context に足すときは、足す先が見出しで決まっているので、欄を出さない */}
      <Show when={a().workspace}>
        {(w) => <Item label={T("contextAsk.field.workspace")} value={w()} />}
      </Show>
      <Item
        label={T("contextAsk.field.title")}
        value={item().title || T("contextAsk.noTitle")}
      />
      {(() => {
        const it = item();
        return it.kind === "url" ? (
          <Item label={T("contextAsk.field.url")} value={it.url} />
        ) : (
          <>
            {/* パスの Machine は、いつも頼んだ Machine（context-commands.ts）。上と同じ、画面の名前で出す */}
            <Item
              label={T("contextAsk.field.pathMachine")}
              value={a().machine}
            />
            <Item label={T("contextAsk.field.path")} value={it.path} />
          </>
        );
      })()}
    </dl>
  );
}

/** 頼みが無ければ何も出さない。 */
export function ContextAddDialog(): JSX.Element {
  return (
    <Show when={currentContextAdd()} keyed>
      {(ask) => (
        <ConfirmCard
          label={T(
            ask.workspace === undefined
              ? "contextAsk.global.label"
              : "contextAsk.label",
          )}
          title={T(
            ask.workspace === undefined
              ? "contextAsk.global.title"
              : "contextAsk.title",
          )}
          yes={T("contextAsk.allow")}
          no={T("confirm.deny")}
          asked
          canAllow={canAllowContextAdd()}
          onYes={() => ask.resolve(true)}
          onNo={() => ask.resolve(false)}
        >
          <CardText>
            {ask.workspace === undefined
              ? T("contextAsk.global.lead", {
                  machine: ask.machine,
                  tab: ask.tab,
                })
              : T("contextAsk.lead", {
                  machine: ask.machine,
                  tab: ask.tab,
                  workspace: ask.workspace,
                })}
          </CardText>
          <Fields ask={ask} />
          <Show when={waitingContextAdds() > 0}>
            <CardText role="status">
              {T("contextAsk.waiting", { count: waitingContextAdds() })}
            </CardText>
          </Show>
        </ConfirmCard>
      )}
    </Show>
  );
}
