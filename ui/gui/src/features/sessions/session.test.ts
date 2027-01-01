import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type {
  AttachInfo,
  HelloResult,
} from "../../infrastructure/rpc/protocol.ts";
import type { ClosedEvent, NativeApi } from "./native.ts";
import { connectedId, fakeNative, fast, waitFor } from "./fakeNative.ts";
import { needsHandover, Session, type SessionState } from "./session.ts";
import { setLang } from "../../i18n/index.ts";

// 日本語の文で確かめる（画面の言葉の既定は英語）
setLang("ja");

describe("Session", () => {
  it("切れたら resume を付けてつなぎ直す", async () => {
    const f = fakeNative({ serverIds: ["A", "A"] });
    const s = new Session(f.api, "h", fast);
    s.start();
    await waitFor(s, (st) => st.kind === "connected");

    const states: string[] = [];
    s.onState((st) => states.push(st.kind));
    f.drop(connectedId(f));
    await waitFor(s, (st) => st.kind === "reconnecting");
    await waitFor(s, (st) => st.kind === "connected");
    await new Promise((r) => setTimeout(r, 10));

    const hellos = f.sent.filter((x) => x.msg.method === "session.hello");
    assert.equal(hellos[0].msg.params.resume, undefined);
    assert.deepEqual(hellos[1].msg.params.resume, { serverId: "A", rev: 3 });
    assert.ok(states.includes("reconnecting"));
    await s.close();
  });

  it("serverId が違っても、つなぎ直す", async () => {
    const f = fakeNative({ serverIds: ["A", "B"] });
    const s = new Session(f.api, "h", fast);
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    f.drop(connectedId(f));
    await waitFor(s, (st) => st.kind === "reconnecting");
    await waitFor(s, (st) => st.kind === "connected");
    assert.equal(s.connection?.hello.serverId, "B");
    await s.close();
  });

  it("回数を使い切ったら failed になり、retry で数え直す", async () => {
    const f = fakeNative({ serverIds: ["fail"] });
    const s = new Session(f.api, "h", { ...fast, maxAttempts: 3 });
    s.start();
    const st = await waitFor(s, (x) => x.kind === "failed");
    assert.match((st as { message: string }).message, /refused/);
    assert.equal(f.connects, 3);
    s.retry();
    await waitFor(s, (x) => x.kind === "failed");
    assert.equal(f.connects, 6);
  });

  it("設定の誤りで kisui serve が動かなければ、つなぎ直さずに理由を出し、retry でつなぎ直す", async () => {
    const f = fakeNative({ serverIds: ["mistake", "A"] });
    const s = new Session(f.api, "h", fast);
    s.start();
    const st = await waitFor(s, (x) => x.kind === "failed");
    assert.match((st as { message: string }).message, /refused/);
    assert.equal(f.connects, 1);
    s.retry();
    await waitFor(s, (x) => x.kind === "connected");
    await s.close();
  });

  it("ping の返事が来なければ切れたとみなしてつなぎ直す", async () => {
    let silent = true;
    const f = fakeNative({
      serverIds: ["A"],
      pingReply: () => !silent,
    });
    const s = new Session(f.api, "h", {
      delays: [5],
      pingIntervalMs: 20,
      pingTimeoutMs: 20,
    });
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    await waitFor(s, (st) => st.kind === "reconnecting");
    silent = false;
    await waitFor(s, (st) => st.kind === "connected");
    assert.ok(f.connects >= 2);
    await s.close();
  });

  it("別の kisui-terminal に引き継がれたら、つなぎ直さない", async () => {
    const f = fakeNative({ serverIds: ["A", "A"] });
    const s = new Session(f.api, "h", fast);
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    const id = connectedId(f);
    f.emit(id, {
      jsonrpc: "2.0",
      method: "session.superseded",
      params: { by: { client: {}, connectedAt: "t" } },
    });
    f.drop(id);
    await waitFor(s, (st) => st.kind === "superseded");
    await new Promise((r) => setTimeout(r, 30));
    assert.equal(f.connects, 1);
  });

  it("session.superseded を受けたら、shj が閉じ損ねても閉じて、引き継いだ kisui-terminal を状態に載せる", async () => {
    const f = fakeNative({ serverIds: ["A", "A"] });
    const s = new Session(f.api, "h", fast);
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    const by = {
      client: { name: "kisui-terminal", version: "2", kind: "web" },
      connectedAt: "2026-11-01T10:00:00Z",
    };
    f.emit(connectedId(f), {
      jsonrpc: "2.0",
      method: "session.superseded",
      params: { by },
    });
    const st = await waitFor(s, (x) => x.kind === "superseded");
    assert.deepEqual(st, { kind: "superseded", by });
    assert.equal(s.connection, undefined);
    await new Promise((r) => setTimeout(r, 30));
    assert.equal(f.connects, 1, "自動では取り返さない");
  });

  it("引き継がれた後に retry すると、resume を付けてつなぎ直す", async () => {
    const f = fakeNative({ serverIds: ["A", "A"] });
    const s = new Session(f.api, "h", fast);
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    await new Promise((r) => setTimeout(r, 10));
    f.emit(connectedId(f), {
      jsonrpc: "2.0",
      method: "session.superseded",
      params: { by: { client: {}, connectedAt: "t" } },
    });
    await waitFor(s, (st) => st.kind === "superseded");
    s.retry();
    await waitFor(s, (st) => st.kind === "connected");
    assert.equal(f.connects, 2);
    const hellos = f.sent.filter((x) => x.msg.method === "session.hello");
    assert.deepEqual(hellos[1].msg.params.resume, { serverId: "A", rev: 3 });
    await s.close();
  });

  it("ping に not_owner が返ったら、引き継がれたとみなして取り返さない", async () => {
    const f = fakeNative({
      serverIds: ["A", "A"],
      pingError: () => ({ code: -32002, message: "not owner" }),
    });
    const s = new Session(f.api, "h", {
      delays: [5],
      pingIntervalMs: 20,
      pingTimeoutMs: 1000,
    });
    s.start();
    const st = await waitFor(s, (x) => x.kind === "superseded");
    assert.deepEqual(st, { kind: "superseded" });
    await new Promise((r) => setTimeout(r, 60));
    assert.equal(f.connects, 1);
  });
});

describe("待ち時間と閉じる", () => {
  it("一度もつながっていないうちは connecting のまま、retryNow で待ちを飛ばす", async () => {
    const f = fakeNative({ serverIds: ["fail", "A"] });
    const s = new Session(f.api, "h", { ...fast, delays: [60000] });
    s.start();
    const w = await waitFor(
      s,
      (st) => st.kind === "connecting" && st.retryAt !== undefined,
    );
    assert.equal((w as { attempt: number }).attempt, 2);
    s.retryNow();
    await waitFor(s, (st) => st.kind === "connected");
    assert.equal(f.connects, 2);
    await s.close();
  });

  it("待っている最中に close すると、それ以上つなぎに行かない", async () => {
    const f = fakeNative({ serverIds: ["fail"] });
    const s = new Session(f.api, "h", { ...fast, delays: [30] });
    s.start();
    await waitFor(s, (st) => st.kind === "connecting" && !!st.retryAt);
    await s.close();
    const n = f.connects;
    await new Promise((r) => setTimeout(r, 80));
    assert.equal(f.connects, n);
    assert.equal(s.state.kind, "closed");
  });
});

describe("機能の要求と知らせ", () => {
  const settle = () => new Promise((r) => setTimeout(r, 10));

  it("知らせを、受けるものに渡す。つなぎ直しても外れず、あとから足しても届く。外したら届かない", async () => {
    const f = fakeNative({ serverIds: ["A", "A"] });
    const s = new Session(f.api, "h", fast);
    const got: string[] = [];
    const emit = (id: string, method: string, n: string) =>
      f.emit(id, { jsonrpc: "2.0", method, params: { id: n } });
    const off = s.on("update.check", (n) => got.push(`first ${n.id}`));
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    s.on("update.check", (n) => got.push(`second ${n.id}`));
    s.on("mic.stop", (n) => got.push(`mic ${n.id}`));
    const before = connectedId(f);
    emit(before, "update.check", "u1");
    emit(before, "mic.stop", "m1");
    await settle();
    assert.deepEqual(got.splice(0), ["first u1", "second u1", "mic m1"]);

    f.drop(before);
    await waitFor(s, (st) => st.kind === "reconnecting");
    await waitFor(s, (st) => st.kind === "connected");
    off();
    emit(before, "update.check", "late"); // 前の接続から遅れて届いたもの
    emit(connectedId(f), "update.check", "u2");
    await settle();
    assert.deepEqual(got, ["second u2"]);
    await s.close();
  });

  it("notify は今の接続で送り、つながっていなければ何もしない", async () => {
    const f = fakeNative({ serverIds: ["A"] });
    const s = new Session(f.api, "h", fast);
    const sent = () =>
      f.sent
        .filter((x) => x.msg.method === "pane.opened")
        .map((x) => x.msg.params);
    s.notify("pane.opened", { id: "o0", error: "no" });
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    s.notify("pane.opened", { id: "o1", termId: "t9" });
    await settle();
    assert.deepEqual(sent(), [{ id: "o1", termId: "t9" }]);
    await s.close();
    s.notify("pane.opened", { id: "o2", error: "no" });
    await settle();
    assert.equal(sent().length, 1);
  });

  it("要るものを持たない古い serve には、要求を送らずに投げる", async () => {
    const f = fakeNative({ serverIds: ["A"] });
    const s = new Session(f.api, "h", fast);
    await assert.rejects(s.request("pane.run", { cmd: "list" }, "pane.run"));
    s.start();
    await waitFor(s, (st) => st.kind === "connected");
    assert.equal(s.has("pane.run"), false);
    await assert.rejects(s.request("pane.run", { cmd: "list" }, "pane.run"));
    assert.equal(f.sent.filter((x) => x.msg.method === "pane.run").length, 0);
    await s.close();
  });
});

describe("kisui が無いリモート", () => {
  it("つなぎ直さず、聞く段階で止まる。ユーザーが答えるまで何も入れない", async () => {
    const f = fakeNative({ serverIds: ["missing"] });
    const s = new Session(f.api, "h", fast);
    s.start();
    const st = await waitFor(s, (x) => x.kind === "needs-install");
    assert.equal(st.kind === "needs-install" && st.plan.version, "0.0.0");
    await new Promise((r) => setTimeout(r, 30));
    assert.equal(f.connects, 1, "つなぎ直しを繰り返さない");
    assert.deepEqual(f.installs, [], "聞く前に入れない");
    await s.close();
  });

  it("入れると答えたら入れて、つなぎ直して connected になる", async () => {
    const f = fakeNative({ serverIds: ["missing"] });
    const s = new Session(f.api, "h", fast);
    s.start();
    await waitFor(s, (x) => x.kind === "needs-install");
    const done = s.install();
    assert.equal(s.state.kind, "installing");
    await done;
    await waitFor(s, (x) => x.kind === "connected");
    assert.deepEqual(f.installs, ["h"]);
    await s.close();
  });

  it("入れるのに失敗したら、理由付きで聞く段階に戻る（つながない）", async () => {
    const f = fakeNative({
      serverIds: ["missing"],
      installFails: "SHA-256 mismatch",
    });
    const s = new Session(f.api, "h", fast);
    s.start();
    await waitFor(s, (x) => x.kind === "needs-install");
    await s.install();
    assert.ok(
      s.state.kind === "needs-install" &&
        s.state.error?.includes("SHA-256 mismatch"),
    );
    assert.equal(f.connects, 1);
    await s.close();
  });

  it("入れないと答えたら何も入れず failed。つなぎ直すと、もう一度聞く", async () => {
    const f = fakeNative({ serverIds: ["missing"] });
    const s = new Session(f.api, "h", fast);
    s.start();
    await waitFor(s, (x) => x.kind === "needs-install");
    s.declineInstall();
    assert.equal(s.state.kind, "failed");
    assert.deepEqual(f.installs, []);
    s.retry();
    await waitFor(s, (x) => x.kind === "needs-install");
    assert.deepEqual(f.installs, []);
    await s.close();
  });

  it("聞く段階以外では install() は何もしない", async () => {
    const f = fakeNative({ serverIds: ["A"] });
    const s = new Session(f.api, "h", fast);
    s.start();
    await waitFor(s, (x) => x.kind === "connected");
    await s.install();
    assert.deepEqual(f.installs, []);
    await s.close();
  });
});

describe("入れている最中に切る", () => {
  it("close() が askpass の質問を取り消す", async () => {
    const f = fakeNative({ serverIds: ["missing"], installHangs: true });
    const s = new Session(f.api, "h", fast);
    s.start();
    await waitFor(s, (x) => x.kind === "needs-install");
    void s.install();
    assert.equal(s.state.kind, "installing");
    await s.close();
    assert.deepEqual(f.cancels, f.installIds);
    assert.equal(f.cancels.length, 1);
    f.hang.forEach((h) => h());
    await new Promise((r) => setTimeout(r, 10));
    assert.equal(s.state.kind, "closed", "取り消しの失敗で状態を戻さない");
  });
});

describe("新しい版の kisui serve への切り替え（#8）", () => {
  const attach: AttachInfo = {
    executable: "/opt/kisui-2/kisui",
    version: "2",
    commit: "y",
    channel: "stable",
    env: { KISUI_SHJ_DIR: "/opt/kisui-2/shj" },
  };
  const handovers = (f: ReturnType<typeof fakeNative>) =>
    f.sent.filter((x) => x.msg.method === "server.handover");

  it("serve の版が attach と違えば、聞かずに server.handover を頼み、resume でつなぎ直す", async () => {
    const f = fakeNative({
      serverIds: ["A"],
      attach,
      capabilities: ["server.handover"],
    });
    const s = new Session(f.api, "h", fast);
    const states: SessionState[] = [];
    s.onState((st) => states.push(st));
    s.start();
    const st = await waitFor(
      s,
      (x) => x.kind === "connected" && x.hello.shj.version === "2",
    );
    assert.equal((st as { handoverError?: string }).handoverError, undefined);
    assert.deepEqual(
      handovers(f).map((x) => x.msg.params),
      [{ executable: attach.executable, env: attach.env }],
    );
    // 切り替えている間は switching が付き、古い serve では connected にならない
    assert.ok(
      states.some((x) => x.kind === "connecting" && x.switching === true),
    );
    assert.equal(states.filter((x) => x.kind === "connected").length, 1);
    const hellos = f.sent.filter((x) => x.msg.method === "session.hello");
    assert.equal(hellos.length, 2);
    assert.deepEqual(hellos[1].msg.params.resume, { serverId: "A", rev: 3 });
    await s.close();
  });

  it("切り替えが断られたら、古い serve のまま connected になり、理由を持つ", async () => {
    const f = fakeNative({
      serverIds: ["A"],
      attach,
      capabilities: ["server.handover"],
      handover: { code: -32603, message: "new serve: exec format error" },
    });
    const s = new Session(f.api, "h", fast);
    s.start();
    const st = await waitFor(s, (x) => x.kind === "connected");
    assert.equal(st.kind, "connected");
    if (st.kind !== "connected") return;
    assert.equal(st.hello.shj.version, "1");
    assert.match(st.handoverError ?? "", /exec format error/);
    // 古い serve のまま使える
    assert.deepEqual(
      await s.request("app.send", {
        workspaceId: "w-A",
        id: "a",
        messages: [],
      }),
      {},
    );
    // 切れてつなぎ直しても、もう一度は頼まない
    f.drop(connectedId(f));
    await waitFor(s, (x) => x.kind === "reconnecting");
    await waitFor(s, (x) => x.kind === "connected");
    assert.equal(handovers(f).length, 1);
    assert.equal(f.connects, 2);
    await s.close();
  });

  it("返事の前に切れたら、普通のつなぎ直しになり、もう一度は頼まない", async () => {
    const f = fakeNative({
      serverIds: ["A"],
      attach,
      capabilities: ["server.handover"],
      handover: "drop",
    });
    const s = new Session(f.api, "h", fast);
    s.start();
    const st = await waitFor(s, (x) => x.kind === "connected");
    assert.equal(st.kind === "connected" && st.handoverError, undefined);
    assert.equal(handovers(f).length, 1);
    assert.equal(f.connects, 2);
    await s.close();
  });

  it("返事が来ないまま時間切れになったら、切り替え中の表示を外して普通のつなぎ直しになる", async () => {
    const f = fakeNative({
      serverIds: ["A"],
      attach,
      capabilities: ["server.handover"],
      handover: "silent",
    });
    const s = new Session(f.api, "h", { ...fast, handoverTimeoutMs: 20 });
    const states: SessionState[] = [];
    s.onState((st) => states.push(st));
    s.start();
    const st = await waitFor(s, (x) => x.kind === "connected");
    assert.equal(st.kind === "connected" && st.hello.shj.version, "1");
    assert.equal(st.kind === "connected" && st.handoverError, undefined);
    assert.equal(handovers(f).length, 1);
    assert.equal(f.connects, 2);
    // 時間切れのあとのつなぎ直しには switching が付かない
    const after = states.filter(
      (x) =>
        (x.kind === "connecting" || x.kind === "reconnecting") &&
        /timed out/.test(x.reason ?? ""),
    );
    assert.ok(after.length > 0);
    assert.ok(
      after.every(
        (x) =>
          (x.kind === "connecting" || x.kind === "reconnecting") &&
          x.switching === undefined,
      ),
    );
    await s.close();
  });

  it("1 つ前の major の serve には、その major で通し直して切り替えを頼み、新しい serve に今の major でつなぐ（#552）", async () => {
    const f = fakeNative({
      serverIds: ["A"],
      attach,
      capabilities: ["server.handover"],
      previousMajor: true,
    });
    const s = new Session(f.api, "h", fast);
    const states: SessionState[] = [];
    s.onState((st) => states.push(st));
    s.start();
    const st = await waitFor(s, (x) => x.kind === "connected");
    assert.equal(st.kind === "connected" && st.hello.shj.version, "2");
    assert.equal(st.kind === "connected" && st.hello.protocol.major, 5);
    assert.equal(handovers(f).length, 1);
    assert.deepEqual(
      f.sent
        .filter((x) => x.msg.method === "session.hello")
        .map((x) => x.msg.params.protocol.major),
      [5, 4, 5],
    );
    // 古い serve では connected にならず、切り替えのほかは何も頼まない
    assert.equal(states.filter((x) => x.kind === "connected").length, 1);
    const old = f.sent.filter((x) => x.id === f.sent[0]!.id);
    assert.deepEqual(
      old.map((x) => x.msg.method),
      ["session.hello", "session.hello", "server.handover"],
    );
    await s.close();
  });

  it("1 つ前の major の serve を切り替えられなければ、その serve は使わず、理由を出して failed になる（#552）", async () => {
    for (const o of [
      // 切り替えを断られた
      {
        attach,
        capabilities: ["server.handover"],
        handover: { code: -32603, message: "new serve: exec format error" },
        want: /incompatible protocol[^]*exec format error/,
      },
      // 切り替えを頼めない（server.handover が無い・attach が名乗らない）
      { attach, capabilities: [], want: /incompatible protocol/ },
      { capabilities: ["server.handover"], want: /incompatible protocol/ },
    ]) {
      const { want, ...rest } = o;
      const f = fakeNative({ serverIds: ["A"], previousMajor: true, ...rest });
      const s = new Session(f.api, "h", fast);
      const states: SessionState[] = [];
      s.onState((st) => states.push(st));
      s.start();
      const st = await waitFor(s, (x) => x.kind === "failed");
      assert.match(st.kind === "failed" ? st.message : "", want);
      assert.ok(!states.some((x) => x.kind === "connected"));
      assert.equal(f.connects, 1, "つなぎ直しを繰り返さない");
      assert.equal(s.connection, undefined);
      await s.close();
    }
  });

  it("版が同じ・serve が server.handover を持たない・attach が名乗らないときは頼まない", async () => {
    for (const o of [
      {
        attach: { ...attach, version: "1", commit: "x" },
        capabilities: ["server.handover"],
      },
      { attach, capabilities: [] },
      { capabilities: ["server.handover"] },
    ]) {
      const f = fakeNative({ serverIds: ["A"], ...o });
      const s = new Session(f.api, "h", fast);
      s.start();
      await waitFor(s, (x) => x.kind === "connected");
      assert.equal(handovers(f).length, 0);
      await s.close();
    }
  });
});

describe("needsHandover", () => {
  const hello = (version: string, commit: string, caps = ["server.handover"]) =>
    ({
      shj: { version, commit, channel: "nightly" },
      capabilities: caps,
    }) as unknown as HelloResult;
  const a = (version: string, commit: string): AttachInfo => ({
    executable: "/k",
    version,
    commit,
    channel: "nightly",
  });

  it("version か commit が違えば切り替える（nightly どうしは commit で見分ける）", () => {
    assert.equal(
      needsHandover({
        hello: hello("0.2.0", "abc"),
        attach: a("0.2.0", "abc"),
      }),
      false,
    );
    assert.equal(
      needsHandover({
        hello: hello("0.2.0", "abc"),
        attach: a("0.2.0", "def"),
      }),
      true,
    );
    assert.equal(
      needsHandover({
        hello: hello("0.1.0", "abc"),
        attach: a("0.2.0", "abc"),
      }),
      true,
    );
    assert.equal(
      needsHandover({
        hello: hello("0.1.0", "abc", []),
        attach: a("0.2.0", "abc"),
      }),
      false,
    );
    assert.equal(needsHandover({ hello: hello("0.1.0", "abc") }), false);
  });
});
