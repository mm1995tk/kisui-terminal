import {
  createMemo,
  createSignal,
  For,
  Match,
  onCleanup,
  onMount,
  Show,
  Switch,
  type JSX,
} from "solid-js";

import { textOf } from "../features/list-parts.ts";
import { listsOf } from "../features/popups.ts";
import type {
  Bar,
  Choice,
  Field,
  Foot,
  Hint,
  Popup,
  Status,
} from "../../schema/wire.ts";
import { T } from "../i18n/index.ts";
import { Kbd } from "#support/ui/components/key_guide/key_guide.tsx";
import { useEditorUi } from "./context.ts";
import { FieldView } from "./field.tsx";
import { Icon } from "./icon.tsx";
import { Hints, Keys } from "./keys.tsx";
import { colorOf } from "./spans.ts";
import { titleParts, type TitleItem } from "../features/title-parts.ts";
import { fitBar } from "../features/bar.ts";
import { Spans } from "./spans.tsx";

/** 1 行の帯：見出し、状態行、差分モードの上の行。lit なら、つかんでいる境目の色にする。 */
export function BarView(props: {
  bar: Bar;
  class?: string;
  lit?: boolean;
}): JSX.Element {
  const ui = useEditorUi();
  let el!: HTMLDivElement;
  const [cols, setCols] = createSignal(0);
  onMount(() => {
    const ro = new ResizeObserver(([e]) =>
      setCols(Math.floor(e!.contentRect.width / ui.cell.w + 0.01)),
    );
    ro.observe(el);
    onCleanup(() => ro.disconnect());
  });
  const fitted = createMemo(() =>
    cols() > 0 ? fitBar(props.bar, cols()) : { left: [], right: [] },
  );
  const onPress = (e: PointerEvent) => {
    const act = (e.target as HTMLElement).closest<HTMLElement>("[data-do]");
    if (e.button === 0 && act) ui.send({ t: "do", do: act.dataset.do! });
  };
  return (
    <div
      ref={el}
      class={`ed-bar ${props.class ?? ""}`}
      onPointerDown={onPress}
      data-lit={props.lit ? "" : undefined}
      style={{ background: colorOf(ui.spans().colors, props.bar.bg) }}
    >
      <Spans spans={fitted().left} />
      <Spans spans={fitted().right} />
    </div>
  );
}

/** Pane の上の端の帯の上での、字の役割。shj のテーマの色は、暗い地の上の色なので、帯の上では使わない。 */
function toneOf(fg: string | undefined): string {
  switch (fg) {
    case "strong":
      return "strong";
    case "diff.add.sign":
      return "added";
    case "diff.del.sign":
      return "deleted";
    case "diag.warn":
      return "warning";
    default:
      return "";
  }
}

/** 並べた名前のうち、今のものを明るくする切り替え。どこを押しても切り替わる。 */
function Segments(props: { of: Choice }): JSX.Element {
  return (
    <span class="ed-segments" data-do={props.of.do}>
      <For each={props.of.names}>
        {(name, i) => (
          <span data-on={i() === props.of.on ? "" : undefined}>{name}</span>
        )}
      </For>
    </span>
  );
}

/**
 * 本文の上の名前の行：ファイル名とコピーのボタン、差分の増減、差分モードの比べているもの。中身は shj の帯（Bar）で、桁ではなく、字の幅に
 * 合わせて並べる。入りきらなければ、give が hide なら右側を出さず、それでも足りなければ、名前の後の説明（tail）、shrink が指すもの
 * （無ければ、左側の最後のもの）の順に「…」で縮める。
 */
export function TitleLine(props: {
  bar: Bar;
  /** Pane の上の端の帯（PaneHead）の上に置くか。そうでなければ、本文の上に、shj のテーマの色の行として置く */
  onHead?: boolean;
}): JSX.Element {
  const ui = useEditorUi();
  const inkOf = (name: string | undefined) => colorOf(ui.spans().colors, name);
  const shrink = () =>
    props.bar.shrink >= 0
      ? props.bar.shrink
      : (props.bar.left?.length ?? 0) - 1;
  const tail = () =>
    (props.bar.tail ?? [])
      .map((s) => s.s.trim())
      .filter(Boolean)
      .join(" ");
  const onPress = (e: PointerEvent) => {
    const act = (e.target as HTMLElement).closest<HTMLElement>("[data-do]");
    if (e.button === 0 && act) ui.send({ t: "do", do: act.dataset.do! });
  };
  const item = ({ s, shrinks, icon }: TitleItem) => {
    // 地の色のある太字は、差分モードの名前（DIFF・PR）の札。ほかの地の色は、今いる区画の名前の印
    const badge = !!s.bg && !!s.b;
    return (
      <span
        class={badge ? "ed-title-badge" : icon ? "ed-title-icon" : undefined}
        data-tone={props.onHead && !badge ? toneOf(s.fg) : undefined}
        data-shrink={shrinks ? "" : undefined}
        data-strong={s.b ? "" : undefined}
        title={shrinks ? s.s.trim() : undefined}
        style={{
          color: props.onHead && !badge ? undefined : inkOf(s.fg),
          background: badge ? inkOf(s.bg) : undefined,
        }}
      >
        {s.s.trim()}
      </span>
    );
  };
  const items = (spans: Bar["left"] | undefined, shrink = -1) => (
    <For each={titleParts(spans ?? [], shrink)}>
      {(p) => (
        <Show when={p.do} fallback={<For each={p.items}>{item}</For>}>
          <span
            class="ed-title-button"
            data-do={p.do}
            data-shrink={p.items.some((i) => i.shrinks) ? "" : undefined}
          >
            <For each={p.items}>{item}</For>
          </span>
        </Show>
      )}
    </For>
  );
  return (
    <div
      class="ed-title"
      data-give={props.bar.give || undefined}
      onPointerDown={onPress}
    >
      <div class="ed-title-part">
        {items(props.bar.left, shrink())}
        <Show when={tail()}>
          {(text) => (
            <span class="ed-title-tail" title={text()}>
              {items(props.bar.tail)}
            </span>
          )}
        </Show>
      </div>
      <Show when={props.bar.right?.length}>
        <div class="ed-title-part" data-right="">
          <Switch fallback={items(props.bar.right)}>
            <Match when={props.bar.choice}>
              {(c) => <Segments of={c()} />}
            </Match>
            <Match when={props.bar.keys?.length}>
              <Hints items={props.bar.keys} />
            </Match>
          </Switch>
        </div>
      </Show>
    </div>
  );
}

/** 編集の場所の上に出す注意（差分モードで、比べている側がずれているとき）。色は、shj の帯の地の色。 */
export function Caution(props: { bar: Bar }): JSX.Element {
  const ui = useEditorUi();
  // 先頭の印は、絵で出す
  const text = () => textOf(props.bar.left).trim().replace(/^⚠\s*/, "");
  return (
    <div
      class="ed-caution"
      role="status"
      style={{ "--tone": colorOf(ui.spans().colors, props.bar.bg) }}
    >
      <Icon name="warning" />
      <span class="ed-said">{text()}</span>
    </div>
  );
}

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
