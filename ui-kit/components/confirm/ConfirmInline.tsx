// 一覧の行の中で、その行への操作（消す・閉じるなど）を確かめる問い。何を消すかを、その行の上で見せたまま聞く。
// 幅の狭い行（サイドバー）では、行のすぐ下に出す（ConfirmBelow）。
// 行の右に「問いの文 [y 実行] [n やめる]」を出し、行の地と枠を壊す操作の色にする（行の要素に data-confirming を付ける。confirm.css）。
// キー（y・n・Esc）は、行を持つ一覧が takeConfirmKey（ui-kit/components/confirm/confirmKey.ts）で受ける。ボタンはマウス用で、フォーカスは移さない。
// 行の無い操作と、プログラムからの頼みは ConfirmCard.tsx。使い分けは docs/design/ui-ux-review.md の「確定と取り消し」。
import { Show, type JSX } from "solid-js";

import { takeConfirmKey } from "./confirmKey.ts";
import { dropDoubleClick } from "../../behaviors/dropDoubleClick.ts";
import { focusLeft } from "../../behaviors/focusLeft.ts";
import { Kbd } from "../key-guide/KeyHints.tsx";
import "./confirm.css";

/** 行の中の問い。 */
export function ConfirmInline(props: {
  /** 問いの文（「消しますか？」） */
  ask: string;
  /** 読み上げる文。何を消す・閉じるのかの名前を入れる */
  label: string;
  /** y で起きる操作の名前（delete・close） */
  yes: string;
  /** やめるボタンの字 */
  no: string;
  onYes: () => void;
  onNo: () => void;
}): JSX.Element {
  // 行を押したことにしない（選ぶ・開くが起きないように）。一覧のフォーカスも動かさない
  const answer = (f: () => void) => ({
    type: "button" as const,
    tabIndex: -1,
    onMouseDown: (e: MouseEvent) => e.preventDefault(),
    onDblClick: (e: MouseEvent) => e.stopPropagation(),
    onClick: (e: MouseEvent) => {
      e.stopPropagation();
      // 答えるとボタンが消えるので、続けて押した 2 回目が、行を開くダブルクリックになる
      dropDoubleClick();
      f();
    },
  });
  return (
    <span class="confirm-inline" role="alert" aria-label={props.label}>
      <span class="confirm-inline-ask">{props.ask}</span>
      <button
        {...answer(() => props.onYes())}
        class="confirm-inline-btn"
        data-answer="yes"
      >
        <Kbd>y</Kbd>
        {props.yes}
      </button>
      <button {...answer(() => props.onNo())} class="confirm-inline-btn">
        <Kbd>n</Kbd>
        {props.no}
      </button>
    </span>
  );
}

/**
 * 幅の狭い行（サイドバーの帯・タブの行）の問い。行のすぐ下に、失うものの文（note）と問いを出す。
 * takeFocus なら、キーを受ける一覧が無い所なので、フォーカスを取って自分で y・n・Esc を受ける。フォーカスがほかへ移ったら
 * onLeave を呼ぶ（聞くのをやめる。InlineInput.tsx と同じ）。フォーカスを戻すのは、答えを受けた側。
 */
export function ConfirmBelow(
  props: Parameters<typeof ConfirmInline>[0] & {
    note?: string;
    takeFocus?: boolean;
    onLeave?: () => void;
  },
): JSX.Element {
  return (
    <div
      class="confirm-below"
      tabIndex={props.takeFocus ? -1 : undefined}
      onClick={(e) => e.stopPropagation()}
      onKeyDown={(e) => {
        if (!props.takeFocus) return;
        e.stopPropagation();
        takeConfirmKey(e, { yes: props.onYes, no: props.onNo });
      }}
      onFocusOut={(e) => {
        // ほかのアプリに切り替えただけでは、聞くのをやめない
        if (props.takeFocus && focusLeft(e.currentTarget)) props.onLeave?.();
      }}
      ref={(el) => {
        // 押したボタンや、リーダーの後のターミナルとフォーカスを取り合わないよう、1 拍置いて取る（InlineInput.tsx と同じ）
        // 一覧の一番下の行でも問いが見えるように、見える所まで動かす
        setTimeout(() => {
          el.scrollIntoView({ block: "nearest" });
          if (props.takeFocus) el.focus({ preventScroll: true });
        });
      }}
    >
      <Show when={props.note}>
        {(n) => <span class="confirm-note">{n()}</span>}
      </Show>
      <ConfirmInline
        ask={props.ask}
        label={props.label}
        yes={props.yes}
        no={props.no}
        onYes={props.onYes}
        onNo={props.onNo}
      />
    </div>
  );
}
