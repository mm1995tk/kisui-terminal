import assert from "node:assert/strict";
import { describe, it } from "node:test";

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
    assert.deepEqual(w.workspaces, [{ id: "w-B" }]);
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
    assert.deepEqual(seen, [["w-A"]]);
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
    assert.deepEqual(seen, [["w-A"], ["w-A"]]);
    f.emit(connectedId(f), {
      jsonrpc: "2.0",
      method: "workspace.changed",
      params: { removed: ["w-A"] },
    });
    await new Promise((r) => setTimeout(r, 10));
    assert.deepEqual(seen, [["w-A"], ["w-A"], []]);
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
    assert.equal(w.focus, "w-A");
    f.emit(connectedId(f), {
      jsonrpc: "2.0",
      method: "workspace.changed",
      params: { removed: ["w-A"] },
    });
    await new Promise((r) => setTimeout(r, 10));
    assert.deepEqual(seen, ["w-A", null]);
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
    assert.deepEqual(
      w.workspaces.map((x) => x.id),
      ["new"],
    );
    assert.equal(w.focus, "new");
    assert.equal(w.focusKnown, true);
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
    assert.equal(w.focus, null);
    assert.equal(w.focusKnown, true);
    assert.deepEqual(seen, [null]);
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
    assert.equal(w.focus, null);
    assert.equal(w.focusKnown, true);
    assert.deepEqual(seen, [null]);
    await s.close();
  });

  it("focusWorkspace は workspace.focus を送り、受け付けられたらフォーカスを移す", async () => {
    const f = fakeNative({ serverIds: ["A"] });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    await new Promise((r) => setTimeout(r, 10));
    assert.equal(w.focus, null);
    await w.focusWorkspace("w-A");
    await new Promise((r) => setTimeout(r, 10));
    const sentFocus = f.sent.filter((x) => x.msg.method === "workspace.focus");
    assert.deepEqual(sentFocus.at(-1)!.msg.params, { id: "w-A" });
    assert.equal(w.focus, "w-A");

    await assert.rejects(w.focusWorkspace("nope"), /no such workspace/);
    assert.equal(w.focus, "w-A", "断られたらフォーカスは変えない");
    await s.close();
  });

  it("つながっていないときの focusWorkspace は投げる", async () => {
    const f = fakeNative({ serverIds: ["A"] });
    const s = new Session(f.api, "h", fast);
    const w = new ServeWorkspaces(s);
    await assert.rejects(w.focusWorkspace("w-A"), /つながっていません/);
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
    assert.deepEqual(sets(), [{ tabs }]);
    const renamed = [{ ...tabs[0], name: "review" }];
    w.syncGws(renamed);
    await settle();
    assert.deepEqual(sets(), [{ tabs }, { tabs: renamed }]);
    f.drop(connectedId(f));
    await waitFor(s, (st) => st.kind === "reconnecting");
    await waitFor(s, (st) => st.kind === "connected");
    w.syncGws(renamed);
    await settle();
    assert.deepEqual(sets(), [{ tabs }, { tabs: renamed }, { tabs: renamed }]);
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
    assert.equal(f.sent.filter((x) => x.msg.method === "gws.set").length, 0);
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
    assert.deepEqual(c.params("workspace.create"), [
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
    assert.deepEqual(c.params("workspace.create"), [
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
    assert.deepEqual(c.params("workspace.create"), [
      { startDir: "", shell: "" },
    ]);
    await c.s.close();
  });

  it("要求のたびに設定を読み直す（設定を変えた次のターミナルから効く）", async () => {
    const c = await connected([cap], { shell: "/bin/fish" });
    await c.w.createWorkspace();
    await c.w.createWorkspace();
    assert.equal(c.reads(), 2);
    await c.s.close();
  });

  it("印の無い古い kisui serve には、startDir も shell も送らず、設定も読まない", async () => {
    const c = await connected(["workspace.create.command"], {
      startDir: "~/work",
      shell: "/bin/fish",
    });
    await c.w.createWorkspace();
    await c.w.createWorkspace("/src", { argv: ["/bin/ls"], name: "ls" });
    assert.deepEqual(c.params("workspace.create"), [
      {},
      { dir: "/src", argv: ["/bin/ls"], name: "ls" },
    ]);
    assert.equal(c.reads(), 0);
    await c.s.close();
  });

  it("設定を受け取っていない Session は、印があっても何も付けない", async () => {
    const c = await connected([cap], undefined);
    await c.w.createWorkspace();
    assert.deepEqual(c.params("workspace.create"), [{}]);
    await c.s.close();
  });

  it("kisui serve がシェルを断ったら、直し方を添えた文で投げる", async () => {
    const c = await connected(
      [cap],
      { shell: "~/bin/none" },
      "/home/u/bin/none",
    );
    await assert.rejects(c.w.createWorkspace(), /\/home\/u\/bin\/none/);
    await assert.rejects(
      c.w.createWorkspace(),
      (e: Error) => !e.message.includes("rpc error"),
    );
    await c.s.close();
  });
});
