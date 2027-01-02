import { isComposingKey } from "#support/ui/ime.ts";
import { T } from "../i18n/index.ts";
import {
  createEffect,
  Match,
  onCleanup,
  Show,
  Switch,
  type JSX,
} from "solid-js";
import { Portal } from "solid-js/web";

import type { ExtraPane } from "#desktop/infrastructure/rpc/protocol.ts";
import type { FileAppProps } from "#desktop/views/modules/apps/file_app.ts";
import { baseName, fileLabel, seekTo, videoKey } from "../features/media.ts";
import styles from "./media.module.css";
import { createFileSource } from "./file_source.ts";
import { createImageZoom } from "./image_zoom.ts";
import { openKeyList } from "#desktop/views/modules/commands/key_list_dialog.tsx";
import { watchStuckSeek, type StuckSeekWatch } from "../features/stuck_seek.ts";

/** 帯の、App の部分に出すもの：ファイルの名前と、ペインを閉じる ×。動画・画像・PDF で同じ。 */
function FileBar(props: {
  /** 帯の、App の部分の要素 */
  bar: HTMLElement;
  path: string;
  /** × の読み上げの名前 */
  closeLabel: string;
  onClose: () => void;
}): JSX.Element {
  return (
    <Portal mount={props.bar}>
      <span class={styles.name} title={props.path}>
        {baseName(props.path)}
      </span>
      <button
        type="button"
        class={styles.close}
        aria-label={props.closeLabel}
        title={T("button.close")}
        onClick={() => props.onClose()}
      >
        ×
      </button>
    </Portal>
  );
}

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
 * 画像と PDF のペイン。帯は動画のペイン（VideoView）と同じ（FileBar）で、中身は media.read で取って（file_source.ts）、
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

/**
 * 動画のペイン（#555）。shj が頼んだ動画を media.read で取って <video> で再生する（取るのは file_source.ts）。帯の × で閉じる。
 * キーは、このペインにキーが向いているときだけ受ける：空白と k は再生・停止、← → は 5 秒、j l は 10 秒、m は消音、Esc はターミナルへ戻る。GUI のショートカット
 * （リーダー・Cmd+D など）はここで止めず、いつも通り GUI が受ける。隠したら止める（音が鳴り続けないように。戻しても再開しない）。
 */
export function VideoView(props: FileAppProps): JSX.Element {
  let view!: HTMLDivElement;
  let video: HTMLVideoElement | undefined;
  let seekWatch: StuckSeekWatch | undefined;
  const source = createFileSource(
    () => props.pane,
    () => props.read,
  );

  const focus = () => (video ?? view).focus();
  props.focusRef(focus);
  onCleanup(() => props.focusRef(undefined));

  createEffect(() => {
    if (props.hidden) video?.pause();
  });

  const onKeyDown = (e: KeyboardEvent) => {
    const k = videoKey(e);
    if (!k) return;
    // キーの一覧とターミナルへ戻るのは、動画を取っている間でも効く
    if (k.kind === "help" || k.kind === "leave") {
      e.preventDefault();
      e.stopPropagation();
      if (k.kind === "help") openKeyList("video");
      else props.onLeave();
      return;
    }
    if (!video) return;
    e.preventDefault();
    e.stopPropagation();
    if (k.kind === "toggle") seekWatch?.toggle();
    else if (k.kind === "mute") seekWatch?.toggleMute();
    else video.currentTime = seekTo(video.currentTime, k.dt, video.duration);
  };

  return (
    <div class={styles.view} tabindex="-1" ref={view} onKeyDown={onKeyDown}>
      <FileBar
        bar={props.bar}
        path={props.pane.path}
        closeLabel={T("video.closePane")}
        onClose={props.onClose}
      />
      <div class={styles.body}>
        <Switch>
          <Match when={source.load().kind === "ready" && source.load()}>
            {(l) => (
              <video
                ref={(el) => {
                  video = el;
                  const watch = watchStuckSeek(el);
                  seekWatch = watch;
                  onCleanup(() => {
                    watch.dispose();
                    if (seekWatch === watch) seekWatch = undefined;
                    if (video === el) video = undefined;
                  });
                }}
                src={(l() as { url: string }).url}
                // WebKit は、見えなくした <video> のボタンの跡を、上の画面に残すことがある
                controls={!props.hidden}
                autoplay
                playsinline
                tabindex="0"
                onError={() => source.fail(T("video.unsupported"))}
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
                    : T("video.loading", {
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
