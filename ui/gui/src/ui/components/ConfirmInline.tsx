// 一覧の行の中で、その行への操作（消す・閉じるなど）を確かめる問い。何を消すかを、その行の上で見せたまま聞く。
// 行の右に「問いの文 [y 実行] [n やめる]」を出し、行の地と枠を壊す操作の色にする（行の要素に data-confirming を付ける。confirm.css）。
// キー（y・n・Esc）は、行を持つ一覧が takeConfirmKey（ui/components/confirmKey.ts）で受ける。ボタンはマウス用で、フォーカスは移さない。
// 行の無い操作と、プログラムからの頼みは ConfirmCard.tsx。使い分けは docs/design/ui-ux-review.md の「閉じる・削除・切断」。
import type { JSX } from "solid-js";

import { T } from "../../i18n/index.ts";
import { Kbd } from "./KeyHints.tsx";
import "./confirm.css";

/** 行の中の問い。 */
export function ConfirmInline(props: {
  /** 問いの文（「消しますか？」） */
  ask: string;
  /** 読み上げる文。何を消す・閉じるのかの名前を入れる */
  label: string;
  /** y で起きる操作の名前（delete・close） */
  yes: string;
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
        {T("confirm.keys.no")}
      </button>
    </span>
  );
}
