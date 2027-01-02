// プロキシのパネルに出す通信。一覧（FlowList）と、選んだ 1 つの中身（FlowDetail）。
import { For, Show, type JSX, createEffect, on } from "solid-js";

import type {
  ProxyDetailState,
  ProxySide,
} from "../../../../features/proxy/controller.ts";
import {
  formatDuration,
  formatSize,
  formatTime,
  flowUrl,
  statusText,
  statusKind,
} from "../../../../features/proxy/model.ts";
import { T } from "../../../../i18n/index.ts";
import type {
  ProxyBody,
  ProxyFlow,
} from "../../../../infrastructure/rpc/protocol.ts";
import styles from "./proxy_panel.module.css";

// プロキシのパネル（#409）の上の段：通信の一覧。1 行が通信 1 つ（メソッド・状態・ホストとパス・大きさ・時間）。

/** 通信の一覧。通信が無い間は empty の文を出す。 */
export function FlowList(props: {
  flows: readonly ProxyFlow[];
  /** 選んでいる通信の id */
  selected: number | undefined;
  /** まだ何も通っていないときに出す文 */
  empty: string;
  onSelect: (id: number) => void;
}): JSX.Element {
  let list!: HTMLDivElement;

  // 選んだ行が見える所までスクロールする
  createEffect(
    on(
      () => props.selected,
      (id) => {
        if (id === undefined) return;
        list
          ?.querySelector(`[data-flow="${id}"]`)
          ?.scrollIntoView({ block: "nearest" });
      },
    ),
  );
  // 何も選んでいない間は、新しい通信が見えるよう、下の端に付いていく
  createEffect(
    on(
      () => props.flows.length,
      () => {
        if (props.selected === undefined && list)
          list.scrollTop = list.scrollHeight;
      },
    ),
  );

  /** まだ終わっていない（応答の大きさと時間を出さない） */
  const waiting = (f: ProxyFlow) => f.state === "pending" || f.state === "held";

  const row = (f: ProxyFlow) => (
    <tr
      class={styles.row}
      role="row"
      aria-selected={f.id === props.selected}
      data-flow={f.id}
      data-held={f.state === "held" ? "" : undefined}
      title={
        f.state === "held"
          ? `${flowUrl(f)}\n${T("proxy.held.note")}`
          : f.error
            ? `${flowUrl(f)}\n${f.error}`
            : flowUrl(f)
      }
      onClick={() => props.onSelect(f.id)}
    >
      <td class={styles.cell}>
        {f.method}
        <Show when={f.resentFrom !== undefined}>
          <span
            class={styles.resent}
            title={T("proxy.resentFrom", { id: f.resentFrom ?? 0 })}
          >
            {" ↻"}
          </span>
        </Show>
        <Show when={f.edited}>
          <span class={styles.resent} title={T("proxy.edited")}>
            {" ✎"}
          </span>
        </Show>
      </td>
      <td class={`${styles.cell} ${styles.status}`} data-kind={statusKind(f)}>
        {statusText(f)}
      </td>
      <td class={styles.cell}>
        <span class={styles.host}>{f.host}</span>
        <span class={styles.path}>{f.path}</span>
      </td>
      <td class={`${styles.cell} ${styles.optional}`} data-kind="number">
        {waiting(f) ? "" : formatSize(f.respSize)}
      </td>
      <td class={`${styles.cell} ${styles.optional}`} data-kind="number">
        {waiting(f) ? "" : formatDuration(f.durationMs)}
      </td>
    </tr>
  );

  return (
    <div class={styles.list} ref={list}>
      <Show
        when={props.flows.length > 0}
        fallback={<p class={styles.note}>{props.empty}</p>}
      >
        <table class={styles.table} role="grid">
          <colgroup>
            <col class={styles.colMethod} />
            <col class={styles.colStatus} />
            <col />
            <col class={styles.colSize} />
            <col class={styles.colTime} />
          </colgroup>
          <thead>
            <tr>
              <th class={styles.th}>{T("proxy.col.method")}</th>
              <th class={styles.th}>{T("proxy.col.status")}</th>
              <th class={styles.th}>{T("proxy.col.url")}</th>
              <th class={`${styles.th} ${styles.optional}`} data-kind="number">
                {T("proxy.col.size")}
              </th>
              <th class={`${styles.th} ${styles.optional}`} data-kind="number">
                {T("proxy.col.time")}
              </th>
            </tr>
          </thead>
          <tbody>
            <For each={props.flows}>{row}</For>
          </tbody>
        </table>
      </Show>
    </div>
  );
}

// プロキシのパネル（#409）の下の部分：選んだ通信の中身。「要求」と「応答」を切り替えて、ヘッダーと本文を出す。

/** 本文 1 つ。字として読めなければ、その旨と大きさだけを出す。 */
function Body(props: { body: ProxyBody }): JSX.Element {
  return (
    <Show
      when={props.body.size > 0}
      fallback={<p class={styles.note}>{T("proxy.body.empty")}</p>}
    >
      <Show
        when={props.body.text !== undefined}
        fallback={
          <p class={styles.note}>
            {props.body.encoding
              ? T("proxy.body.encoded", {
                  encoding: props.body.encoding,
                  size: formatSize(props.body.size),
                })
              : T("proxy.body.binary", { size: formatSize(props.body.size) })}
          </p>
        }
      >
        <pre class={styles.body}>{props.body.text}</pre>
        <Show when={props.body.truncated}>
          <p class={styles.note}>
            {T("proxy.body.truncated", { size: formatSize(props.body.size) })}
          </p>
        </Show>
      </Show>
    </Show>
  );
}

/** ヘッダーの並びと本文（要求か応答の片側）。 */
function Side(props: {
  headers: [string, string][];
  body: ProxyBody;
  /** 止めている要求の本文を、kisui serve が読んでいない（#411） */
  unread?: boolean;
}): JSX.Element {
  return (
    <>
      <h3 class={styles.section}>{T("proxy.headers")}</h3>
      <dl class={styles.headers}>
        <For each={props.headers}>
          {([name, value]) => (
            <div class={styles.header}>
              <dt class={styles.name}>{name}:</dt>
              <dd class={styles.value}>{value}</dd>
            </div>
          )}
        </For>
      </dl>
      <h3 class={styles.section}>{T("proxy.body")}</h3>
      <Show
        when={!props.unread}
        fallback={<p class={styles.note}>{T("proxy.body.unread")}</p>}
      >
        <Body body={props.body} />
      </Show>
    </>
  );
}

/** 「要求」「応答」の切り替えの 1 つ。 */
function SideTab(props: {
  label: string;
  selected: boolean;
  onClick: () => void;
}): JSX.Element {
  return (
    <button
      type="button"
      class={styles.tab}
      role="tab"
      tabIndex={-1}
      aria-selected={props.selected}
      onClick={() => props.onClick()}
    >
      {props.label}
    </button>
  );
}

/**
 * 選んだ通信 flow の中身。detail は読んだ中身（読んでいる間は、detail も error も無い。その通信のものだけを渡す）。
 */
export function FlowDetail(props: {
  flow: ProxyFlow;
  detail: ProxyDetailState | undefined;
  side: ProxySide;
  onSide: (side: ProxySide) => void;
}): JSX.Element {
  const f = () => props.flow;
  return (
    <>
      <div class={styles.tabs} role="tablist">
        <SideTab
          label={T("proxy.side.request")}
          selected={props.side === "request"}
          onClick={() => props.onSide("request")}
        />
        <SideTab
          label={T("proxy.side.response")}
          selected={props.side === "response"}
          onClick={() => props.onSide("response")}
        />
      </div>
      <div class={styles.content}>
        <Show when={props.side === "request" && f().resentFrom !== undefined}>
          <p class={`${styles.line} ${styles.resent}`}>
            {T("proxy.resentFrom", { id: f().resentFrom ?? 0 })}
          </p>
        </Show>
        <Show when={props.side === "request" && f().edited}>
          <p class={`${styles.line} ${styles.resent}`}>{T("proxy.edited")}</p>
        </Show>
        <p class={styles.line}>
          {props.side === "request"
            ? `${f().method} ${flowUrl(f())}`
            : `${statusText(f())} · ${formatTime(f().time)}${
                f().state === "pending" || f().state === "held"
                  ? ""
                  : ` · ${formatDuration(f().durationMs)}`
              }`}
        </p>
        <Show when={f().error}>
          <p class={styles.error}>{f().error}</p>
        </Show>
        <Show when={props.detail?.error}>
          <p class={styles.error}>{props.detail?.error}</p>
        </Show>
        <Show
          when={props.detail?.detail}
          fallback={
            <Show when={!props.detail?.error}>
              <p class={styles.note}>{T("proxy.detail.loading")}</p>
            </Show>
          }
        >
          {(d) => (
            <Show
              when={props.side === "request"}
              fallback={<Side headers={d().respHeaders} body={d().respBody} />}
            >
              <Side
                headers={d().reqHeaders}
                body={d().reqBody}
                unread={d().state === "held" && d().reqBodyUnread}
              />
            </Show>
          )}
        </Show>
      </div>
    </>
  );
}
