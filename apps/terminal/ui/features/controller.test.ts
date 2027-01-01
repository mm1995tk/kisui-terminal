// フォーカスしているペインだけを出す（Cmd+Shift+Enter）の決まり（#551）と、App のペインの隣のターミナルを確かめる。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import { T } from "../i18n/index.ts";
import { ErrorCode, RpcError } from "#desktop/infrastructure/rpc/message.ts";
import type { Workspace } from "#desktop/infrastructure/rpc/protocol.ts";
import type { Session } from "#desktop/features/sessions/session.ts";
import {
  TermGroup,
  type TermGroups,
} from "#desktop/features/serve-panes/group.ts";
import type { TermPort } from "#desktop/features/serve-panes/program.ts";
import { newTermLink } from "./link.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す（compose.test.ts と同じ）
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createRoot, createSignal } = await import("solid-js");
const { createTerminals } =
  await import("#desktop/features/serve-panes/controller.ts");

async function settle(): Promise<void> {
  for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
}

const ws = (over: Partial<Workspace> = {}): Workspace => ({
  id: "w1",
  folder: "/repo",
  kind: "git",
  name: "repo",
  terms: ["t1", "t2"],
  ...over,
});

/** キーを向けているペインだけを覚える、TermGroup の代わり。 */
function fakeGroup(ids: string[]) {
  const g = {
    activeId: ids[0] as string | undefined,
    setActive(i: number) {
      g.activeId = ids[i];
    },
    activate(id: string) {
      if (!ids.includes(id)) return false;
      g.activeId = id;
      return true;
    },
    activatePane(id: string) {
      return g.activate(id);
    },
  };
  return g;
}

function setup(first: Workspace, real?: TermGroup) {
  const group = fakeGroup(["t1", "t2"]);
  const [workspaces, setWorkspaces] = createSignal<Record<string, Workspace[]>>(
    { local: [first] },
  );
  let focused = 0;
  let dispose!: () => void;
  const terminals = createRoot((d) => {
    dispose = d;
    return createTerminals({
      sessions: () => ({ local: {} as Session }),
      workspaces,
      termGroups: new Map([
        [
          "local",
          {
            get: (id: string) =>
              id === "w1"
                ? (real ?? (group as unknown as TermGroup))
                : undefined,
          } as unknown as TermGroups,
        ],
      ]),
      focus: () => ({ target: "local", id: "w1" }),
      focusTerminal: () => {
        focused++;
      },
    });
  });
  return {
    terminals,
    group,
    setWorkspaces,
    focused: () => focused,
    dispose,
  };
}

describe("フォーカスしているペインだけを出す", () => {
  it("ほかのペインを隠しても、キーを向けているペインは変えない", () => {
    const { terminals, group, dispose } = setup(ws());
    group.activate("t2");
    assert.equal(terminals.canZoomWs("local", "w1"), true);
    assert.equal(terminals.setZoom(), true);
    assert.equal(terminals.zoomed(), true);
    assert.equal(group.activeId, "t2");
    assert.equal(terminals.setZoom(), false);
    assert.equal(terminals.zoomed(), false);
    dispose();
  });

  it("ペインが 1 つなら何もしない", () => {
    const { terminals, dispose } = setup(ws({ terms: [] }));
    assert.equal(terminals.canZoomWs("local", "w1"), false);
    assert.equal(terminals.setZoom(), false);
    assert.equal(terminals.zoomed(), false);
    dispose();
  });

  it("ターミナルでないペインも数える", () => {
    const { terminals, dispose } = setup(
      ws({
        terms: [],
        extras: [
          {
            id: "x1",
            kind: "image",
            path: "/a.png",
            mime: "image/png",
            size: 1,
          },
        ],
      }),
    );
    assert.equal(terminals.setZoom(), true);
    dispose();
  });

  it("ペインが 1 つになったら、隠している状態を忘れる（あとから足したペインは出る）", async () => {
    const { terminals, setWorkspaces, dispose } = setup(ws());
    terminals.setZoom(true);
    setWorkspaces({ local: [ws({ terms: [] })] });
    await settle();
    setWorkspaces({ local: [ws()] });
    await settle();
    assert.equal(terminals.zoomed(), false);
    dispose();
  });
});

describe("App のペインの隣のターミナル", () => {
  it("最初の頼みで下に分けて足し、次からは同じものを使う。隠すと、App のペインだけを出す", async () => {
    const calls: { method: string; params: any }[] = [];
    let next = 1;
    const port: TermPort = {
      async request(method, params) {
        calls.push({ method, params });
        return (
          method === "term.create" ? { termId: `t${++next}`, pid: 1 } : {}
        ) as never;
      },
      ackTerm() {},
    };
    const x1 = {
      id: "x1",
      kind: "app",
      app: "editor",
      path: "/a",
      mime: "",
      size: 0,
    } as const;
    const w = ws({ terms: [], extras: [x1] });
    const group = new TermGroup(
      port,
      newTermLink,
      { id: "w1", terms: ["t1"], extras: [x1] },
      () => {},
    );
    group.activateExtra("x1");
    const { terminals, dispose } = setup(w, group);
    const at = { target: "local", ws: "w1", pane: "x1" };
    const sent = (m: string) =>
      calls.filter((c) => c.method === m).map((c) => c.params);

    await terminals.appTerminal(at, "hide", ""); // まだ無いものは隠さない
    assert.equal(terminals.zoomed(), false);
    // 続けて頼んでも、足すのは 1 つ
    await Promise.all([
      terminals.appTerminal(at, "run", "make", { SOCKET: "/s" }),
      terminals.appTerminal(at, "paste", "x"),
    ]);
    assert.deepEqual(
      sent("term.create").map((p) => [p.split, p.env]),
      [[{ target: "x1", dir: "down" }, { SOCKET: "/s" }]],
    );
    assert.deepEqual(
      sent("term.input").map((p) => [p.termId, atob(p.data)]),
      [
        ["t2", "make\r"],
        ["t2", "x"],
      ],
    );
    assert.equal(group.activeId, "t2");

    group.activateExtra("x1");
    await terminals.appTerminal(at, "toggle", "");
    assert.equal(terminals.zoomed(), true);
    assert.equal(group.activeId, "x1");
    await terminals.appTerminal(at, "toggle", "");
    assert.equal(terminals.zoomed(), false);
    assert.equal(group.activeId, "t2");
    assert.equal(sent("term.create").length, 1);
    dispose();

    // Window を作り直しても、App のペインを下に分けたターミナルを、また使う
    const again = setup(
      ws({
        terms: ["t1", "t2"],
        extras: [x1],
      }),
      new TermGroup(
        port,
        newTermLink,
        {
          id: "w1",
          terms: ["t1", "t2"],
          extras: [x1],
          places: { t2: { target: "x1", dir: "down" } },
        },
        () => {},
      ),
    );
    await again.terminals.appTerminal(at, "run", "ls");
    assert.equal(sent("term.create").length, 1);
    assert.deepEqual(sent("term.input").at(-1)?.termId, "t2");
    again.dispose();
  });

  it("ターミナルの場所に出した App は、そのターミナルを下に分ける。人が前に分けたターミナルは、出すだけで、打ち込まない", async () => {
    const calls: { method: string; params: any }[] = [];
    const port: TermPort = {
      async request(method, params) {
        calls.push({ method, params });
        return (
          method === "term.create" ? { termId: "t3", pid: 1 } : {}
        ) as never;
      },
      ackTerm() {},
    };
    const x1 = {
      id: "x1",
      kind: "app",
      app: "editor",
      over: "t1",
      path: "/a",
      mime: "",
      size: 0,
    } as const;
    const group = new TermGroup(
      port,
      newTermLink,
      {
        id: "w1",
        terms: ["t1", "t2"],
        extras: [x1],
        places: { t2: { target: "t1", dir: "down" } },
      },
      () => {},
    );
    const { terminals, dispose } = setup(
      ws({
        terms: ["t1", "t2"],
        extras: [x1],
      }),
      group,
    );
    const at = { target: "local", ws: "w1", pane: "t1" };
    const sent = (m: string) =>
      calls.filter((c) => c.method === m).map((c) => c.params);

    await terminals.appTerminal(at, "show", "");
    assert.equal(group.activeId, "t2");
    assert.equal(sent("term.create").length, 0);
    await terminals.appTerminal(at, "run", "make");
    assert.deepEqual(
      sent("term.create").map((p) => p.split),
      [{ target: "t1", dir: "down" }],
    );
    assert.deepEqual(
      sent("term.input").map((p) => p.termId),
      ["t3"],
    );
    await terminals.appTerminal(at, "hide", "");
    assert.equal(terminals.zoomed(), true);
    assert.equal(group.activeId, "t1");
    dispose();
  });

  it("App が頼む cd は、シェルが前面にいるときだけ打つ。断られたら、キーを移さず、理由を持って失敗する", async () => {
    const calls: { method: string; params: any }[] = [];
    /** term.cd を断る回数 */
    let refuse = 0;
    const port: TermPort = {
      async request(method, params) {
        calls.push({ method, params });
        if (method === "term.cd" && refuse > 0) {
          refuse--;
          throw new RpcError({
            code: ErrorCode.Busy,
            message: "a program is running in the terminal: t2",
            data: { reason: "running" },
          });
        }
        return (
          method === "term.create" ? { termId: "t2", pid: 1 } : {}
        ) as never;
      },
      ackTerm() {},
    };
    const x1 = {
      id: "x1",
      kind: "app",
      app: "editor",
      path: "/a",
      mime: "",
      size: 0,
    } as const;
    const group = new TermGroup(
      port,
      newTermLink,
      { id: "w1", terms: ["t1"], extras: [x1] },
      () => {},
    );
    group.activateExtra("x1");
    const { terminals, dispose } = setup(
      ws({ terms: [], extras: [x1] }),
      group,
    );
    const at = { target: "local", ws: "w1", pane: "x1" };
    const sent = (m: string) =>
      calls.filter((c) => c.method === m).map((c) => c.params);

    // 足したばかりのシェルが、設定ファイルのコマンドを動かしている間は待つ
    refuse = 1;
    await terminals.appTerminal(at, "cd", "/a/it's");
    const cd = { termId: "t2", path: "/a/it's" };
    assert.deepEqual(sent("term.cd"), [cd, cd]);
    assert.equal(group.activeId, "t2");

    group.activateExtra("x1");
    refuse = 1;
    await assert.rejects(terminals.appTerminal(at, "cd", "/b"), {
      message: T("err.cd.running"),
    });
    assert.equal(sent("term.cd").length, 3);
    assert.equal(group.activeId, "x1");

    // 断られたあとの頼みは、続けて行う
    await terminals.appTerminal(at, "cd", "/b");
    assert.equal(group.activeId, "t2");
    assert.equal(sent("term.create").length, 1);
    assert.deepEqual(sent("term.input"), []);
    dispose();
  });
});
