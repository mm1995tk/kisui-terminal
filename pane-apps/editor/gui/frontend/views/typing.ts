// 打ったものを受ける、隠れた入力欄。エディタの画面のどこに打っても、ここに入る。
//
// - キーは、そのまま shj に送る（意味は shj が決める）。画面が受けるキー（リーダーと Shortcut）は、その前に window の capture で取られる。
// - かな漢字変換の間だけ、入力欄を見せて、打ちかけの字を出す（出す所は typing-place.ts）。確定した字は text で送る。
// - 変換している間に画面を押すか、フォーカスがよそへ移ると、見えている字で確定する（WebView の入力欄と同じ）。

import { sendsCmd, toPress } from "../features/keys.ts";
import type { KeyPress, ToEditor } from "../../schema/wire.ts";
import { isComposingKey } from "#support/ui/ime.ts";
import type { Compose } from "./create_composing.ts";
import { TypingPlace } from "./typing-place.ts";

/** Ctrl をこれだけ押したままにしたら、案内を出してもらう（ms）。Ctrl+F などを続けて打つ間は出さない長さ */
const CTRL_HOLD_MS = 500;

export class Typing {
  /** 打ちかけの字を出す所 */
  readonly place: TypingPlace;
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

  constructor(
    el: HTMLTextAreaElement,
    mac: boolean,
    send: (m: ToEditor) => void,
    onCompose: (at: Compose, text: string) => void,
  ) {
    this.place = new TypingPlace(el, mac, () => this.composing);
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
      this.place.fit();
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
        this.place.fit();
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
    // ポップアップの中で選んだ字のコピー。打っている間はメニューの Copy が動かない（support/ui/behaviors/edit_keys.ts）ので、ここでする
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

  beforeEach(() =>
    vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }),
  );
  afterEach(() => {
    vi.useRealTimers();
    vi.unstubAllGlobals();
  });

  function field(mac = false) {
    const el = Object.assign(new EventTarget(), {
      value: "",
      dataset: {} as Record<string, string>,
      style: {},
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
    vi.stubGlobal("document", page);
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
    const input = (text: string) => {
      el.value = text;
      on("input");
    };
    const begin = (text: string) => {
      on("compositionstart");
      input(text);
    };
    return {
      el,
      sent,
      composed,
      page,
      typing,
      on,
      /** 入力欄の中身が text になる。 */
      input,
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
      /** 変換して、確定せずに text を出しておく。 */
      begin,
      /** 変換して、text に確定する。 */
      convert: (text: string) => {
        begin(text);
        on("compositionend");
      },
    };
  }
  /** 確定した字が入力欄に入るのを待つ。 */
  const settle = () => vi.advanceTimersByTime(0);

  describe("キー", () => {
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
      const hold = (ms: number) => {
        f.key("Control", { ctrlKey: true });
        vi.advanceTimersByTime(ms);
      };
      const press = () => {
        f.key("f", { ctrlKey: true });
        f.on("keyup", { key: "f", code: "f" });
      };
      const up = () => f.on("keyup", { key: "Control", code: "ControlLeft" });
      hold(CTRL_HOLD_MS - 1);
      press();
      vi.advanceTimersByTime(CTRL_HOLD_MS);
      up();
      expect(f.sent.splice(0), "すぐ打てば出さない").toStrictEqual([
        "key f",
        "keyup",
      ]);
      hold(CTRL_HOLD_MS);
      press();
      up();
      up();
      expect(f.sent.splice(0)).toStrictEqual([
        "ctrlHeld true",
        "key f",
        "keyup",
        "ctrlHeld false",
      ]);
      hold(CTRL_HOLD_MS);
      f.on("blur");
      expect(f.sent).toStrictEqual(["ctrlHeld true", "ctrlHeld false"]);
    });
  });

  describe("かな漢字変換", () => {
    it("始まりと、打ちかけの字と、確定した字を送ったか・やめたかを知らせる", () => {
      const f = field();
      f.convert("日本");
      settle();
      expect(f.composed.splice(0)).toStrictEqual([
        "on",
        "on 日本",
        "sent 日本",
      ]);
      f.convert("");
      settle();
      expect(f.composed.splice(0)).toStrictEqual(["on", "on", "off"]);
      // 確定してすぐ次の変換を始めたら、切れ目を入れない
      f.convert("日");
      f.on("compositionstart");
      settle();
      expect(f.composed).toStrictEqual(["on", "on 日", "on"]);
    });

    it("確定した字は、すぐ後の操作より先に、1 度だけ送る", () => {
      const f = field();
      const then = (next: () => void) => {
        f.convert("日本");
        next();
        settle();
        return f.sent.splice(0);
      };
      expect(then(() => f.key("Enter"))).toStrictEqual([
        "text 日本",
        "key enter",
      ]);
      expect(then(() => f.typing.paste("a\r\nb"))).toStrictEqual([
        "text 日本",
        "paste a\nb",
      ]);
      const clipboardData = { getData: () => "c" };
      expect(then(() => f.on("paste", { clipboardData }))).toStrictEqual([
        "text 日本",
        "paste c",
      ]);
      expect(
        then(() => {
          f.typing.settle();
          f.sent.push("press");
        }),
      ).toStrictEqual(["text 日本", "press"]);
      expect(
        then(() => f.key("Enter", { keyCode: 229 })),
        "変換を確定する Enter は送らない",
      ).toStrictEqual(["text 日本"]);
    });

    // 変換が終わった知らせ（compositionend）と、字が入り直すこと（input）と、押した知らせの順は、OS と IME による
    describe("変換している間に画面を押すと、字は押したことの前に 1 度だけ送る", () => {
      /** 変換の途中から steps の順に起きる。inBlur は、フォーカスを外す間に起きること。 */
      const happen = (steps: string, inBlur = "") => {
        const f = field();
        const did: Record<string, () => void> = {
          終わる: () => f.on("compositionend", { data: "日本" }),
          入る: () => {
            // 打ちかけの字を消してから、確定した字を入れる
            f.input("");
            f.input("日本");
          },
          押す: () => {
            f.typing.settle();
            f.sent.push("press");
          },
          間を置く: settle,
        };
        const run = (list: string) => {
          for (const step of list ? list.split(" → ") : []) did[step]!();
        };
        f.el.beforeBlur = () => run(inBlur);
        f.begin("日本");
        run(steps);
        settle();
        f.key("j");
        expect(f.sent).toStrictEqual(["text 日本", "press", "key j"]);
        expect(f.typing.focused).toBe(true);
        expect(f.el.dataset).not.toHaveProperty("composing");
        // 同じ字を続けて変換しても、また送る
        f.convert("日本");
        settle();
        expect(f.sent.slice(3)).toStrictEqual(["text 日本"]);
        return f.composed;
      };

      it.each([
        "終わる → 入る → 押す",
        "終わる → 押す → 入る",
        "入る → 終わる → 押す",
        "入る → 押す → 終わる",
        "押す → 終わる → 入る",
        "押す → 入る → 終わる",
        "押す → 終わる → 間を置く → 入る",
        "押す → 間を置く → 入る → 終わる",
        // 終わった知らせも、字が入り直すことも無い
        "押す",
      ])("%s", (steps) => void happen(steps));

      // macOS：フォーカスを外すと、外れた知らせより先に、変換が終わった知らせが来る
      it.each([
        ["押す", "終わる → 入る"],
        ["押す", "入る → 終わる"],
        ["押す → 入る", "終わる"],
      ])(
        "%s（フォーカスを外す間に、%s）",
        (steps, inBlur) => void happen(steps, inBlur),
      );

      it("確定したことも、押したときに 1 度だけ知らせる", () => {
        const once = ["on", "on 日本", "sent 日本"];
        expect(happen("押す → 入る → 終わる")).toStrictEqual([
          ...once,
          ...once,
        ]);
      });
    });

    it("やめたすぐ後に押しても、やめた字は送らない", () => {
      const f = field();
      f.begin("日本");
      f.input("");
      f.on("compositionend", { data: "" });
      f.typing.settle();
      settle();
      expect(f.sent).toStrictEqual([]);
      expect(f.composed).toStrictEqual(["on", "on 日本", "on", "off"]);
    });

    it("フォーカスがよそへ移ると送り、ほかのアプリに切り替えただけなら続ける", () => {
      const f = field();
      f.begin("日本");
      f.on("blur"); // 窓がフォーカスを失っても、窓の中では入力欄にフォーカスが残る
      expect(f.sent).toStrictEqual([]);
      f.el.blur();
      expect(f.sent).toStrictEqual(["text 日本"]);
      expect(f.typing.focused).toBe(false);
    });
  });
}
