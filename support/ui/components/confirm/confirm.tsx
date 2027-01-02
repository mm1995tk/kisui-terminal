// 確かめる問い。Dialog（ConfirmCard）と、一覧の行の中・すぐ下（ConfirmInline・ConfirmBelow）。
import { Show, type JSX, onCleanup, onMount } from "solid-js";

import {
  takeConfirmKey,
  confirmKey,
  createTypingPause,
} from "./confirm-key.ts";
import { dropDoubleClick } from "../../behaviors/drop_double_click.ts";
import { focusLeft } from "../../behaviors/focus_left.ts";
import { Kbd } from "../key_guide/key_guide.tsx";
import "./confirm.css";
import { Button } from "../button/button.tsx";
import { CardActions, CardBody, CardTitle, ModalCard } from "../card/card.tsx";
import { isCancelKey } from "../../behaviors/cancel_key.ts";

// 確かめる Dialog。一覧の行への操作でないもの（動いているプログラムがあるペインを閉じるなど）と、プログラムからの頼み（許すか）に使う。
// 一覧の行への操作は、その行の中で聞く（ConfirmInline）。使い分けは docs/design/ui-ux-review.md の「確定と取り消し」。
// どの確かめる Dialog でもキーは同じ：y で実行、n と Esc でやめる、Enter では何も起きない、選択肢が 3 つある許可だけ a でいつも許す
// （support/ui/components/confirm/confirm-key.ts）。ボタンの字の前に、そのキーを出す。

/**
 * 確かめる Dialog。中身（children）に、実行すると何が起きるかを書く。答えは onYes・onNo・onAlways で受ける（閉じるのは呼んだ側）。
 * フォーカスは、ボタンではなく Dialog そのものに置く（打っていた Enter や Space がボタンを押さないように）。
 */
export function ConfirmCard(props: {
  /** 読み上げる、Dialog の名前 */
  label: string;
  /** 見出し（問い） */
  title: JSX.Element;
  /** 幅（px）。省くと 560px */
  width?: number;
  /** できなかった理由など（ModalCard の status） */
  status?: JSX.Element;
  /** 実行のボタンの字（何が起きるか） */
  yes: string;
  /** やめるボタンの字 */
  no: string;
  /** いつも許すボタンの字。渡すと 3 つ目の答え（a）を足す */
  always?: string;
  /** 消す・終わらせる・捨てる操作か（実行のボタンを赤くする） */
  danger?: boolean;
  /**
   * プログラムの頼みで（人の操作と関係なく）開いたか。打つ手が止まるまで、y と a を受けない（createTypingPause）
   */
  asked?: boolean;
  /** 許す答えを受けられるか（出てから少しの間は、ボタンも押せない。features/allow_delay.ts）。省くと受けられる */
  canAllow?: boolean;
  onYes: () => void;
  onNo: () => void;
  onAlways?: () => void;
  children: JSX.Element;
}): JSX.Element {
  let body!: HTMLDivElement;
  let dialog: HTMLElement | null = null;
  const pause = createTypingPause(() => performance.now());
  const allowed = () => props.canAllow !== false;
  // フォーカスは Dialog そのものか、中のボタン・一覧にある。どこにあっても効くように、Dialog で受ける
  const onKeyDown = (e: KeyboardEvent) => {
    const paused = pause.keyPressed(e.key);
    // Esc は ModalCard が受ける（onCancel）
    if (e.defaultPrevented || isCancelKey(e)) return;
    const k = confirmKey(e, props.always !== undefined);
    if (k === null) return;
    e.preventDefault();
    if (k === "no") props.onNo();
    else if (allowed() && (paused || !props.asked)) {
      if (k === "yes") props.onYes();
      else props.onAlways?.();
    }
  };
  onMount(() => {
    dialog = body.closest("dialog");
    dialog?.addEventListener("keydown", onKeyDown);
  });
  onCleanup(() => dialog?.removeEventListener("keydown", onKeyDown));

  return (
    <ModalCard
      label={props.label}
      width={props.width}
      focusSelf
      onCancel={props.onNo}
      header={<CardTitle>{props.title}</CardTitle>}
      status={props.status}
      footer={
        <CardActions>
          <Button onClick={props.onNo}>
            <Kbd>n</Kbd>
            {props.no}
          </Button>
          <Show when={props.always}>
            {(always) => (
              <Button disabled={!allowed()} onClick={() => props.onAlways?.()}>
                <Kbd>a</Kbd>
                {always()}
              </Button>
            )}
          </Show>
          <Button
            variant={props.danger ? "danger" : "primary"}
            disabled={!allowed()}
            onClick={props.onYes}
          >
            <Kbd>y</Kbd>
            {props.yes}
          </Button>
        </CardActions>
      }
    >
      <CardBody ref={body}>{props.children}</CardBody>
    </ModalCard>
  );
}

// 一覧の行の中で、その行への操作（消す・閉じるなど）を確かめる問い。何を消すかを、その行の上で見せたまま聞く。
// 幅の狭い行（サイドバー）では、行のすぐ下に出す（ConfirmBelow）。
// 行の右に「問いの文 [y 実行] [n やめる]」を出し、行の地と枠を壊す操作の色にする（行の要素に data-confirming を付ける。confirm.css）。
// キー（y・n・Esc）は、行を持つ一覧が takeConfirmKey（support/ui/components/confirm/confirm-key.ts）で受ける。ボタンはマウス用で、フォーカスは移さない。
// 行の無い操作と、プログラムからの頼みは ConfirmCard。使い分けは docs/design/ui-ux-review.md の「確定と取り消し」。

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
 * onLeave を呼ぶ（聞くのをやめる。input.tsx の InlineInput と同じ）。フォーカスを戻すのは、答えを受けた側。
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
        // 押したボタンや、リーダーの後のターミナルとフォーカスを取り合わないよう、1 拍置いて取る（input.tsx の InlineInput と同じ）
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
