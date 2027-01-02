// ssh 先のマシンに、手元の PC のペインの操作を許す Dialog。時間を決めて許す（PaneGrantDialog）のと、頼みごとに許すかを聞く（PaneApprovalDialog）。
import { Match, Show, Switch, type JSX, createSignal } from "solid-js";

import { T } from "../../../../i18n/index.ts";
import {
  canAllowPaneApproval,
  currentPaneApproval,
  type PaneApproval,
} from "../../../../features/sessions/pane_approval.ts";
import {
  CardText,
  ModalCard,
  CardBody,
  CardTitle,
  CardError,
  CardActions,
} from "#support/ui/components/card/card.tsx";
import { ConfirmCard } from "#support/ui/components/confirm/confirm.tsx";
import { isComposingKey } from "#support/ui/ime.ts";
import {
  GRANT_DEFAULT,
  parseGrantTime,
} from "../../../../features/sessions/pane_grant.ts";
import { Button } from "#support/ui/components/button/button.tsx";
import { Field, Input } from "#support/ui/components/input/input.tsx";

// ssh 先のマシンのペインに、手元の PC のペインの操作（kisui pane … --machine local）を、時間を決めて許す Dialog
// （マシンのダイアログ（リーダーの m）の p で、その上に出す）。決まりは features/sessions/pane_grant.ts。
// 入れるのは時間だけ（"30m"・"1h"・"1h30m"。DB の権限の引き上げと同じ書き方）。「Allow」と Enter で、呼んだ側が許して Dialog を閉じる。
// 読めない時間・長すぎる時間は、理由を出して直せるようにする。

/**
 * 時間を決めて許す Dialog。machine はマシンの名前（出すだけ）。onSubmit は「Allow」と Enter で、読めた時間（秒）を渡して呼ぶ。
 * onCancel は「Cancel」と Esc で呼ぶ。
 */
export function PaneGrantDialog(props: {
  machine: string;
  onSubmit: (seconds: number) => void;
  onCancel: () => void;
}): JSX.Element {
  const [time, setTime] = createSignal(GRANT_DEFAULT);
  const [error, setError] = createSignal<string | undefined>();

  function submit() {
    const r = parseGrantTime(time());
    if ("error" in r) setError(r.error);
    else props.onSubmit(r.seconds);
  }
  function onKeyDown(e: KeyboardEvent) {
    if (isComposingKey(e)) return;
    if (e.key === "Enter") {
      e.preventDefault();
      submit();
    }
  }

  return (
    <ModalCard
      label={T("paneGrant.title")}
      onCancel={props.onCancel}
      header={<CardTitle>{T("paneGrant.title")}</CardTitle>}
      status={
        <Show when={error()}>
          {(e) => <CardError role="alert">{e()}</CardError>}
        </Show>
      }
      footer={
        <CardActions>
          <Button onClick={props.onCancel}>{T("button.cancel")}</Button>
          <Button variant="primary" onClick={submit}>
            {T("paneGrant.allow")}
          </Button>
        </CardActions>
      }
    >
      <CardBody>
        <CardText>{T("paneGrant.lead", { machine: props.machine })}</CardText>
        <Field>
          {T("paneGrant.time")}
          <Input
            type="text"
            value={time()}
            onInput={(e) => {
              setTime(e.currentTarget.value);
              setError(undefined);
            }}
            onKeyDown={onKeyDown}
            autofocus
          />
        </Field>
      </CardBody>
    </ModalCard>
  );
}

// ssh 先のマシンのペインが、手元の PC のペインに頼んだこと（kisui pane … --machine local）を、許すかを聞く Dialog。
// 出るのは、人がそのマシンに時間を決めて許している間（マシンのダイアログの p）だけ。決まりは features/sessions/pane_approval.ts。
//
// - ペインを作る頼み：動かすコマンド・フォルダ・名前・入れるワークスペースを、省かずに全部見せる。選ぶのは
//   断る（n）・「Allow, ask each time」（y。作ったペインへの操作も毎回聞く）・「Allow, do not ask for this pane」（a。以後聞かない）。
// - 「毎回聞く」ペインへの操作（send・keys・read・close）：送る字・押すキーを全部見せる。選ぶのは、断る（n）・「Allow」（y）。
// 答えるキーは confirm.tsx。
// どのマシンの頼みか（Dialog が知っている名前）は、そのマシンが決めた字（コマンド・名前・送る字）とは別の所に出す。

/** 見出しと中身の 1 組（中身は、そのマシンが決めた字。等幅で、折り返して全部出す）。 */
function Item(props: { label: string; value: string }): JSX.Element {
  return (
    <>
      <dt>{props.label}</dt>
      <dd>{props.value}</dd>
    </>
  );
}

/** コマンドの語を、区切りが分かるように 1 行にする（空白や引用符を含む語は JSON の書き方で囲む）。 */
function commandText(argv: readonly string[]): string {
  return argv
    .map((a) => (/^[A-Za-z0-9_@%+=:,./-]+$/.test(a) ? a : JSON.stringify(a)))
    .join(" ");
}

function OpenBody(props: {
  ask: Extract<PaneApproval, { kind: "open" }>;
}): JSX.Element {
  const a = () => props.ask;
  return (
    <dl class="approval-items">
      <Item
        label={T("paneApproval.field.command")}
        value={
          a().argv.length > 0 ? commandText(a().argv) : T("paneApproval.shell")
        }
      />
      <Item
        label={T("paneApproval.field.cwd")}
        value={a().cwd || T("paneApproval.startDir")}
      />
      <Item label={T("paneApproval.field.name")} value={a().name} />
      <Item
        label={
          a().isNew
            ? T("paneApproval.field.workspaceNew")
            : T("paneApproval.field.workspace")
        }
        value={a().workspace}
      />
    </dl>
  );
}

function OpBody(props: {
  ask: Extract<PaneApproval, { kind: "op" }>;
}): JSX.Element {
  const a = () => props.ask;
  return (
    <dl class="approval-items">
      <Switch>
        <Match when={a().cmd === "send"}>
          <Item label={T("paneApproval.op.send")} value={a().text ?? ""} />
        </Match>
        <Match when={a().cmd === "keys"}>
          <Item
            label={T("paneApproval.op.keys")}
            value={(a().keys ?? []).join(" ")}
          />
        </Match>
        <Match when={a().cmd === "read"}>
          <Item label={T("paneApproval.op.read")} value="" />
        </Match>
        <Match when={a().cmd === "close"}>
          <Item label={T("paneApproval.op.close")} value="" />
        </Match>
      </Switch>
    </dl>
  );
}

/** 頼みが無ければ何も出さない。machineOf は、頼んだマシン（ssh の行き先）の、Dialog が知っている名前。 */
export function PaneApprovalDialog(props: {
  machineOf: (target: string) => string;
}): JSX.Element {
  return (
    <Show when={currentPaneApproval()} keyed>
      {(ask) => {
        const machine = props.machineOf(ask.from);
        return (
          <ConfirmCard
            label={T("paneApproval.label")}
            title={T(
              ask.kind === "open"
                ? "paneApproval.title.open"
                : "paneApproval.title.op",
            )}
            yes={T(
              ask.kind === "open"
                ? "paneApproval.allowAsk"
                : "paneApproval.allow",
            )}
            no={T("confirm.deny")}
            always={
              ask.kind === "open" ? T("paneApproval.allowQuiet") : undefined
            }
            asked
            canAllow={canAllowPaneApproval()}
            onYes={() =>
              ask.kind === "open" ? ask.resolve("allow-ask") : ask.resolve(true)
            }
            onAlways={() => ask.kind === "open" && ask.resolve("allow")}
            onNo={() =>
              ask.kind === "open" ? ask.resolve("deny") : ask.resolve(false)
            }
          >
            <CardText>
              {ask.kind === "open"
                ? T("paneApproval.lead.open", { machine })
                : T("paneApproval.lead.op", { machine, pane: ask.pane })}
            </CardText>
            {ask.kind === "open" ? (
              <OpenBody ask={ask} />
            ) : (
              <OpBody ask={ask} />
            )}
            <CardText>{T("paneApproval.note")}</CardText>
          </ConfirmCard>
        );
      }}
    </Show>
  );
}
