import { describe, expect, it } from "vitest";

import { T } from "../i18n/index.ts";
import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type { TermInfo } from "#desktop/infrastructure/rpc/protocol.ts";
import type { TermPort } from "#desktop/features/serve-panes/program.ts";
import {
  decodeBase64,
  encodeBase64,
  exitedNotice,
  TermLink,
  type TermSink,
} from "./link.ts";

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
    expect((f.calls as { method: string }[]).at(-1)!.method).toBe("term.input");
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
    f.handlers["term.putFile"] = (p) => ({ path: p.path ?? `/tmp/${p.name}` });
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
