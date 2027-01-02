// Detached Window の画面の、Terminal tab の持ち物（#609）。設計は docs/design/ の、Detached Window の文書の「Terminal tab を移す」。
//
// この Window にある Terminal tab のペイン（TermGroup）を、Main Window の画面から届くタブの状態で作り、保つ。kisui serve には
// 自分ではつながず、中継（detached_relay-client.ts の DetachedTermClient）に頼む。ターミナルの持ち物（TermGroup・PaneProgram）は、
// Main Window の画面と同じもの。
// 画面にも Tauri にも触らない。native 側とのやりとりは、受け取った DetachedTermOs で行う。
import { createSignal, onCleanup, onMount } from "solid-js";

import { createAppPort } from "../apps/link.ts";
import type { AppPort } from "../apps/port.ts";
import {
  DetachedTermClient,
  type DetachedTermOs,
} from "./detached_relay-client.ts";
import type { NewProgram } from "./program.ts";
import { TermGroup, type KeptReason, type RunningPane } from "./group.ts";

/** createDetachedTerminal が返す持ち物。 */
export type DetachedTerminal = ReturnType<typeof createDetachedTerminal>;

/**
 * この Window にある Terminal tab の持ち物を作り、中継を始める。Solid の所有者の中で呼ぶ。
 */
export function createDetachedTerminal(deps: {
  os: DetachedTermOs;
  /** ペインのプログラムを受け持つものの作り方（App の登録表から） */
  newProgram: NewProgram;
  /** ターミナルでないペインを閉じられなかった（TermGroup の onKept） */
  onKept?: (why: KeptReason) => void;
  /** 閉じようとしたターミナルで、プログラムが動いている（TermGroup の onRunning） */
  onRunning?: (pane: RunningPane) => void;
}) {
  const client = new DetachedTermClient(deps.os);
  // ペインの並びが変わったら進める（TermGroup は signal ではない）
  const [version, setVersion] = createSignal(0);
  const changed = () => setVersion((v) => v + 1);
  const [connected, setConnected] = createSignal(false);
  /**
   * この Window が、このタブを持たなくなったか。最後のターミナルを閉じると、返事より先にタブが無くなることがある。待っていた頼みは
   * 失敗になるが、閉じられなかったのではないので、伝えない
   */
  let gone = false;
  /** この Window のタブのペイン。タブを持っていない・タブが無くなったら undefined */
  let group: { id: string; terms: TermGroup } | undefined;

  const offs = [
    client.onState((s) => {
      setConnected(s.connected);
      const w = s.workspace;
      if (!w) {
        // タブが無くなった（Main Window の画面が、この Window を閉じる）
        if (group) {
          group = undefined;
          changed();
        }
        return;
      }
      if (group?.id === w.id) {
        group.terms.update(w);
        return;
      }
      group = {
        id: w.id,
        terms: new TermGroup(
          client,
          deps.newProgram,
          w,
          changed,
          (m) => console.warn(`[detached terminal] ${m}`),
          undefined,
          (why) => {
            if (!gone) deps.onKept?.(why);
          },
          deps.onRunning,
        ),
      };
      changed();
    }),
    client.onEvent((e) => group?.terms.handle(e)),
    // マシンにつなぎ直した。画面の状態を取り直す
    client.onConnected(() => group?.terms.reconnected()),
  ];
  onCleanup(() => {
    gone = true;
    offs.forEach((f) => f());
    client.dispose();
  });
  onMount(() => {
    void client
      .start()
      .catch((e) => console.error("detached terminal: cannot listen", e));
  });

  return {
    /** この Window のタブのペイン。signal として読める。タブを持っていなければ undefined */
    group(): TermGroup | undefined {
      void version();
      return group?.terms;
    },
    /** この Window のタブの、App のペイン id の App とやりとりする口 */
    appPort: (id: string): AppPort =>
      createAppPort(client.apps, { workspaceId: group?.id ?? "", id }),
    /** タブのマシンに、Main Window の画面がつながっているか */
    connected,
  };
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { createEffect, createRoot } = await import("solid-js");
  const { fakeProgram, settle } =
    await import("../../../tests/support/term_port.ts");
  type ToDetached = import("./detached_relay.ts").ToDetached;
  type FromDetached = import("./detached_relay.ts").FromDetached;
  type FakeProgram = import("../../../tests/support/term_port.ts").FakeProgram;

  /** native 側の代わりにつないで動き出した持ち物。deliver は、Main Window の画面から届けるもの。 */
  async function setup() {
    const sent: FromDetached[] = [];
    let receive: ((messages: ToDetached[]) => void) | undefined;
    const kept: KeptReason[] = [];
    let drawn = 0;
    const { term, dispose } = createRoot((dispose) => {
      const term = createDetachedTerminal({
        newProgram: fakeProgram,
        os: {
          async send(messages) {
            sent.push(...messages);
            return [];
          },
          async onMessages(h) {
            receive = h;
            return () => (receive = undefined);
          },
        },
        onKept: (why) => kept.push(why),
      });
      createEffect(() => (term.group(), drawn++));
      return { term, dispose };
    });
    await settle();
    return {
      term,
      kept,
      dispose,
      drawn: () => drawn,
      listening: () => receive !== undefined,
      deliver: (...messages: ToDetached[]) => receive?.(messages),
      /** タブの状態が届いた。terms を省くと、タブが無くなった */
      tab: (terms?: string[], focused?: string) =>
        receive?.([
          {
            kind: "state",
            workspace: terms ? { id: "w1", terms, focused } : null,
            connected: true,
          },
        ]),
      /** method の要求への、失敗の返事 */
      fail(method: string) {
        const hello = sent.find((m) => m.kind === "hello")!;
        const rq = sent.find(
          (m) => m.kind === "request" && m.method === method,
        );
        if (hello.kind !== "hello" || rq?.kind !== "request")
          throw new Error(`${method} を頼んでいない`);
        const error = { code: -32603, message: "disconnected" };
        receive?.([{ kind: "reply", id: rq.id, client: hello.client, error }]);
      },
    };
  }

  it("届いたタブの状態でペインを作り、変わったら同じ持ち物のまま並べ直し、タブが無くなったら外す", async () => {
    const t = await setup();
    expect(t.term.group()).toBeUndefined();
    expect(t.term.connected()).toBe(false);

    t.tab(["t1", "t2"], "t2");
    const g = t.term.group()!;
    expect(g.paneIds).toStrictEqual(["t1", "t2"]);
    expect(g.activeId, "serve が覚えているフォーカスで始める").toBe("t2");
    expect(t.term.connected()).toBe(true);
    const output = {
      method: "term.output",
      params: { termId: "t1", seq: 1, data: "YQ==" },
    } as const;
    t.deliver({ kind: "event", ...output });
    expect((g.list[0] as FakeProgram).events).toStrictEqual([output]);

    const before = t.drawn();
    t.tab(["t1", "t2", "t3"]);
    expect(t.term.group()).toBe(g);
    expect(g.paneIds).toStrictEqual(["t1", "t2", "t3"]);
    expect(t.drawn(), "並びが変わったら、描き直させる").toBeGreaterThan(before);

    t.tab();
    expect(t.term.group()).toBeUndefined();
    t.dispose();
    expect(t.listening()).toBe(false);
  });

  it("閉じる頼みが失敗したら伝える。返事より先に、この Window のタブが無くなったのなら伝えない", async () => {
    for (const [gone, want] of [
      [false, ["failed"]],
      [true, []],
    ] as const) {
      const t = await setup();
      t.tab(["t1"]);
      t.term.group()!.closePane("t1");
      await settle();
      if (gone) t.dispose();
      else t.fail("term.close");
      await settle();
      expect(t.kept).toStrictEqual(want);
      if (!gone) t.dispose();
    }
  });
}
