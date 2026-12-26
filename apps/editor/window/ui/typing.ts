// 打ったものを受ける、隠れた入力欄。エディタの画面のどこに打っても、ここに入る。
//
// - キーは、そのまま shj に送る（意味は shj が決める）。画面が受けるキー（リーダーと Shortcut）は、その前に window の capture で取られる。
// - かな漢字変換の間だけ、入力欄をカーソルの位置に出し、打ちかけの字を見せる。確定した字は text で送る。

import { widthOf } from "../features/cells.ts";
import { toPress } from "../features/keys.ts";
import type { KeyPress, ToEditor } from "../features/wire.ts";
import { inCols } from "./cellSize.ts";
import { isComposingKey } from "#gui/features/commands/ime.ts";
import type { Compose } from "./createComposing.ts";

export class Typing {
  private readonly el: HTMLTextAreaElement;
  private readonly mac: boolean;
  private readonly send: (m: ToEditor) => void;
  /** 押したことを送ったキー（code ごと）。離したことを送るため */
  private readonly pressed = new Map<string, KeyPress>();
  private composing = false;
  private wasAt = "";

  constructor(
    el: HTMLTextAreaElement,
    mac: boolean,
    send: (m: ToEditor) => void,
    onCompose: (at: Compose) => void,
  ) {
    this.el = el;
    this.mac = mac;
    this.send = send;
    el.addEventListener("keydown", (e) => this.keyDown(e));
    el.addEventListener("keyup", (e) => this.keyUp(e));
    el.addEventListener("paste", (e) => {
      e.preventDefault();
      this.paste(e.clipboardData?.getData("text/plain") ?? "");
    });
    el.addEventListener("compositionstart", () => {
      this.composing = true;
      el.dataset.composing = "";
      this.fit();
      onCompose("on");
    });
    el.addEventListener("compositionend", () => {
      this.composing = false;
      delete el.dataset.composing;
      // 確定した字が入力欄に入るのは、この知らせの後のことがある
      setTimeout(() => {
        // もう次の変換が始まっていれば、続いているものとする
        if (!this.composing) onCompose(this.flush() ? "sent" : "off");
      }, 0);
    });
    el.addEventListener("input", () => {
      if (this.composing) this.fit();
      else this.flush();
    });
    el.addEventListener("blur", () => this.releaseAll());
  }

  /** 打ったキーを受けているか。 */
  get focused(): boolean {
    return document.activeElement === this.el;
  }

  focus(): void {
    // 入力欄が見えるように画面が動くのを止める
    this.el.focus({ preventScroll: true });
  }

  /** 文字を貼る。 */
  paste(text: string): void {
    this.flush();
    if (text) this.send({ t: "paste", text: text.replaceAll("\r\n", "\n") });
  }

  /** 打ちかけの字と IME の窓を出す所（画面の左上から。px）。 */
  moveTo(x: number, y: number): void {
    const at = `translate(${Math.round(x)}px, ${Math.round(y)}px)`;
    if (at === this.wasAt || this.composing) return;
    this.wasAt = at;
    this.el.style.transform = at;
    this.nudge();
  }

  /**
   * 入力欄が動いたことを、macOS の IME に伝える。WebKit は、選んだ範囲が変わったときにしか場所を伝え直さないので、
   * 字を 1 つ足して範囲を動かし、すぐ元に戻す（コードから変えても input は来ない）。
   */
  private nudge(): void {
    const { el } = this;
    if (!this.mac || !this.focused || el.value) return;
    el.value = " ";
    el.setSelectionRange(1, 1);
    el.value = "";
    el.setSelectionRange(0, 0);
  }

  private fit(): void {
    this.el.style.width = inCols(Math.max(2, widthOf(this.el.value) + 1));
  }

  /** 入力欄に入った字（確定した字・絵文字の入力など）を送り、空に戻す。送ったかを返す。 */
  private flush(): boolean {
    if (this.composing) return false;
    const text = this.el.value;
    this.el.value = "";
    if (text) this.send({ t: "text", text });
    return text !== "";
  }

  private keyDown(e: KeyboardEvent): void {
    if (this.composing || isComposingKey(e)) return;
    // Cmd は画面と OS の Shortcut（貼り付けなど）。ターミナルと同じく送らない
    if (this.mac && e.metaKey) return;
    if (!this.mac && isPasteKey(e)) return;
    const press = toPress(e, this.mac);
    if (!press) return;
    e.preventDefault();
    // 確定した字がまだ入力欄に残っていれば、このキーより先に送る
    this.flush();
    this.pressed.set(e.code, press);
    this.send({ t: "key", press });
  }

  private keyUp(e: KeyboardEvent): void {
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

/** Linux・Windows の貼り付けのキー（ターミナルと同じ）。貼り付けた字は paste で来る。 */
function isPasteKey(e: KeyboardEvent): boolean {
  if (e.shiftKey && !e.ctrlKey && !e.altKey && e.key === "Insert") return true;
  return e.ctrlKey && e.shiftKey && !e.altKey && e.code === "KeyV";
}
