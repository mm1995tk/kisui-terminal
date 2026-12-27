import { For, Match, Show, Switch, type JSX } from "solid-js";

import { titleParts } from "../features/titleParts.ts";
import type { Bar, Choice, Span } from "../features/wire.ts";
import { useEditorUi } from "./context.ts";
import { Hints } from "./Keys.tsx";
import { colorOf } from "./spans.ts";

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
 * 合わせて並べる。入りきらなければ、give が hide なら右側を出さず、それでも足りなければ、shrink が指すもの（無ければ、左側の最後のもの）を「…」で縮める。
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
  const onPress = (e: PointerEvent) => {
    const act = (e.target as HTMLElement).closest<HTMLElement>("[data-do]");
    if (e.button === 0 && act) ui.send({ t: "do", do: act.dataset.do! });
  };
  const item = (s: Span, shrinks: boolean) => {
    // 地の色のある太字は、差分モードの名前（DIFF・PR）の札。ほかの地の色は、今いる区画の名前の印
    const badge = !!s.bg && !!s.b;
    return (
      <span
        class={badge ? "ed-title-badge" : undefined}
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
        <Show
          when={p.do}
          fallback={<For each={p.items}>{(i) => item(i.s, i.shrinks)}</For>}
        >
          <span
            class="ed-title-button"
            data-do={p.do}
            data-shrink={p.items.some((i) => i.shrinks) ? "" : undefined}
          >
            <For each={p.items}>{(i) => item(i.s, i.shrinks)}</For>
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
        {items(props.bar.tail)}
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
