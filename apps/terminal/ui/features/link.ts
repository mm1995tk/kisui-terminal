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
} from "#desktop/features/serve-panes/program.ts";
import type { TermInfo } from "#desktop/infrastructure/rpc/protocol.ts";

/** 落とせるファイル 1 つの大きさ（MB）。serve の側（apps/terminal/backend/drop.go の maxDropSize）と同じ。 */
const MAX_DROP_MB = 100;
/** 落とされたファイルを分けて送る大きさ（バイト）。同じ接続を使う出力やキーを、長く待たせない大きさにする。 */
const DROP_CHUNK = 512 * 1024;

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
export const exitedNotice = (): string =>
  `\r\n${T("terminal.commandExited")}\r\n`;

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

  /**
   * 落とされたファイルを、シェルが動いているマシンに置いて、そのパスを返す（term.putFile）。できなければ、人に見せる理由の
   * エラーを投げる。
   */
  async putFile(file: File): Promise<string> {
    if (file.size > MAX_DROP_MB * 1024 * 1024)
      throw new Error(
        T("terminal.drop.tooLarge", {
          name: file.name,
          max: String(MAX_DROP_MB),
        }),
      );
    let path: string | undefined;
    let at = 0;
    try {
      do {
        const end = Math.min(at + DROP_CHUNK, file.size);
        const data = await file.slice(at, end).arrayBuffer();
        const r = await this.port.request("term.putFile", {
          termId: this.termId,
          ...(path === undefined ? { name: file.name } : { path }),
          data: encodeBase64(new Uint8Array(data)),
          ...(end < file.size ? { more: true } : {}),
        });
        path = r.path;
        at = end;
      } while (at < file.size);
    } catch (e) {
      if (e instanceof RpcError && e.code === ErrorCode.MethodNotFound)
        throw new Error(T("terminal.drop.oldServe"));
      throw e;
    }
    return path;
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

/** バイト列を base64 にする（term.input の data）。 */
export function encodeBase64(data: Uint8Array): string {
  let s = "";
  for (let i = 0; i < data.length; i += 0x8000)
    s += String.fromCharCode(...data.subarray(i, i + 0x8000));
  return btoa(s);
}

/** base64 をバイト列に戻す（term.output の data、term.attach の snapshot）。 */
export function decodeBase64(b64: string): Uint8Array {
  const s = atob(b64);
  const out = new Uint8Array(s.length);
  for (let i = 0; i < s.length; i++) out[i] = s.charCodeAt(i);
  return out;
}

/** kisui に登録する、ターミナルの作り方 */
export const newTermLink: NewProgram = (port, id, onError) =>
  new TermLink(port, id, onError);

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const enc = new TextEncoder();
  const dec = new TextDecoder();
  const b64 = (s: string) => encodeBase64(enc.encode(s));

  /** 返事を手で返す偽の shj。term.list は alive に出したターミナルを返す。 */
  function fakePort(opts: { terms?: TermInfo[] } = {}) {
    const calls: { method: string; params: any }[] = [];
    const acks: { termId: string; seq: number }[] = [];
    const handlers: Record<string, (params: any) => unknown> = {
      "term.list": () => ({ terms: opts.terms ?? [alive("t1")] }),
      "term.attach": () => ({ seq: 0, snapshot: "", cols: 80, rows: 24 }),
      "term.input": () => ({}),
      "term.resize": () => ({}),
      "term.close": () => ({}),
      "term.restart": () => ({ pid: 2, cwd: "/w" }),
    };
    const port: TermPort = {
      async request(method, params) {
        calls.push({ method, params });
        const r = handlers[method]!(params);
        if (r instanceof Error) throw r;
        return r as never;
      },
      ackTerm(termId, seq) {
        acks.push({ termId, seq });
      },
    };
    return { port, calls, acks, handlers };
  }

  /** 書いたものを溜める偽の画面。done は手で呼ぶ（coneko-term の書き終わり）。 */
  function fakeSink() {
    const out: string[] = [];
    const pending: (() => void)[] = [];
    let resets = 0;
    const sink: TermSink = {
      write(data, done) {
        out.push(dec.decode(data));
        pending.push(done);
      },
      notice(text) {
        out.push(text);
      },
      reset() {
        resets++;
        out.length = 0;
      },
    };
    return {
      sink,
      out,
      text: () => out.join(""),
      flush: () => pending.splice(0).forEach((f) => f()),
      resets: () => resets,
    };
  }

  /** term.list に出るターミナル。 */
  function alive(termId: string, isAlive = true): TermInfo {
    return {
      termId,
      pid: 1,
      cwd: "/w",
      workspaceId: "w1",
      title: "",
      cols: 80,
      rows: 24,
      alive: isAlive,
    };
  }

  // 返事を待つ await がいくつか続くので、何回か回す
  const tick = async () => {
    for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
  };

  function output(termId: string, seq: number, s: string) {
    return {
      method: "term.output" as const,
      params: { termId, seq, data: b64(s) },
    };
  }

  const exitOf = (termId: string) => ({
    method: "term.exit" as const,
    params: { termId, code: 0 },
  });

  describe("TermLink", () => {
    it("つないだら画面の状態を取り直し、出力を書いて、書き終えた分を ack する", async () => {
      const f = fakePort();
      f.handlers["term.attach"] = () => ({
        seq: 2,
        snapshot: b64("$ "),
        cols: 80,
        rows: 24,
      });
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      expect(f.calls.map((c) => c.method)).toStrictEqual([
        "term.attach",
        "term.list",
      ]);
      expect(f.calls[0]!.params).toStrictEqual({ termId: "t1" });
      expect(s.text()).toBe("$ ");

      link.handle(output("t1", 7, "hello"));
      expect(s.text()).toBe("$ hello");
      expect(f.acks).toStrictEqual([]); // 書き終えるまで返さない
      s.flush();
      expect(f.acks).toStrictEqual([{ termId: "t1", seq: 7 }]);
    });

    it("取り直した分と重なる出力は重なりを捨て、別のターミナルの出力は無視する", async () => {
      const f = fakePort();
      f.handlers["term.attach"] = () => ({
        seq: 4,
        snapshot: b64("abcd"),
        cols: 80,
        rows: 24,
      });
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      link.handle(output("t1", 3, "abc")); // 全部取り直し済み
      link.handle(output("t1", 6, "cdef")); // cd は取り直し済み
      link.handle(output("t9", 10, "zzz"));
      expect(s.text()).toBe("abcdef");
    });

    it("seq が飛んだら、term.attach で画面の状態を取り直し、reset してから書く。返事を待つ間の出力は、書き出しのあとの分だけをつなぐ", async () => {
      const f = fakePort();
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      link.handle(output("t1", 3, "abc"));
      f.handlers["term.attach"] = () => ({
        seq: 20,
        snapshot: b64("[rest]"),
        cols: 80,
        rows: 24,
      });
      const resets = s.resets();
      link.handle(output("t1", 15, "xyz")); // 3..12 が捨てられた
      link.handle(output("t1", 20, "late!")); // attach の返事待ちの間。書き出し（seq 20）に入っている
      link.handle(output("t1", 25, "next!")); // 書き出しのあとの分
      await tick();
      expect(f.calls.at(-1)).toStrictEqual({
        method: "term.attach",
        params: { termId: "t1" },
      });
      expect(s.resets()).toBe(resets + 1);
      expect(s.text()).toBe("[rest]next!");
      link.handle(output("t1", 27, "ok"));
      expect(s.text()).toBe("[rest]next!ok");
    });

    it("つないだターミナルの大きさが画面と違えば合わせる", async () => {
      const f = fakePort({ terms: [{ ...alive("t3"), cols: 50 }] });
      const s = fakeSink();
      const link = new TermLink(f.port, "t3");
      link.resize(120, 40);
      link.bind(s.sink);
      await tick();
      expect(f.calls.map((c) => c.method)).toStrictEqual([
        "term.resize",
        "term.attach",
        "term.list",
        "term.resize",
      ]);
      expect(f.calls[3]!.params).toStrictEqual({
        termId: "t3",
        cols: 120,
        rows: 40,
      });
    });

    it("キー入力を base64 にして送り、大きさが変わったら term.resize を送る", async () => {
      const f = fakePort();
      const link = new TermLink(f.port, "t1");
      link.bind(fakeSink().sink);
      await tick();
      link.input(enc.encode("ls\r"));
      link.resize(90, 20);
      link.resize(90, 20);
      await tick();
      expect(f.calls.slice(2)).toStrictEqual([
        { method: "term.input", params: { termId: "t1", data: b64("ls\r") } },
        { method: "term.resize", params: { termId: "t1", cols: 90, rows: 20 } },
      ]);
    });

    it("つなぎ直したら画面の状態を取り直す", async () => {
      const f = fakePort();
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      link.handle(output("t1", 2, "ab"));
      f.calls.length = 0;
      link.reconnected();
      await tick();
      expect(f.calls).toStrictEqual([
        { method: "term.attach", params: { termId: "t1" } },
        { method: "term.list", params: {} },
      ]);
    });

    it("シェルが終わって serve がペインを閉じたら（serve にターミナルがもう無い）、知らせを出さず、Enter にも応えない", async () => {
      const f = fakePort();
      const s = fakeSink();
      const errors: string[] = [];
      const link = new TermLink(f.port, "t1", (m) => errors.push(m));
      link.bind(s.sink);
      await tick();
      // serve は、シェルが終わるとターミナルを閉じてから term.exit を送る
      f.handlers["term.attach"] = () =>
        new RpcError({ code: ErrorCode.NotFound, message: "no such terminal" });
      link.handle(exitOf("t1"));
      await tick();
      expect(s.text(), "作り直しの案内を出さない").toBe("");
      expect(link.hasExited).toBe(true);
      f.calls.length = 0;
      link.input(enc.encode("\r"));
      link.input(enc.encode("a"));
      await tick();
      expect(
        f.calls,
        "Enter を待たない（term.restart を送らない）",
      ).toStrictEqual([]);
      expect(errors).toStrictEqual([]);
    });

    it("外している間にシェルが終わってペインが閉じていたら、付け直しても知らせを出さず、Enter にも応えない", async () => {
      const f = fakePort();
      const link = new TermLink(f.port, "t1");
      link.bind(fakeSink().sink);
      await tick();
      link.unbind();
      f.handlers["term.attach"] = () =>
        new RpcError({ code: ErrorCode.NotFound, message: "no such terminal" });
      const s = fakeSink();
      link.bind(s.sink);
      await tick();
      expect(s.text()).toBe("");
      expect(link.hasExited).toBe(true);
      f.calls.length = 0;
      link.input(enc.encode("\r"));
      await tick();
      expect(f.calls).toStrictEqual([]);
    });

    it("付け直したとき、term.list にターミナルが無ければ（ペインが閉じた）、知らせを出さない", async () => {
      const f = fakePort();
      const link = new TermLink(f.port, "t1");
      link.bind(fakeSink().sink);
      await tick();
      link.unbind();
      f.handlers["term.list"] = () => ({ terms: [] });
      const s = fakeSink();
      link.bind(s.sink);
      await tick();
      expect(s.text()).toBe("");
      f.calls.length = 0;
      link.input(enc.encode("\r"));
      await tick();
      expect(f.calls).toStrictEqual([]);
    });

    it("終わっても serve にターミナルが残ったら（kisui pane open のコマンド）、知らせを出して Enter で term.restart する", async () => {
      const f = fakePort();
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      f.handlers["term.attach"] = () => ({
        seq: 5,
        snapshot: b64("exit\n"),
        cols: 80,
        rows: 24,
      });
      link.handle(exitOf("t1"));
      await tick();
      expect(s.text()).toBe("exit\n" + exitedNotice());

      f.calls.length = 0;
      link.input(enc.encode("a")); // Enter 以外は何もしない
      await tick();
      expect(f.calls).toStrictEqual([]);

      f.handlers["term.attach"] = () => ({
        seq: 8,
        snapshot: b64("new\n"),
        cols: 80,
        rows: 24,
      });
      link.input(enc.encode("\r"));
      link.input(enc.encode("\r")); // 続けて押しても 1 回だけ
      await tick();
      expect(f.calls).toStrictEqual([
        { method: "term.restart", params: { termId: "t1" } },
        { method: "term.attach", params: { termId: "t1" } },
      ]);
      expect(link.id).toBe("t1");
      expect(link.hasExited).toBe(false);
      expect(s.text()).toBe("new\n"); // 取り直した画面に置き換わる（終わった知らせは消える）

      // 作り直したシェルの入力は、また送る
      link.input(enc.encode("ls"));
      await tick();
      expect((f.calls as { method: string }[]).at(-1)!.method).toBe(
        "term.input",
      );
    });

    it("term.restart が断られたら知らせ、また Enter で試せる", async () => {
      const f = fakePort();
      const errors: string[] = [];
      const link = new TermLink(f.port, "t1", (m) => errors.push(m));
      link.bind(fakeSink().sink);
      await tick();
      link.handle(exitOf("t1"));
      await tick();
      f.handlers["term.restart"] = () =>
        new RpcError({ code: ErrorCode.Busy, message: "still running" });
      link.input(enc.encode("\r"));
      await tick();
      expect(errors.length).toBe(1);
      expect(errors[0]!).toMatch(/term\.restart/);
      expect(link.hasExited).toBe(true);
      f.calls.length = 0;
      f.handlers["term.restart"] = () => ({ pid: 3, cwd: "/w" });
      link.input(enc.encode("\r"));
      await tick();
      expect(f.calls[0]!.method).toBe("term.restart");
    });

    it("外したら出力を書かず ack もしない。また付けたら画面の状態を取り直す", async () => {
      const f = fakePort();
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      link.handle(output("t1", 2, "ab"));
      link.unbind();
      s.flush(); // 外す前に書いた分の書き終わり
      link.handle(output("t1", 4, "cd"));
      expect(f.acks).toStrictEqual([]);

      const s2 = fakeSink();
      f.calls.length = 0;
      link.bind(s2.sink);
      await tick();
      expect(f.calls).toStrictEqual([
        { method: "term.attach", params: { termId: "t1" } },
        { method: "term.list", params: {} },
      ]);
    });

    it("取り直した分を画面が書き終える前に欠けが続いても、取り直しは書き終えてから 1 回だけ", async () => {
      const f = fakePort();
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      s.flush();
      let attaches = 0;
      f.handlers["term.attach"] = () => {
        attaches++;
        return { seq: attaches * 100, snapshot: b64("R"), cols: 80, rows: 24 };
      };
      link.handle(output("t1", 10, "x")); // 0..9 が欠けた
      await tick();
      expect(attaches).toBe(1);
      // 書き終える前に、また欠ける
      link.handle(output("t1", 150, "y"));
      link.handle(output("t1", 180, "z"));
      await tick();
      expect(attaches).toBe(1);
      s.flush(); // 取り直した分を書き終えた
      await tick();
      expect(attaches).toBe(2);
      expect(f.calls.at(-1)!.params).toStrictEqual({ termId: "t1" });
      s.flush();
      await tick();
      expect(attaches).toBe(2); // 欠けが無ければもう取り直さない
    });

    it("取り直しの返事を待つ間のキー入力も送る", async () => {
      const f = fakePort();
      const link = new TermLink(f.port, "t1");
      link.bind(fakeSink().sink);
      await tick();
      let answer!: () => void;
      f.handlers["term.attach"] = () =>
        new Promise((r) => {
          answer = () => r({ seq: 20, snapshot: "", cols: 80, rows: 24 });
        });
      link.handle(output("t1", 20, "x")); // 欠けたので取り直す
      link.input(enc.encode("\x03"));
      await tick();
      expect(f.calls.at(-1)).toStrictEqual({
        method: "term.input",
        params: { termId: "t1", data: b64("\x03") },
      });
      answer();
    });

    it("外している間に終わったコマンドの欄が残っていれば、付け直したときに知らせて Enter で作り直せる", async () => {
      const f = fakePort();
      const link = new TermLink(f.port, "t1");
      link.bind(fakeSink().sink);
      await tick();
      link.unbind();
      link.handle(exitOf("t1")); // 外しているので届かない
      f.handlers["term.list"] = () => ({ terms: [alive("t1", false)] });
      const s = fakeSink();
      link.bind(s.sink);
      await tick();
      expect(s.text().endsWith(exitedNotice())).toBeTruthy();
      expect(s.text().split(exitedNotice()).length - 1).toBe(1); // 1 回だけ
      f.calls.length = 0;
      link.input(enc.encode("\r"));
      await tick();
      expect(f.calls[0]!.method).toBe("term.restart");
    });

    it("term.input が not_found で、ターミナルがもう無ければ、シェルが終わってタブが閉じたものとして扱う（知らせは出さない）", async () => {
      const f = fakePort();
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      f.handlers["term.input"] = () =>
        new RpcError({
          code: ErrorCode.NotFound,
          message: "no such terminal",
        });
      f.handlers["term.list"] = () => ({ terms: [] });
      link.input(enc.encode("a"));
      await tick();
      expect(s.text()).toBe("");
      expect(link.hasExited).toBe(true);
      f.calls.length = 0;
      link.input(enc.encode("\r"));
      await tick();
      expect(f.calls).toStrictEqual([]);
    });

    it("term.input が not_found で、終わったターミナルが残っていれば（kisui pane open のコマンド）、知らせて Enter で作り直せる", async () => {
      const f = fakePort();
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      f.handlers["term.input"] = () =>
        new RpcError({
          code: ErrorCode.NotFound,
          message: "terminal has exited",
        });
      f.handlers["term.list"] = () => ({ terms: [alive("t1", false)] });
      link.input(enc.encode("a"));
      await tick();
      expect(s.text().endsWith(exitedNotice())).toBeTruthy();
      f.calls.length = 0;
      link.input(enc.encode("\r"));
      await tick();
      expect(f.calls[0]!.method).toBe("term.restart");
    });

    it("serve にターミナルが無ければ（serve が作り直された）、知らせを出さず、Enter にも応えない", async () => {
      const f = fakePort();
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      f.handlers["term.attach"] = () =>
        new RpcError({ code: ErrorCode.NotFound, message: "no such terminal" });
      link.reconnected();
      await tick();
      expect(link.hasExited).toBe(true);
      expect(s.text()).toBe("");
      f.calls.length = 0;
      link.input(enc.encode("\r"));
      await tick();
      expect(f.calls).toStrictEqual([]);
    });

    it("終わって残ったペインをつなぎ直すと、画面は書き出しに置き換わるので、終わった知らせをもう一度出す", async () => {
      const f = fakePort();
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      f.handlers["term.attach"] = () => ({
        seq: 5,
        snapshot: b64("exit\n"),
        cols: 80,
        rows: 24,
      });
      link.handle(exitOf("t1"));
      await tick();
      f.handlers["term.list"] = () => ({ terms: [alive("t1", false)] });
      link.reconnected();
      await tick();
      expect(s.text()).toBe("exit\n" + exitedNotice());
    });

    it("書き出しの返事を待つ間に届いた出力が、書き出しより前の分だけなら書かない", async () => {
      const f = fakePort();
      const s = fakeSink();
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      let answer!: () => void;
      f.handlers["term.attach"] = () =>
        new Promise((r) => {
          answer = () => r({ seq: 10, snapshot: b64("S"), cols: 80, rows: 24 });
        });
      link.reconnected();
      link.handle(output("t1", 4, "old")); // 書き出しに入っている
      link.handle(output("t1", 10, "olde")); // これも
      answer();
      await tick();
      expect(s.text()).toBe("S");
    });

    // タブを切り替えた直後に、空の画面（カーソルだけ）を見せないため（PaneGrid が drawn まで前のペインを残す）
    it("bind のあと、画面の状態の書き出しを書き終えてから drawn を 1 回だけ呼ぶ", async () => {
      const f = fakePort();
      let answer!: () => void;
      f.handlers["term.attach"] = () =>
        new Promise((r) => {
          answer = () => r({ seq: 2, snapshot: b64("$ "), cols: 80, rows: 24 });
        });
      const s = fakeSink();
      let drawn = 0;
      s.sink.drawn = () => drawn++;
      const link = new TermLink(f.port, "t1");
      link.bind(s.sink);
      await tick();
      expect(drawn).toBe(0); // 返事を待つ間は、画面は空
      answer();
      await tick();
      expect(s.text()).toBe("$ ");
      expect(drawn).toBe(0); // 書き終えるまでは、まだ描けていない
      s.flush();
      expect(drawn).toBe(1);
      // 取り直し（つなぎ直し）では呼ばない
      link.reconnected();
      await tick();
      answer();
      await tick();
      s.flush();
      expect(drawn).toBe(1);
    });

    it("書き出しが空・取り直せなかったときも drawn を呼び、外したあとの返事では呼ばない", async () => {
      const empty = fakePort();
      const s1 = fakeSink();
      let d1 = 0;
      s1.sink.drawn = () => d1++;
      new TermLink(empty.port, "t1").bind(s1.sink);
      await tick();
      expect(d1).toBe(1);

      const fail = fakePort();
      fail.handlers["term.attach"] = () => new Error("not connected");
      const s2 = fakeSink();
      let d2 = 0;
      s2.sink.drawn = () => d2++;
      new TermLink(fail.port, "t1").bind(s2.sink);
      await tick();
      expect(d2).toBe(1);

      const late = fakePort();
      let answer!: () => void;
      late.handlers["term.attach"] = () =>
        new Promise((r) => {
          answer = () => r({ seq: 1, snapshot: b64("x"), cols: 80, rows: 24 });
        });
      const s3 = fakeSink();
      let d3 = 0;
      s3.sink.drawn = () => d3++;
      const link = new TermLink(late.port, "t1");
      link.bind(s3.sink);
      link.unbind();
      answer();
      await tick();
      s3.flush();
      expect(d3).toBe(0);
    });
  });

  describe("base64", () => {
    it("どのバイトも行き来できる", () => {
      const all = Uint8Array.from({ length: 256 }, (_, i) => i);
      expect(decodeBase64(encodeBase64(all))).toStrictEqual(all);
      const big = new Uint8Array(100_000).fill(0x79);
      expect(decodeBase64(encodeBase64(big)).length).toBe(100_000);
    });
  });

  describe("putFile", () => {
    /** 始めの要求に /tmp/<name> を返す serve */
    function setup() {
      const f = fakePort();
      f.handlers["term.putFile"] = (p) => ({
        path: p.path ?? `/tmp/${p.name}`,
      });
      return { ...f, link: new TermLink(f.port, "t1") };
    }

    it("分けて順に送り、置いたパスを返す", async () => {
      const { link, calls } = setup();
      const size = 512 * 1024;
      const file = new File([new Uint8Array(size).fill(1), "end"], "a.png");
      expect(await link.putFile(file)).toBe("/tmp/a.png");
      expect(
        calls.map(({ params: { data, ...rest } }) => ({
          ...rest,
          length: decodeBase64(data).length,
        })),
      ).toStrictEqual([
        { termId: "t1", name: "a.png", more: true, length: size },
        { termId: "t1", path: "/tmp/a.png", length: 3 },
      ]);
    });

    it("空のファイルも置く", async () => {
      const { link, calls } = setup();
      expect(await link.putFile(new File([], "e"))).toBe("/tmp/e");
      expect(calls[0]!.params).toStrictEqual({
        termId: "t1",
        name: "e",
        data: "",
      });
    });

    it("大きすぎるファイルは送らない。古い serve なら、そう伝える", async () => {
      const { link, calls, handlers } = setup();
      const big = { name: "b", size: 100 * 1024 * 1024 + 1 } as File;
      await expect(link.putFile(big)).rejects.toMatchObject({
        message: T("terminal.drop.tooLarge", { name: "b", max: "100" }),
      });
      expect(calls.length).toBe(0);
      handlers["term.putFile"] = () =>
        new RpcError({ code: ErrorCode.MethodNotFound, message: "no" });
      await expect(link.putFile(new File(["a"], "a"))).rejects.toMatchObject({
        message: T("terminal.drop.oldServe"),
      });
    });
  });
}
