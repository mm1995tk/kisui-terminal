// DB に入るための Dialog：パスワードを聞く Dialog（DbPasswordDialog）と、権限を時間を決めて強める Dialog（DbElevateDialog）。
import { T } from "../../i18n/index.ts";
import { createSignal, For, Show, type JSX } from "solid-js";

import {
  durationText,
  remainingText,
  type DbActor,
  type ElevateRow,
} from "../../features/elevate.ts";
import type { DbElevateAsk } from "../../features/elevate-controller.ts";
import { dbElevateKey } from "../../features/keys.ts";
import { Button } from "#support/ui/components/button/button.tsx";
import "#support/ui/components/card/card.css";
import {
  CardActions,
  CardBody,
  CardError,
  CardText,
  CardTitle,
  ModalCard,
} from "#support/ui/components/card/card.tsx";
import { Field, Input } from "#support/ui/components/input/input.tsx";
import type { DbPasswordAsk } from "../../features/controller.ts";

// DB のパスワードを聞く Dialog（#347）。kisui serve が password_required を返したときに出す。
// 打ったパスワードは、送り直す 1 回の要求に付けるだけで、Dialog は保存しない（pane-apps/db-client/ui/features/controller.ts）。見た目は ssh の質問の Dialog と同じ。

/** 入力欄の form。Key footer の実行（form の外）が、この id で送る */
const FORM_ID = "db-password-form";

/** パスワードを聞く Dialog。答えは onReply に渡す（null はやめた。Esc もやめる）。 */
export function DbPasswordDialog(props: {
  ask: DbPasswordAsk;
  onReply: (password: string | null) => void;
}): JSX.Element {
  const [answer, setAnswer] = createSignal("");
  const [reveal, setReveal] = createSignal(false);
  const vars = () => ({
    connection: props.ask.connection,
    machine: props.ask.machine,
  });

  function reply(v: string | null) {
    setAnswer("");
    props.onReply(v);
  }

  return (
    <ModalCard
      label={T("db.password.label")}
      onCancel={() => reply(null)}
      header={<CardTitle>{T("db.password.label")}</CardTitle>}
      footer={
        <CardActions>
          <Button onClick={() => reply(null)}>{T("button.cancelAlt")}</Button>
          <Button type="submit" form={FORM_ID} variant="primary">
            {T("db.password.ok")}
          </Button>
        </CardActions>
      }
    >
      <form
        id={FORM_ID}
        method="dialog"
        onSubmit={(e) => {
          e.preventDefault();
          reply(answer());
        }}
      >
        <CardBody>
          <Field>
            <span class="card-text">
              {props.ask.reason === "missing"
                ? T("db.password.missing", vars())
                : props.ask.passwordSource === "keychain"
                  ? T("db.password.rejectedKeychain", vars())
                  : props.ask.passwordSource === "file"
                    ? T("db.password.rejectedFile", vars())
                    : T("db.password.rejected", vars())}
            </span>
            <Input
              type={reveal() ? "text" : "password"}
              value={answer()}
              autocomplete="off"
              onInput={(e) => setAnswer(e.currentTarget.value)}
              autofocus
            />
          </Field>
          <label class="card-check">
            <input
              type="checkbox"
              checked={reveal()}
              onChange={(e) => setReveal(e.currentTarget.checked)}
            />
            {T("db.password.reveal")}
          </label>
          <p class="card-text">{T("db.password.note")}</p>
        </CardBody>
      </form>
    </ModalCard>
  );
}

// DB の権限を、時間を決めて一時的に強める Dialog（DB のタブの Dialog（リーダーの `a`）の `p`。#383・#458）。出している DB のタブの接続（の変種）の、強められる権限
// （自分のもの・コーディングエージェントのもの）を並べ、選んだものを、打った時間の間だけ強める。強めてよいか・上限の時間は
// kisui serve のマシンの設定（権限の elevate-to・elevate-max）が決め、時間の字を読むのも kisui serve（pane-apps/db-client/ui/features/elevate-controller.ts）。

/** 行の見出し：誰の権限か。 */
const who = (actor: DbActor) =>
  T(actor === "human" ? "db.elevate.row.human" : "db.elevate.row.agent");

/**
 * 強める Dialog。↓ ↑（Ctrl+J / Ctrl+K）で強める権限を選び、時間を打って Enter で onSubmit（誰の権限を、どの時間）、Esc で onCancel を呼ぶ。
 * 時間の入力欄には、選んだ権限の上限を初めから入れておく（打ち替えるまでは、選ぶ行に合わせて替わる）。
 */
export function DbElevateDialog(props: {
  ask: DbElevateAsk;
  onSubmit: (actor: DbActor, duration: string) => void;
  onCancel: () => void;
}): JSX.Element {
  const rows = () => props.ask.rows ?? [];
  const [sel, setSel] = createSignal(0);
  /** 打ち替えた時間（打ち替えるまでは undefined：選んだ権限の上限を出す） */
  const [typed, setTyped] = createSignal<string>();
  const row = (): ElevateRow | undefined =>
    rows()[Math.min(sel(), rows().length - 1)];
  const time = () => typed() ?? durationText(row()?.maxSeconds ?? 0);

  function submit() {
    const r = row();
    if (r) props.onSubmit(r.actor, time());
  }

  function onKeyDown(e: KeyboardEvent) {
    const k = dbElevateKey(e);
    if (!k) return;
    e.preventDefault();
    if (k.kind === "step")
      setSel((i) => Math.min(rows().length - 1, Math.max(0, i + k.step)));
    else submit();
  }

  return (
    <ModalCard
      label={T("db.elevate.label")}
      onCancel={props.onCancel}
      header={
        <CardTitle>
          {T("db.elevate.title", { connection: props.ask.connection })}
        </CardTitle>
      }
      status={
        <Show when={props.ask.error}>
          {(error) => <CardError role="alert">{error()}</CardError>}
        </Show>
      }
      footer={
        <CardActions>
          <Button onClick={props.onCancel}>{T("button.cancel")}</Button>
          <Button
            variant="primary"
            disabled={rows().length === 0}
            onClick={submit}
          >
            {T("db.elevate.do")}
          </Button>
        </CardActions>
      }
    >
      <CardBody>
        <CardText>{T("db.elevate.text")}</CardText>
      </CardBody>
      <Show
        when={rows().length > 0}
        fallback={<p class="card-empty">{T("db.elevate.loading")}</p>}
      >
        <ul class="card-rows" role="listbox" aria-label={T("db.elevate.list")}>
          <For each={rows()}>
            {(r, i) => (
              <li role="presentation">
                <button
                  type="button"
                  class="card-row"
                  role="option"
                  tabIndex={-1}
                  aria-selected={r === row()}
                  // 入力欄からフォーカスを動かさない（押したあとも ↑ ↓ と Enter が効くように）
                  onMouseDown={(ev) => ev.preventDefault()}
                  onClick={() => setSel(i())}
                  onDblClick={submit}
                >
                  <span class="card-row-name">
                    {who(r.actor)}
                    {": "}
                    {T("db.elevate.row.detail", {
                      from: r.from,
                      to: r.to,
                      run: r.run,
                    })}
                  </span>
                  <span class="card-row-state">
                    {r.remainingSeconds !== undefined
                      ? `${T("db.elevate.row.on", { time: remainingText(r.remainingSeconds) })} · `
                      : ""}
                    {T("db.elevate.row.max", {
                      max: durationText(r.maxSeconds),
                    })}
                  </span>
                </button>
              </li>
            )}
          </For>
        </ul>
        <CardBody>
          <Field>
            {T("db.elevate.time")}
            <Input
              type="text"
              autocomplete="off"
              spellcheck={false}
              placeholder={T("db.elevate.timePlaceholder")}
              aria-label={T("db.elevate.time")}
              value={time()}
              onInput={(e) => setTyped(e.currentTarget.value)}
              onKeyDown={onKeyDown}
              ref={(el) =>
                queueMicrotask(() => {
                  el.focus();
                  el.select();
                })
              }
            />
          </Field>
        </CardBody>
      </Show>
    </ModalCard>
  );
}
