import { describe, expect, it } from "vitest";

import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type {
  TermInfo,
  Workspace,
} from "#desktop/infrastructure/rpc/protocol.ts";
import {
  type RunningPane,
  TermGroup,
  TermGroups,
  type TermLayout,
} from "#desktop/features/serve-panes/group.ts";
import type { TermPort } from "#desktop/features/serve-panes/program.ts";
import {
  exitedNotice,
  newTermLink,
  type TermLink,
  type TermSink,
} from "./link.ts";

function alive(termId: string): TermInfo {
  return {
    termId,
    pid: 1,
    cwd: "/w",
    workspaceId: "w1",
    title: "",
    cols: 80,
    rows: 24,
    alive: true,
  };
}

/**
 * 返事をすぐ返す偽の shj。term.create は t10, t11, … と作る。
 * pane.focus（キーを向けているペインの知らせ）は calls に入れず、知らせたペインの id を focus に並べる。
 */
function fakePort() {
  const calls: { method: string; params: any }[] = [];
  const focus: string[] = [];
  let next = 9;
  const handlers: Record<string, (params: any) => unknown> = {
    // 欄のターミナルは全部動いている
    "term.list": () => ({
      terms: ["t1", "t2", "t3", "t10", "t11"].map(alive),
    }),
    "term.create": () => ({ termId: `t${++next}`, pid: 1, cwd: "/w" }),
    "term.attach": () => ({ seq: 0, snapshot: "", cols: 80, rows: 24 }),
    "term.input": () => ({}),
    "term.resize": () => ({}),
    "term.close": () => ({}),
    "term.restart": () => ({ pid: 2, cwd: "/w" }),
    "layout.resize": (p) => ({ ratio: p.ratio }),
    "pane.focus": () => ({}),
  };
  const port: TermPort = {
    async request(method, params) {
      if (method === "pane.focus") {
        focus.push((params as { pane: string }).pane);
        const r = handlers[method]!(params);
        if (r instanceof Error) throw r;
        return r as never;
      }
      calls.push({ method, params });
      const r = handlers[method]!(params);
      if (r instanceof Error) throw r;
      return r as never;
    },
    ackTerm() {},
  };
  return { port, calls, handlers, focus };
}

function sink(): TermSink & { text: string } {
  const s = {
    text: "",
    write(data: Uint8Array, done: () => void) {
      s.text += new TextDecoder().decode(data);
      done();
    },
    notice(t: string) {
      s.text += t;
    },
    reset() {
      s.text = "";
    },
  };
  return s;
}

const tick = async () => {
  for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
};

/** 画面の代わりに、並んだターミナルを全部 bind する。 */
function bindAll(g: TermGroup, sinks = new Map<unknown, TermSink>()) {
  for (const l of g.list) {
    if (sinks.has(l)) continue;
    const s = sink();
    sinks.set(l, s);
    (l as TermLink).bind(s);
  }
  return sinks;
}

/** ワークスペース w1 の並び：最初のターミナル first と、そのあとに足した rest。 */
const layout = (rest: string[] = [], first = "t1"): TermLayout => ({
  id: "w1",
  terms: [first, ...rest],
});
const ids = (g: TermGroup) => g.list.map((l) => l.id);
const extraId = (g: TermGroup): string | undefined => g.activeExtra?.id;
const extraIds = (g: TermGroup): string[] => g.extras.map((x) => x.id);

describe("TermGroup", () => {
  it("serve の並び（terms）のとおりに並べる。最初の active は最初のターミナル", () => {
    const f = fakePort();
    const g = new TermGroup(
      f.port,
      newTermLink,
      layout(["t2", "t3"]),
      () => {},
    );
    expect(ids(g)).toStrictEqual(["t1", "t2", "t3"]);
    expect(g.active?.id).toBe("t1");
    expect(f.calls, "作るのは serve。ここでは何も送らない").toStrictEqual([]);
  });

  it("キーを向けているペインを、serve に pane.focus で知らせる。移るたびに知らせ、同じペインは知らせ直さない", async () => {
    const f = fakePort();
    const g = new TermGroup(
      f.port,
      newTermLink,
      layout(["t2", "t3"]),
      () => {},
    );
    await tick();
    expect(
      f.focus,
      "最初にキーを向けるペイン（最初のターミナル）",
    ).toStrictEqual(["t1"]);
    g.activate("t2");
    g.activate("t2");
    await tick();
    expect(f.focus).toStrictEqual(["t1", "t2"]);
    // serve の一覧が同じペインを言っている間は、知らせ直さない
    g.update({ ...layout(["t2", "t3"]), focused: "t2" });
    await tick();
    expect(f.focus).toStrictEqual(["t1", "t2"]);
    // 返事を待つ間に続けて移ったら、返事のあとに最新の 1 つだけ送る
    let release = () => {};
    f.handlers["pane.focus"] = () =>
      new Promise((r) => (release = () => r({})));
    g.activate("t3");
    g.activate("t1");
    g.activate("t2");
    await tick();
    expect(f.focus).toStrictEqual(["t1", "t2", "t3"]);
    f.handlers["pane.focus"] = () => ({});
    release();
    await tick();
    expect(f.focus).toStrictEqual(["t1", "t2", "t3", "t2"]);
  });

  it("serve が覚えているフォーカス（Workspace.focused）があれば、そのペインから始める。ターミナルでないペインでも", async () => {
    const f = fakePort();
    const g = new TermGroup(
      f.port,
      newTermLink,
      { ...layout(["t2", "t3"]), focused: "t3" },
      () => {},
    );
    await tick();
    expect(g.activeId).toBe("t3");
    expect(f.focus, "serve が覚えているものと同じなら知らせない").toStrictEqual(
      [],
    );
    const video = {
      id: "x1",
      kind: "video" as const,
      path: "/w/a.mp4",
      mime: "video/mp4",
      size: 1,
    };
    const g2 = new TermGroup(
      f.port,
      newTermLink,
      { ...layout(["t2"]), extras: [video], focused: "x1" },
      () => {},
    );
    expect(g2.activeId).toBe("x1");
    // もう無いペインを覚えていたら、最初のターミナルから始めて、知らせ直す
    const g3 = new TermGroup(
      f.port,
      newTermLink,
      { ...layout(["t2"]), focused: "t9" },
      () => {},
    );
    await tick();
    expect(g3.activeId).toBe("t1");
    expect(f.focus).toStrictEqual(["t1"]);
  });

  it("serve の一覧のフォーカスが食い違っていたら（serve が忘れた・断られた）、知らせ直す", async () => {
    const f = fakePort();
    const g = new TermGroup(f.port, newTermLink, layout(["t2"]), () => {});
    g.activate("t2");
    await tick();
    expect(f.focus).toStrictEqual(["t1", "t2"]);
    // serve を起動し直した：一覧に focused が無い
    g.update(layout(["t2"]));
    await tick();
    expect(f.focus).toStrictEqual(["t1", "t2", "t2"]);
    // 断られても、続けては送り直さない（次の一覧で食い違っていれば、もう一度だけ送る）
    f.handlers["pane.focus"] = () => new Error("no such pane");
    g.activate("t1");
    await tick();
    expect(f.focus).toStrictEqual(["t1", "t2", "t2", "t1"]);
    g.update({ ...layout(["t2"]), focused: "t2" });
    await tick();
    expect(f.focus).toStrictEqual(["t1", "t2", "t2", "t1", "t1"]);
  });

  it("shj の一覧が変わったら合わせる。残るものは同じ TermLink のまま", () => {
    const f = fakePort();
    let changes = 0;
    const g = new TermGroup(
      f.port,
      newTermLink,
      layout(["t2"]),
      () => changes++,
    );
    const before = [...g.list];
    g.update(layout(["t2"]));
    expect(changes, "同じなら通知しない").toBe(0);
    g.update(layout(["t2", "t3"]));
    expect(ids(g)).toStrictEqual(["t1", "t2", "t3"]);
    expect(g.list[0]).toBe(before[0]);
    expect(g.list[1]).toBe(before[1]);
    expect(changes).toBe(1);

    g.setActive(2);
    g.update(layout(["t2"])); // t3 が消えた（active だった）
    expect(ids(g)).toStrictEqual(["t1", "t2"]);
    expect(g.active?.id).toBe("t2");
  });

  it("最初のターミナルが閉じても（シェルが終わった・閉じた）、残りは同じ TermLink のまま並ぶ", () => {
    const f = fakePort();
    const g = new TermGroup(
      f.port,
      newTermLink,
      layout(["t2", "t3"]),
      () => {},
    );
    const t2 = g.list[1]!;
    g.update(layout(["t3"], "t2"));
    expect(ids(g)).toStrictEqual(["t2", "t3"]);
    expect(g.list[0]).toBe(t2);
    expect(g.active?.id, "active だった欄が消えたら、同じ場所の欄へ").toBe(
      "t2",
    );
  });

  it("shj が出した欄（termId）を active にする。無ければ false", () => {
    const f = fakePort();
    const g = new TermGroup(
      f.port,
      newTermLink,
      layout(["t2", "t3"]),
      () => {},
    );
    expect(g.activate("t3")).toBe(true);
    expect(g.active?.id).toBe("t3");
    expect(g.activate("t9")).toBe(false);
    expect(g.active?.id).toBe("t3");
  });

  it("ターミナルでない欄（動画）を、ターミナルの後ろに並べる。変わらなければ同じ物のまま残す", () => {
    const f = fakePort();
    let changed = 0;
    const x1 = {
      id: "x1",
      kind: "video",
      path: "/v/a.mp4",
      mime: "video/mp4",
      size: 5,
    } as const;
    const g = new TermGroup(
      f.port,
      newTermLink,
      { ...layout(["t2"]), extras: [x1] },
      () => changed++,
    );
    expect(g.extras.map((x) => x.id)).toStrictEqual(["x1"]);
    expect(extraId(g)).toBeUndefined();
    // workspace.changed が同じ欄を届け直しても、作り直さない（動画を取り直さない）
    const kept = g.extras[0];
    g.update({ ...layout(["t2"]), extras: [{ ...x1 }] });
    expect(g.extras[0]).toBe(kept);
    expect(changed).toBe(0);
    expect(g.activateExtra("x1")).toBe(true);
    expect(extraId(g)).toBe("x1");
    expect(g.activateExtra("x9")).toBe(false);
    // ターミナルを押すと、欄からキーが戻る。今のターミナルを押し直しても戻る
    g.setActive(1);
    expect(extraId(g)).toBeUndefined();
    // 欄が一覧から消えたら外す
    g.activateExtra("x1");
    g.update(layout(["t2"]));
    expect(extraIds(g)).toStrictEqual([]);
    expect(extraId(g)).toBeUndefined();
  });

  it("最後のターミナルが無くなると、残った欄にキーを向ける。最後の欄は、タブが一覧から消えるまで出しておく", () => {
    const f = fakePort();
    f.handlers["extra.close"] = () => ({});
    const extra = (id: string) => ({
      id,
      kind: "image" as const,
      path: `/${id}.png`,
      mime: "image/png",
      size: 1,
    });
    const extras = [extra("x1"), extra("x2")];
    const g = new TermGroup(
      f.port,
      newTermLink,
      { id: "w1", terms: ["t1"], extras },
      () => {},
    );
    expect(g.activeId).toBe("t1");
    g.update({ id: "w1", terms: [], extras });
    expect(g.activeId).toBe("x1");
    expect(g.active).toBeUndefined();
    expect(g.closeActive()).toBe(true);
    expect([g.paneIds, g.activeId]).toStrictEqual([["x2"], "x2"]);
    expect(g.closeActive()).toBe(true);
    expect([g.paneIds, g.activeId]).toStrictEqual([["x2"], "x2"]);
    expect(f.calls.map((c) => [c.method, c.params.id])).toStrictEqual([
      ["extra.close", "x1"],
      ["extra.close", "x2"],
    ]);
    // 起動し直したあとなど、はじめからターミナルが無いタブ
    const bare = new TermGroup(
      f.port,
      newTermLink,
      { id: "w1", terms: [], extras, focused: "x2" },
      () => {},
    );
    expect(bare.activeId).toBe("x2");
  });

  it("欄を閉じると extra.close を送り、一覧から消えるまで並べ直さない。Cmd+W も欄を閉じる", () => {
    const f = fakePort();
    f.handlers["extra.close"] = () => ({});
    const x1 = {
      id: "x1",
      kind: "video",
      path: "/v/a.mp4",
      mime: "video/mp4",
      size: 5,
    } as const;
    const g = new TermGroup(
      f.port,
      newTermLink,
      { ...layout(["t2"]), extras: [x1] },
      () => {},
    );
    g.activateExtra("x1");
    expect(g.closeActive()).toBe(true);
    expect(f.calls.at(-1)).toStrictEqual({
      method: "extra.close",
      params: { workspaceId: "w1", id: "x1" },
    });
    expect(extraIds(g)).toStrictEqual([]);
    g.update({ ...layout(["t2"]), extras: [x1] }); // 返事の前に届いた古い一覧
    expect(extraIds(g)).toStrictEqual([]);
    g.update(layout(["t2"]));
    g.update({ ...layout(["t2"]), extras: [{ ...x1, id: "x2" }] }); // 次の動画は並ぶ
    expect(g.extras.map((x) => x.id)).toStrictEqual(["x2"]);
  });

  it("App が閉じる頼みを受けたら、こちらでは閉じない。返事が無ければ、確かめずに閉じる", () => {
    const f = fakePort();
    f.handlers["extra.close"] = () => ({});
    const x1 = {
      id: "x1",
      kind: "app",
      app: "editor",
      path: "/a",
      mime: "",
      size: 0,
    } as const;
    const g = new TermGroup(
      f.port,
      newTermLink,
      { ...layout(["t2"]), extras: [x1] },
      () => {},
    );
    let asks = 0;
    g.setCloser("x1", () => (++asks === 1 ? "asked" : "silent"));
    expect(g.closePane("x1")).toBe("asked");
    expect(extraIds(g)).toStrictEqual(["x1"]);
    expect(f.calls.length).toBe(0);
    expect(g.closePane("x1")).toBe(true);
    expect(extraIds(g)).toStrictEqual([]);
    expect(f.calls.at(-1)?.method).toBe("extra.close");
    expect(f.calls.at(-1)?.params.force).toBe(true);
  });

  it("保存していないものがあって serve が閉じるのを断ったら、App の欄を戻して伝える", async () => {
    const f = fakePort();
    f.handlers["extra.close"] = () => {
      throw new RpcError({
        code: ErrorCode.Busy,
        message: "busy",
        data: { reason: "unsaved" },
      });
    };
    const x1 = {
      id: "x1",
      kind: "app",
      app: "editor",
      path: "/a",
      mime: "",
      size: 0,
    } as const;
    // 部品がまだ関数を渡していないときも、App につながる途中で聞けないときも
    for (const closer of [undefined, () => "unready" as const]) {
      // 閉じた App にキーが向いていて、返事を待つ間にほかの欄へ移らなければ、キーも戻す
      for (const [from, to, after] of [
        ["x1", undefined, "x1"],
        ["x1", "t2", "t2"],
        ["t1", undefined, "t1"],
      ] as const) {
        const told: string[] = [];
        const g = new TermGroup(
          f.port,
          newTermLink,
          { ...layout(["t2"]), extras: [x1] },
          () => {},
          undefined,
          undefined,
          (why) => void told.push(why),
        );
        g.activatePane(from);
        g.setCloser("x1", closer);
        expect(g.closePane("x1")).toBe("asked");
        expect(extraIds(g)).toStrictEqual([]);
        expect(g.activeId).toBe("t1");
        if (to) g.activatePane(to);
        await new Promise((done) => setImmediate(done));
        expect(extraIds(g)).toStrictEqual(["x1"]);
        expect(g.activeId).toBe(after);
        const close = f.calls.filter((c) => c.method === "extra.close").at(-1);
        expect(close?.params.force).toBeUndefined();
        expect(told).toStrictEqual(["unsaved"]);
      }
    }
  });

  it("接続が切れていて閉じる頼みが届かなかったら、欄を戻して伝える。欄がもう無いなら、外したままにする", async () => {
    const f = fakePort();
    const x1 = {
      id: "x1",
      kind: "app",
      app: "editor",
      path: "/a",
      mime: "",
      size: 0,
    } as const;
    for (const [error, ids, told] of [
      [new Error("not connected"), ["x1"], ["failed"]],
      [new RpcError({ code: ErrorCode.NotFound, message: "gone" }), [], []],
    ] as const) {
      f.handlers["extra.close"] = () => {
        throw error;
      };
      const got: string[] = [];
      const now = { ...layout(["t2"]), extras: [x1] };
      const g = new TermGroup(
        f.port,
        newTermLink,
        now,
        () => {},
        undefined,
        undefined,
        (why) => void got.push(why),
      );
      g.setCloser("x1", () => "unready");
      g.activatePane("x1");
      g.closeActive();
      await new Promise((done) => setImmediate(done));
      g.update(now); // つなぎ直した
      expect(extraIds(g)).toStrictEqual(ids);
      expect(got).toStrictEqual(told);
    }
  });

  it("ターミナルの場所に出した App を続けて 2 回閉じても、返事が来るまで、そのターミナルは閉じない", async () => {
    const f = fakePort();
    let refuse = () => {};
    f.handlers["extra.close"] = () =>
      new Promise((_, no) => {
        refuse = () =>
          no(
            new RpcError({
              code: ErrorCode.Busy,
              message: "busy",
              data: { reason: "unsaved" },
            }),
          );
      });
    f.handlers["term.close"] = () => ({});
    const x1 = {
      id: "x1",
      kind: "app",
      app: "editor",
      over: "t2",
      path: "/a",
      mime: "",
      size: 0,
    } as const;
    const g = new TermGroup(
      f.port,
      newTermLink,
      { ...layout(["t2"]), extras: [x1] },
      () => {},
    );
    g.setCloser("x1", () => "unready");
    g.activate("t2");
    expect(g.closeActive()).toBe("asked");
    expect(g.closeActive()).toBe("asked");
    refuse();
    await new Promise((done) => setImmediate(done));
    expect(g.coverOf("t2")?.id).toBe("x1");
    expect(
      f.calls.map((c) => c.method).filter((m) => m.endsWith(".close")),
    ).toStrictEqual(["extra.close"]);
  });

  it("ターミナルの場所に出した App を閉じるのを断られたら、また同じ場所に出す", async () => {
    const f = fakePort();
    f.handlers["extra.close"] = () => {
      throw new RpcError({
        code: ErrorCode.Busy,
        message: "busy",
        data: { reason: "unsaved" },
      });
    };
    const x1 = {
      id: "x1",
      kind: "app",
      app: "editor",
      over: "t2",
      path: "/a",
      mime: "",
      size: 0,
    } as const;
    let told = 0;
    const g = new TermGroup(
      f.port,
      newTermLink,
      { ...layout(["t2"]), extras: [x1] },
      () => {},
      undefined,
      undefined,
      () => told++,
    );
    g.closeExtra("x1");
    expect(g.coverOf("t2")).toBeUndefined();
    await new Promise((done) => setImmediate(done));
    expect(g.coverOf("t2")?.id).toBe("x1");
    expect(extraIds(g)).toStrictEqual([]);
    expect(told).toBe(1);
  });

  it("ターミナルの場所に出す App は、並びもキーの行き先も変えない。閉じる操作は App だけを閉じ、ターミナルに戻る", async () => {
    const f = fakePort();
    f.handlers["extra.close"] = () => ({});
    f.handlers["term.close"] = () => ({});
    const x1 = {
      id: "x1",
      kind: "app",
      app: "editor",
      over: "t2",
      path: "/a",
      mime: "",
      size: 0,
    } as const;
    let changes = 0;
    const g = new TermGroup(
      f.port,
      newTermLink,
      layout(["t2"]),
      () => changes++,
    );
    g.activate("t2");
    const before = { ids: g.paneIds, tree: g.layout, changes };
    g.update({ ...layout(["t2"]), extras: [x1] });
    expect(changes).toBe(before.changes + 1);
    expect(g.paneIds).toStrictEqual(before.ids);
    expect(g.layout).toStrictEqual(before.tree);
    expect(g.activeId).toBe("t2");
    expect(g.coverOf("t2")?.id).toBe("x1");
    expect(g.coverOf("t1")).toBeUndefined();
    g.update({ ...layout(["t2"]), extras: [{ ...x1 }] }); // 同じ一覧なら、作り直さない
    expect(g.coverOf("t2")).toBe(x1);
    expect(changes).toBe(before.changes + 1);

    // App が受ければ、App が終わるまで出したまま
    let asks = 0;
    g.setCloser("x1", () => (++asks === 1 ? "asked" : "silent"));
    expect(g.closeActive()).toBe("asked");
    expect(g.coverOf("t2")?.id).toBe("x1");
    expect(g.closeActive()).toBe(true);
    expect(g.coverOf("t2")).toBeUndefined();
    expect(f.calls.at(-1)).toStrictEqual({
      method: "extra.close",
      params: { workspaceId: "w1", id: "x1", force: true },
    });
    g.update({ ...layout(["t2"]), extras: [x1] }); // 返事の前に届いた古い一覧
    expect(g.coverOf("t2")).toBeUndefined();
    g.update(layout(["t2"]));
    expect(g.paneIds).toStrictEqual(before.ids);
    expect(g.closeActive()).toBe(true); // 次は、ターミナルを閉じる
    await tick();
    expect(ids(g)).toStrictEqual(["t1"]);

    // ターミナルの無い App は出さない
    g.update({ ...layout(), extras: [x1] });
    expect(g.paneIds).toStrictEqual(["t1"]);
    expect(g.coverOf("t2")).toBeUndefined();
  });

  it("隣へ移るとき、ターミナルでない欄も木に入る。欄の数に上限は無い", async () => {
    const f = fakePort();
    const x1 = {
      id: "x1",
      kind: "video",
      path: "/v/a.mp4",
      mime: "video/mp4",
      size: 5,
    } as const;
    const g = new TermGroup(
      f.port,
      newTermLink,
      { ...layout(["t2"]), extras: [x1] },
      () => {},
    );
    g.setActive(1);
    // 木が無い（古い serve）ので自動：t1 の右に t2 と x1 が上下に並ぶ
    expect(g.move("down")).toBe(true);
    expect(extraId(g)).toBe("x1");
    expect(g.move("down")).toBe(false);
    expect(g.move("up")).toBe(true);
    expect(g.active?.id).toBe("t2");
    expect(extraId(g)).toBeUndefined();
    expect(g.move("left")).toBe(true);
    expect(g.active?.id).toBe("t1");
    for (let i = 0; i < 8; i++) expect(await g.add()).toBe(true);
    expect(g.list.length + g.extras.length).toBe(11);
  });

  it("足すと term.create（ワークスペースと分ける欄と向きを指して）で作って active にする。数に上限は無い", async () => {
    const f = fakePort();
    const g = new TermGroup(f.port, newTermLink, layout(), () => {});
    expect(await g.add("down")).toBe(true);
    expect(f.calls[0]).toStrictEqual({
      method: "term.create",
      params: {
        workspaceId: "w1",
        cols: 80,
        rows: 24,
        split: { target: "t1", dir: "down" },
      },
    });
    expect(ids(g)).toStrictEqual(["t1", "t10"]);
    expect(g.active?.id).toBe("t10");
    // workspace.changed が後から届いても、重ねて並べない
    g.update(layout(["t10"]));
    expect(ids(g)).toStrictEqual(["t1", "t10"]);
    for (let i = 0; i < 6; i++) expect(await g.add()).toBe(true);
    expect(g.list.length).toBe(8);
    // 二度目からは、今の欄（直前に足した欄）を分ける
    expect(f.calls[1]!.params.split).toStrictEqual({
      target: "t10",
      dir: "right",
    });
  });

  it("左と上にも分けられる（向きをそのまま term.create に渡す）", async () => {
    const f = fakePort();
    const g = new TermGroup(f.port, newTermLink, layout(), () => {});
    expect(await g.add("left")).toBe(true);
    expect(await g.add("up")).toBe(true);
    expect(f.calls[0]!.params.split).toStrictEqual({
      target: "t1",
      dir: "left",
    });
    expect(f.calls[1]!.params.split).toStrictEqual({
      target: "t10",
      dir: "up",
    });
  });

  it("workspace.changed が term.create の返事より先に届いても、重ねて並べない", async () => {
    const f = fakePort();
    const g = new TermGroup(f.port, newTermLink, layout(), () => {});
    f.handlers["term.create"] = () => {
      g.update(layout(["t10"])); // 通知が先
      return { termId: "t10", pid: 1, cwd: "/w" };
    };
    expect(await g.add()).toBe(true);
    expect(ids(g)).toStrictEqual(["t1", "t10"]);
    expect(g.active?.id).toBe("t10");
  });

  it("term.create が断られたら知らせて false", async () => {
    const f = fakePort();
    const errors: string[] = [];
    const g = new TermGroup(
      f.port,
      newTermLink,
      layout(),
      () => {},
      (m) => errors.push(m),
    );
    f.handlers["term.create"] = () =>
      new RpcError({ code: ErrorCode.Busy, message: "full" });
    expect(await g.add()).toBe(false);
    expect(errors.length).toBe(1);
    expect(ids(g)).toStrictEqual(["t1"]);
  });

  it("矢印で隣へ移り、端では動かない", () => {
    const f = fakePort();
    const g = new TermGroup(f.port, newTermLink, layout(["t2"]), () => {});
    expect(g.move("right")).toBe(true);
    expect(g.active?.id).toBe("t2");
    expect(g.move("right")).toBe(false);
    expect(g.move("left")).toBe(true);
    expect(g.active?.id).toBe("t1");
  });

  it("隣と場所を入れ替える：隣の id を決めて layout.swap を送る。フォーカスは今の欄のまま。隣が無ければ何も送らない", () => {
    const f = fakePort();
    const g = new TermGroup(f.port, newTermLink, layout(["t2"]), () => {});
    expect(g.swap("right")).toBe(true);
    expect(f.calls.at(-1)).toStrictEqual({
      method: "layout.swap",
      params: { workspaceId: "w1", pane: "t1", other: "t2" },
    });
    expect(g.active?.id).toBe("t1");
    // 端、または向きに欄が無いときは送らない
    const n = f.calls.length;
    expect(g.swap("left")).toBe(false);
    expect(g.swap("up")).toBe(false);
    expect(f.calls.length).toBe(n);
    // serve の木が替わっても、並びは serve の terms のまま、フォーカスも今の欄のまま
    g.update({
      ...layout(["t2"]),
      layout: {
        dir: "right",
        ratio: 0.5,
        a: { pane: "t2" },
        b: { pane: "t1" },
      },
    });
    expect(ids(g)).toStrictEqual(["t1", "t2"]);
    expect(g.active?.id).toBe("t1");
    expect(g.swap("left")).toBe(true);
    expect(f.calls.at(-1)!.params).toStrictEqual({
      workspaceId: "w1",
      pane: "t1",
      other: "t2",
    });
  });

  it("シェルが終わった欄は、serve が閉じる。こちらからは term.close を送らず、serve の一覧から消えたら外す", async () => {
    const f = fakePort();
    const g = new TermGroup(
      f.port,
      newTermLink,
      layout(["t2", "t3"]),
      () => {},
    );
    bindAll(g);
    await tick();
    g.setActive(1);
    f.calls.length = 0;
    // serve は、ターミナルを閉じてから term.exit を送る
    f.handlers["term.attach"] = () =>
      new RpcError({ code: ErrorCode.NotFound, message: "no such terminal" });
    g.handle({ method: "term.exit", params: { termId: "t2", code: 0 } });
    await tick();
    expect(ids(g), "一覧から消えるまで残す").toStrictEqual(["t1", "t2", "t3"]);
    expect(!f.calls.some((c) => c.method === "term.close")).toBeTruthy();
    g.update(layout(["t3"]));
    expect(ids(g)).toStrictEqual(["t1", "t3"]);
    expect(g.active?.id, "同じ場所の欄が active になる").toBe("t3");
  });

  it("closeActive：欄を閉じて term.close を送り、隣が active になる。同じ id の term.exit が来ても二重に閉じない", async () => {
    const f = fakePort();
    const g = new TermGroup(
      f.port,
      newTermLink,
      layout(["t2", "t3"]),
      () => {},
    );
    bindAll(g);
    await tick();
    g.setActive(1);
    f.calls.length = 0;
    expect(g.closeActive()).toBe(true);
    await tick();
    expect(ids(g)).toStrictEqual(["t1", "t3"]);
    expect(g.active?.id).toBe("t3");
    g.handle({ method: "term.exit", params: { termId: "t2", code: 0 } });
    await tick();
    expect(ids(g)).toStrictEqual(["t1", "t3"]);
    expect(
      f.calls.filter((c) => c.method === "term.close").length,
      "term.close は 1 回だけ",
    ).toBe(1);
  });

  it("closeActive：最初のターミナルも閉じられる。term.close の結果が一覧に届くまで、並べ直さない", async () => {
    const f = fakePort();
    const g = new TermGroup(f.port, newTermLink, layout(["t2"]), () => {});
    bindAll(g);
    await tick();
    f.calls.length = 0;
    expect(g.active?.id).toBe("t1");
    expect(g.closeActive()).toBe(true);
    await tick();
    expect(ids(g)).toStrictEqual(["t2"]);
    expect(g.active?.id).toBe("t2");
    expect(
      f.calls.filter((c) => c.method === "term.close").map((c) => c.params),
    ).toStrictEqual([{ termId: "t1", keepRunning: true }]);
    // term.close の結果が workspace.changed で届く前の一覧に t1 が残っていても、並べ直さない
    g.update(layout(["t2"]));
    expect(ids(g)).toStrictEqual(["t2"]);
    g.update(layout([], "t2"));
    expect(ids(g)).toStrictEqual(["t2"]);
  });

  it("closeActive：最後のターミナルを閉じると term.close を送る。欄は、serve がタブごと閉じて一覧から消えるまで出しておく", async () => {
    const f = fakePort();
    const g = new TermGroup(f.port, newTermLink, layout(), () => {});
    bindAll(g);
    await tick();
    f.calls.length = 0;
    expect(g.closeActive()).toBe(true);
    await tick();
    expect(
      f.calls.filter((c) => c.method === "term.close").map((c) => c.params),
    ).toStrictEqual([{ termId: "t1", keepRunning: true }]);
    expect(ids(g), "ターミナルの無いタブを出さない").toStrictEqual(["t1"]);
    expect(g.active?.id).toBe("t1");
  });

  it("closeActive：プログラムが動いていると serve が断ったら、欄を残して人に確かめる。閉じると決めたら、keepRunning を付けずに送り直す", async () => {
    const f = fakePort();
    let running = true;
    f.handlers["term.close"] = (p) => {
      if (running && p.keepRunning)
        throw new RpcError({
          code: ErrorCode.Busy,
          message: "busy",
          data: { reason: "running" },
        });
      return {};
    };
    const asked: RunningPane[] = [];
    const kept: string[] = [];
    const g = new TermGroup(
      f.port,
      newTermLink,
      { ...layout(["t2"]), titles: { t1: "build" } },
      () => {},
      undefined,
      undefined,
      (why) => kept.push(why),
      (p) => asked.push(p),
    );
    bindAll(g);
    await tick();
    f.calls.length = 0;
    expect(g.closeActive()).toBe(true);
    g.closeActive(); // 返事を待つ間に押しても、もう一度は送らない
    await tick();
    expect(ids(g), "聞いている間は残す").toStrictEqual(["t1", "t2"]);
    expect(asked.map((p) => p.title)).toStrictEqual(["build"]);
    asked[0].close();
    await tick();
    expect(ids(g)).toStrictEqual(["t2"]);
    expect(
      f.calls.filter((c) => c.method === "term.close").map((c) => c.params),
    ).toStrictEqual([{ termId: "t1", keepRunning: true }, { termId: "t1" }]);
    // onRunning を渡さなければ、確かめずに閉じる
    const plain = new TermGroup(f.port, newTermLink, layout(["t2"]), () => {});
    expect(plain.closeActive()).toBe(true);
    await tick();
    expect(ids(plain)).toStrictEqual(["t2"]);
    // 頼みが届かなかったら、欄を残して伝える
    running = false;
    await g.add("right", "t2");
    f.handlers["term.close"] = () => {
      throw new Error("not connected");
    };
    g.closePane("t2");
    await tick();
    expect(ids(g).includes("t2")).toBeTruthy();
    expect(kept).toStrictEqual(["failed"]);
  });

  // ペインの Dialog（リーダーの p。#457）は、今使っている欄ではなく、Dialog で選んだ欄に操作する
  it("欄を id で指して操作する：隣を調べる・active にする・分ける・入れ替える・閉じる。今使っている欄は、指した操作のほかでは動かない", async () => {
    const f = fakePort();
    const video = {
      id: "x1",
      kind: "video" as const,
      path: "/w/a.mp4",
      mime: "video/mp4",
      size: 1,
    };
    // t1 | t2 | x1 と横に並ぶ
    const tree = {
      ...layout(["t2"]),
      extras: [video],
      layout: {
        dir: "right" as const,
        ratio: 0.3,
        a: { pane: "t1" },
        b: {
          dir: "right" as const,
          ratio: 0.5,
          a: { pane: "t2" },
          b: { pane: "x1" },
        },
      },
    };
    const g = new TermGroup(f.port, newTermLink, tree, () => {});
    expect(g.active?.id).toBe("t1");
    // 隣は、指した欄から数える
    expect(g.neighborOf("right", "t2")).toStrictEqual({ from: "t2", to: "x1" });
    expect(g.neighborOf("right", "x1")).toBeUndefined();
    expect(g.active?.id).toBe("t1");
    // 入れ替え：指した欄と、その隣
    expect(g.swap("left", "x1")).toBe(true);
    expect(f.calls.at(-1)).toStrictEqual({
      method: "layout.swap",
      params: { workspaceId: "w1", pane: "x1", other: "t2" },
    });
    expect(g.active?.id).toBe("t1");
    // 分ける：指した欄を分け、新しい欄が active になる
    expect(await g.add("down", "t2")).toBe(true);
    expect(f.calls.at(-1)!.params.split).toStrictEqual({
      target: "t2",
      dir: "down",
    });
    expect(g.active?.id).toBe("t10");
    // active にする：ターミナルでも、ターミナルでない欄でも
    expect(g.activatePane("t2")).toBe(true);
    expect(g.activeId).toBe("t2");
    expect(g.activatePane("x1")).toBe(true);
    expect(g.activeId).toBe("x1");
    expect(g.activatePane("nope")).toBe(false);
    // 閉じる：どの欄も閉じられる。今使っていない欄を閉じても、今使っている欄は変わらない
    expect(g.closePane("t2")).toBe(true);
    await tick();
    expect(ids(g)).toStrictEqual(["t1", "t10"]);
    expect(g.closePane("t1")).toBe(true);
    await tick();
    expect(ids(g)).toStrictEqual(["t10"]);
    expect(g.activeId).toBe("x1");
    expect(g.closePane("x1")).toBe(true);
    expect(extraIds(g)).toStrictEqual([]);
    expect(g.closePane("nope")).toBe(false);
  });

  it("コマンド（kisui pane open）が終わって serve が残した欄は、Enter で作り直せる", async () => {
    const f = fakePort();
    const g = new TermGroup(f.port, newTermLink, layout(["t2"]), () => {});
    const sinks = bindAll(g) as Map<unknown, TermSink & { text: string }>;
    await tick();
    g.handle({ method: "term.exit", params: { termId: "t1", code: 0 } });
    await tick();
    expect(ids(g)).toStrictEqual(["t1", "t2"]);
    expect(sinks.get(g.list[0])!.text.endsWith(exitedNotice())).toBeTruthy();
    f.calls.length = 0;
    g.list[0]!.input(new TextEncoder().encode("\r"));
    await tick();
    expect(f.calls[0]!.method).toBe("term.restart");
    expect(!f.calls.some((c) => c.method === "term.close")).toBeTruthy();
  });
});

describe("TermGroups", () => {
  const ws = (id: string, first: string, rest: string[] = []): Workspace => ({
    id,
    folder: null,
    kind: null,
    name: null,
    terms: [first, ...rest],
  });

  it("ワークスペースごとに持ち、増えたら作り、消えたら忘れる。残るものは同じまま", () => {
    const f = fakePort();
    let changes = 0;
    const gs = new TermGroups(f.port, newTermLink, () => changes++);
    gs.sync([ws("a", "t1")]);
    const a = gs.get("a")!;
    expect(a.active?.id).toBe("t1");
    expect(changes).toBe(1);
    gs.sync([ws("a", "t1", ["t3"]), ws("b", "t2")]);
    expect(gs.get("a")).toBe(a);
    expect(ids(a)).toStrictEqual(["t1", "t3"]);
    expect(ids(gs.get("b")!)).toStrictEqual(["t2"]);
    gs.sync([ws("b", "t2")]);
    expect(gs.get("a")).toBeUndefined();
    expect(gs.get("b")).toBeTruthy();
  });

  it("通知は termId が合うワークスペースの欄だけが受ける", async () => {
    const f = fakePort();
    const gs = new TermGroups(f.port, newTermLink, () => {});
    gs.sync([ws("a", "t1"), ws("b", "t2")]);
    const sa = sink();
    const sb = sink();
    (gs.get("a")!.list[0] as TermLink).bind(sa);
    (gs.get("b")!.list[0] as TermLink).bind(sb);
    await tick();
    gs.handle({
      method: "term.output",
      params: { termId: "t2", seq: 2, data: btoa("hi") },
    });
    expect(sa.text).toBe("");
    expect(sb.text).toBe("hi");
  });
});

describe("欄どうしの Pane border を動かす（#18）", () => {
  const split = (terms: string[]): TermLayout => ({
    ...layout(terms),
    layout: {
      dir: "right",
      ratio: 0.5,
      a: { pane: "t1" },
      b: { pane: "t2" },
    },
  });

  it("すぐ画面に出して layout.resize を送り、返事のあとは serve の木に任せる", async () => {
    const f = fakePort();
    f.handlers["layout.resize"] = (p) => ({ ratio: p.ratio });
    let changes = 0;
    const g = new TermGroup(
      f.port,
      newTermLink,
      split(["t2"]),
      () => changes++,
    );
    expect(g.setBorder("t2", 0.3)).toBe(true);
    expect((g.layout as { ratio: number }).ratio, "送る前から出る").toBe(0.3);
    expect(changes).toBe(1);
    await tick();
    expect(f.calls.at(-1)).toStrictEqual({
      method: "layout.resize",
      params: { workspaceId: "w1", pane: "t2", ratio: 0.3 },
    });
    // serve の木が届く。重ねていた割合は外れ、serve の値が出る
    g.update({
      ...split(["t2"]),
      layout: { ...split(["t2"]).layout!, ratio: 0.3 } as never,
    });
    expect((g.layout as { ratio: number }).ratio).toBe(0.3);
  });

  it("送っている間に動かした分は、最新の 1 つだけを次に送る", async () => {
    const f = fakePort();
    const waits: (() => void)[] = [];
    f.port.request = async (method, params: any) => {
      f.calls.push({ method, params });
      if (method === "layout.resize")
        await new Promise<void>((r) => waits.push(r));
      return { ratio: params.ratio } as never;
    };
    const g = new TermGroup(f.port, newTermLink, split(["t2"]), () => {});
    g.setBorder("t2", 0.3);
    g.setBorder("t2", 0.4);
    g.setBorder("t2", 0.45);
    await tick();
    const sent = () => f.calls.filter((c) => c.method === "layout.resize");
    expect(sent().length, "返事が来るまで次は送らない").toBe(1);
    waits.shift()!();
    await tick();
    expect(sent().map((c) => c.params.ratio)).toStrictEqual([0.3, 0.45]);
    waits.shift()!();
    await tick();
  });

  it("最小の大きさを下回る位置には動かさない。Pane border が無ければ false", async () => {
    const f = fakePort();
    f.handlers["layout.resize"] = (p) => ({ ratio: p.ratio });
    const g = new TermGroup(f.port, newTermLink, split(["t2"]), () => {});
    g.setBorder("t2", 0.01); // 80 列の 2 枚：20 / 160 = 0.125
    expect((g.layout as { ratio: number }).ratio).toBe(0.125);
    expect(g.setBorder("t9", 0.5)).toBe(false);
    await tick();
  });

  it("serve が断ったら理由を出し、重ねていた割合を外す", async () => {
    const f = fakePort();
    f.handlers["layout.resize"] = () =>
      new RpcError({ code: ErrorCode.Busy, message: "too small" });
    const errors: string[] = [];
    const g = new TermGroup(
      f.port,
      newTermLink,
      split(["t2"]),
      () => {},
      (m) => errors.push(m),
    );
    g.setBorder("t2", 0.3);
    await tick();
    expect(errors.length).toBe(1);
    expect((g.layout as { ratio: number }).ratio).toBe(0.5);
  });
  describe("resizeToward（kisui pane resize）", () => {
    it("面した境界を、リサイズモードのキー 1 回分（2%）の回数分、その向きへ動かす", async () => {
      const f = fakePort();
      f.handlers["layout.resize"] = (p) => ({ ratio: p.ratio });
      const g = new TermGroup(f.port, newTermLink, split(["t2"]), () => {});
      expect(g.resizeToward("t1", "right", 5)).toBe(true);
      expect(
        Math.abs((g.layout as { ratio: number }).ratio - 0.6) < 1e-9,
      ).toBeTruthy();
      expect(g.resizeToward("t1", "left", 2)).toBe(true);
      expect(
        Math.abs((g.layout as { ratio: number }).ratio - 0.56) < 1e-9,
      ).toBeTruthy();
      await tick();
      expect(f.calls.at(-1)?.method).toBe("layout.resize");
    });

    it("端の欄は反対側の境界を動かす。その軸の境界が無ければ false", async () => {
      const f = fakePort();
      f.handlers["layout.resize"] = (p) => ({ ratio: p.ratio });
      const g = new TermGroup(f.port, newTermLink, split(["t2"]), () => {});
      expect(g.resizeToward("t2", "right", 5)).toBe(true);
      expect(
        Math.abs((g.layout as { ratio: number }).ratio - 0.6) < 1e-9,
      ).toBeTruthy();
      expect(g.resizeToward("t1", "down", 1)).toBe(false);
      await tick();
    });

    it("すでに最小の大きさなら、動かさず false", async () => {
      const f = fakePort();
      f.handlers["layout.resize"] = (p) => ({ ratio: p.ratio });
      const g = new TermGroup(f.port, newTermLink, split(["t2"]), () => {});
      g.setBorder("t2", 0.01); // 0.125 に収まる
      expect(g.resizeToward("t1", "left", 3)).toBe(false);
      await tick();
    });
  });
});

describe("欄の名前", () => {
  it("titles を持ち、変わったら onChange を呼ぶ", () => {
    const f = fakePort();
    let changes = 0;
    const g = new TermGroup(
      f.port,
      newTermLink,
      layout(["t2"]),
      () => changes++,
    );
    expect(g.titles).toStrictEqual({});
    g.update({ ...layout(["t2"]), titles: { t1: "build" } });
    expect(g.titles).toStrictEqual({ t1: "build" });
    expect(changes).toBe(1);
    g.update({ ...layout(["t2"]), titles: { t1: "build" } });
    expect(changes).toBe(1);
    g.update(layout(["t2"]));
    expect(g.titles).toStrictEqual({});
    expect(changes).toBe(2);
  });
});

describe("TermGroup：別の画面（Detached Window の画面）がタブを描いている間", () => {
  it("キーを向けているペインを serve に知らせず、serve が覚えているフォーカス（その画面が知らせたもの）に合わせる", async () => {
    const f = fakePort();
    let remote = false;
    let changes = 0;
    const g = new TermGroup(
      f.port,
      newTermLink,
      layout(["t2", "t3"]),
      () => changes++,
      () => {},
      () => remote,
    );
    await tick();
    expect(f.focus).toStrictEqual(["t1"]);

    // タブが Detached Window に移った。その画面が t3 にキーを向けた（serve の一覧に出る）
    remote = true;
    changes = 0;
    g.update({ ...layout(["t2", "t3"]), focused: "t3" });
    await tick();
    expect(g.active?.id, "serve のフォーカスに合わせる").toBe("t3");
    expect(changes > 0, "描き直しを知らせる").toBeTruthy();
    expect(f.focus, "食い違いと見て、送り直さない").toStrictEqual(["t1"]);
    // こちらでペインを移しても、知らせない（決めるのは、描いている画面）
    g.activate("t2");
    await tick();
    expect(f.focus).toStrictEqual(["t1"]);

    // タブが戻ったら、また知らせる
    remote = false;
    g.activate("t1");
    await tick();
    expect(f.focus).toStrictEqual(["t1", "t1"]);
  });

  it("TermGroups は、ワークスペースごとに、別の画面が描いているかを渡す", async () => {
    const f = fakePort();
    const remote = new Set<string>(["w1"]);
    const groups = new TermGroups(
      f.port,
      newTermLink,
      () => {},
      () => {},
      (id) => remote.has(id),
    );
    groups.sync([layout(["t2"]), { id: "w2", terms: ["t5"] }]);
    await tick();
    expect(f.focus, "w1 は別の画面が描いているので、知らせない").toStrictEqual([
      "t5",
    ]);
  });
});
