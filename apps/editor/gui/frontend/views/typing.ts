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

if (import.meta.vitest) {
  const { afterEach, beforeEach, describe, expect, it, vi } = import.meta
    .vitest;

  function field(mac = false) {
    const el = Object.assign(new EventTarget(), {
      value: "",
      dataset: {} as Record<string, string>,
      style: { cssText: "" } as Record<string, string>,
      scrollTo: () => {},
      focus: () => {
        page.activeElement = el;
      },
      /** フォーカスが外れる前に、WebView がすること */
      beforeBlur: () => {},
      blur: () => {
        page.activeElement = null;
        el.beforeBlur();
        el.dispatchEvent(new Event("blur"));
      },
    });
    const page = {
      activeElement: el as unknown,
      /** 画面で選んでいる字 */
      picked: "",
      getSelection: () => page.picked,
      /** 画面で選んでいる字を写した回数 */
      copies: 0,
      execCommand: () => ++page.copies,
      // 字の幅を測る canvas は無い。全角の字は、どれも同じ幅とみなす
      createElement: () => ({ getContext: () => null }),
    };
    Object.assign(globalThis, { document: page });
    const sent: string[] = [];
    const composed: string[] = [];
    const typing = new Typing(
      el as unknown as HTMLTextAreaElement,
      mac,
      (m: ToEditor) =>
        sent.push(
          m.t === "key"
            ? `key ${m.press.code}`
            : "text" in m
              ? `${m.t} ${m.text}`
              : m.t === "ctrlHeld"
                ? `ctrlHeld ${m.on}`
                : m.t,
        ),
      (at, text) => composed.push(`${at} ${text}`.trimEnd()),
    );
    const on = (type: string, more: object = {}) =>
      el.dispatchEvent(Object.assign(new Event(type), more));
    return {
      el,
      sent,
      composed,
      page,
      typing,
      on,
      key: (key: string, more: object = {}) =>
        on("keydown", {
          key,
          code: key,
          shiftKey: false,
          ctrlKey: false,
          altKey: false,
          metaKey: false,
          ...more,
        }),
      /** 変換して、text に確定する。 */
      convert: (text: string) => {
        on("compositionstart");
        el.value = text;
        on("input");
        on("compositionend");
      },
      /** 変換して、確定せずに text を出しておく。 */
      begin: (text: string) => {
        on("compositionstart");
        el.value = text;
        on("input");
      },
    };
  }

  describe("Typing", () => {
    beforeEach(() =>
      vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
    );
    afterEach(() => vi.useRealTimers());

    it("macOS では、insert モードの操作の Cmd のキーだけを送る", () => {
      const f = field(true);
      const cmd = (key: string, code = key, more = {}) => {
        f.key(key, { code, metaKey: true, ...more });
        return f.sent.splice(0);
      };
      expect(cmd("a", "KeyA")).toStrictEqual(["key a"]);
      expect(cmd("Backspace")).toStrictEqual(["key backspace"]);
      expect(cmd("ArrowLeft", "ArrowLeft", { shiftKey: true })).toStrictEqual([
        "key left",
      ]);
      expect(cmd("v", "KeyV")).toStrictEqual([]);
      expect(cmd("h", "KeyH")).toStrictEqual([]);
      expect(cmd("f", "KeyF", { ctrlKey: true })).toStrictEqual([]);
      expect(cmd("S", "KeyS", { shiftKey: true })).toStrictEqual([]);
      f.page.picked = "説明";
      expect(cmd("c", "KeyC")).toStrictEqual([]);
      expect(f.page.copies, "選んだ字のコピーは画面がする").toBe(1);
      f.page.picked = "";
      expect(cmd("c", "KeyC")).toStrictEqual(["key c"]);
      f.on("blur");
      expect(f.sent, "離したことは送らない").toStrictEqual([]);
    });

    it("Ctrl だけを押したままにすると伝え、離すか、フォーカスを失うと取り消す", () => {
      const f = field();
      const ctrl = () => f.key("Control", { ctrlKey: true });
      const up = () => f.on("keyup", { key: "Control", code: "ControlLeft" });
      ctrl();
      vi.advanceTimersByTime(CTRL_HOLD_MS - 1);
      f.key("f", { ctrlKey: true });
      f.on("keyup", { key: "f", code: "f" });
      vi.advanceTimersByTime(CTRL_HOLD_MS);
      up();
      expect(f.sent.splice(0), "すぐ打てば出さない").toStrictEqual([
        "key f",
        "keyup",
      ]);
      ctrl();
      vi.advanceTimersByTime(CTRL_HOLD_MS);
      f.key("f", { ctrlKey: true });
      f.on("keyup", { key: "f", code: "f" });
      expect(f.sent.splice(0)).toStrictEqual([
        "ctrlHeld true",
        "key f",
        "keyup",
      ]);
      up();
      up();
      expect(f.sent.splice(0)).toStrictEqual(["ctrlHeld false"]);
      ctrl();
      vi.advanceTimersByTime(CTRL_HOLD_MS);
      f.on("blur");
      expect(f.sent).toStrictEqual(["ctrlHeld true", "ctrlHeld false"]);
    });

    it("変換の始まりと、確定した字を送ったか・やめたかを知らせる", () => {
      const f = field();
      f.convert("日本");
      expect(f.composed).toStrictEqual(["on", "on 日本"]);
      vi.advanceTimersByTime(0);
      expect(f.composed.splice(0)).toStrictEqual([
        "on",
        "on 日本",
        "sent 日本",
      ]);
      f.convert("");
      vi.advanceTimersByTime(0);
      expect(f.composed.splice(0)).toStrictEqual(["on", "on", "off"]);
      // 確定してすぐ次の変換を始めたら、切れ目を入れない
      f.convert("日");
      f.on("compositionstart");
      vi.advanceTimersByTime(0);
      expect(f.composed).toStrictEqual(["on", "on 日", "on"]);
    });

    it("欄に重ねると、欄の場所と字の見た目で、地を透かして出す", () => {
      const f = field();
      const at = {
        x: 570,
        y: 62,
        width: 336,
        height: 20,
        indent: 14,
        above: 0,
      };
      f.typing.cover(at, false, { "line-height": "20px" });
      const wide = f.el.style.width;
      f.begin("世界");
      expect(f.el.style.cssText).toBe(
        "line-height: 20px; left: 570px; top: 62px; width: 336px; height: 20px; text-indent: 14px; background-color: transparent; clip-path: inset(0px 0 0)",
      );
      expect(f.el.style.width, "幅を、打ちかけの字に合わせない").toBe(wide);
    });

    it("字の間は、本文と桁で折り返す欄では桁にそろえ、1 行の欄では足さない", () => {
      const f = field();
      const at = {
        x: 570,
        y: 62,
        width: 336,
        height: 20,
        indent: 14,
        above: 0,
      };
      const gap = () => f.el.style.letterSpacing;
      f.typing.moveTo(0, 0, "");
      f.begin("世界");
      expect(gap()!).toMatch(/--ed-wide-gap/);
      f.typing.cover(at, false, {});
      expect(gap()).toBe("normal");
      f.typing.cover(at, true, {});
      expect(gap()!).toMatch(/--ed-wide-gap/);
      f.el.value = "sekai";
      f.on("input");
      expect(gap()).toBe("normal");
    });

    it("桁で折り返す欄では、欄にちょうど入る字が次の行へ落ちないように、半角の半分だけ広くする", () => {
      const f = field();
      const at = {
        x: 570,
        y: 62,
        width: 336,
        height: 20,
        indent: 14,
        above: 0,
      };
      f.typing.cover(at, true, {});
      expect(f.el.style.cssText!).toMatch(
        /; width: calc\(336px \+ calc\(0\.5 \* var\(--ed-ch\)\)\);/,
      );
    });

    it("変換の途中で、欄に重ねた字は欄と一緒に動き、本文の字は動かない", () => {
      const f = field();
      const at = {
        x: 570,
        y: 62,
        width: 336,
        height: 20,
        indent: 14,
        above: 0,
      };
      f.typing.cover(at, false, {});
      f.begin("世界");
      f.typing.cover({ ...at, indent: 7 }, false, {});
      expect(f.el.style.cssText!).toMatch(/text-indent: 7px/);
      f.typing.settle();
      f.on("compositionend");
      f.el.value = "";
      f.typing.moveTo(100.4, 34, "var(--ed-curline)");
      const text =
        "transform: translate(100px, 34px); background-color: var(--ed-curline)";
      expect(f.el.style.cssText).toBe(text);
      f.begin("世界");
      f.typing.moveTo(100, 51, "");
      expect(f.el.style.cssText).toBe(text);
    });

    it("変換で確定した字を送る", () => {
      const f = field();
      f.convert("日本");
      expect(f.sent).toStrictEqual([]);
      vi.advanceTimersByTime(0);
      expect(f.sent).toStrictEqual(["text 日本"]);
    });

    it("確定した字は、すぐ後に押したキーより先に送り、2 度は送らない", () => {
      const f = field();
      f.convert("日本");
      f.key("Enter");
      vi.advanceTimersByTime(0);
      expect(f.sent).toStrictEqual(["text 日本", "key enter"]);
    });

    it("確定した字は、すぐ後に貼ったものより先に送る", () => {
      const f = field();
      f.convert("日本");
      f.typing.paste("a\r\nb");
      f.convert("語");
      f.on("paste", { clipboardData: { getData: () => "c" } });
      vi.advanceTimersByTime(0);
      expect(f.sent).toStrictEqual([
        "text 日本",
        "paste a\nb",
        "text 語",
        "paste c",
      ]);
    });

    it("変換を確定する Enter は送らず、字だけを送る", () => {
      const f = field();
      f.convert("日本");
      f.key("Enter", { keyCode: 229 });
      vi.advanceTimersByTime(0);
      expect(f.sent).toStrictEqual(["text 日本"]);
    });

    it("変換している間に画面を押すと、見えている字を送り、すぐ次のキーを受ける", () => {
      const f = field();
      f.begin("日本");
      f.typing.settle();
      expect(f.sent).toStrictEqual(["text 日本"]);
      expect(f.composed).toStrictEqual(["on", "on 日本", "sent 日本"]);
      expect(f.typing.focused).toBeTruthy();
      // WebView は、後から変換を終わらせ、字を入れ直す
      f.el.value = "";
      f.on("input");
      f.el.value = "日本";
      f.on("input");
      f.on("compositionend");
      vi.advanceTimersByTime(0);
      f.key("j");
      f.convert("日本");
      vi.advanceTimersByTime(0);
      expect(f.sent).toStrictEqual(["text 日本", "key j", "text 日本"]);
      const once = ["on", "on 日本", "sent 日本"];
      expect(f.composed).toStrictEqual([...once, ...once]);
    });

    // 変換が終わった知らせ（compositionend）と、字が入り直すこと（input）と、押した知らせの順は、OS と IME による
    describe("変換している間に画面を押すと、字は押したことの前に 1 度だけ送る", () => {
      type Step = "end" | "input" | "press" | "later";
      const orders: { name: string; steps: Step[]; inBlur?: Step[] }[] = [
        { name: "終わり → 入る → 押す", steps: ["end", "input", "press"] },
        { name: "終わり → 押す → 入る", steps: ["end", "press", "input"] },
        { name: "入る → 終わり → 押す", steps: ["input", "end", "press"] },
        { name: "入る → 押す → 終わり", steps: ["input", "press", "end"] },
        { name: "押す → 終わり → 入る", steps: ["press", "end", "input"] },
        { name: "押す → 入る → 終わり", steps: ["press", "input", "end"] },
        {
          name: "押す → 終わり → 間を置いて入る",
          steps: ["press", "end", "later", "input"],
        },
        {
          name: "押す → 間を置いて終わる",
          steps: ["press", "later", "input", "end"],
        },
        // macOS：フォーカスを外すと、外れた知らせより先に、変換が終わった知らせが来る
        {
          name: "押す（外す間に、終わり → 入る）",
          steps: ["press"],
          inBlur: ["end", "input"],
        },
        {
          name: "押す（外す間に、入る → 終わり）",
          steps: ["press"],
          inBlur: ["input", "end"],
        },
        {
          name: "押す（外す間に終わる）→ 入る",
          steps: ["press", "input"],
          inBlur: ["end"],
        },
      ];
      for (const { name, steps, inBlur = [] } of orders)
        it(name, () => {
          const f = field();
          const did: Record<Step, () => void> = {
            end: () => f.on("compositionend", { data: "日本" }),
            input: () => {
              // 打ちかけの字を消してから、確定した字を入れる
              for (const value of ["", "日本"]) {
                f.el.value = value;
                f.on("input");
              }
            },
            press: () => {
              f.typing.settle();
              f.sent.push("press");
            },
            later: () => vi.advanceTimersByTime(0),
          };
          const run = (list: Step[]) => {
            for (const step of list) did[step]();
          };
          f.el.beforeBlur = () => run(inBlur);
          f.begin("日本");
          run(steps);
          vi.advanceTimersByTime(0);
          f.key("j");
          expect(f.sent).toStrictEqual(["text 日本", "press", "key j"]);
          expect(f.typing.focused).toBeTruthy();
          expect(!("composing" in f.el.dataset)).toBeTruthy();
          // 同じ字を続けて変換しても、また送る
          f.convert("日本");
          vi.advanceTimersByTime(0);
          expect(f.sent.slice(3)).toStrictEqual(["text 日本"]);
        });
    });

    it("変換をやめたすぐ後に押しても、やめた字は送らない", () => {
      const f = field();
      f.begin("日本");
      f.el.value = "";
      f.on("input");
      f.on("compositionend", { data: "" });
      f.typing.settle();
      vi.advanceTimersByTime(0);
      expect(f.sent).toStrictEqual([]);
      expect(f.composed).toStrictEqual(["on", "on 日本", "on", "off"]);
    });

    it("変換の終わりの知らせが来なくても、送った字を 2 度は送らない", () => {
      const f = field();
      f.begin("日本");
      f.typing.settle();
      f.key("j");
      f.key("k");
      expect(f.sent).toStrictEqual(["text 日本", "key j", "key k"]);
    });

    it("確定したばかりの字は、画面を押したことより先に送る", () => {
      const f = field();
      f.convert("日本");
      f.typing.settle();
      expect(f.sent).toStrictEqual(["text 日本"]);
      vi.advanceTimersByTime(0);
      expect(f.sent).toStrictEqual(["text 日本"]);
    });

    it("変換している間に、フォーカスがよそへ移ると送り、ほかのアプリに切り替えただけなら続ける", () => {
      const f = field();
      f.begin("日本");
      f.on("blur"); // 窓がフォーカスを失っても、窓の中では入力欄にフォーカスが残る
      expect(f.sent).toStrictEqual([]);
      f.el.blur();
      expect(f.sent).toStrictEqual(["text 日本"]);
      expect(!f.typing.focused).toBeTruthy();
    });
  });
}
