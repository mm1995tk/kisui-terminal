// Detached Window に移した Terminal tab（#609）を、偽の kisui serve から、Main Window の画面・native 側の代わり・Detached Window の
// 画面を通って、ターミナルの画面（TermLink）まで、つないで動かす。それぞれの決まりは、それぞれのファイルのテストが見る。
import { createRoot, createSignal } from "solid-js";
import { describe, expect, it } from "vitest";

import type {
  FromDetached,
  RelayTab,
  TermDetachedEvent,
  TermRelayOs,
  ToDetached,
} from "#desktop/features/serve_panes/detached_relay.ts";
import type { DetachedTermOs } from "#desktop/features/serve_panes/detached_relay-client.ts";
import { createTermRelay } from "#desktop/features/serve_panes/detached_relay-store.ts";
import { createDetachedTerminal } from "#desktop/features/serve_panes/detached_terminal.ts";
import type { RunningPane } from "#desktop/features/serve_panes/group.ts";
import {
  MachineLayouts,
  type LayoutPort,
} from "#desktop/features/serve_panes/layouts.ts";
import { LayoutRecords } from "#desktop/features/serve_panes/layout_records.ts";
import type { Session, TermEvent } from "#desktop/features/sessions/session.ts";
import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type { Workspace } from "#desktop/infrastructure/rpc/protocol.ts";
import {
  fakeTermPort,
  settle as soon,
} from "../../../../app/desktop/tests/support/term_port.ts";
import { encodeBase64 } from "../features/base64.ts";
import { newTermLink, type TermLink } from "../features/link.ts";

/** 2 つの画面の間を行き来する頼みと返事が、済むまで待つ。 */
const settle = async () => {
  for (let i = 0; i < 4; i++) await soon();
};

/** kisui serve への接続の代わり。動いているターミナルは t1 と t2。 */
function fakeServe() {
  const terms = new Set<(e: TermEvent) => void>();
  const states = new Set<() => void>();
  const f = fakeTermPort({
    "term.attach": () => ({ seq: 0, snapshot: "", cols: 80, rows: 24 }),
    "term.list": () => ({
      terms: ["t1", "t2"].map((termId) => ({
        termId,
        workspaceId: "w1",
        cols: 80,
        rows: 24,
        alive: true,
      })),
    }),
  });
  const on =
    <H>(set: Set<H>) =>
    (h: H) => {
      set.add(h);
      return () => set.delete(h);
    };
  return {
    ...f,
    port: {
      ...f.port,
      state: { kind: "connected" },
    } as LayoutPort<{ kind: string }>,
    session: {
      onTerm: on(terms),
      onApp: () => () => {},
      onState: on(states),
    } as unknown as Session,
    output: (termId: string, seq: number, text: string) =>
      terms.forEach((h) =>
        h({
          method: "term.output",
          params: {
            termId,
            seq,
            data: encodeBase64(new TextEncoder().encode(text)),
          },
        }),
      ),
    /** つなぎ直した */
    reconnected: () => states.forEach((h) => h()),
  };
}

/** native 側の代わり。2 つの画面の頼みを、1 回ずつ待たせて渡す。 */
function fakeNative() {
  let main: ((e: never) => void) | undefined;
  let moved: ((e: TermDetachedEvent) => void) | undefined;
  let detached: ((messages: ToDetached[]) => void) | undefined;
  let held: (() => void) | undefined;
  const later = () => new Promise((r) => setTimeout(r, 0));
  let deliveries = 0;
  const tab: RelayTab = { machine: "m1", workspace: "w1" };
  const mainOs: TermRelayOs = {
    async deliver(_label, _tab, messages) {
      deliveries++;
      await later();
      detached?.(messages);
    },
    release: async () => {},
    async onFromDetached(h) {
      main = h as never;
      return () => (main = undefined);
    },
    async onTermDetached(h) {
      moved = h;
      return () => (moved = undefined);
    },
  };
  const detachedOs: DetachedTermOs = {
    async send(messages: FromDetached[]) {
      await later();
      main?.({ ...tab, label: "d1", messages } as never);
      return [];
    },
    async onMessages(h) {
      detached = h;
      return () => (detached = undefined);
    },
    async onHeld(h) {
      held = h;
      return () => (held = undefined);
    },
  };
  return {
    mainOs,
    detachedOs,
    deliveries: () => deliveries,
    /** タブ w1 を、Window d1 に移した */
    move() {
      moved?.({ ...tab, label: "d1" });
      held?.();
    },
  };
}

/** タブ w1（t1・t2）を Detached Window に移し、その画面がペインを出すところまで進める。 */
async function setup() {
  const serve = fakeServe();
  const native = fakeNative();
  const asked: RunningPane[] = [];
  const w1: Workspace = {
    id: "w1",
    folder: "/w",
    kind: "cwd",
    name: "w1",
    terms: ["t1", "t2"],
  };
  const { term, dispose } = createRoot((dispose) => {
    const [sessions] = createSignal({ m1: serve.session });
    const [workspaces, setWorkspaces] = createSignal<
      Record<string, Workspace[]>
    >({});
    const layouts = new MachineLayouts({
      target: "m1",
      port: serve.port,
      records: new LayoutRecords(undefined),
      changed: (list) => setWorkspaces({ m1: list }),
    });
    setWorkspaces({ m1: layouts.list([w1]) });
    createTermRelay({
      os: native.mainOs,
      sessions,
      port: () => layouts,
      workspaces,
    });
    const term = createDetachedTerminal({
      os: native.detachedOs,
      newProgram: newTermLink,
      onRunning: (p) => asked.push(p),
    });
    return { term, dispose };
  });
  await settle();
  native.move();
  await settle();
  return { serve, native, asked, term, dispose };
}

/** 書いたものを溜め、flush で書き終える画面。 */
function fakeSink(link: TermLink) {
  const out: string[] = [];
  const writing: (() => void)[] = [];
  link.bind({
    write(data, done) {
      out.push(new TextDecoder().decode(data));
      writing.push(done);
    },
    notice: (text) => void out.push(text),
    reset: () => void (out.length = 0),
  });
  return {
    text: () => out.join(""),
    waiting: () => writing.length,
    flush: () => writing.splice(0).forEach((done) => done()),
  };
}

describe("Detached Window に移した Terminal tab", () => {
  it("流量の調整は端から端まで 1 本：出力は欠けも入れ替わりも無く届き、term.ack は、その画面が書き終えた分だけ kisui serve に届く", async () => {
    const { serve, native, term, dispose } = await setup();
    const screen = fakeSink(term.group()!.list[0] as TermLink);
    await settle();
    serve.calls.length = 0;
    const before = native.deliveries();
    const N = 300;
    const seqs: number[] = [];
    let want = "";
    for (let i = 0; i < N; i++) {
      want += `line ${i}\r\n`;
      seqs.push(want.length);
      serve.output("t1", want.length, `line ${i}\r\n`);
    }
    serve.output("t9", 5, "other"); // ほかのタブの出力
    await settle();
    expect(screen.text()).toBe(want);
    expect(serve.calls, "欠けて、取り直していない").toStrictEqual([]);
    // 画面が書き終えるまで、term.ack は届かない（Main Window の画面は、自分では返さない）。kisui serve は ack から 256 KiB より先を
    // 送らないので、画面が遅れている間、中継の途中に溜まる量は増えない
    expect(screen.waiting()).toBe(N);
    expect(serve.acks).toStrictEqual([]);
    screen.flush();
    await settle();
    expect(serve.acks.map((a) => a.seq)).toStrictEqual(seqs);
    // 溜まった分はまとめて渡す（出力 1 つごとに native 側を呼ばない）
    expect(native.deliveries() - before).toBeLessThan(N / 10);
    dispose();
  });

  it("マシンにつなぎ直したら、画面の状態を取り直す", async () => {
    const { serve, term, dispose } = await setup();
    fakeSink(term.group()!.list[0] as TermLink);
    await settle();
    serve.calls.length = 0;
    serve.reconnected();
    await settle();
    expect(serve.calls.map((c) => c.method)).toStrictEqual([
      "term.attach",
      "term.list",
    ]);
    dispose();
  });

  it("ターミナルを閉じる頼みと、プログラムが動いているという返事が、行き来する", async () => {
    const { serve, asked, term, dispose } = await setup();
    serve.handlers["term.close"] = (p) =>
      p.keepRunning
        ? new RpcError({
            code: ErrorCode.Busy,
            message: "busy",
            data: { reason: "running" },
          })
        : {};
    const g = term.group()!;
    g.closePane("t1");
    await settle();
    expect(g.paneIds).toStrictEqual(["t1", "t2"]);
    asked[0]!.close();
    await settle();
    expect(g.paneIds).toStrictEqual(["t2"]);
    expect(serve.params("term.close")).toStrictEqual([
      { termId: "t1", keepRunning: true },
      { termId: "t1" },
    ]);
    dispose();
  });

  it("並びへの頼みは、Main Window の持つ木を変える。kisui serve には送らず、変わった木が返事より先に届く", async () => {
    const { serve, term, dispose } = await setup();
    const g = term.group()!;
    const tree = (ratio: number) => ({
      dir: "right",
      ratio,
      a: { pane: "t2" },
      b: { pane: "t1" },
    });
    g.swap("right");
    await settle();
    expect(g.layout).toStrictEqual(tree(0.5));
    g.setBorder("t1", 0.3);
    await new Promise((r) => setTimeout(r, 80));
    await settle();
    // 返事が来て、動かしている間に重ねていた割合が外れても、変わった木のまま
    expect(g.layout).toStrictEqual(tree(0.3));
    expect(serve.params("layout.swap")).toStrictEqual([]);
    expect(serve.params("layout.resize")).toStrictEqual([]);
    dispose();
  });
});
