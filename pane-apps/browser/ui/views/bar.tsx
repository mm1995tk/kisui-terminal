// 内蔵ブラウザの、ページの端に出す帯：URL バー（UrlBar）と、ページ内検索の欄（FindBar）。
// ページの問いの帯（page_ask_bar.tsx）は、Detached Window も使うので分けてある。ここに入れると、browser.css がその Window にも入り、CSS を読む順も変わる。
import { isComposingKey } from "#support/ui/ime.ts";
import { T } from "../i18n/index.ts";
import { createSignal, onCleanup, Show, type JSX } from "solid-js";
import { Portal } from "solid-js/web";

import { isCancelKey } from "#support/ui/behaviors/cancel_key.ts";
import { focusLeft } from "#support/ui/behaviors/focus_left.ts";
import { urlOrSearch } from "../features/url_input.ts";
import "./browser.css";
import type { BrowserOs } from "../features/os.ts";
import { glass } from "#support/ui/components/glass/glass.tsx";

// 内蔵ブラウザのページの上の端の URL バー（#232）。ブラウザのタブを出している間、今のページの URL（中継しているタブは中継前の元の URL）を出す。
// 押すか、ブラウザのタブの Dialog（リーダーの a）の u で書き換えられる。Enter で開き（URL でなければ Google で検索する。features/url_input.ts の urlOrSearch）、Esc か、ほかへキーが移ると元の URL に戻す（ほかのアプリに切り替えただけなら、打ちかけのまま残す）。
// Pane の上の端の帯の、App の部分に描く（帯の面と高さは kisui が描く。docs/design/panes.md の「Pane の上の端の帯」）。

/**
 * 内蔵ブラウザのタブ 1 つの URL バー（戻る・進む・読み込み直すのボタンと、URL の入力欄）。
 * 開いたタブが替わるときは作り直す（打ちかけを持ち越さない）。
 */
export function UrlBar(props: {
  /** 帯の、App の部分の要素 */
  bar: HTMLElement;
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
    <Portal mount={props.bar}>
      <div class="url-bar" role="search">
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
    </Portal>
  );
}

// 内蔵ブラウザのページ内検索の欄（#205。ブラウザのタブの Dialog の /、ブラウザを出している間は Cmd+F / Ctrl+F でも）。
// ブラウザを出す場所の下の端に置き、ページの上に重なる（data-overlay。overlay.ts の OVERLAY_SELECTORS）。
// 字を打つたびに探し（今の所から探し直す）、Enter で次、Shift+Enter で前へ。端では折り返す。Esc で閉じ、キーをページに戻す。
// 探すのは native 側（browser.rs の browser_find。WebKit の window.find）で、見つけた所はページの選択になる。

/** 打ち終えるのを待つ時間（ミリ秒）。打つたびにページで探さないように。 */
const TYPE_WAIT_MS = 120;

/**
 * 内蔵ブラウザのタブ 1 つのページ内検索の欄（入力欄・見つからないときの知らせ・キーの案内・閉じるボタン）。
 * ブラウザを出す場所の下の端に出す。出たら入力欄にキーを向ける。
 */
export function FindBar(props: {
  /** 探すタブ */
  tab: string;
  findInTab: BrowserOs["findInTab"];
  /** 閉じる（呼んだ側が、キーをページに戻す） */
  onClose: () => void;
  /** 入力欄にキーを向ける関数を受け取る（開いている間にもう一度 Cmd+F を押したとき） */
  focusRef: (focus: () => void) => void;
}): JSX.Element {
  // 口は、出ている間、同じ
  const { findInTab } = props;
  let input!: HTMLInputElement;
  const [query, setQuery] = createSignal("");
  const [found, setFound] = createSignal<boolean | undefined>();
  // 後から出した問い合わせの答えだけを使う（打つのが速いと、前の答えが後に届くことがある）
  let seq = 0;
  let timer: ReturnType<typeof setTimeout> | undefined;
  onCleanup(() => clearTimeout(timer));

  function find(mode: "first" | "next" | "prev") {
    clearTimeout(timer);
    const text = query();
    const mine = ++seq;
    if (text === "") {
      setFound(undefined);
      return;
    }
    findInTab(props.tab, text, mode).then(
      (ok) => {
        if (mine === seq) setFound(ok);
      },
      () => {
        if (mine === seq) setFound(false);
      },
    );
  }

  const focus = () => {
    input.focus();
    input.select();
  };
  props.focusRef(focus);

  return (
    <div
      class="find-bar"
      {...glass("float", "small")}
      data-overlay=""
      role="search"
      aria-label={T("find.label")}
    >
      <input
        ref={(el) => {
          input = el;
          queueMicrotask(focus);
        }}
        class="find-input"
        type="text"
        spellcheck={false}
        autocomplete="off"
        placeholder={T("find.placeholder")}
        aria-label={T("find.label")}
        aria-invalid={found() === false}
        value={query()}
        onInput={(e) => {
          setQuery(e.currentTarget.value);
          clearTimeout(timer);
          timer = setTimeout(() => find("first"), TYPE_WAIT_MS);
        }}
        onKeyDown={(e) => {
          if (isComposingKey(e)) return;
          if (isCancelKey(e)) {
            e.preventDefault();
            props.onClose();
          } else if (
            e.key === "Enter" &&
            !e.ctrlKey &&
            !e.metaKey &&
            !e.altKey
          ) {
            e.preventDefault();
            find(e.shiftKey ? "prev" : "next");
          }
        }}
      />
      <Show when={found() === false}>
        <span class="find-status" role="status">
          {T("find.notFound")}
        </span>
      </Show>
      <span class="find-hint">{T("find.hint")}</span>
    </div>
  );
}
