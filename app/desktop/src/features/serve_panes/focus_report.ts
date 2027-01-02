// 1 つのタブで、キーを向けているペインを kisui serve に知らせる（pane.focus。#550）。serve は、File tree の根などのフォルダを、
// このペインのシェルの cwd から求める。どのペインに向けるかを決めるのは group.ts。
import type { WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import type { TermPort } from "./program.ts";

export class FocusReport {
  private readonly port: Pick<TermPort, "request">;
  private readonly wsId: WorkspaceId;
  private readonly active: () => string | undefined;
  private readonly remote: () => boolean;
  /** serve に知らせた（か、serve が覚えていると分かっている）ペインの id */
  private told?: string;
  /** pane.focus の返事を待っている（送るのは 1 つずつ。待つ間に移った分は、返事のあとに最新の 1 つだけ送る） */
  private telling = false;

  constructor(
    port: Pick<TermPort, "request">,
    wsId: WorkspaceId,
    /** キーを向けているペインの id */
    active: () => string | undefined,
    /** このタブを、別の画面が描いているか。描いている間は、その画面が知らせるので、こちらは知らせない */
    remote: () => boolean,
  ) {
    this.port = port;
    this.wsId = wsId;
    this.active = active;
    this.remote = remote;
  }

  /** serve の一覧にある、覚えているペイン。返事を待っている間の一覧は、まだ古いことがあるので見ない。 */
  known(id: string | undefined): void {
    if (!this.telling) this.told = id;
  }

  /**
   * 知らせたものと違えば、知らせる。断られても（閉じたばかりのペインなど）送り直さない。次にペインを移ったとき・serve の一覧が
   * 食い違っていると分かったとき（known）に、また送る。
   */
  tell(): void {
    const id = this.active();
    if (this.remote()) return;
    if (id === undefined || id === this.told || this.telling) return;
    this.told = id;
    this.telling = true;
    this.port
      .request("pane.focus", { workspaceId: this.wsId, pane: id })
      .catch(() => {})
      .finally(() => {
        this.telling = false;
        this.tell();
      });
  }
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { fakeTermPort, settle } =
    await import("../../../tests/support/term_port.ts");

  /** at にキーを向けているタブ。 */
  function setup(at: string) {
    const f = fakeTermPort();
    const state = { at, remote: false };
    const report = new FocusReport(
      f.port,
      "w1",
      () => state.at,
      () => state.remote,
    );
    /** id にキーを移す */
    const move = (id: string) => {
      state.at = id;
      report.tell();
    };
    return { f, state, report, move };
  }

  it("移るたびに知らせ、同じペインは知らせ直さない。返事を待つ間に続けて移ったら、最新の 1 つだけ送る", async () => {
    const { f, report, move } = setup("t1");
    move("t1");
    await settle();
    move("t1");
    expect(f.focus).toStrictEqual(["t1"]);
    for (const id of ["t2", "t3", "t1", "t4"]) move(id);
    report.known("t1"); // 待っている間の一覧は古い
    await settle();
    expect(f.focus).toStrictEqual(["t1", "t2", "t4"]);
  });

  it("serve の一覧と食い違っていたら（忘れた・断られた）、知らせ直す。続けては送り直さない", async () => {
    const { f, report, move } = setup("t1");
    f.handlers["pane.focus"] = () => new Error("no such pane");
    move("t1");
    await settle();
    expect(f.focus).toStrictEqual(["t1"]);
    report.known("t1");
    report.tell();
    expect(f.focus).toStrictEqual(["t1"]);
    report.known(undefined);
    report.tell();
    await settle();
    expect(f.focus).toStrictEqual(["t1", "t1"]);
  });

  it("別の画面が描いている間は知らせず、戻ったら知らせる", async () => {
    const { f, state, move } = setup("t1");
    state.remote = true;
    move("t2");
    expect(f.focus).toStrictEqual([]);
    state.remote = false;
    move("t2");
    expect(f.focus).toStrictEqual(["t2"]);
  });
}
