import { describe, expect, it } from "vitest";

import { setLang } from "../../i18n/index.ts";
import { fakeNative, fast, waitFor } from "../sessions/fakeNative.ts";
import { Session } from "../sessions/session.ts";
import { createTermPort } from "./termPort.ts";

// 日本語の文で確かめる（画面の言葉の既定は英語）
setLang("ja");

const settle = () => new Promise((r) => setTimeout(r, 5));

describe("createTermPort", () => {
  const cap = "workspace.create.shell";
  /** つないだマシンのターミナルへの頼みの口と、送った引数。 */
  async function connected(
    capabilities: string[],
    defaults: { startDir?: string; shell?: string } | undefined,
    refuseShell?: string,
  ) {
    const f = fakeNative({ serverIds: ["A"], capabilities, refuseShell });
    let reads = 0;
    const s = new Session(f.api, "h", fast);
    const port = createTermPort(
      s,
      defaults &&
        (async () => {
          reads++;
          return defaults;
        }),
    );
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    const params = (method: string) =>
      f.sent.filter((x) => x.msg.method === method).map((x) => x.msg.params);
    return { s, port, params, reads: () => reads };
  }

  it("term.create と term.restart には shell だけを付ける", async () => {
    const c = await connected([cap], {
      startDir: "~/work",
      shell: "/bin/fish",
    });
    await c.port.request("term.create", {
      workspaceId: "w",
      cols: 80,
      rows: 24,
    });
    await c.port.request("term.restart", { termId: "t1" });
    // シェルを始めない要求には付けない
    void c.port.request("term.close", { termId: "t1" }).catch(() => {});
    await settle();
    expect(c.params("term.create")).toStrictEqual([
      { shell: "/bin/fish", workspaceId: "w", cols: 80, rows: 24 },
    ]);
    expect(c.params("term.restart")).toStrictEqual([
      { shell: "/bin/fish", termId: "t1" },
    ]);
    expect(c.params("term.close")).toStrictEqual([{ termId: "t1" }]);
    await c.s.close();
  });

  it("書いていないシェルは空の文字列で送り、始めるたびに設定を読み直す", async () => {
    const c = await connected([cap], {});
    await c.port.request("term.create", {
      workspaceId: "w",
      cols: 80,
      rows: 24,
    });
    await c.port.request("term.restart", { termId: "t1" });
    expect(c.params("term.create")).toStrictEqual([
      { shell: "", workspaceId: "w", cols: 80, rows: 24 },
    ]);
    expect(c.reads()).toBe(2);
    await c.s.close();
  });

  it("印の無い古い kisui serve には、shell を送らず、設定も読まない", async () => {
    const c = await connected([], { shell: "/bin/fish" });
    await c.port.request("term.create", {
      workspaceId: "w",
      cols: 80,
      rows: 24,
    });
    await c.port.request("term.restart", { termId: "t1" });
    expect(c.params("term.create")).toStrictEqual([
      { workspaceId: "w", cols: 80, rows: 24 },
    ]);
    expect(c.params("term.restart")).toStrictEqual([{ termId: "t1" }]);
    expect(c.reads()).toBe(0);
    await c.s.close();
  });

  it("kisui serve がシェルを断ったら、直し方を添えた文で投げる", async () => {
    const c = await connected(
      [cap],
      { shell: "~/bin/none" },
      "/home/u/bin/none",
    );
    await expect(
      c.port.request("term.create", { workspaceId: "w", cols: 80, rows: 24 }),
    ).rejects.toSatisfy(
      (e: Error) =>
        e.message.includes("/home/u/bin/none") &&
        !e.message.includes("rpc error"),
    );
    await c.s.close();
  });

  it("フォルダを決めてペインを足すのは、受けられない古い kisui serve には送らずに断る", async () => {
    const c = await connected([cap], {});
    await expect(
      c.port.request("term.create", {
        workspaceId: "w",
        cols: 80,
        rows: 24,
        dir: "/src",
      }),
    ).rejects.toThrow();
    expect(c.params("term.create")).toStrictEqual([]);
    await c.s.close();
  });

  it("フォーカスしているペインの知らせは、受けられない古い kisui serve には送らない", async () => {
    const old = await connected([], undefined);
    const focus = { workspaceId: "w-A", pane: "t1" };
    expect(await old.port.request("pane.focus", focus)).toStrictEqual({});
    expect(old.params("pane.focus")).toStrictEqual([]);
    await old.s.close();
    const now = await connected(["pane.focus"], undefined);
    void now.port.request("pane.focus", focus).catch(() => {});
    await settle();
    expect(now.params("pane.focus")).toStrictEqual([focus]);
    await now.s.close();
  });
});
