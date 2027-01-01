// 打ったものを受ける、隠れた入力欄。エディタの画面のどこに打っても、ここに入る。
//
// - キーは、そのまま shj に送る（意味は shj が決める）。画面が受けるキー（リーダーと Shortcut）は、その前に window の capture で取られる。
// - かな漢字変換の間だけ、入力欄を見せて、打ちかけの字を出す。確定した字は text で送る。
//   - 本文では、カーソルの位置に出す（moveTo）。
//   - 画面の欄（FieldView.tsx）では、欄の上に、欄と同じ幅・行の高さ・字で重ねる（cover）。欄は、打ちかけの字の分を空けておく。
//     どの欄でも、確定した後と同じ所に、同じ見た目で出る。
// - 変換している間に画面を押すか、フォーカスがよそへ移ると、見えている字で確定する（WebView の入力欄と同じ）。

import { widthOf } from "../features/cells.ts";
import type { FieldSpot } from "../features/geometry.ts";
import { sendsCmd, toPress } from "../features/keys.ts";
import type { KeyPress, ToEditor } from "../../schema/wire.ts";
import { evenGap, inCols } from "./cellSize.ts";
import { isComposingKey } from "#ui-kit/ime.ts";
import type { Compose } from "./createComposing.ts";

/** Ctrl をこれだけ押したままにしたら、案内を出してもらう（ms）。Ctrl+F などを続けて打つ間は出さない長さ */
export const CTRL_HOLD_MS = 500;

export class Typing {
  private readonly el: HTMLTextAreaElement;
  private readonly mac: boolean;
  private readonly send: (m: ToEditor) => void;
  private readonly onCompose: (at: Compose, text: string) => void;
  /** 押したことを送ったキー（code ごと）。離したことを送るため */
  private readonly pressed = new Map<string, KeyPress>();
  private composing = false;
  /** Ctrl を押したままにする時間を待つ間の timer */
  private ctrlWait: ReturnType<typeof setTimeout> | undefined;
  /** Ctrl を押したままにしていると、shj に伝えたか */
  private ctrlHeld = false;
  /** 終わった変換の字。入力欄に入るのを待っている間だけある */
  private ended: string | undefined;
  /**
   * WebView を待たずに送った、打ちかけの字。WebView が後から入力欄に入れ直しても、もう 1 度は送らない。
   * over は、変換が終わった知らせが来たか。来るまでに入力欄に入るものは、どれもこの変換のもの
   */
  private taken: { text: string; over: boolean } | undefined;
  /** 今の場所と見た目 */
  private was = "";
  /** 画面の欄に重ねているか */
  private covering = false;
  /** 出す所が、字を桁にそろえて描くか。本文と、桁で折り返す欄 */
  private grid = true;

  constructor(
    el: HTMLTextAreaElement,
    mac: boolean,
    send: (m: ToEditor) => void,
    onCompose: (at: Compose, text: string) => void,
  ) {
    this.el = el;
    this.mac = mac;
    this.send = send;
    this.onCompose = onCompose;
    el.addEventListener("keydown", (e) => this.keyDown(e));
    el.addEventListener("keyup", (e) => this.keyUp(e));
    el.addEventListener("paste", (e) => {
      e.preventDefault();
      this.paste(e.clipboardData?.getData("text/plain") ?? "");
    });
    el.addEventListener("compositionstart", () => {
      this.composing = true;
      this.ended = undefined;
      this.taken = undefined;
      el.dataset.composing = "";
      this.fit();
      onCompose("on", "");
    });
    el.addEventListener("compositionend", (e) => {
      this.composing = false;
      if (!this.taken) this.ended = e.data;
      delete el.dataset.composing;
      // 確定した字が入力欄に入るのは、この知らせの後のことがある
      setTimeout(() => {
        // もう次の変換が始まっていれば、続いているものとする
        if (this.composing) return;
        const sent = this.flush();
        this.ended = undefined;
        if (this.taken) this.taken.over = true;
        else onCompose(sent ? "sent" : "off", sent);
      }, 0);
    });
    el.addEventListener("input", () => {
      if (this.composing) {
        this.fit();
        onCompose("on", el.value);
      } else this.flush();
    });
    el.addEventListener("blur", () => {
      this.releaseAll();
      this.releaseCtrl();
      // ほかのアプリに切り替えただけなら、変換は戻ってから続けられる
      if (this.composing && !this.focused) this.take(el.value);
    });
  }

  /** 打ったキーを受けているか。 */
  get focused(): boolean {
    return document.activeElement === this.el;
  }

  focus(): void {
    // 入力欄が見えるように画面が動くのを止める
    this.el.focus({ preventScroll: true });
  }

  /**
   * 打ちかけの字を、見えているとおりに確定して送る。画面を押したときに、押したことを送る前に呼ぶ。
   *
   * 押しても入力欄はフォーカスを失わない（press.ts の keepFocus）ので、放っておくと変換が続く。すると、打つ相手の欄が閉じた後も、
   * 変換を確定するまで、キーを IME が受け続ける。IME に変換をやめさせるには、フォーカスを外す。
   *
   * 変換が終わった知らせと、字が入力欄に入るのは、押した知らせの前にも後にもなる（OS と IME による）。どの順でも、
   * 字はここで送る。
   */
  settle(): void {
    if (this.composing) {
      this.take(this.el.value);
      this.el.blur();
      this.focus();
    } else if (this.ended) this.take(this.el.value || this.ended);
    else if (!this.taken || this.taken.over) this.flush();
  }

  /** 打ちかけの字 text を送り、変換は終わったことにする。 */
  private take(text: string): void {
    this.composing = false;
    this.ended = undefined;
    delete this.el.dataset.composing;
    // 入力欄を空にするのは、WebView の変換が終わってから。先に空にすると、IME が次の変換を始めなくなる（WebKitGTK）
    this.taken = { text, over: false };
    if (text) this.send({ t: "text", text });
    this.onCompose(text ? "sent" : "off", text);
  }

  /** 文字を貼る。 */
  paste(text: string): void {
    this.flush();
    if (text) this.send({ t: "paste", text: text.replaceAll("\r\n", "\n") });
  }

  /** 打ちかけの字と IME の窓を、本文の (x, y)（画面の左上から。px）に出す。ground は、その行の地の色（無ければ本文の地）。 */
  moveTo(x: number, y: number, ground: string): void {
    // 変換の途中で本文が動いても、打ちかけの字は動かさない
    if (this.composing && !this.covering) return;
    this.covering = false;
    this.grid = true;
    this.place({
      transform: `translate(${Math.round(x)}px, ${Math.round(y)}px)`,
      "background-color": ground,
    });
    this.fit();
  }

  /**
   * 打ちかけの字と IME の窓を、画面の欄の at に出す。grid は、欄が字を桁にそろえて描くか、look は、欄の字の見た目（CSS）。
   * 変換の途中でも、欄に合わせて動かす。
   */
  cover(
    at: FieldSpot,
    grid: boolean,
    look: Readonly<Record<string, string>>,
  ): void {
    this.covering = true;
    this.grid = grid;
    this.place({
      ...look,
      left: `${at.x}px`,
      top: `${at.y}px`,
      // 折り返す欄では、半角の半分だけ広くする。ならした字の間（evenGap）は、行の途中で桁と少しずれ、欄にちょうど入る字が次の行へ落ちる
      width: grid ? `calc(${at.width}px + ${inCols(0.5)})` : `${at.width}px`,
      height: `${at.height}px`,
      "text-indent": `${at.indent}px`,
      "background-color": "transparent",
      // 打つ所は欄の外にあるので、欄がスクロールして隠した行は、ここで切る
      "clip-path": `inset(${at.above}px 0 0)`,
    });
    this.fit();
    // 欄に入りきらない字を打つと、WebView が中身を動かす。欄と同じ所を見せる
    this.el.scrollTo(0, 0);
  }

  private place(css: Readonly<Record<string, string>>): void {
    const now = Object.entries(css)
      .map(([name, value]) => `${name}: ${value}`)
      .join("; ");
    if (now === this.was) return;
    this.was = now;
    this.el.style.cssText = now;
    this.nudge();
  }

  /**
   * 入力欄が動いたことを、macOS の IME に伝える。WebKit は、選んだ範囲が変わったときにしか場所を伝え直さないので、
   * 字を 1 つ足して範囲を動かし、すぐ元に戻す（コードから変えても input は来ない）。
   */
  private nudge(): void {
    const { el } = this;
    if (!this.mac || !this.focused || this.composing || el.value) return;
    el.value = " ";
    el.setSelectionRange(1, 1);
    el.value = "";
    el.setSelectionRange(0, 0);
  }

  /** 字の間を、打ちかけの字に合わせる。本文では、入力欄の幅も合わせる。 */
  private fit(): void {
    const { style, value } = this.el;
    style.letterSpacing = this.grid ? evenGap(value) : "normal";
    if (this.covering) return;
    style.width = inCols(Math.max(2, widthOf(value) + 1));
  }

  /** 入力欄に入った字（確定した字・絵文字の入力など）を送り、空に戻す。送った字を返す。 */
  private flush(): string {
    if (this.composing) return "";
    const text = this.el.value;
    this.el.value = "";
    const { taken } = this;
    if (!text || (taken && (!taken.over || text === taken.text))) return "";
    this.ended = undefined;
    this.send({ t: "text", text });
    return text;
  }

  private keyDown(e: KeyboardEvent): void {
    clearTimeout(this.ctrlWait);
    if (this.composing || isComposingKey(e)) return;
    if (e.key === "Control") return this.waitCtrl(e);
    if (!this.mac && isPasteKey(e)) return;
    const press = toPress(e, this.mac);
    if (!press) return;
    const cmd = this.mac && e.metaKey;
    if (cmd && !sendsCmd(press)) return;
    e.preventDefault();
    // ポップアップの中で選んだ字のコピー。打っている間はメニューの Copy が動かない（ui-kit/behaviors/editKeys.ts）ので、ここでする
    if (cmd && press.code === "c" && picked()) {
      document.execCommand("copy");
      return;
    }
    // 確定した字がまだ入力欄に残っていれば、このキーより先に送る
    this.flush();
    if (this.taken?.over) this.taken = undefined;
    // macOS は、Cmd を押している間に離したキーの keyup を送らない
    if (!cmd) this.pressed.set(e.code, press);
    this.send({ t: "key", press });
  }

  /** Ctrl だけを押した。このまま押し続けたら、shj に伝える。 */
  private waitCtrl(e: KeyboardEvent): void {
    if (this.ctrlHeld || e.shiftKey || e.altKey || e.metaKey) return;
    this.ctrlWait = setTimeout(() => {
      this.ctrlHeld = true;
      this.send({ t: "ctrlHeld", on: true });
    }, CTRL_HOLD_MS);
  }

  private releaseCtrl(): void {
    clearTimeout(this.ctrlWait);
    if (!this.ctrlHeld) return;
    this.ctrlHeld = false;
    this.send({ t: "ctrlHeld", on: false });
  }

  private keyUp(e: KeyboardEvent): void {
    if (e.key === "Control") this.releaseCtrl();
    const press = this.pressed.get(e.code);
    if (!press) return;
    this.pressed.delete(e.code);
    this.send({ t: "keyup", press: { ...press, repeat: false } });
  }

  /** 押したままフォーカスを失うと keyup が来ないので、離したことにする。 */
  private releaseAll(): void {
    for (const press of this.pressed.values())
      this.send({ t: "keyup", press: { ...press, repeat: false } });
    this.pressed.clear();
  }
}

/** 画面の字（ホバーの説明など）を選んでいるか。 */
function picked(): boolean {
  return !!document.getSelection()?.toString();
}

/** Linux・Windows の貼り付けのキー（ターミナルと同じ）。貼り付けた字は paste で来る。 */
function isPasteKey(e: KeyboardEvent): boolean {
  if (e.shiftKey && !e.ctrlKey && !e.altKey && e.key === "Insert") return true;
  return e.ctrlKey && e.shiftKey && !e.altKey && e.code === "KeyV";
}
