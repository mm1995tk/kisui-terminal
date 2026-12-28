// 確かめる Dialog。一覧の行への操作でないもの（動いているプログラムがあるペインを閉じるなど）と、プログラムからの頼み（許すか）に使う。
// 一覧の行への操作は、その行の中で聞く（ConfirmInline.tsx）。使い分けは docs/design/ui-ux-review.md の「確定と取り消し」。
// どの確かめる Dialog でもキーは同じ：y で実行、n と Esc でやめる、Enter では何も起きない、選択肢が 3 つある許可だけ a でいつも許す
// （ui-kit/components/confirm/confirmKey.ts）。ボタンの字の前に、そのキーを出す。
import { onCleanup, onMount, Show, type JSX } from "solid-js";

import { confirmKey, createTypingPause } from "./confirmKey.ts";
import { Button } from "../button/Button.tsx";
import { CardActions, CardBody, CardTitle, ModalCard } from "../card/Card.tsx";
import { isCancelKey } from "../../behaviors/cancelKey.ts";
import { Kbd } from "../key-guide/KeyHints.tsx";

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
  /** 許す答えを受けられるか（出てから少しの間は、ボタンも押せない。features/allowDelay.ts）。省くと受けられる */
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
