// マシンの接続（Session）の上の、ターミナルへの頼みの口（layouts.ts が包む）。古い kisui serve との違いと、手元の設定のシェルを付けるのを、
// ここで済ませる。
import type { Requests } from "../../infrastructure/rpc/protocol.ts";
import type { Session, SessionState } from "../sessions/session.ts";
import { shellParam, TERM_DIR_CAPABILITY } from "../sessions/term_defaults.ts";
import {
  defaultsFor,
  dirRefusal,
  shellChecked,
  type ReadTermDefaults,
} from "../sessions/term_start.ts";
import type { LayoutPort } from "./layouts.ts";
import type { TermMethod } from "./program.ts";

/** 接続 s の上に、ターミナルへの頼みの口を作る。readDefaults が無ければ、手元の設定を付けない。 */
export function createTermPort(
  s: Session,
  readDefaults?: ReadTermDefaults,
): LayoutPort<SessionState> {
  /** term.create・term.restart。手元の設定のシェルを付ける（term_defaults.ts）。 */
  async function start<M extends "term.create" | "term.restart">(
    method: M,
    params: Requests[M]["params"],
  ): Promise<Requests[M]["result"]> {
    // フォルダを決めてペインを足す指定（term.create の dir。#610）は、受けられる kisui serve にだけ送る
    // （古い serve は dir を無視して、分けるペインの cwd で始めるので、送らずに断る）
    const dir =
      method === "term.create"
        ? (params as Requests["term.create"]["params"]).dir
        : undefined;
    const { client } = s.need(
      dir === undefined ? undefined : TERM_DIR_CAPABILITY,
    );
    const defaults = defaultsFor(s, readDefaults);
    try {
      return await (defaults
        ? shellChecked(
            client.request(method, {
              ...shellParam(await defaults),
              ...params,
            }),
          )
        : client.request(method, params));
    } catch (e) {
      throw (dir === undefined ? undefined : dirRefusal(e, dir, "pane")) ?? e;
    }
  }

  return {
    get state() {
      return s.state;
    },
    /** つながっていなければ何もしない（つなぎ直したら term.attach で取り直す） */
    ackTerm: (termId, seq) => s.notify("term.ack", { termId, seq }),
    async request<M extends TermMethod | "media.read">(
      method: M,
      params: Requests[M]["params"],
    ): Promise<Requests[M]["result"]> {
      // フォーカスしているペインの知らせは、受けられる kisui serve にだけ送る（古い serve は method を知らずに断る）
      if (method === "pane.focus" && s.connection && !s.has("pane.focus"))
        return {} as Requests[M]["result"];
      if (method === "term.create" || method === "term.restart")
        return start(method, params as never) as Promise<Requests[M]["result"]>;
      return s.request(method, params);
    },
  };
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { fakeNative, fast, waitFor } =
    await import("../../../tests/support/fake_native.ts");
  const { Session } = await import("../sessions/session.ts");

  /** shell を設定したマシンの、capabilities を持つ kisui serve につないで、use に口を渡す。 */
  async function connected(
    capabilities: string[],
    use: (
      port: LayoutPort<SessionState>,
      f: ReturnType<typeof fakeNative>,
    ) => Promise<void>,
    refuseShell?: string,
  ) {
    const f = fakeNative({ serverIds: ["A"], capabilities, refuseShell });
    const s = new Session(f.api, "h", fast);
    const port = createTermPort(s, async () => ({
      startDir: "~/work",
      shell: "/bin/fish",
    }));
    s.start();
    await waitFor(s, "connected");
    await use(port, f);
    await s.close();
  }
  const SHELL = "workspace.create.shell";
  const size = { workspaceId: "w", cols: 80, rows: 24 };

  it("シェルを始める term.create と term.restart にだけ、設定の shell を付ける。受けられない古い kisui serve には付けない", async () => {
    for (const [capabilities, shell] of [
      [[SHELL], { shell: "/bin/fish" }],
      [[], {}],
    ] as const)
      await connected([...capabilities], async (port, f) => {
        await port.request("term.create", size);
        await port.request("term.restart", { termId: "t1" });
        void port.request("term.close", { termId: "t1" }).catch(() => {});
        expect(f.params("term.create")).toStrictEqual([{ ...shell, ...size }]);
        expect(f.params("term.restart")).toStrictEqual([
          { ...shell, termId: "t1" },
        ]);
      });
  });

  it("kisui serve がシェルを断ったら、直し方を添えた文で投げる", () =>
    connected(
      [SHELL],
      async (port) => {
        const e: Error = await port.request("term.create", size).then(
          () => new Error("断られなかった"),
          (e) => e,
        );
        expect(e.message).toMatch(/\/bin\/none/);
        expect(e.message).not.toMatch(/rpc error/);
      },
      "/bin/none",
    ));

  it("フォルダを決めてペインを足すのは、受けられない古い kisui serve には送らずに断る", () =>
    connected([SHELL], async (port, f) => {
      await expect(
        port.request("term.create", { ...size, dir: "/src" }),
      ).rejects.toThrow();
      expect(f.params("term.create")).toStrictEqual([]);
    }));

  it("フォーカスしているペインの知らせは、受けられない古い kisui serve には送らない", async () => {
    const focus = { workspaceId: "w-A", pane: "t1" };
    await connected([], async (port, f) => {
      expect(await port.request("pane.focus", focus)).toStrictEqual({});
      expect(f.params("pane.focus")).toStrictEqual([]);
    });
    await connected(["pane.focus"], async (port, f) => {
      void port.request("pane.focus", focus).catch(() => {});
      await new Promise((r) => setTimeout(r));
      expect(f.params("pane.focus")).toStrictEqual([focus]);
    });
  });
}
