import { describe, expect, it } from "vitest";

import { setLang } from "../../i18n/index.ts";
import { connectedId, fakeNative, fast, waitFor } from "./fakeNative.ts";
import { ServeWorkspaces } from "./serveWorkspaces.ts";
import { Session } from "./session.ts";

// 日本語の文で確かめる（画面の言葉の既定は英語）
setLang("ja");

const settle = () => new Promise((r) => setTimeout(r, 10));

describe("ServeWorkspaces", () => {
  it("別の kisui serve（serverId が違う）へつなぎ直したら、一覧を取り直す", async () => {
    const f = fakeNative({ serverIds: ["A", "B"] });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    f.drop(connectedId(f));
    await waitFor(s, (st) => st.kind === "reconnecting");
    await waitFor(s, (st) => st.kind === "connected");
    await settle();
    expect(w.workspaces).toStrictEqual([{ id: "w-B" }]);
    await s.close();
  });

  it("状態が connected になったと伝わるときには、もう新しい一覧を読める", async () => {
    const f = fakeNative({ serverIds: ["A"] });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    const seen: string[][] = [];
    s.onState((st) => {
      if (st.kind === "connected") seen.push(w.workspaces.map((x) => x.id));
    });
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    expect(seen).toStrictEqual([["w-A"]]);
    await s.close();
  });

  it("onWorkspaces は、つながったときと workspace.changed のあとに一覧を渡す", async () => {
    const f = fakeNative({ serverIds: ["A"] });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    const seen: string[][] = [];
    w.onWorkspaces((ws) => seen.push(ws.map((x) => x.id)));
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    await new Promise((r) => setTimeout(r, 10));
    // hello の一覧と、フォーカスを尋ねた workspace.list の一覧
    expect(seen).toStrictEqual([["w-A"], ["w-A"]]);
    f.emit(connectedId(f), {
      jsonrpc: "2.0",
      method: "workspace.changed",
      params: { removed: ["w-A"] },
    });
    await new Promise((r) => setTimeout(r, 10));
    expect(seen).toStrictEqual([["w-A"], ["w-A"], []]);
    await s.close();
  });

  it("つながると workspace.list で shj のフォーカスを知り、フォーカス先が消えたら null にする", async () => {
    const f = fakeNative({ serverIds: ["A"], focus: "w-A" });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    const seen: (string | null)[] = [];
    w.onFocus((id) => seen.push(id));
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    await new Promise((r) => setTimeout(r, 10));
    expect(w.focus).toBe("w-A");
    f.emit(connectedId(f), {
      jsonrpc: "2.0",
      method: "workspace.changed",
      params: { removed: ["w-A"] },
    });
    await new Promise((r) => setTimeout(r, 10));
    expect(seen).toStrictEqual(["w-A", null]);
    await s.close();
  });

  it("workspace.list の返事より先に届いた知らせと、待つ間に移したフォーカスを、古い返事で消さない", async () => {
    let done!: () => void;
    const f = fakeNative({
      serverIds: ["A"],
      focus: "w-A",
      listWait: new Promise((r) => (done = r)),
    });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    f.emit(connectedId(f), {
      jsonrpc: "2.0",
      method: "workspace.changed",
      params: { added: [{ id: "new" }], removed: ["w-A"] },
    });
    await w.focusWorkspace("new");
    done();
    await new Promise((r) => setTimeout(r, 10));
    expect(w.workspaces.map((x) => x.id)).toStrictEqual(["new"]);
    expect(w.focus).toBe("new");
    expect(w.focusKnown).toBe(true);
    await s.close();
  });

  it("kisui serve が workspaces.json から戻して起動し、フォーカスが無くても、尋ね終えたら focusKnown になり、onFocus に null を知らせる", async () => {
    const f = fakeNative({ serverIds: ["A"], focus: null });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    const seen: (string | null)[] = [];
    w.onFocus((id) => seen.push(id));
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    await new Promise((r) => setTimeout(r, 10));
    expect(w.focus).toBeNull();
    expect(w.focusKnown).toBe(true);
    expect(seen).toStrictEqual([null]);
    await s.close();
  });

  it("workspace.list が失敗しても、接続が切れていなければ、尋ね終えたことにして onFocus に知らせる", async () => {
    const f = fakeNative({ serverIds: ["A"], listFails: true });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    const seen: (string | null)[] = [];
    w.onFocus((id) => seen.push(id));
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    await new Promise((r) => setTimeout(r, 10));
    expect(w.focus).toBeNull();
    expect(w.focusKnown).toBe(true);
    expect(seen).toStrictEqual([null]);
    await s.close();
  });

  it("focusWorkspace は workspace.focus を送り、受け付けられたらフォーカスを移す", async () => {
    const f = fakeNative({ serverIds: ["A"] });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    await new Promise((r) => setTimeout(r, 10));
    expect(w.focus).toBeNull();
    await w.focusWorkspace("w-A");
    await new Promise((r) => setTimeout(r, 10));
    const sentFocus = f.sent.filter((x) => x.msg.method === "workspace.focus");
    expect(sentFocus.at(-1)!.msg.params).toStrictEqual({ id: "w-A" });
    expect(w.focus).toBe("w-A");

    await expect(w.focusWorkspace("nope")).rejects.toThrow(/no such workspace/);
    expect(w.focus, "断られたらフォーカスは変えない").toBe("w-A");
    await s.close();
  });

  it("つながっていないときの focusWorkspace は投げる", async () => {
    const f = fakeNative({ serverIds: ["A"] });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    await expect(w.focusWorkspace("w-A")).rejects.toThrow(/つながっていません/);
  });

  it("syncGws は gws.set で知らせ、同じ接続に同じ中身は送らず、つなぎ直したら送り直す（#502）", async () => {
    const f = fakeNative({ serverIds: ["A", "A"], capabilities: ["gws.set"] });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    const tabs = [{ workspaceId: "w-A", id: "gaaaaaaaaaa", name: "ws1" }];
    const sets = () =>
      f.sent.filter((x) => x.msg.method === "gws.set").map((x) => x.msg.params);
    w.syncGws(tabs);
    w.syncGws([...tabs]);
    await settle();
    expect(sets()).toStrictEqual([{ tabs }]);
    const renamed = [{ ...tabs[0], name: "review" }];
    w.syncGws(renamed);
    await settle();
    expect(sets()).toStrictEqual([{ tabs }, { tabs: renamed }]);
    f.drop(connectedId(f));
    await waitFor(s, (st) => st.kind === "reconnecting");
    await waitFor(s, (st) => st.kind === "connected");
    w.syncGws(renamed);
    await settle();
    expect(sets()).toStrictEqual([
      { tabs },
      { tabs: renamed },
      { tabs: renamed },
    ]);
    await s.close();
  });

  it("gws.set の印の無い古い serve には、syncGws は何も送らない（#502）", async () => {
    const f = fakeNative({ serverIds: ["A"] });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    w.syncGws([{ workspaceId: "w-A", id: "gaaaaaaaaaa", name: "ws1" }]);
    await settle();
    expect(f.sent.filter((x) => x.msg.method === "gws.set").length).toBe(0);
    await s.close();
  });
});

describe("createWorkspace：マシンのターミナルの始め方（始めるフォルダとシェル）", () => {
  const cap = "workspace.create.shell";
  /** つないだマシンのワークスペースと、ワークスペースを作る要求で送った引数。 */
  async function connected(
    capabilities: string[],
    defaults: { startDir?: string; shell?: string } | undefined,
    refuseShell?: string,
  ) {
    const f = fakeNative({ serverIds: ["A"], capabilities, refuseShell });
    let reads = 0;
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(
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
    return { s, w, params, reads: () => reads };
  }

  it("workspace.create に、設定の startDir と shell を付ける", async () => {
    const c = await connected([cap], {
      startDir: "~/work",
      shell: "/bin/fish",
    });
    await c.w.createWorkspace();
    expect(c.params("workspace.create")).toStrictEqual([
      { startDir: "~/work", shell: "/bin/fish" },
    ]);
    await c.s.close();
  });

  it("フォルダを明示したら dir も送り、startDir はそのまま付ける（serve は dir を先に使う）", async () => {
    const c = await connected([cap, "workspace.create.command"], {
      startDir: "~/work",
      shell: "/bin/fish",
    });
    await c.w.createWorkspace("/src");
    await c.w.createWorkspace("/src", { argv: ["/bin/ls"], name: "ls" });
    expect(c.params("workspace.create")).toStrictEqual([
      { startDir: "~/work", shell: "/bin/fish", dir: "/src" },
      {
        startDir: "~/work",
        shell: "/bin/fish",
        dir: "/src",
        argv: ["/bin/ls"],
        name: "ls",
      },
    ]);
    await c.s.close();
  });

  it("書いていない項目は空の文字列で送る（serve が、前に渡したシェルを覚えたままにしない）", async () => {
    const c = await connected([cap], {});
    await c.w.createWorkspace();
    expect(c.params("workspace.create")).toStrictEqual([
      { startDir: "", shell: "" },
    ]);
    await c.s.close();
  });

  it("要求のたびに設定を読み直す（設定を変えた次のターミナルから効く）", async () => {
    const c = await connected([cap], { shell: "/bin/fish" });
    await c.w.createWorkspace();
    await c.w.createWorkspace();
    expect(c.reads()).toBe(2);
    await c.s.close();
  });

  it("印の無い古い kisui serve には、startDir も shell も送らず、設定も読まない", async () => {
    const c = await connected(["workspace.create.command"], {
      startDir: "~/work",
      shell: "/bin/fish",
    });
    await c.w.createWorkspace();
    await c.w.createWorkspace("/src", { argv: ["/bin/ls"], name: "ls" });
    expect(c.params("workspace.create")).toStrictEqual([
      {},
      { dir: "/src", argv: ["/bin/ls"], name: "ls" },
    ]);
    expect(c.reads()).toBe(0);
    await c.s.close();
  });

  it("設定を受け取っていない Session は、印があっても何も付けない", async () => {
    const c = await connected([cap], undefined);
    await c.w.createWorkspace();
    expect(c.params("workspace.create")).toStrictEqual([{}]);
    await c.s.close();
  });

  it("kisui serve がシェルを断ったら、直し方を添えた文で投げる", async () => {
    const c = await connected(
      [cap],
      { shell: "~/bin/none" },
      "/home/u/bin/none",
    );
    await expect(c.w.createWorkspace()).rejects.toThrow(/\/home\/u\/bin\/none/);
    await expect(c.w.createWorkspace()).rejects.toSatisfy(
      (e: Error) => !e.message.includes("rpc error"),
    );
    await c.s.close();
  });
});
