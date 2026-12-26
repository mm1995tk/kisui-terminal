// 内蔵ブラウザのページの上の端の URL バー（#232）。ブラウザのタブを出している間、今のページの URL（中継しているタブは中継前の元の URL）を出す。
// 押すか、ブラウザのタブの Dialog（リーダーの a）の u で書き換えられる。Enter で開き（URL でなければ Google で検索する。tabs.ts の urlOrSearch）、Esc か、ほかへキーが移ると元の URL に戻す（ほかのアプリに切り替えただけなら、打ちかけのまま残す）。
// 上の端に置き、ページはその下に下がる（data-overlay-top。overlay.ts の OVERLAY_SELECTORS）。
import { isComposingKey } from "#gui/features/commands/ime.ts";
import { T } from "#gui/i18n/index.ts";
import { createSignal, Show, type JSX } from "solid-js";

import { isCancelKey } from "#gui/ui/components/cancelKey.ts";
import { focusLeft } from "#gui/ui/components/focusLeft.ts";
import { ProxyMark } from "#gui/ui/components/ProxyMark.tsx";
import type { PaneMachine } from "#gui/features/sessions/paneMachine.ts";
import { MachineMark } from "#gui/ui/components/PaneHead.tsx";
import { urlOrSearch } from "../features/tabs.ts";
import { glass } from "#gui/ui/components/Glass.tsx";
import { glassBarRef } from "#gui/ui/components/glassBars.ts";
import "./browser.css";

/**
 * 内蔵ブラウザのタブ 1 つの URL バー（戻る・進む・読み込み直すのボタンと、URL の入力欄）。
 * 開いたタブが替わるときは作り直す（打ちかけを持ち越さない）。
 */
export function UrlBar(props: {
  /** 今のページの URL（元の URL） */
  url: string;
  /** 決めた。開く URL を渡す */
  onSubmit: (url: string) => void;
  /** 書き換えをやめた（呼んだ側が、キーをページに戻す） */
  onCancel: () => void;
  /** 戻る・進む・読み込み直す（ブラウザのタブの Dialog の h・l・r と同じ） */
  onNav: (action: "back" | "forward" | "reload") => void;
  /** 戻る先・進む先があるか（#450）。無い方のボタンは押せない見た目にし、押しても何もしない */
  canGoBack: boolean;
  canGoForward: boolean;
  /** 読み込み中の進み具合（0〜100。#449）。読み込み中でなければ undefined */
  loading: number | undefined;
  /** 読み込みを止める（ブラウザのタブの Dialog の c と同じ。読み込み中は、↻ が「×」になる） */
  onStop: () => void;
  /** このページの通信を記録しているか（プロキシに通している） */
  proxied?: boolean;
  /** localhost 系の URL のページをつないでいるマシン。ほかのページは、どのマシンでも同じなので undefined */
  machine?: PaneMachine;
  /** Pane が低くて、ページを出せないか（出せないことを、バーの中に出す） */
  tooLow?: boolean;
  /** 入力欄にキーを向ける関数を受け取る（ブラウザのタブの Dialog の u） */
  focusRef: (focus: () => void) => void;
}): JSX.Element {
  let input!: HTMLInputElement;
  /** 打っている途中のもの。null なら書き換えていない（今の URL を出す） */
  const [draft, setDraft] = createSignal<string | null>(null);
  const [invalid, setInvalid] = createSignal(false);
  /** 入力欄にキーがあるまま、ほかのアプリか Window に切り替えたか */
  let away = false;
  /** 入力欄にキーが無いときに押して、まだ離していないか */
  let pressed = false;

  props.focusRef(() => input.focus());

  function submit() {
    const u = urlOrSearch(draft() ?? props.url);
    if (u === null) {
      setInvalid(true);
      return;
    }
    setDraft(null);
    props.onSubmit(u);
  }

  const navButton = (
    label: string,
    glyph: string,
    onClick: () => void,
    enabled = true,
  ) => (
    <button
      type="button"
      class="url-bar-button"
      disabled={!enabled}
      aria-label={label}
      title={label}
      // ボタンを押してもキーを入力欄から奪わない（押したあとは呼んだ側がページにキーを戻す）
      onMouseDown={(ev) => ev.preventDefault()}
      onClick={onClick}
    >
      {glyph}
    </button>
  );

  return (
    // 外側は Pane と同じ大きさ。Pane が低いときの並べ方（browser.css の @container）の、高さの測り元
    <div class="url-bar-pane">
      <div
        class="pane-head url-bar"
        ref={glassBarRef}
        {...glass("bar")}
        data-overlay-top
        role="search"
        style={
          props.machine ? { "--machine-color": props.machine.color } : undefined
        }
      >
        <Show when={props.machine}>{(m) => <MachineMark machine={m()} />}</Show>
        {navButton(
          T("leader.browser.back"),
          "←",
          () => props.onNav("back"),
          props.canGoBack,
        )}
        {navButton(
          T("leader.browser.forward"),
          "→",
          () => props.onNav("forward"),
          props.canGoForward,
        )}
        {props.loading === undefined
          ? navButton(T("leader.browser.reload"), "↻", () =>
              props.onNav("reload"),
            )
          : navButton(T("leader.browser.stop"), "×", props.onStop)}
        <input
          ref={input}
          class="url-bar-input"
          type="text"
          inputmode="url"
          spellcheck={false}
          autocomplete="off"
          aria-label={T("urlBar.label")}
          placeholder={T("urlBar.placeholder")}
          aria-invalid={invalid()}
          value={draft() ?? props.url}
          onMouseDown={(e) => {
            pressed =
              e.button === 0 &&
              !e.ctrlKey &&
              document.activeElement !== e.currentTarget;
            // 1 回目で全部選んだあとの、2 回目。選んだものがあると、WebKit は押した所の語を選ばない
            if (e.detail === 2) e.currentTarget.setSelectionRange(0, 0);
          }}
          onFocus={(e) => {
            // ほかのアプリから戻っただけなら、選び直さない（打ちかけの続きを打てる）。押したときは、離してから選ぶ：ここで選んでも、
            // WebKit がこのあと、押した所にカーソルを置いて外す
            if (!away && !pressed) e.currentTarget.select();
            away = false;
          }}
          onClick={(e) => {
            const el = e.currentTarget;
            // なぞって一部を選んだなら、そのまま。キーがもう欄にあるときに押したら、カーソルを動かすだけ
            if (pressed && el.selectionStart === el.selectionEnd) el.select();
            pressed = false;
          }}
          onInput={(e) => {
            setDraft(e.currentTarget.value);
            setInvalid(false);
          }}
          onBlur={(e) => {
            away = !focusLeft(e.currentTarget);
            pressed = false;
            if (away) return;
            setDraft(null);
            setInvalid(false);
          }}
          onKeyDown={(e) => {
            if (isComposingKey(e)) return;
            if (isCancelKey(e)) {
              e.preventDefault();
              setDraft(null);
              setInvalid(false);
              props.onCancel();
            } else if (e.key === "Enter") {
              e.preventDefault();
              submit();
            }
          }}
        />
        <Show when={props.proxied}>
          <ProxyMark />
        </Show>
        <Show when={props.tooLow && !invalid()}>
          {/* Pane が低いと、バーの下に文を出す所が無いので、バーの中に出す */}
          <span class="url-bar-note" role="status" title={T("browser.tooLow")}>
            {T("browser.tooLow")}
          </span>
        </Show>
        <Show when={invalid()}>
          {/* 入力欄の下の行に出す（低い Pane では欄の右。browser.css）。バーが高くなった分、ページは下がる */}
          <span class="url-error" role="alert">
            {T("urlBar.invalid")}
          </span>
        </Show>
        <Show when={props.loading !== undefined}>
          {/* URL バーの下の端の線（ページには重ねず、バーの中に収める） */}
          <div
            class="url-bar-progress"
            role="progressbar"
            aria-label={T("urlBar.loading")}
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={props.loading}
            style={{ width: `${Math.max(props.loading ?? 0, 8)}%` }}
          />
        </Show>
      </div>
    </div>
  );
}
