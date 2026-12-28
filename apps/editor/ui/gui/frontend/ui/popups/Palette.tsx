import { Match, Show, Switch, type JSX } from "solid-js";

import {
  pathParts,
  splitAt,
  textOf,
  trimEnd,
} from "../../features/listParts.ts";
import { listsOf, moreOf } from "../../features/popups.ts";
import { never } from "../../features/never.ts";
import {
  type About,
  type Grave,
  type ListItem,
  type Popup,
  type TextView,
} from "../../../schema/wire.ts";
import { FieldView } from "../FieldView.tsx";
import { FileIcon, Icon, type IconName } from "../Icon.tsx";
import { Keys } from "../Keys.tsx";
import { PopupText } from "../PopupText.tsx";
import { Foot, keysOf, Kind, Matched, Rows } from "./parts.tsx";

/** 選ぶ画面：入力欄と、合った項目。問いのときは、入力欄だけ。 */
export function Palette(props: { popup: Popup }): JSX.Element {
  const list = () => listsOf(props.popup.body)[0];
  /** 選んでいる項目の全文 */
  const text = () =>
    props.popup.body?.find((v): v is TextView => v.kind === "text");
  const asked = () => props.popup.fields?.[0];
  /** 操作を選んでいる（先頭が ">"）。">" は、絵で出す */
  const command = () => {
    const f = asked();
    return !!f && f.text.startsWith(">") && f.cursor > 0;
  };
  const field = () => {
    const f = asked()!;
    return command()
      ? { ...f, text: f.text.slice(1), cursor: f.cursor - 1, placeholder: "" }
      : f;
  };
  /** 何を選ぶか */
  const what = () => (asked()?.label ?? "").replace(/[>:]\s*$/, "").trim();
  return (
    <>
      <div class="ed-ask-line">
        <Icon name={command() ? "command" : "search"} />
        <Show when={what()}>
          <span class="ed-what">{what()}</span>
        </Show>
        <Show when={asked()}>
          <FieldView field={field()} />
        </Show>
        <Show when={list()}>
          {(v) => <span class="ed-count">{v().total}</span>}
        </Show>
      </div>
      <Show when={list()}>
        {(v) => (
          <Rows
            view={v()}
            name="palette"
            row={(it) => <PaletteRow item={it} />}
          />
        )}
      </Show>
      <Show when={text()}>
        {(v) => (
          <>
            <div class="ed-reading ed-preview ed-picked">
              <PopupText view={v()} />
            </div>
            <Foot items={keysOf(props.popup)} end={moreOf(v())} />
          </>
        )}
      </Show>
    </>
  );
}

/** 診断の重さの絵。 */
function graveIcon(grave: Exclude<Grave, "">): IconName {
  switch (grave) {
    case "error":
    case "warning":
    case "info":
      return grave;
    case "hint":
      return "info";
    default:
      return never(grave);
  }
}

/** 項目 1 つ：指すものの絵、名前、場所、右端に行の番号かキー。 */
function PaletteRow(props: { item: ListItem }): JSX.Element {
  const about = (): About => props.item.about ?? {};
  const parts = () => splitAt(props.item.label, about().lead ?? 0);
  /** ヤンクした所と、いつか */
  const from = () => {
    const { path, line, when } = about();
    return [path && `${pathParts(path).name}:${line}`, when]
      .filter(Boolean)
      .join("   ");
  };
  const detail = () => textOf(props.item.detail).trim();
  return (
    <>
      <Switch>
        <Match when={about().grave || undefined}>
          {(g) => (
            <Icon name={graveIcon(g() as Exclude<Grave, "">)} tone={g()} />
          )}
        </Match>
        <Match when={about().kind}>{(k) => <Kind kind={k()} />}</Match>
        <Match when={!about().code && about().path}>
          {(p) => <FileIcon name={pathParts(p()).name} />}
        </Match>
      </Switch>
      <Matched
        class={about().code ? "ed-name ed-mono" : "ed-name"}
        spans={parts()[1]}
      />
      <Show
        when={parts()[0].length > 0}
        fallback={<span class="ed-sub">{about().in}</span>}
      >
        <Matched class="ed-sub" spans={trimEnd(parts()[0])} />
      </Show>
      <span class="ed-end">
        <Switch>
          <Match when={about().keys}>
            <Keys text={detail()} />
          </Match>
          <Match when={!props.item.about}>{detail()}</Match>
          <Match when={about().code}>
            <span class="ed-from">{from()}</span>
          </Match>
          <Match when={!about().grave && about().line}>{about().line}</Match>
        </Switch>
      </span>
    </>
  );
}
