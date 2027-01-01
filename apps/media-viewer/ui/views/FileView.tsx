import { isComposingKey } from "#ui-kit/ime.ts";
import { T } from "../i18n/index.ts";
import { Match, onCleanup, Show, Switch, type JSX } from "solid-js";

import type { ExtraPane } from "#desktop/infrastructure/rpc/protocol.ts";
import type { FileAppProps } from "#desktop/views/modules/apps/fileApp.ts";
import { baseName, fileLabel } from "../features/media.ts";
import { FileBar } from "./FileBar.tsx";
import styles from "./media.module.css";
import { createFileSource } from "./fileSource.ts";
import { createImageZoom } from "./imageZoom.ts";
import { openKeyList } from "#desktop/views/modules/commands/KeyListDialog.tsx";

/** WebView が PDF を表示できるか（WebKitGTK は偽。古い WebView で値が無いときは表示を試す）。 */
function pdfViewable(): boolean {
  return navigator.pdfViewerEnabled !== false;
}

/** 種類ごとの本文（画像は <img>、PDF は <iframe>）。 */
function Body(props: {
  pane: ExtraPane;
  url: string;
  fail: (text: string) => void;
  imgRef?: (el: HTMLImageElement) => void;
  imgStyle?: JSX.CSSProperties;
}): JSX.Element {
  return (
    <Switch>
      <Match when={props.pane.kind === "pdf"}>
        <Show
          when={pdfViewable()}
          fallback={
            <p class={styles.note} role="status">
              {T("file.pdfUnsupported", { path: props.pane.path })}
            </p>
          }
        >
          <iframe
            src={props.url}
            title={baseName(props.pane.path)}
            class={styles.pdf}
          />
        </Show>
      </Match>
      <Match when={true}>
        <img
          ref={(el) => props.imgRef?.(el)}
          style={props.imgStyle}
          draggable={false}
          src={props.url}
          alt={baseName(props.pane.path)}
          onError={() => props.fail(T("file.imageUnsupported"))}
        />
      </Match>
    </Switch>
  );
}

/**
 * 画像と PDF のペイン。帯は動画のペイン（VideoView）と同じ（FileBar.tsx）で、中身は media.read で取って（fileSource.ts）、
 * 画像は <img>、PDF は WebView の PDF 表示（<iframe>）で出す。種類を足すときは、Body に 1 つ足す。
 * WebView が PDF を表示できない環境（WebKitGTK など）では、iframe に渡さず、ペインにその理由を出す。
 */
export function FileView(props: FileAppProps): JSX.Element {
  let view!: HTMLDivElement;
  let body!: HTMLDivElement;
  const source = createFileSource(
    () => props.pane,
    () => props.read,
  );
  props.focusRef(() => view.focus());
  onCleanup(() => props.focusRef(undefined));
  const ready = () => {
    const l = source.load();
    return l.kind === "ready" ? l : undefined;
  };
  const zoom = createImageZoom({
    enabled: () => props.pane.kind === "image",
    body: () => body,
    url: () => ready()?.url,
    onLeave: () => props.onLeave(),
    onHelp: () => openKeyList("image"),
  });

  // PDF のキーは Esc（ターミナルへ戻る）だけ。PDF の中を押した後は、WebView の PDF 表示がキーを取るので、ここに届かない
  const onKeyDown = (e: KeyboardEvent) => {
    if (props.pane.kind === "image") return zoom.onKeyDown(e);
    if (isComposingKey(e) || e.key !== "Escape") return;
    if (e.ctrlKey || e.altKey || e.metaKey || e.shiftKey) return;
    e.preventDefault();
    e.stopPropagation();
    props.onLeave();
  };

  const label = () => fileLabel(props.pane.kind);

  return (
    <div class={styles.view} tabindex="-1" ref={view} onKeyDown={onKeyDown}>
      <FileBar
        bar={props.bar}
        path={props.pane.path}
        closeLabel={T("file.closePane", { what: label() })}
        onClose={props.onClose}
      />
      <div
        class={styles.body}
        classList={{
          [styles.zoomed!]: zoom.zoomed(),
          [styles.dragging!]: zoom.dragging(),
        }}
        ref={body}
        onPointerDown={zoom.onPointerDown}
        onPointerMove={zoom.onPointerMove}
        onPointerUp={zoom.onPointerUp}
        onPointerCancel={zoom.onPointerUp}
      >
        <Switch>
          <Match when={ready()}>
            {(l) => (
              <Body
                pane={props.pane}
                url={l().url}
                fail={source.fail}
                imgRef={zoom.imgRef}
                imgStyle={{ transform: zoom.transform() }}
              />
            )}
          </Match>
          <Match when={source.load()}>
            {(l) => (
              <p class={styles.note} role="status">
                {(() => {
                  const v = l();
                  return v.kind === "error"
                    ? v.text
                    : T("file.loading", {
                        what: label(),
                        percent: Math.round(
                          (v.kind === "loading" ? v.ratio : 1) * 100,
                        ),
                      });
                })()}
              </p>
            )}
          </Match>
        </Switch>
      </div>
    </div>
  );
}
