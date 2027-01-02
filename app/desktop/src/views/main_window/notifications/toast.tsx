// 少しの間だけ出て、自分で消える知らせ。「コピーしました」など（CopiedToast）と、表示の大きさ（ScaleToast）。
import { createSignal, Show } from "solid-js";

import { T } from "../../../i18n/index.ts";
import copiedStyles from "./copied_toast.module.css";
import { TimedNotice } from "./timed_notice.ts";
import { glass } from "#support/ui/components/glass/glass.tsx";
import scaleStyles from "./scale_toast.module.css";

const [copiedVisible, setCopiedVisible] = createSignal(false);
/** 出す文。無ければ「コピーしました」 */
const [text, setText] = createSignal<string | undefined>();
const copiedTimer = new TimedNotice(setCopiedVisible);

/** 画面のどこからでも呼べる「コピーしました」（コピーに成功したときだけ呼ぶ）。 */
export const copiedNotice = {
  show(): void {
    setText(undefined);
    copiedTimer.show();
  },
};

/** 同じ場所に、ほかの短い知らせ（「ブックマークに足しました」。#205）を出す。 */
export function showToast(message: string): void {
  setText(message);
  copiedTimer.show();
}

/**
 * 画面の下の中央に出る「コピーしました」などの短い知らせ。copiedNotice.show()・showToast() で出て、自分で消える。
 * overPage のときは、内蔵ブラウザのページ（子の webview）の上に重なる印（data-overlay）を付ける。付けないとページの下に隠れる。
 */
export function CopiedToast(props: {
  /** 内蔵ブラウザのページを出しているか */
  overPage?: boolean;
}) {
  return (
    <Show when={copiedVisible()}>
      <div
        class={copiedStyles.toast}
        {...glass("float", "small")}
        role="status"
        data-overlay={props.overPage ? "" : undefined}
      >
        {text() ?? T("toast.copied")}
      </div>
    </Show>
  );
}

const [scaleVisible, setScaleVisible] = createSignal(false);
const [percent, setPercent] = createSignal(100);
const scaleTimer = new TimedNotice(setScaleVisible);

/** 表示の大きさ（#594）を変えたときに呼ぶ。少しの間だけ「90%」のように出す。 */
export function showScale(v: number): void {
  setPercent(Math.round(v * 100));
  scaleTimer.show();
}

/**
 * 画面の右上に出る今の大きさ。showScale() で出て、自分で消える。
 * overPage のときは、内蔵ブラウザのページ（子の webview）の下に隠れないよう、画面の下の中央に出し、ページの上に重なる印
 * （data-overlay）を付ける（pane-apps/browser/ui/views/overlay.ts）。macOS 以外では、ページは下の端だけを上げて避けるので、
 * 右上のままではページが丸ごと隠れる。
 */
export function ScaleToast(props: {
  /** 内蔵ブラウザのページを出しているか */
  overPage?: boolean;
}) {
  return (
    <Show when={scaleVisible()}>
      <div
        class={
          props.overPage
            ? `${scaleStyles.toast} ${scaleStyles.overPage}`
            : scaleStyles.toast
        }
        {...glass("float", "small")}
        role="status"
        data-overlay={props.overPage ? "" : undefined}
      >
        {percent()}%
      </div>
    </Show>
  );
}
