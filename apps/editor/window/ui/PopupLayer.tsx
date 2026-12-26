import {
  createEffect,
  createMemo,
  createSignal,
  For,
  Index,
  Match,
  onCleanup,
  onMount,
  Show,
  Switch,
  type JSX,
} from "solid-js";

import { columnOf, placeAt, spot } from "../features/geometry.ts";
import { hintParts, onRow, pressesThrough } from "../features/popups.ts";
import type {
  AtText,
  ListView,
  Popup,
  PopupName,
  SplitView,
  TextView,
  View,
} from "../features/wire.ts";
import { T } from "#gui/i18n/index.ts";
import { useEditorUi } from "./context.ts";
import { FieldView, LabeledField } from "./FieldView.tsx";
import { ListBody } from "./ListBody.tsx";
import { PopupText } from "./PopupText.tsx";

/** 重ねて出すもの。後のものほど上に置く。 */
export function PopupLayer(props: { popups: readonly Popup[] }): JSX.Element {
  // 同じ種類のものは 1 つしか出ないので、名前が同じ間は、部品を作り直さない
  const names = createMemo(
    () => props.popups.map((p) => p.name).filter((n) => !onRow(n)),
    [],
    { equals: (a, b) => a.join() === b.join() },
  );
  return (
    <For each={names()}>
      {(name) => {
        const popup = createMemo<Popup>(
          (was) => props.popups.find((p) => p.name === name) ?? was,
          { name, at: { kind: "place", place: "top" } },
        );
        return <PopupBox popup={popup()} />;
      }}
    </For>
  );
}

/** ポップアップ 1 つ。枠と広さは名前で、置き方は at で決まる。 */
function PopupBox(props: { popup: Popup }): JSX.Element {
  const ui = useEditorUi();
  const { name } = props.popup;
  const onDown = (e: PointerEvent) => {
    const act = (e.target as HTMLElement).closest<HTMLElement>("[data-do]");
    if (e.button !== 0 || !act) return;
    e.preventDefault();
    ui.send({ t: "do", do: act.dataset.do! });
  };
  // 中の文章は、WebView の選択で選べる。離したら写して、キーを受け直す
  const onUp = (e: PointerEvent) => {
    if (e.button === 0) take(e);
    ui.focus();
  };
  const take = (e: PointerEvent) => {
    const s = getSelection();
    const text = s && !s.isCollapsed ? s.toString() : "";
    if (text) ui.copy(text);
    else {
      const link = (e.target as HTMLElement).closest<HTMLElement>("[data-url]");
      if (link) ui.openUrl(link.dataset.url!);
    }
  };
  /** ポップアップから、文章でもポップアップでもない所へ出た（文章の側は pointer.ts が知らせる）。 */
  const onLeave = (e: PointerEvent) => {
    const to = e.relatedTarget;
    if (to instanceof Element && to.closest(".ed-text, .ed-popup")) return;
    ui.send({ t: "leave" });
  };
  let rest = 0;
  const onWheel = (e: WheelEvent) => {
    rest += e.deltaMode === 0 ? e.deltaY / ui.cell.h : e.deltaY;
    const by = Math.trunc(rest);
    rest -= by;
    if (by) ui.send({ t: "popupScroll", name, by });
  };
  const box = (
    <Frame
      popup={props.popup}
      onDown={onDown}
      onUp={onUp}
      onWheel={onWheel}
      onLeave={onLeave}
    />
  );
  return (
    <>
      <Show when={!pressesThrough(name)}>
        <div
          class="ed-backdrop"
          onPointerDown={() => ui.send({ t: "dismiss", name })}
        />
      </Show>
      <Show
        when={props.popup.at.kind === "text" && (props.popup.at as AtText)}
        fallback={<Placed popup={props.popup}>{box}</Placed>}
      >
        {(at) => (
          <Show
            when={name === "point"}
            fallback={
              <Hung at={at()} name={name}>
                {box}
              </Hung>
            }
          >
            <Bubble at={at()}>{box}</Bubble>
          </Show>
        )}
      </Show>
    </>
  );
}

/** 画面の決まった場所に置く。 */
function Placed(props: { popup: Popup; children: JSX.Element }): JSX.Element {
  const ui = useEditorUi();
  const place = () =>
    props.popup.at.kind === "place" ? props.popup.at.place : "top";
  // 編集の区画の中に置くものは、その区画の大きさの箱に入れる。検索の箱は、その中の検索している文章の上に置く
  const box = () => {
    const r = ["top", "full", "foot"].includes(place())
      ? ui.room()
      : props.popup.name === "find"
        ? columnOf(ui.region(), ui.activeText()?.box())
        : ui.region();
    return {
      left: `${r.left}px`,
      top: `${r.top}px`,
      width: `${r.right - r.left}px`,
      height: `${r.bottom - r.top}px`,
    };
  };
  let host!: HTMLDivElement;
  onMount(() => {
    if (props.popup.name !== "find") return;
    const el = host.firstElementChild as HTMLElement;
    const ro = new ResizeObserver(() =>
      ui.setHeadBox(2 * el.offsetTop + el.offsetHeight),
    );
    ro.observe(el);
    onCleanup(() => {
      ro.disconnect();
      ui.setHeadBox(0);
    });
  });
  return (
    <div class="ed-placed" data-place={place()} style={box()} ref={host}>
      {props.children}
    </div>
  );
}

/** 要素の大きさ（px）を追う。 */
function createSize(el: () => HTMLElement) {
  const [size, setSize] = createSignal({ width: 0, height: 0 });
  onMount(() => {
    const ro = new ResizeObserver(() =>
      setSize({ width: el().offsetWidth, height: el().offsetHeight }),
    );
    ro.observe(el());
    onCleanup(() => ro.disconnect());
  });
  return size;
}

/** 文章の場所に付ける。文章がスクロールしたら一緒に動き、その場所が見えなくなったら隠す。 */
function Hung(props: {
  at: AtText;
  name: PopupName;
  children: JSX.Element;
}): JSX.Element {
  const ui = useEditorUi();
  let el!: HTMLDivElement;
  let inner!: HTMLDivElement;
  const size = createSize(() => inner);
  createEffect(() => {
    const text = ui.text(props.at.key);
    const { row, rows, col, above } = props.at;
    const room = ui.room();
    const s = size();
    if (!text || s.height === 0) {
      el.style.visibility = "hidden";
      return;
    }
    const box = text.box();
    const { cell } = ui;
    const place = () => {
      const seen = text.surface.seen;
      const p = spot(row, col, seen, cell);
      const top = box.top + p.y;
      const bottom = top + rows * cell.h;
      const gutter = seen.gutter * cell.w;
      const shown =
        bottom > box.top + 1 &&
        top < box.top + seen.height - 1 &&
        (props.name === "card" || (p.x >= gutter - 1 && p.x < seen.width));
      el.style.visibility = shown ? "" : "hidden";
      if (!shown) return;
      // コメントの箱は、文字が続けて読めるように少し左から出す
      const x =
        box.left +
        (props.name === "card" ? Math.max(0, p.x - 4 * cell.w) : p.x);
      const at = placeAt({ x, top, bottom }, s, room, !!above);
      el.style.transform = `translate(${Math.round(at.x)}px, ${Math.round(at.y)}px)`;
      el.style.height = `${Math.floor(at.height)}px`;
    };
    place();
    onCleanup(text.surface.follow(place));
  });
  return (
    <div class="ed-hung" ref={el}>
      <div class="ed-hung-inner" ref={inner}>
        {props.children}
      </div>
    </div>
  );
}

/** 行の間に空けてある所に入れる、指差しの吹き出し。文章の一部のように、はみ出た分は切る。 */
function Bubble(props: { at: AtText; children: JSX.Element }): JSX.Element {
  const ui = useEditorUi();
  let clip!: HTMLDivElement;
  let el!: HTMLDivElement;
  const size = createSize(() => el);
  createEffect(() => {
    const text = ui.text(props.at.key);
    const s = size();
    const { row, rows } = props.at;
    if (!text) return;
    const box = text.box();
    Object.assign(clip.style, {
      left: `${box.left}px`,
      top: `${box.top}px`,
      width: `${box.right - box.left}px`,
      height: `${box.bottom - box.top}px`,
    });
    const place = () => {
      const seen = text.surface.seen;
      const top = spot(row, 0, seen, ui.cell).y;
      let y = top + rows * ui.cell.h;
      // 行と吹き出しを合わせて区画に入らないときだけ、行に重ねて下端に残す
      if (y + s.height - top > seen.height && top < seen.height)
        y = Math.min(y, seen.height - s.height);
      el.style.transform = `translateY(${Math.round(y)}px)`;
    };
    place();
    onCleanup(text.surface.follow(place));
  });
  return (
    <div class="ed-clip" ref={clip}>
      <div class="ed-bubble" ref={el}>
        {props.children}
      </div>
    </div>
  );
}

/** 枠と中身。中身は、見出し・入力欄・形・案内の順に並べる。 */
function Frame(props: {
  popup: Popup;
  onDown: (e: PointerEvent) => void;
  onUp: (e: PointerEvent) => void;
  onWheel: (e: WheelEvent) => void;
  onLeave: (e: PointerEvent) => void;
}): JSX.Element {
  const { name } = props.popup;
  const body = () => props.popup.body ?? [];
  const text = () => body().find((v): v is TextView => v.kind === "text");
  return (
    <div
      class="ed-popup ed-frame"
      data-name={name}
      role={
        name === "completion" || name === "signature" ? undefined : "dialog"
      }
      aria-label={props.popup.title?.trim() || T("editor.popup")}
      onPointerDown={props.onDown}
      onPointerUp={props.onUp}
      onWheel={props.onWheel}
      onPointerLeave={props.onLeave}
    >
      <Show when={props.popup.title}>
        <div class="ed-popup-title">{props.popup.title!.trim()}</div>
      </Show>
      <Show when={props.popup.fields?.length}>
        <Fields popup={props.popup} />
      </Show>
      <Show when={name === "composer" && props.popup.hint}>
        <div class="ed-hint">{props.popup.hint}</div>
      </Show>
      <Index each={body()}>
        {(v, i) => (
          <Part view={v()} name={name} index={listsIn(body().slice(0, i))} />
        )}
      </Index>
      <Show when={name !== "composer" && (props.popup.hint || more(text()))}>
        <Foot name={name} hint={props.popup.hint ?? ""} at={more(text())} />
      </Show>
    </div>
  );
}

/** 入力欄。検索では枠に入れる。全文検索は 1 行に 2 つずつ並べて、名前を枠に付ける。 */
function Fields(props: { popup: Popup }): JSX.Element {
  return (
    <div class="ed-fields">
      <For each={props.popup.fields}>
        {(f) => (
          <Show
            when={props.popup.name === "search" || props.popup.name === "find"}
            fallback={<LabeledField field={f} />}
          >
            <div class="ed-boxed" data-focused={f.focused ? "" : undefined}>
              <Show when={props.popup.name === "search"}>
                <span class="ed-boxed-label">{f.label}</span>
              </Show>
              <FieldView field={f} />
            </div>
          </Show>
        )}
      </For>
    </div>
  );
}

/** 形の並び vs の中の、項目の並びの数。 */
function listsIn(vs: readonly View[]): number {
  let n = 0;
  for (const v of vs) {
    if (v.kind === "list") n++;
    if (v.kind === "split") n += listsIn([v.first, v.second]);
  }
  return n;
}

/** 中の形 1 つ。index は、この前にある項目の並びの数。 */
function Part(props: {
  view: View;
  name: PopupName;
  index: number;
}): JSX.Element {
  return (
    <Switch>
      <Match when={props.view.kind === "text"}>
        <PopupText view={props.view as TextView} />
      </Match>
      <Match when={props.view.kind === "list"}>
        <ListBody
          view={props.view as ListView}
          name={props.name}
          index={props.index}
        />
      </Match>
      <Match when={props.view.kind === "split" && (props.view as SplitView)}>
        {(v) => (
          <div class="ed-popup-split">
            <Part view={v().first} name={props.name} index={props.index} />
            <Part
              view={v().second}
              name={props.name}
              index={props.index + listsIn([v().first])}
            />
          </div>
        )}
      </Match>
    </Switch>
  );
}

/** 文章が長くて一部だけを出しているとき、どこを出しているか。全部出していれば空。 */
function more(t: TextView | undefined): string {
  const n = t?.lines?.length ?? 0;
  const [top, total] = [t?.top ?? 0, t?.total ?? 0];
  if (!t || total <= n) return "";
  return `${top > 0 ? "↑ " : ""}${top + n}/${total}${top + n < total ? " ↓" : ""}`;
}

/** 下の案内と、文章のどこを出しているか。 */
function Foot(props: {
  name: PopupName;
  hint: string;
  at: string;
}): JSX.Element {
  return (
    <div class="ed-popup-foot">
      <Show
        when={props.name === "hover"}
        fallback={<span class="ed-hint">{props.hint}</span>}
      >
        <span class="ed-hint">
          <For each={hintParts(props.hint)}>
            {(p) => (
              <span>
                {p.name}
                <Show when={p.key}>
                  {": "}
                  <b>{p.key}</b>
                </Show>
              </span>
            )}
          </For>
        </span>
      </Show>
      <span class="ed-hint">{props.at}</span>
    </div>
  );
}
