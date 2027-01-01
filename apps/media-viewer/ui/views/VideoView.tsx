import { T } from "../i18n/index.ts";
import { createEffect, Match, onCleanup, Switch, type JSX } from "solid-js";

import { openKeyList } from "#desktop/views/modules/commands/KeyListDialog.tsx";
import type { FileAppProps } from "#desktop/views/modules/apps/fileApp.ts";
import { seekTo, videoKey } from "../features/media.ts";
import { watchStuckSeek, type StuckSeekWatch } from "../features/stuckSeek.ts";
import { FileBar } from "./FileBar.tsx";
import { createFileSource } from "./fileSource.ts";
import styles from "./media.module.css";

/**
 * 動画のペイン（#555）。shj が頼んだ動画を media.read で取って <video> で再生する（取るのは fileSource.ts）。帯の × で閉じる。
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
