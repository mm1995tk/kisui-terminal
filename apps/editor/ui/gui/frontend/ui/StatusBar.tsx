import { For, Show, type JSX } from "solid-js";

import { textOf } from "../features/listParts.ts";
import { listsOf } from "../features/popups.ts";
import type { Field, Foot, Hint, Popup, Status } from "../../schema/wire.ts";
import { T } from "../i18n/index.ts";
import { Kbd } from "#ui-kit/components/key-guide/KeyHints.tsx";
import { BarView } from "./BarView.tsx";
import { useEditorUi } from "./context.ts";
import { FieldView } from "./FieldView.tsx";
import { Icon } from "./Icon.tsx";
import { Hints, Keys } from "./Keys.tsx";
import { colorOf } from "./spans.ts";

/** 画面の下：差分モードのキーの行と、状態行。分けたものを送らない古い shj では、届いた帯をそのまま出す。 */
export function FootArea(props: {
  foot: Foot;
  cmdline: Popup | undefined;
  confirm: Popup | undefined;
  ref: (el: HTMLElement) => void;
}): JSX.Element {
  const field = () => props.cmdline?.fields?.[0];
  // 最後の帯が状態行。コマンド行を開いている間は、そこに入力欄を出す
  const bars = () =>
    field() ? props.foot.bars?.slice(0, -1) : props.foot.bars;
  return (
    <div class="ed-foot" ref={props.ref}>
      <Show
        when={props.foot.status}
        fallback={
          <>
            <For each={bars()}>{(b) => <BarView bar={b} />}</For>
            <Show when={field()}>
              {(f) => (
                <div class="ed-status">
                  <CommandLine field={f()} />
                </div>
              )}
            </Show>
          </>
        }
      >
        {(status) => (
          <>
            <Show when={props.foot.keys?.length}>
              <div class="ed-status">
                <Hints items={props.foot.keys} />
              </div>
            </Show>
            <StatusBar status={status()} cmdline={props.cmdline} />
          </>
        )}
      </Show>
      <Show when={props.confirm}>{(p) => <Ask popup={p()} />}</Show>
    </div>
  );
}

/** コマンド行の入力欄と、その前の名前。 */
function CommandLine(props: { field: Field }): JSX.Element {
  return (
    <>
      <span class="ed-prompt">{props.field.label}</span>
      <FieldView field={props.field} />
    </>
  );
}

/** 状態行。コマンド行を開いている間は、そこに入力欄を出す。 */
function StatusBar(props: {
  status: Status;
  cmdline: Popup | undefined;
}): JSX.Element {
  const ui = useEditorUi();
  const s = () => props.status;
  const field = () => props.cmdline?.fields?.[0];
  /** キーの案内。欄では、ほかに出すものが無ければ、モードごとの基本のキーを出す */
  const keys = () => {
    if (s().keys?.length || !ui.field || s().msg || s().pending)
      return s().keys;
    return [...fieldHints(s().mode ?? ""), ...ui.field.keys()];
  };
  const count = (name: "error" | "warning", n: number) => (
    <span class="ed-fact" data-on={n > 0 ? "" : undefined}>
      <Icon name={name} tone={name} />
      {n}
    </span>
  );
  return (
    <div class="ed-status" data-error={s().err && !field() ? "" : undefined}>
      <Show when={!field() && s().mode}>
        <span
          class="ed-pill"
          style={{ "--pill": colorOf(ui.spans().colors, s().color) }}
        >
          {s().mode}
        </span>
      </Show>
      <Show
        when={field()}
        fallback={
          <>
            <Show when={s().pending}>{(k) => <Keys text={k()} />}</Show>
            <Show when={s().tour}>
              <span class="ed-pill" data-tour="">
                {s().tour}
              </span>
            </Show>
            <For each={s().marks}>
              {(m) => <span class="ed-fact">{m}</span>}
            </For>
            <Show when={s().branch}>
              <span class="ed-fact">
                <Icon name="branch" />
                {s().branch}
              </span>
            </Show>
            <Show when={(s().errors ?? 0) + (s().warnings ?? 0) > 0}>
              {count("error", s().errors ?? 0)}
              {count("warning", s().warnings ?? 0)}
            </Show>
            <Show
              when={keys()?.length}
              fallback={
                <span class="ed-said" role="status">
                  {s().msg}
                </span>
              }
            >
              <Hints items={keys()} />
            </Show>
            <Show when={!ui.field}>
              <span class="ed-facts">
                <For each={s().facts}>{(f) => <span>{f}</span>}</For>
              </span>
            </Show>
          </>
        }
      >
        {(f) => <CommandLine field={f()} />}
      </Show>
    </div>
  );
}

/** 欄の、モード mode（shj が出す名前）の基本のキー。 */
function fieldHints(mode: string): Hint[] {
  if (mode.trim() !== "NOR")
    return [{ key: "Esc", name: T("field.keys.normal") }];
  return [
    { key: "i", name: T("field.keys.insert") },
    { key: "v", name: T("field.keys.select") },
    { key: "Space", name: T("field.keys.menu") },
  ];
}

/** 状態行で聞く問いと、答え。押しても答えられる。開いている別のポップアップより先に答えるので、その上に出す。 */
function Ask(props: { popup: Popup }): JSX.Element {
  const ui = useEditorUi();
  const answers = () => listsOf(props.popup.body)[0]?.items ?? [];
  return (
    <div class="ed-popup ed-ask" role="alertdialog">
      <span class="ed-said">{props.popup.title?.trim()}</span>
      <For each={answers()}>
        {(it, i) => (
          <span
            class="ed-answer"
            data-main={i() === 0 ? "" : undefined}
            onPointerDown={(e) => {
              if (e.button !== 0) return;
              ui.send({
                t: "item",
                name: "confirm",
                list: 0,
                row: i(),
                clicks: 1,
              });
            }}
          >
            <Kbd>{it.key ?? ""}</Kbd>
            {textOf(it.label)}
          </span>
        )}
      </For>
    </div>
  );
}
