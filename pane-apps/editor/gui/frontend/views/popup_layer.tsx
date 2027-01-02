import {
  createEffect,
  createMemo,
  createSignal,
  For,
  onCleanup,
  onMount,
  Show,
  type JSX,
} from "solid-js";
import { Dynamic } from "solid-js/web";

import { columnOf, placeAt, spot } from "../features/geometry.ts";
import { onRow, pressesThrough } from "../features/popups.ts";
import type { AtText, Popup, PopupName } from "../../schema/wire.ts";
import { T } from "../i18n/index.ts";
import { glass } from "#support/ui/components/glass/glass.tsx";
import { useEditorUi } from "./context.ts";
import "./popups/popups.css";

import { Completion, Signature } from "./popups/completion.tsx";
import { Find, Search } from "./popups/search.tsx";
import {
  Card,
  Composer,
  Context,
  Hover,
  Point,
  Proposal,
  Trust,
} from "./popups/reading.tsx";
import { KeyGuide } from "./popups/key_guide.tsx";
import { Palette } from "./popups/palette.tsx";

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

/** ポインタの下の、中身のはみ出した入れ物が、ホイールの向きにまだ動けるか。 */
function scrollsItself(e: WheelEvent): boolean {
  const frame = e.currentTarget as HTMLElement;
  let el = e.target as HTMLElement | null;
  for (; el && el !== frame; el = el.parentElement) {
    const room = el.scrollHeight - el.clientHeight;
    if (room <= 1 || getComputedStyle(el).overflowY !== "auto") continue;
    if (e.deltaY < 0 ? el.scrollTop > 0 : el.scrollTop < room - 1) return true;
  }
  return false;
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
    if (scrollsItself(e)) return;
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
        : ui.corner();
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
      // 広い側に入る高さまでにする。中身がはみ出せば、中でスクロールする
      const most = Math.max(top - room.top, room.bottom - bottom);
      el.style.setProperty("--ed-most", `${Math.floor(most)}px`);
      const at = placeAt({ x, top, bottom }, s, room, !!above);
      el.style.transform = `translate(${Math.round(at.x)}px, ${Math.round(at.y)}px)`;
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

/** 枠。中身は、名前ごとの部品が描く。 */
function Frame(props: {
  popup: Popup;
  onDown: (e: PointerEvent) => void;
  onUp: (e: PointerEvent) => void;
  onWheel: (e: WheelEvent) => void;
  onLeave: (e: PointerEvent) => void;
}): JSX.Element {
  const { name } = props.popup;
  return (
    <div
      class="ed-popup ed-frame"
      data-name={name}
      {...glass("float", "small")}
      role={
        name === "completion" || name === "signature" ? undefined : "dialog"
      }
      aria-label={props.popup.title?.trim() || T("editor.popup")}
      onPointerDown={props.onDown}
      onPointerUp={props.onUp}
      onWheel={props.onWheel}
      onPointerLeave={props.onLeave}
    >
      <PopupBody popup={props.popup} />
    </div>
  );
}

/** 状態行に出すので、枠の中には何も出さない（features/popups.ts の onRow）。 */
const OnRow = (): JSX.Element => null;

const BODIES: Readonly<
  Record<PopupName, (props: { popup: Popup }) => JSX.Element>
> = {
  find: Find,
  point: Point,
  completion: Completion,
  hover: Hover,
  signature: Signature,
  card: Card,
  composer: Composer,
  menu: KeyGuide,
  palette: Palette,
  search: Search,
  context: Context,
  proposal: Proposal,
  keys: KeyGuide,
  trust: Trust,
  cmdline: OnRow,
  confirm: OnRow,
};

/** 枠の中身。名前ごとに決まる。 */
function PopupBody(props: { popup: Popup }): JSX.Element {
  return <Dynamic component={BODIES[props.popup.name]} popup={props.popup} />;
}
