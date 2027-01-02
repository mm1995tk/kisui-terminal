// `kisui proxy panel・close・stop・hold`（#517）：Pane の中のコマンドが Window に頼む、Tab をプロキシに通す操作（proxy.*）。
// commands/window_run.ts の受け持ちの表を作る。行うことはキー操作の Command（proxy.panel・proxy.close・proxy.stop・proxy.hold）と
// 同じで、違いは、相手の Tab を引数（`kisui tab` と同じ id か名前）で指すこと（Terminal tab は、その中の通しているペインか、最後に使った
// ペインが相手。controller.ts の subjectOf）と、hold を入れるかやめるかを引数で決めること。
// キーを動かす（パネルに向ける・ターミナルに戻す）のは、指した Tab が今出している Tab のときだけ（controller.ts の *Of）。
// 画面にも Tauri にも触らない。
//
// 届く範囲：どれも remote を書かず、手元の PC の Pane の頼みだけを受ける。プロキシに通すと、その Tab の通信（Browser tab なら
// 手元の PC の webview の通信）を記録し、要求を止めて書き換えられる。リモートの Machine の Pane に、手元の PC の Tab の通信の
// 行き先を変えさせない。
import { untrack, type Accessor } from "solid-js";

import { T } from "../../i18n/index.ts";
import {
  argFlag,
  argString,
  WindowCommandError,
  type WindowCommandTable,
} from "../commands/window_run.ts";
import type { Problem } from "../problem.ts";
import type { GwsState } from "../workspaces/model.ts";
import type { Row } from "../workspaces/rows.ts";
import {
  findTabs,
  tabEntries,
  type TabEntry,
} from "../workspaces/tabs/reachable_tabs.ts";
import type { Proxy, ProxyFail, ProxySubject } from "./controller.ts";

/** `kisui proxy` の答え（app/cli/proxywin.go の proxyState と同じ形）。 */
export interface ProxyStateInfo {
  /** 指した Tab の id */
  id: string;
  /** プロキシに通しているか */
  on: boolean;
  /** 要求を行き先に送る前に止めているか */
  holding: boolean;
}

/** `kisui proxy` の受け持ちの表を作る。 */
export function createProxyCommands(deps: {
  proxy: Pick<
    Proxy,
    | "subjectOf"
    | "openPanelOf"
    | "closePanelOf"
    | "stopOf"
    | "holdOf"
    | "stateOf"
  >;
  gws: Accessor<GwsState>;
  /** Sidebar の行（workspaces/controller.ts の rows） */
  rows: Accessor<readonly Row[]>;
}): WindowCommandTable {
  /** 引数 tab が指す Tab 1 つと、それを通す相手。無い・2 つ以上に当たる・通せない Tab（Database tab）は断る。 */
  function resolve(args: Record<string, unknown>): {
    e: TabEntry;
    s: ProxySubject;
  } {
    const tab = argString(args, "tab").trim();
    const found = findTabs(
      tabEntries(untrack(deps.gws), untrack(deps.rows)),
      tab,
    );
    if (found.length > 1)
      throw new WindowCommandError(
        T("tabCli.err.ambiguous", {
          tab,
          count: found.length,
          ids: found.map((e) => e.id).join(", "),
        }),
      );
    const e = found[0];
    if (!e) throw new WindowCommandError(T("tabCli.err.noTab", { tab }));
    const s = deps.proxy.subjectOf(e.ref);
    if (!s)
      throw new WindowCommandError(T("proxyCli.err.kind", { tab: e.name }));
    return { e, s };
  }

  /** controller の操作 f を、できなかった理由を受け取りながら行う。できなかったら、その理由で断る。 */
  async function attempt<R>(
    f: (fail: ProxyFail) => Promise<R | undefined>,
  ): Promise<R> {
    let why: Problem | undefined;
    const ok = await f((p) => {
      why ??= p;
    });
    if (ok) return ok;
    if (!why) throw new WindowCommandError(T("proxyCli.err.busy"));
    // 見出しが「プロキシを使えない」だけのものは、理由だけを出す
    throw new WindowCommandError(
      why.title === T("cannot.proxy.title")
        ? why.error
        : `${why.title}: ${why.error}`,
    );
  }

  /**
   * 止めた要求が残っていれば断る（`close` と `hold --off` は、止めていた要求をそのまま行き先に流す。人がパネルで書き換え・捨てる
   * つもりで止めていた要求を、CLI が流さないように。止めた要求は、人がパネルで流す・捨てる）。
   */
  function needNoHeld(e: TabEntry, s: ProxySubject) {
    const held = deps.proxy.stateOf(s)?.held ?? 0;
    if (held > 0)
      throw new WindowCommandError(
        T("proxyCli.err.held", { tab: e.name, count: held }),
      );
  }

  /** 指した Tab の今の状態（答え）。 */
  function stateOf(e: TabEntry, s: ProxySubject): ProxyStateInfo {
    const st = deps.proxy.stateOf(s);
    return { id: e.id, on: !!st, holding: st?.holding ?? false };
  }

  return {
    "proxy.panel": {
      run: async (args) => {
        const { e, s } = resolve(args);
        // 通すターミナルを足したら、足したペインの状態を返す
        return stateOf(
          e,
          await attempt((fail) => deps.proxy.openPanelOf(s, fail)),
        );
      },
    },

    "proxy.close": {
      run: (args) => {
        const { e, s } = resolve(args);
        needNoHeld(e, s);
        // 開いていなければ何もしない（キー操作と同じ）
        deps.proxy.closePanelOf(s);
        return stateOf(e, s);
      },
    },

    "proxy.stop": {
      run: async (args) => {
        const { e, s } = resolve(args);
        await attempt((fail) => deps.proxy.stopOf(s, fail));
        return stateOf(e, s);
      },
    },

    "proxy.hold": {
      run: async (args) => {
        const { e, s } = resolve(args);
        const off = argFlag(args, "off");
        if (off) needNoHeld(e, s);
        await attempt((fail) => deps.proxy.holdOf(s, !off, fail));
        return stateOf(e, s);
      },
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { createWindowRun } = await import("../commands/window_run.ts");
  const { LOCAL } = await import("../sessions/native.ts");
  const { refKey } = await import("../workspaces/model.ts");

  // Workspace 1 つに、手元の PC の Terminal tab が 2 つ（同じ名前）・Browser tab・Database tab
  const tabs: GwsState["list"][number]["tabs"] = [
    { kind: "term", target: LOCAL, ws: "w1", title: "" },
    { kind: "term", target: LOCAL, ws: "w2", title: "" },
    { kind: "browser", id: "tpage" },
    { kind: "db", id: "dbmain", target: LOCAL, connection: "main" },
  ];
  const titles = ["repo", "repo", "Docs", "main"];
  const gws = "gaaaaaaaaaa";
  const rows = [
    {
      gws,
      tabs: {
        shown: refKey(tabs[0]!),
        focused: true,
        items: tabs.map((t, i) => ({ key: refKey(t), title: titles[i] })),
      },
    },
  ] as unknown as Row[];

  /** fail は、操作ができない理由。held は、止めた要求の数 */
  function setup(opts: { fail?: string; held?: number } = {}) {
    const calls: unknown[][] = [];
    const on = new Set<string>();
    const act = (
      name: string,
      s: ProxySubject,
      fail: ProxyFail,
      ...rest: unknown[]
    ) => {
      calls.push([name, s.scope, ...rest]);
      if (opts.fail)
        fail({ title: "Cannot use the proxy here", error: opts.fail });
      return !opts.fail;
    };
    const table = createProxyCommands({
      proxy: {
        subjectOf: (ref) =>
          ref.kind === "term"
            ? ({ kind: "term", scope: `pane:t-${ref.ws}` } as ProxySubject)
            : ref.kind === "browser"
              ? ({ kind: "browser", scope: `b:${ref.id}` } as ProxySubject)
              : undefined,
        openPanelOf: async (s, fail) => {
          if (!act("panel", s, fail)) return undefined;
          on.add(s.scope);
          return s;
        },
        closePanelOf: (s) => {
          calls.push(["close", s.scope]);
          return true;
        },
        stopOf: async (s, fail) => {
          on.delete(s.scope);
          return act("stop", s, fail);
        },
        holdOf: async (s, hold, fail) => act("hold", s, fail, hold),
        stateOf: (s) =>
          on.has(s.scope)
            ? { port: 40000, holding: false, held: opts.held ?? 0 }
            : undefined,
      },
      gws: () => ({ list: [{ id: gws, name: "", num: 1, tabs }] }),
      rows: () => rows,
    });
    const w = createWindowRun([table]);
    const run = (
      command: string,
      args: Record<string, unknown>,
      from = LOCAL,
    ) => w.run(from, { id: "x", pane: "t1", tab: "w1", command, args });
    return { calls, run };
  }
  /** 断る答え。why は、理由に入っている字 */
  const refused = (why = /./) => ({ error: expect.stringMatching(why) });

  describe("kisui proxy panel・close・stop・hold（#517）", () => {
    it("id か名前で指した Tab に、キー操作と同じ操作をし、今の状態を返す", async () => {
      const { calls, run } = setup();
      expect(await run("proxy.panel", { tab: "w2" })).toStrictEqual({
        result: { id: "w2", on: true, holding: false },
      });
      expect(await run("proxy.hold", { tab: "Docs" })).toStrictEqual({
        result: { id: "tpage", on: false, holding: false },
      });
      await run("proxy.hold", { tab: "w2", off: true });
      await run("proxy.close", { tab: "w2" });
      expect(await run("proxy.stop", { tab: "w2" })).toStrictEqual({
        result: { id: "w2", on: false, holding: false },
      });
      expect(calls).toStrictEqual([
        ["panel", "pane:t-w2"],
        ["hold", "b:tpage", true],
        ["hold", "pane:t-w2", false],
        ["close", "pane:t-w2"],
        ["stop", "pane:t-w2"],
      ]);
    });

    it("無い・2 つ以上に当たる・Database tab は、何もせずに断る", async () => {
      const { calls, run } = setup();
      expect(await run("proxy.panel", { tab: "nope" })).toMatchObject(
        refused(/nope/),
      );
      expect(await run("proxy.panel", { tab: "repo" })).toMatchObject(
        refused(/w1, w2/),
      );
      expect(await run("proxy.panel", { tab: "main" })).toMatchObject(
        refused(),
      );
      expect(await run("proxy.panel", {})).toMatchObject(refused());
      expect(calls).toStrictEqual([]);
    });

    it("できなかった理由を、そのまま返す", async () => {
      const fail = "This tab is not sent through the proxy.";
      const { run } = setup({ fail });
      expect(await run("proxy.stop", { tab: "w1" })).toMatchObject({
        error: fail,
      });
    });

    it("止めた要求が残っている間の close と hold --off は、流さずに断る（hold を入れるのは通す）", async () => {
      const { calls, run } = setup({ held: 2 });
      await run("proxy.panel", { tab: "w1" });
      expect(await run("proxy.close", { tab: "w1" })).toMatchObject(
        refused(/2/),
      );
      expect(await run("proxy.hold", { tab: "w1", off: true })).toMatchObject(
        refused(),
      );
      expect(await run("proxy.hold", { tab: "w1" })).toHaveProperty("result");
      expect(calls).toStrictEqual([
        ["panel", "pane:t-w1"],
        ["hold", "pane:t-w1", true],
      ]);
    });

    it("リモートの Machine の Pane の頼みは断る", async () => {
      const { calls, run } = setup();
      for (const c of [
        "proxy.panel",
        "proxy.close",
        "proxy.stop",
        "proxy.hold",
      ])
        expect(await run(c, { tab: "w1" }, "dev-vm"), c).toMatchObject(
          refused(),
        );
      expect(calls).toStrictEqual([]);
    });
  });
}
