// Dialog のカード（モック Connect.dc.html のカードと同じ決まり）。
// リモートを足す Dialog・kisui を入れるかの確認・ssh の質問の Dialog は、真ん中に出して後ろを触らせないもの（ModalCard）。
// つながらない・引き継がれた・新しい版の知らせは、右下に積んで後ろも触れるもの（.card-notice。notice.tsx）。
// 寸法と色は card.css（値は support/ui/styles/tokens.css）、下に並べるボタンは button.tsx。使い方の決まりは docs/design/design-system.md の「Dialog の枠」。
import {
  children,
  createMemo,
  onCleanup,
  onMount,
  Show,
  splitProps,
  type JSX,
} from "solid-js";
import { Dynamic } from "solid-js/web";

import { glass } from "../glass/glass.tsx";
import { isCancelKey } from "../../behaviors/cancel_key.ts";
import { holdDialogKeys } from "../../behaviors/dialog_keys.ts";
import "./card.css";

/**
 * 真ん中に出すカード。出したら showModal で後ろを触らせず、Esc で onCancel を呼ぶ
 * （dialog は自分では閉じない。閉じるのは呼んだ側が出すのをやめたとき）。
 * Esc の keydown は preventDefault する。しないと macOS の WKWebView が AppKit に渡し、
 * 全画面の Window では全画面まで解けてしまうため。
 * 出すのをやめたら close() し、開く前にフォーカスがあった要素へフォーカスを戻す
 * （DOM から外すだけでは close() を通らず、ブラウザが戻さないため）。その間にキーを向ける Pane が替わっていたら、今の Pane に向ける（dialog_keys.ts）。
 * focusSelf なら、中のボタンや入力欄ではなく Dialog そのものにフォーカスを置く
 * （ユーザーの操作と関係なく開く Dialog で、打っていた Enter がボタンを押さないように）。
 *
 * 中は 4 つに分ける：上の header（見出し）と下の footer（ボタンの並び・キーの案内）は動かず、
 * 間の children（中身）だけがスクロールする。中身と footer の間の status（できなかった理由・今の状態の文）も動かない
 * （中身が長くてスクロールしても、理由が見えたままになる）。footer・status は省ける。header は、中身が自分で見出しを描く Dialog だけが省く。
 */
export function ModalCard(props: {
  label: string;
  onCancel: () => void;
  /** 幅（px）。省くとモックの 560px */
  width?: number;
  focusSelf?: boolean;
  /**
   * Dialog の外（暗くした背景）を押したら onCancel を呼ぶ。打ちかけの入力が無い Dialog はどれも付ける。答えや入力を送る Dialog は
   * 付けない（打ちかけの入力を、押し違いで失わないため）。入力欄を開いている間だけ止めるなら false を渡す（押した瞬間の値を見る）
   */
  closeOnOutside?: boolean;
  /** この Dialog から開いた別の Dialog を上に出している。その間は見せない（透ける面が重なると、上の字が読みにくい）。閉じると、元の所に戻る */
  behind?: boolean;
  /** 上に固定する見出し（ふつうは CardTitle）。省けるのは、中身が自分で見出しを描く Dialog だけ（履歴の一覧 HistoryPanel） */
  header?: JSX.Element;
  /** 下に固定するもの（ふつうは CardActions）。省くと出さない */
  footer?: JSX.Element;
  /** 中身の下・footer の上に固定する、できなかった理由と今の状態の文（CardError・role="status" の CardText）。無ければ段ごと出さない */
  status?: JSX.Element;
  /** 中身。Dialog の高さに収まらなければ、ここだけがスクロールする */
  children: JSX.Element;
}): JSX.Element {
  // header・footer は JSX の getter。読むたびに作り直さないよう、1 回だけ解く
  const header = children(() => props.header);
  const footer = children(() => props.footer);
  const status = children(() => props.status);
  // 中に Show を 2 つ並べると [undefined, undefined] に解ける（配列は真）ので、中身があるかを見て、空の段（線だけ）を出さない
  const hasStatus = createMemo(() =>
    status.toArray().some((n) => n != null && n !== false),
  );
  let el!: HTMLDialogElement;
  const before =
    document.activeElement instanceof HTMLElement
      ? document.activeElement
      : null;
  const takeKeys = holdDialogKeys(before);
  // keydown で onCancel を呼んだ直後に cancel が来ても、二重に呼ばない。
  // keydown の既定動作（cancel）はマイクロタスクより後なので、戻すのは setTimeout で次のタスクまで待つ
  let handled = false;
  // 背景（::backdrop）のイベントは、target が dialog そのもの。Dialog の中の余白と分けるため、位置が矩形の外かも見る
  let downOnBackdrop = false;
  const onBackdrop = (e: MouseEvent): boolean => {
    if (e.target !== el) return false;
    const r = el.getBoundingClientRect();
    return (
      e.clientX < r.left ||
      e.clientX > r.right ||
      e.clientY < r.top ||
      e.clientY > r.bottom
    );
  };
  onMount(() => {
    // 取れない WebView では開いたまま（open）の素の Dialog になる
    if (!el.open) el.showModal?.();
    if (!el.open) el.setAttribute("open", "");
    if (props.focusSelf) el.focus();
  });
  // Solid は DOM から外す前に onCleanup を呼ぶので、ここで close() が効く
  onCleanup(() => {
    // 開いている間に、キーを向ける Pane が替わった・前の要素が消えた。close() も前の要素へ戻すので、呼ばずに DOM から外れるのに任せる
    if (takeKeys()) return;
    if (el.open) el.close();
    if (before?.isConnected) before.focus({ preventScroll: true });
  });
  return (
    <dialog
      ref={el}
      class="card card-modal"
      {...glass("float")}
      style={props.width ? { width: `${props.width}px` } : undefined}
      data-behind={props.behind ? "" : undefined}
      aria-label={props.label}
      tabIndex={props.focusSelf ? -1 : undefined}
      onKeyDown={(e) => {
        if (e.defaultPrevented || !isCancelKey(e)) return;
        e.preventDefault();
        handled = true;
        setTimeout(() => (handled = false), 0);
        props.onCancel();
      }}
      onPointerDown={(e) => {
        // 押した瞬間に決める（中の入力欄は、フォーカスが外れて閉じるので、離すときには「入力欄が無い」に変わっている）
        downOnBackdrop = props.closeOnOutside === true && onBackdrop(e);
      }}
      onClick={(e) => {
        // 押し始めも離したのも背景のときだけ閉じる（Dialog の中でつかんだドラッグを、外で離したときに閉じない）
        const down = downOnBackdrop;
        downOnBackdrop = false;
        if (down && onBackdrop(e)) props.onCancel();
      }}
      onCancel={(e) => {
        e.preventDefault();
        if (handled) return;
        props.onCancel();
      }}
    >
      <Show when={header()}>
        <CardHeader>{header()}</CardHeader>
      </Show>
      <div class="card-content">{props.children}</div>
      <Show when={hasStatus()}>
        <div class="card-status">{status()}</div>
      </Show>
      <Show when={footer()}>
        <CardFooter>{footer()}</CardFooter>
      </Show>
    </dialog>
  );
}

// ---- カードの中の部分（真ん中の Dialog ModalCard と、右下の知らせの両方で使う）----
// 並びは card.css と docs/design/design-system.md の「Dialog の枠」：本文の塊（見出し・文・入力欄・エラー）の後に、ボタンの並び。
// どれも、その要素の属性（role・id など）をそのまま受け取り、class を足せる（Dialog ごとの並べ方の CSS）。

/** class を足す（部品の class の後ろに、呼ぶ側の class）。 */
const withClass = (base: string, extra: string | undefined): string =>
  extra ? `${base} ${extra}` : base;

/** 上に固定する見出しの段（下に 1px の線）。ModalCard は header をこれに入れる。自分で使うのは、CardFooter と同じ中身だけ。 */
export function CardHeader(props: { children: JSX.Element }): JSX.Element {
  return <header class="card-header">{props.children}</header>;
}

/**
 * 下に固定する段（上に 1px の線）。ModalCard は footer をこれに入れる。
 * 自分で使うのは、Dialog の枠を自分で持つ中身（履歴の一覧 HistoryPanel。真ん中の Dialog と、外から開く小さな Window の両方に出る）だけ。
 */
export function CardFooter(props: { children: JSX.Element }): JSX.Element {
  return <footer class="card-footer">{props.children}</footer>;
}

/** 本文の塊。見出し・文・入力欄・エラーを入れる。 */
export function CardBody(
  props: JSX.HTMLAttributes<HTMLDivElement>,
): JSX.Element {
  const [own, rest] = splitProps(props, ["class"]);
  return <div {...rest} class={withClass("card-body", own.class)} />;
}

/** Dialog の見出し。右下の知らせのように、Dialog の中の 2 つ目の段の見出しなら level 2。 */
export function CardTitle(
  props: JSX.HTMLAttributes<HTMLHeadingElement> & { level?: 1 | 2 },
): JSX.Element {
  const [own, rest] = splitProps(props, ["class", "level"]);
  return (
    <Dynamic
      component={own.level === 2 ? "h2" : "h1"}
      {...rest}
      class={withClass("card-title", own.class)}
    />
  );
}

/** 本文の文 1 段。 */
export function CardText(
  props: JSX.HTMLAttributes<HTMLParagraphElement>,
): JSX.Element {
  const [own, rest] = splitProps(props, ["class"]);
  return <p {...rest} class={withClass("card-text", own.class)} />;
}

/** できなかった理由。長いエラーも折り返して等幅で出す。 */
export function CardError(
  props: JSX.HTMLAttributes<HTMLPreElement>,
): JSX.Element {
  const [own, rest] = splitProps(props, ["class"]);
  return <pre {...rest} class={withClass("card-error", own.class)} />;
}

/** 下のボタンの並び（Button を右寄せ。主ボタンが右端）。 */
export function CardActions(
  props: JSX.HTMLAttributes<HTMLDivElement>,
): JSX.Element {
  const [own, rest] = splitProps(props, ["class"]);
  return <div {...rest} class={withClass("card-actions", own.class)} />;
}
