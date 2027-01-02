// 1 つのワークスペースのターミナル 1 つと、それを描く画面（coneko-term）をつなぐ（F1）。
// 設計は docs/design/gui-protocol.md の 3 章「ターミナル」。
//
// - ターミナルは kisui serve が作る（ワークスペースを作ると最初の 1 つが、term.create で分けたターミナルができる）。
//   TermLink は termId を知った状態で作り、作る・拾う仕事はしない。
// - term.output は seq（バイト数の累計。そのかたまりの終わり）の順に画面へ書き、書き終えたら term.ack で返す。
//   shj は ack から 256 KiB より先を送らないので、画面が遅れると shj が待ち、`yes` のような大量の出力でも
//   画面が固まらない。
// - seq が飛んだ（溢れて捨てられた）とき・つなぎ直したときは、term.attach で画面の状態の書き出し
//   （画面・scrollback・モード。shj の中の coneko-term が持っている）を取り直す。過去の出力のバイト列は
//   流し直さない（そこに入っている端末への問い合わせに、こちらの coneko-term がもう一度返事をして、
//   シェルに文字が届いてしまうため）。書き出しを受け取ったら画面を reset してから書き、返事の seq より
//   先の term.output を続ける。返事を待つ間に届いた term.output は取っておき、返事のあとに seq で
//   つなぐ（seq 以前の分は書き出しに入っているので捨てる）。
// - bind した画面は、最初の書き出しを書き終えるまで中身が空（カーソルだけ）。書き終えたら（取り直せなかったときも）
//   TermSink.drawn で知らせる。画面はそれまで見せない（タブを切り替えた直後に空のペインが見えないように。PaneGrid）。
// - ターミナルのシェルが終わったら、serve がそのペインを閉じる（ワークスペースの最後のターミナルなら、
//   ターミナルのタブ（serve のワークスペース）ごと閉じる。#453）ので、ここでは知らせも出さず、何も待たない。
//   ターミナルが serve から無くなったと分かったら（term.attach などが not_found）、Enter にも応えない。
//   欄は、ワークスペースの一覧から消えたときに TermGroup が外す。
// - 終わっても serve にターミナルが残るのは、kisui pane open のコマンドが終わったとき（出力を読めるように）と、
//   保存していないもののある App の横に、代わりのシェルを始められないとき（serve がペインごとの印で残す）。このときだけ知らせを出して、Enter で term.restart する（そのペインの最後の cwd、
//   分からなければ start_dir でシェルが始まる。termId はそのまま）。
//
// DOM を使わない。画面は TermSink、shj は TermPort で差し替える。

import { T } from "../i18n/index.ts";
import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type { TermId } from "#desktop/infrastructure/rpc/protocol.ts";
import type { TermEvent } from "#desktop/features/sessions/session.ts";
import {
  DEFAULT_SIZE,
  type NewProgram,
  type PaneProgram,
  type TermPort,
} from "#desktop/features/serve_panes/program.ts";
import { decodeBase64, encodeBase64 } from "./base64.ts";
import { putFile } from "./file_drop.ts";

/** 描く先（coneko-term）。 */
export interface TermSink {
  /** バイト列を書く。書き終えたら done を呼ぶ（coneko-term の write のコールバック）。 */
  write(data: Uint8Array, done: () => void): void;
  /** 知らせ（シェルの出力ではない文字）を書く。 */
  notice(text: string): void;
  /** 中身を消す（別のターミナルを描き始めるとき）。 */
  reset(): void;
  /**
   * bind のあと、最初の画面の状態を書き終えた（取り直せなかったときも呼ぶ）。bind 1 回につき 1 回だけ。
   * それまでの画面は空（カーソルだけ）なので、見せるのはこのあとにする。
   */
  drawn?(): void;
}

/** 終わっても欄が残ったとき（kisui pane open のコマンドが終わった）に画面に出す知らせ。 */
const exitedNotice = (): string => `\r\n${T("terminal.commandExited")}\r\n`;

/**
 * ターミナル 1 つと、それを描く画面をつなぐ。ターミナル 1 つにつき 1 つ作り（並びは TermGroup が持つ）、
 * 欄に出すときに bind、外すときに unbind する。shj からの通知は handle に、つなぎ直したことは reconnected に渡す。
 * 流量制御・欠けの取り直し・つなぎ直しの決まりは、このファイルの先頭のとおり。
 */
export class TermLink implements PaneProgram {
  private readonly port: TermPort;
  private readonly onError: (message: string) => void;
  private sink?: TermSink;
  private readonly termId: TermId;
  /** 画面に渡した分の seq（バイト数の累計） */
  private received = 0;
  /** attach の返事待ち。この間の term.output は取っておく（queued） */
  private attaching = false;
  /** attach の返事待ちの間に届いた term.output */
  private queued: { seq: number; data: Uint8Array }[] = [];
  /** 取り直した書き出しを画面が書き終えるまで。この間は次の取り直しを送らない */
  private restoring = false;
  /** restoring の間に欠けを見つけた。書き終えたら 1 回だけ取り直す */
  private gapPending = false;
  private exited = false;
  /** serve にこのターミナルがもう無い（タブごと閉じた）。作り直せないので、知らせも出さず Enter にも応えない */
  private gone = false;
  /** term.restart の返事待ち（Enter を続けて押しても 1 回だけ送る） */
  private restarting = false;
  private cols = DEFAULT_SIZE.cols;
  private rows = DEFAULT_SIZE.rows;
  /** 続けて始めたとき、古い返事を捨てるための番号 */
  private op = 0;
  /** bind したあと、まだ TermSink.drawn を呼んでいない */
  private drawPending = false;

  constructor(
    port: TermPort,
    termId: TermId,
    onError: (message: string) => void = () => {},
  ) {
    this.port = port;
    this.termId = termId;
    this.onError = onError;
  }

  /** プロセスが終わったか（残った欄を Enter で作り直す前）。 */
  get hasExited(): boolean {
    return this.exited;
  }

  /** 描くターミナル。 */
  get id(): TermId {
    return this.termId;
  }

  /** 画面をつなぐ。画面の状態を取り直して続ける。つながっていないときは、つないだあと reconnected() で始まる。 */
  bind(sink: TermSink): void {
    this.sink = sink;
    sink.reset();
    this.received = 0;
    this.drawPending = true;
    void this.open();
  }

  /** 画面を外す（畳んだ・別のマシンを出した）。シェルは止めない。 */
  unbind(): void {
    this.sink = undefined;
    this.drawPending = false;
    this.nextOp();
  }

  /** つなぎ直した。画面の状態を取り直す。 */
  reconnected(): void {
    if (this.sink) void this.open();
  }

  /** 今の列と行（serve に知らせた最後の大きさ）。 */
  get size(): { cols: number; rows: number } {
    return { cols: this.cols, rows: this.rows };
  }

  /** 画面の大きさが変わった。 */
  resize(cols: number, rows: number): void {
    if (cols <= 0 || rows <= 0) return;
    if (cols === this.cols && rows === this.rows) return;
    this.cols = cols;
    this.rows = rows;
    const id = this.termId;
    if (this.exited) return;
    this.port
      .request("term.resize", { termId: id, cols, rows })
      .catch((e) => this.failed("term.resize", id, e));
  }

  /** キー入力（coneko-term が作ったバイト列）。シェルが終わったあとの Enter で新しいシェルを開く。 */
  input(data: Uint8Array): void {
    const id = this.termId;
    if (this.exited) {
      // serve が残した欄だけ、Enter で新しいシェルを開く
      if (!this.gone && data.includes(13)) void this.restart();
      return;
    }
    // 取り直しの最中でも送る（PTY に書くだけで取り直しとは関係ない。`yes` を止める Ctrl+C を落とさない）
    this.port
      .request("term.input", { termId: id, data: encodeBase64(data) })
      .catch((e) => this.failed("term.input", id, e));
  }

  /**
   * シェルに、フォルダ path へ移ってもらう。打ちかけの行は消える。シェルのほかのプログラムが前面にいるなどで断られたら、何も打たずに
   * 投げる（term.cd。理由は cdRefusal）。
   */
  async cd(path: string): Promise<void> {
    await this.port.request("term.cd", { termId: this.termId, path });
  }

  /** 落とされたファイルを、シェルが動いているマシンに置いて、そのパスを返す（file_drop.ts）。 */
  putFile(file: File): Promise<string> {
    return putFile(this.port, this.termId, file);
  }

  /** shj からの通知。 */
  handle(e: TermEvent): void {
    if (e.params.termId !== this.termId || !this.sink) return;
    switch (e.method) {
      case "term.output":
        this.output(e.params.seq, decodeBase64(e.params.data));
        return;
      case "term.exit":
        // 送り残した出力より先に届くことがあるので、画面の状態を取り直してから知らせる
        this.exited = true;
        void this.attach(this.op).then((r) => {
          if (!this.exited) return;
          // serve がペインを閉じたら、ターミナルはもう無い（not_found）。残っているとき（serve が残したペイン）だけ作り直せる
          if (r === "missing") this.gone = true;
          if (r === "ok") this.sink?.notice(exitedNotice());
        });
        return;
      case "term.title":
        return; // F1 ではタイトルを出す場所が無い
    }
  }

  private output(seq: number, data: Uint8Array): void {
    if (this.attaching) {
      this.queued.push({ seq, data });
      return;
    }
    if (seq <= this.received) return;
    const start = seq - data.length;
    if (start > this.received) {
      // 溢れて捨てられた分がある。画面の状態を取り直す。前に取り直した分を画面が書き終える前なら、
      // 書き終えてから 1 回だけ取り直す（画面に積まれる量を「書き出し 1 回分 + ack の範囲」までにする）
      if (this.restoring) this.gapPending = true;
      else void this.attach(this.op);
      return;
    }
    this.write(data.subarray(this.received - start), seq);
  }

  private write(data: Uint8Array, seq: number): void {
    const sink = this.sink;
    const id = this.termId;
    if (!sink) return;
    this.received = seq;
    const op = this.op;
    sink.write(data, () => {
      // 書き終えた分を返す（別のターミナルに移っていたら返さない）
      if (op === this.op && id === this.termId) this.port.ackTerm(id, seq);
    });
  }

  /** ターミナルにつなぎ、画面の状態を取り直す。 */
  private async open(): Promise<void> {
    const op = this.nextOp();
    const r = await this.attach(op);
    if (op !== this.op) return;
    const wasExited = this.exited;
    if (r === "ok") this.gone = false;
    // 外している間・切れている間に終わったシェルは term.exit が届かないので、生きているかを確かめる
    if (r === "ok" && !wasExited) await this.checkAlive(op);
    if (op !== this.op) return;
    // 前から終わっていたものは、取り直して描き直した画面にもう一度出す（checkAlive で知ったときはそちらが出す）
    if (r === "ok" && wasExited) this.sink?.notice(exitedNotice());
    // serve にターミナルが無い（外している間・切れている間にシェルが終わってタブが閉じた。serve が作り直された）。
    // 欄は、ワークスペースが一覧から消えるまで残る
    if (r === "missing") this.markExited(true);
  }

  /** serve が、終わっても残した欄。term.restart で同じ termId に新しいシェルを始める。 */
  private async restart(): Promise<void> {
    if (this.restarting) return;
    this.restarting = true;
    const id = this.termId;
    const op = this.nextOp();
    try {
      await this.port.request("term.restart", { termId: id });
    } catch (e) {
      if (op === this.op) this.onError(`term.restart: ${message(e)}`);
      return;
    } finally {
      this.restarting = false;
    }
    if (op !== this.op) return;
    this.exited = false;
    await this.attach(op);
  }

  /**
   * 画面の状態の書き出しを取り直して、画面を reset してから書く。ターミナルが無ければ "missing"、
   * ほかの失敗と古い返事は "failed"。書き出しは shj が受け取ったものとみなす（seq までは ack を返さない）。
   */
  private async attach(op: number): Promise<"ok" | "missing" | "failed"> {
    const id = this.termId;
    this.attaching = true;
    this.queued = [];
    try {
      const r = await this.port.request("term.attach", { termId: id });
      if (op !== this.op) return "failed";
      this.attaching = false;
      const data = decodeBase64(r.snapshot);
      this.received = r.seq;
      const sink = this.sink;
      if (sink) {
        sink.reset();
        if (data.length > 0) {
          this.restoring = true;
          sink.write(data, () => {
            if (op !== this.op) return;
            this.restoring = false;
            this.markDrawn(sink);
            if (this.gapPending) {
              this.gapPending = false;
              void this.attach(op);
            }
          });
        } else this.markDrawn(sink);
      }
      // 返事を待つ間に届いた出力のうち、書き出しのあとの分をつなぐ
      const queued = this.queued;
      this.queued = [];
      for (const q of queued) this.output(q.seq, q.data);
      return "ok";
    } catch (e) {
      if (op !== this.op) return "failed";
      this.attaching = false;
      this.queued = [];
      // 取り直せなくても、画面（空か、知らせだけ）は見せる
      if (this.sink) this.markDrawn(this.sink);
      if (e instanceof RpcError && e.code === ErrorCode.NotFound)
        return "missing";
      this.onError(`term.attach: ${message(e)}`);
      return "failed";
    }
  }

  /** bind のあと最初の画面を書き終えたことを、1 回だけ知らせる。 */
  private markDrawn(sink: TermSink): void {
    if (!this.drawPending || sink !== this.sink) return;
    this.drawPending = false;
    sink.drawn?.();
  }

  /** 古い返事と書き終わりを捨てるため、番号を進めて取り直しの状態を戻す。 */
  private nextOp(): number {
    this.attaching = false;
    this.queued = [];
    this.restoring = false;
    this.gapPending = false;
    return ++this.op;
  }

  /**
   * プロセスが終わったことにして知らせる（もう知っていれば何もしない）。gone は、serve にターミナルがもう無い
   * （作り直せないので、知らせを出さない）。
   */
  private markExited(gone = false): void {
    if (gone) this.gone = true;
    if (this.exited) return;
    this.exited = true;
    if (!gone) this.sink?.notice(exitedNotice());
  }

  /** つないだターミナルが term.list で生きているかを確かめ、終わっていれば知らせる。 */
  private async checkAlive(op: number): Promise<void> {
    const id = this.termId;
    try {
      const { terms } = await this.port.request("term.list", {});
      if (op !== this.op) return;
      const t = terms.find((t) => t.termId === id);
      if (!t?.alive) this.markExited(!t);
      // 別の大きさの画面で使っていたターミナルに切り替えたときは、こちらの大きさに合わせる
      else this.sendSize(t.cols, t.rows);
    } catch (e) {
      if (op === this.op) this.onError(`term.list: ${message(e)}`);
    }
  }

  /**
   * term.input・term.resize が失敗した。not_found はプロセスが終わったもの（term.exit を受け損ねた）。serve は、
   * ターミナルが無いときも、終わったターミナルが残っているときも not_found を返すので、term.list で確かめる
   * （残っていれば作り直せる）。
   */
  private failed(method: string, id: TermId, e: unknown): void {
    if (e instanceof RpcError && e.code === ErrorCode.NotFound) {
      if (!this.exited) void this.checkAlive(this.op);
      return;
    }
    this.onError(`${method}: ${message(e)}`);
  }

  /** つないだターミナルの大きさが画面と違えば合わせる。 */
  private sendSize(cols: number, rows: number): void {
    if (cols === this.cols && rows === this.rows) return;
    this.port
      .request("term.resize", {
        termId: this.termId,
        cols: this.cols,
        rows: this.rows,
      })
      .catch((e) => this.onError(`term.resize: ${message(e)}`));
  }
}

function message(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

/** kisui に登録する、ターミナルの作り方 */
export const newTermLink: NewProgram = (port, id, onError) =>
  new TermLink(port, id, onError);

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { fakeTermPort, settle } =
    await import("../../../../app/desktop/tests/support/term_port.ts");

  const enc = new TextEncoder();
  const b64 = (s: string) => encodeBase64(enc.encode(s));

  /** 書いたものを溜める偽の画面。flush で書き終える（coneko-term の書き終わり）。 */
  function fakeSink() {
    const out: string[] = [];
    const writing: (() => void)[] = [];
    const seen = { resets: 0, drawn: 0 };
    const sink: TermSink = {
      write(data, done) {
        out.push(new TextDecoder().decode(data));
        writing.push(done);
      },
      notice: (text) => void out.push(text),
      reset() {
        seen.resets++;
        out.length = 0;
      },
      drawn: () => void seen.drawn++,
    };
    return {
      sink,
      seen,
      text: () => out.join(""),
      flush: () => writing.splice(0).forEach((done) => done()),
    };
  }

  /** 画面につないでいない、ターミナル t1。kisui serve では、動いている。 */
  function setup() {
    const f = fakeTermPort();
    /** kisui serve での t1 の様子と、画面の状態の書き出し。返事を止めると、answer を呼ぶまで返さない */
    const serve = {
      state: "alive" as "alive" | "exited" | "gone",
      cols: 80,
      seq: 0,
      screen: "",
    };
    const waiting: (() => void)[] = [];
    let held = false;
    f.handlers["term.attach"] = () => {
      const reply = () =>
        serve.state === "gone"
          ? notFound()
          : {
              seq: serve.seq,
              snapshot: b64(serve.screen),
              cols: serve.cols,
              rows: 24,
            };
      return held
        ? new Promise((r) => waiting.push(() => r(reply())))
        : reply();
    };
    f.handlers["term.list"] = () => ({
      terms:
        serve.state === "gone"
          ? []
          : [
              {
                termId: "t1",
                cols: serve.cols,
                rows: 24,
                alive: serve.state === "alive",
              },
            ],
    });
    const errors: string[] = [];
    const link = new TermLink(f.port, "t1", (m) => errors.push(m));
    const s = fakeSink();
    return {
      ...f,
      serve,
      errors,
      link,
      ...s,
      /** 取り直しの返事を止める */
      hold: () => void (held = true),
      /** 止めていた返事を返す */
      async answer() {
        waiting.splice(0).forEach((f) => f());
        await settle();
      },
      output: (seq: number, text: string, termId = "t1") =>
        link.handle({
          method: "term.output",
          params: { termId, seq, data: b64(text) },
        }),
      exit: () =>
        link.handle({ method: "term.exit", params: { termId: "t1", code: 0 } }),
      press: (text: string) => link.input(enc.encode(text)),
      /** 前に見たあとに送ったもの */
      async sent() {
        await settle();
        return calls(f.calls.splice(0));
      },
    };
  }
  const calls = (list: { method: string; params: any }[]) =>
    list.map((c) =>
      Object.keys(c.params).length > 1 ? [c.method, c.params] : c.method,
    );
  const notFound = () =>
    new RpcError({ code: ErrorCode.NotFound, message: "no such terminal" });
  /** 画面につないだ、ターミナル t1。 */
  async function bound() {
    const t = setup();
    t.link.bind(t.sink);
    await t.sent();
    t.flush();
    return t;
  }

  describe("出力", () => {
    it("つないだら画面の状態を取り直し、出力を書いて、書き終えた分を ack する", async () => {
      const t = setup();
      Object.assign(t.serve, { seq: 2, screen: "$ " });
      t.link.bind(t.sink);
      expect(await t.sent()).toStrictEqual(["term.attach", "term.list"]);
      t.output(7, "hello");
      expect(t.text()).toBe("$ hello");
      expect(t.acks).toStrictEqual([]);
      t.flush();
      expect(t.acks).toStrictEqual([{ termId: "t1", seq: 7 }]);
    });

    it("取り直した分と重なる出力は重なりを捨て、別のターミナルの出力は無視する", async () => {
      const t = setup();
      Object.assign(t.serve, { seq: 4, screen: "abcd" });
      t.link.bind(t.sink);
      await settle();
      t.output(3, "abc");
      t.output(6, "cdef");
      t.output(9, "zzz", "t9"); // 続きの seq。捨てなければ、書いてしまう
      expect(t.text()).toBe("abcdef");
    });

    it("seq が飛んだら取り直し、reset してから書く。返事を待つ間の出力は、書き出しのあとの分だけをつなぐ", async () => {
      const t = await bound();
      t.output(3, "abc");
      Object.assign(t.serve, { seq: 20, screen: "[rest]" });
      const { resets } = t.seen;
      t.output(15, "xyz"); // 3..12 が捨てられた
      t.output(20, "late!"); // 書き出し（seq 20）に入っている
      t.output(25, "next!");
      expect(await t.sent()).toStrictEqual(["term.attach"]);
      t.output(27, "ok");
      expect(t.text()).toBe("[rest]next!ok");
      expect(t.seen.resets).toBe(resets + 1);
    });

    it("取り直した分を画面が書き終える前に欠けが続いても、取り直しは書き終えてから 1 回だけ", async () => {
      const t = await bound();
      Object.assign(t.serve, { seq: 100, screen: "R" });
      t.output(10, "x");
      expect(await t.sent()).toStrictEqual(["term.attach"]);
      t.output(150, "y");
      t.output(180, "z");
      expect(await t.sent()).toStrictEqual([]);
      t.serve.seq = 200;
      for (const want of [["term.attach"], []]) {
        t.flush();
        expect(await t.sent()).toStrictEqual(want);
      }
    });

    it("つなぎ直したら取り直す", async () => {
      const t = await bound();
      t.link.reconnected();
      expect(await t.sent()).toStrictEqual(["term.attach", "term.list"]);
    });

    it("画面を外したら、書かず、ack も返さず、つなぎ直しても取り直さない。また付けたら取り直す", async () => {
      const t = await bound();
      t.output(2, "ab");
      t.link.unbind();
      t.flush(); // 外す前に書いた分の書き終わり
      t.output(4, "cd");
      t.link.reconnected();
      expect(t.text()).toBe("ab");
      expect(t.acks).toStrictEqual([]);
      expect(await t.sent()).toStrictEqual([]);
      t.link.bind(fakeSink().sink);
      expect(await t.sent()).toStrictEqual(["term.attach", "term.list"]);
    });
  });

  // タブを切り替えた直後に、空の画面（カーソルだけ）を見せないため（PaneGrid が drawn まで前のペインを残す）
  describe("TermSink.drawn", () => {
    it("最初の書き出しを書き終えてから、1 回だけ呼ぶ。取り直しでは呼ばない", async () => {
      const t = setup();
      t.serve.screen = "$ ";
      t.hold();
      t.link.bind(t.sink);
      await settle();
      expect(t.seen.drawn).toBe(0);
      await t.answer();
      expect(t.text()).toBe("$ ");
      expect(t.seen.drawn).toBe(0);
      t.flush();
      expect(t.seen.drawn).toBe(1);
      t.link.reconnected();
      await t.answer();
      t.flush();
      expect(t.seen.drawn).toBe(1);
    });

    it("書き出しが空・取り直せなかったときも呼び、外したあとの返事では呼ばない", async () => {
      expect((await bound()).seen.drawn).toBe(1);

      const fail = setup();
      fail.handlers["term.attach"] = () => new Error("not connected");
      fail.link.bind(fail.sink);
      await settle();
      expect(fail.seen.drawn).toBe(1);
      expect(fail.errors).toStrictEqual(["term.attach: not connected"]);

      const late = setup();
      late.hold();
      late.link.bind(late.sink);
      late.link.unbind();
      await late.answer();
      late.flush();
      expect(late.seen.drawn).toBe(0);
    });
  });

  describe("キー入力と大きさ", () => {
    it("キー入力を base64 にして送る。取り直しの返事を待つ間も送る（`yes` を止める Ctrl+C を落とさない）", async () => {
      const t = await bound();
      t.hold();
      t.output(20, "x"); // 欠けたので取り直す
      t.press("\x03");
      expect(await t.sent()).toStrictEqual([
        "term.attach",
        ["term.input", { termId: "t1", data: b64("\x03") }],
      ]);
    });

    it("大きさが変わったら知らせる。つないだターミナルの大きさが画面と違えば合わせる", async () => {
      const t = setup();
      for (const [cols, rows] of [
        [120, 24],
        [120, 24],
        [0, 24],
      ] as const)
        t.link.resize(cols, rows);
      const resize = ["term.resize", { termId: "t1", cols: 120, rows: 24 }];
      expect(await t.sent()).toStrictEqual([resize]);
      expect(t.link.size).toStrictEqual({ cols: 120, rows: 24 });
      t.serve.cols = 50;
      t.link.bind(t.sink);
      expect(await t.sent()).toStrictEqual([
        "term.attach",
        "term.list",
        resize,
      ]);
      t.serve.cols = 120;
      t.link.reconnected();
      expect(await t.sent()).toStrictEqual(["term.attach", "term.list"]);
    });
  });

  it("cd は、シェルに移ってもらう頼み（term.cd）を送り、断られたら投げる", async () => {
    const t = setup();
    await t.link.cd("/src");
    expect(await t.sent()).toStrictEqual([
      ["term.cd", { termId: "t1", path: "/src" }],
    ]);
    t.handlers["term.cd"] = () => new Error("running");
    await expect(t.link.cd("/src")).rejects.toThrow("running");
  });

  describe("シェルが終わった", () => {
    type T = Awaited<ReturnType<typeof bound>>;
    const input = (t: T) => {
      t.handlers["term.input"] = notFound;
      t.press("a");
    };
    /** 外している間に終わったので、term.exit は届かない */
    const rebind = (t: T) => {
      t.link.unbind();
      t.exit();
      t.link.bind(t.sink);
    };

    // ペインが閉じたのなら、欄は一覧から消えるまで残るだけ。残っているのは、kisui pane open のコマンドなど、serve が残したもの
    it.each([
      ["term.exit が届いた", (t: T) => t.exit()],
      ["外している間に終わった", rebind],
      ["切れている間に終わった", (t: T) => t.link.reconnected()],
      ["入力が not_found で断られた", input],
    ])(
      "%s：ターミナルが serve に残っていれば 1 回だけ知らせて、Enter で作り直せる。もう無ければ、知らせも出さず、Enter にも応えない",
      async (_, notice) => {
        for (const [state, text, enter] of [
          ["exited", exitedNotice(), ["term.restart", "term.attach"]],
          ["gone", "", []],
        ] as const) {
          const t = await bound();
          t.serve.state = state;
          notice(t);
          await t.sent();
          expect(t.link.hasExited).toBe(true);
          expect(t.text()).toBe(text);
          t.press("a"); // Enter のほかは、何もしない
          expect(await t.sent()).toStrictEqual([]);
          t.press("\r");
          expect(await t.sent()).toStrictEqual(enter);
          expect(t.errors).toStrictEqual([]);
        }
      },
    );

    it("付け直したとき、画面の状態は取れても term.list に無ければ（その間に閉じた）、知らせを出さず、Enter にも応えない", async () => {
      const t = await bound();
      t.handlers["term.list"] = () => ({ terms: [] });
      rebind(t);
      await t.sent();
      expect(t.text()).toBe("");
      t.press("\r");
      expect(await t.sent()).toStrictEqual([]);
    });

    it("生きているかを聞けなければ、終わったことにせず、理由を伝える", async () => {
      const t = await bound();
      t.handlers["term.list"] = () => new Error("not connected");
      rebind(t);
      await t.sent();
      expect(t.link.hasExited).toBe(false);
      expect(t.errors).toStrictEqual(["term.list: not connected"]);
    });

    /** コマンドが終わって残った欄。 */
    async function exited() {
      const t = await bound();
      Object.assign(t.serve, { state: "exited", seq: 5, screen: "exit\n" });
      t.exit();
      await t.sent();
      expect(t.text()).toBe("exit\n" + exitedNotice());
      return t;
    }

    it("続けて Enter を押しても、作り直すのは 1 回だけ。画面は新しいシェルのものに置き換わり、入力をまた送る", async () => {
      const t = await exited();
      Object.assign(t.serve, { state: "alive", seq: 8, screen: "new\n" });
      t.press("\r");
      t.press("\r");
      expect(await t.sent()).toStrictEqual(["term.restart", "term.attach"]);
      expect(t.link.hasExited).toBe(false);
      expect(t.text()).toBe("new\n");
      t.press("ls");
      expect((await t.sent())[0]![0]).toBe("term.input");
    });

    it("作り直しを断られたら知らせ、また Enter で試せる", async () => {
      const t = await exited();
      t.handlers["term.restart"] = () => new Error("still running");
      t.press("\r");
      expect(await t.sent()).toStrictEqual(["term.restart"]);
      expect(t.errors).toStrictEqual(["term.restart: still running"]);
      expect(t.link.hasExited).toBe(true);
      t.press("\r");
      expect(await t.sent()).toStrictEqual(["term.restart"]);
    });

    it("つなぎ直すと、画面は書き出しに置き換わるので、終わった知らせをもう一度出す", async () => {
      const t = await exited();
      t.link.reconnected();
      await t.sent();
      expect(t.text()).toBe("exit\n" + exitedNotice());
    });
  });
}
