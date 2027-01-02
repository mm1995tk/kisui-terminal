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
import { Portal } from "solid-js/web";

import type { Cell } from "../features/geometry.ts";
import { EditorStore, type Shapes } from "../features/store.ts";
import { activePane, activeText, focusedText } from "../features/view_tree.ts";
import { headsOf } from "../features/heads.ts";
import { T } from "../i18n/index.ts";
import { monoFontsReady } from "#ui-kit/styles/fonts.ts";
import { MONO_FONT_FAMILY, TERM_FONT_SIZE } from "#ui-kit/styles/monoFont.ts";
import type { AppViewProps } from "#desktop/views/modules/apps/view.ts";
import { registerPasteTarget } from "#desktop/views/modules/clipboard-history/pasteTarget.ts";
import { EditorUiContext, type EditorUi, type FieldMode } from "./context.ts";
import { fitCell, measureCell, ROW_PX } from "./cellSize.ts";
import { createBorders } from "./createBorders.ts";
import { createCaret } from "./createCaret.ts";
import { createComposing } from "./createComposing.ts";
import { createConnection } from "./createConnection.ts";
import { createDiscardAsked } from "./createDiscardAsked.ts";
import { createHeadRoom } from "./createHeadRoom.ts";
import { createLayout } from "./createLayout.ts";
import { createShapes } from "./createShapes.ts";
import { createSizeReport } from "./createSizeReport.ts";
import { createTexts } from "./createTexts.ts";
import { doOutside } from "./doOutside.ts";
import { Caution } from "./Caution.tsx";
import { FootArea } from "./StatusBar.tsx";
import { onNextFrame } from "./nextFrame.ts";
import { offerSide } from "./offerSide.ts";
import { MainArea } from "./Panes.tsx";
import { PopupLayer } from "./PopupLayer.tsx";
import { keepFocus, pressed } from "./press.ts";
import { OuterSide, SideArea } from "./SideArea.tsx";
import { SpanMaker } from "./spans.ts";
import { SplitPane } from "./SplitPane.tsx";
import { TitleLine } from "./TitleLine.tsx";
import type { Typing } from "./typing.ts";
import { TypingField } from "./TypingField.tsx";
import "./editor.css";

/** 色を、editor.css の読む変数（--ed-…）にする。 */
function cssColors(colors: Shapes["colors"]): Record<string, string> {
  return Object.fromEntries(
    Object.entries(colors).map(([k, v]) => [
      `--ed-${k.replaceAll(".", "-")}`,
      v,
    ]),
  );
}

/** App「editor」の画面。編集の状態とキーの意味は shj が持ち、ここは届いた形を描いて、入力を送る。 */
export function EditorView(props: AppViewProps): JSX.Element {
  return <EditorFrame {...props} />;
}

/** 画面が使うもの。field は、ほかの App の中の欄として描くとき（EditorField.tsx） */
export type FrameProps = Omit<AppViewProps, "pane" | "active" | "context"> & {
  field?: FieldMode;
};

/** 字の幅を測ってから、画面を描く。 */
export function EditorFrame(props: FrameProps): JSX.Element {
  let host!: HTMLDivElement;
  const [cell, setCell] = createSignal<Cell>();
  /** shj の版が、この画面と違う */
  const [mismatch, setMismatch] = createSignal(false);
  onMount(() => {
    // 字の幅を測るので、字を読み終えてから始める
    let gone = false;
    let stopFitting: (() => void) | undefined;
    onCleanup(() => {
      gone = true;
      stopFitting?.();
    });
    void monoFontsReady.then(() => {
      if (gone) return;
      const c = measureCell(host);
      stopFitting = fitCell(host, c);
      setCell(c);
    });
  });
  return (
    <div
      class="ed-view"
      ref={host}
      style={{
        "--ed-font": MONO_FONT_FAMILY,
        "--ed-font-size": `${TERM_FONT_SIZE}px`,
        "--ed-row": `${ROW_PX}px`,
      }}
    >
      <Show
        when={!mismatch()}
        fallback={
          <p class="ed-stopped" role="alert">
            {T("editor.version")}
          </p>
        }
      >
        <Show when={cell()} keyed>
          {(c) => (
            <Screen {...props} cell={c} onMismatch={() => setMismatch(true)} />
          )}
        </Show>
      </Show>
    </div>
  );
}

/** 動いている shj の画面。置くとつなぎ、外すと切る。 */
function Screen(
  props: FrameProps & { cell: Cell; onMismatch: () => void },
): JSX.Element {
  const { port, cell, outside, sidebar, field } = props;
  let root!: HTMLDivElement;
  let mid!: HTMLDivElement;
  let foot: HTMLElement | undefined;
  /** kisui のサイドバーに出しているもの */
  let outer: HTMLElement | undefined;
  let typing!: Typing;

  const store = new EditorStore();
  const { up, send, askClose, start } = createConnection(port);
  const link = field?.link(send);
  const { take: takeShapes, ...shapes } = createShapes();
  const { side, main, popups } = shapes;
  /** 開いているフォルダの名前 */
  const [folder, setFolder] = createSignal("");
  const { boxOf, watch, ...layout } = createLayout(
    () => root,
    () => foot,
    field?.within,
  );
  const { take: takeTexts, ...texts } = createTexts(() => caret.syncLater());
  const caret = createCaret({
    cell,
    boxOf,
    text: texts.text,
    focused: () => focusedText(activePane(main())),
    typing: () => typing,
  });
  const { typed, setCompose, came } = createComposing();
  const [hasKeys, setHasKeys] = createSignal(false);
  const activeShown = () => {
    const key = activeText(main())?.key;
    return key === undefined ? undefined : texts.text(key);
  };
  const { moveAsked, ...borders } = createBorders(outside.store);

  const ui: EditorUi = {
    store,
    cell,
    send,
    copy: (text) => {
      outside.copy(text);
      outside.copied();
    },
    focus: () => typing.focus(),
    settle: () => typing.settle(),
    openUrl: (url) => void outside.openUrl(url, "user").catch(() => {}),
    spans: createMemo(() => new SpanMaker(shapes.colors())),
    root: () => root,
    ...layout,
    ...borders,
    ...texts,
    ...createHeadRoom(activeShown),
    activeText: activeShown,
    typed,
    imagesRev: shapes.imagesRev,
    nodesRev: shapes.nodesRev,
    treeTops: new Map(),
    hasKeys,
    setCaret: caret.setCaret,
    field,
  };

  // ---- 始まりと大きさを知らせる ----

  const discard = createDiscardAsked(() => props.discardAsked ?? false, send);
  const attach = () => {
    send({ t: "attach" });
    // shj は、始まりではキーを受けていると思っている
    send({ t: "focus", on: typing.focused });
    if (sidebar) send({ t: "sideOpen", on: !sidebar.closed() });
    discard.attached();
  };
  const size = createSizeReport({
    els: () => ({ root, mid, outer }),
    ui,
    up,
    attach: () => {
      link?.start();
      attach();
    },
  });
  if (link)
    createEffect(() => {
      if (!up()) link.stop();
    });

  // ---- 届いたものを当てる ----

  /** 編集の場所の形が初めて届いたら、それが描かれるときに、最初の画面が出たことを知らせる */
  let cancelDrawn: (() => void) | undefined;
  onCleanup(() => cancelDrawn?.());
  /** 持っていない行を使い回すように言われて、attach を送り直した */
  let lost = false;
  const take = (ms: readonly unknown[]) => {
    const ch = store.apply(ms);
    if (store.version !== undefined && !store.ready) return props.onMismatch();
    if (ch.fresh) lost = false;
    if (ch.lost && !lost) {
      lost = true;
      attach();
    }
    takeShapes(ch);
    takeTexts(ch);
    came();
    for (const o of ch.outside)
      doOutside(o, {
        outside,
        send,
        title: (title) => props.onTitle(title),
        folder: setFolder,
        showSide: () => sidebar?.open(),
        moveBorders: (asked) => moveAsked(asked, size.borders()),
      });
    caret.sync();
    if (ch.shapes.main !== undefined)
      cancelDrawn ??= onNextFrame(props.onDrawn);
  };

  const onPress = (e: PointerEvent) => pressed(e, popups(), ui);

  onMount(() => {
    root.addEventListener("pointerdown", onPress, true);
    onCleanup(registerPasteTarget(root, (text) => typing.paste(text)));
    props.focusRef(() => typing.focus());
    onCleanup(() => props.focusRef(undefined));
    props.closeRef(() => askClose(store.ready));
    onCleanup(() => props.closeRef(undefined));
    watch(root);
    if (field) {
      watch(field.within());
      const onKey = (e: KeyboardEvent) => {
        if (!field.onKey(e)) return;
        e.preventDefault();
        e.stopPropagation();
      };
      root.addEventListener("keydown", onKey, true);
    }
    if (sidebar) offerSide(sidebar, side, folder, ui);
    start({
      up: size.restart,
      first: link && ((ms) => link.arrived(ms)),
      take,
      last: discard.last,
    });
  });

  const row = (name: "cmdline" | "confirm") =>
    popups().find((p) => p.name === name);
  const label = field?.label ?? T("editor.label");
  const vars = createMemo(() => cssColors(shapes.colors()));
  /** 編集の場所の隣に出すもの。kisui のサイドバーがあれば、そちらに出す */
  const inPane = () => (sidebar ? null : side());
  const heads = createMemo(() => headsOf(field ? [] : shapes.head(), main()));
  createEffect(() => props.useBar(heads().top !== undefined));
  onCleanup(() => props.useBar(false));
  return (
    <EditorUiContext.Provider value={ui}>
      <Show when={props.bar()} keyed>
        {(bar) => (
          <Portal mount={bar}>
            <div
              class="ed-top"
              ref={(el) => el.addEventListener("pointerdown", onPress, true)}
              onMouseDown={keepFocus}
            >
              <Show when={heads().top}>
                {(b) => <TitleLine bar={b()} onHead />}
              </Show>
            </div>
          </Portal>
        )}
      </Show>
      <div
        class="ed-root"
        role="group"
        aria-label={label}
        data-field={field && ""}
        ref={root}
        style={vars()}
        onMouseDown={keepFocus}
      >
        <For each={heads().rest}>{(b) => <Caution bar={b} />}</For>
        <div class="ed-mid" ref={mid}>
          <SplitPane
            border="side"
            alone={!inPane()}
            first={
              <Show when={inPane()}>{(v) => <SideArea view={v()} />}</Show>
            }
            second={
              <Show when={main()}>
                {(v) => <MainArea view={v()} onTop={heads().sole} />}
              </Show>
            }
          />
          <Show when={main() && !typed() && field?.placeholder()}>
            {(text) => <span class="ed-placeholder">{text()}</span>}
          </Show>
        </div>
        <FootArea
          foot={shapes.foot()}
          cmdline={row("cmdline")}
          confirm={row("confirm")}
          ref={(el) => (foot = el)}
        />
        <PopupLayer popups={popups()} />
        <Show when={sidebar?.place()} keyed>
          {(place) => (
            <OuterSide
              place={place}
              view={side()}
              vars={{ ...vars(), "--ed-ch": `${cell.w}px` }}
              onPress={onPress}
              ref={(el) => {
                outer = el;
                watch(el);
              }}
            />
          )}
        </Show>
        <TypingField
          label={label}
          ref={(t) => (typing = t)}
          onFocus={setHasKeys}
          onCompose={setCompose}
        />
        <Show when={!up() && main()}>
          <div class="ed-down" role="status">
            {T("editor.reconnecting")}
          </div>
        </Show>
      </div>
    </EditorUiContext.Provider>
  );
}
