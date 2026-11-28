// フォーカスしているペインだけを出す（Cmd+Shift+Enter・shj の頼み）の決まりを確かめる（#551）。
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { describe, it } from "node:test";

import type { Workspace } from "../../infrastructure/rpc/protocol.ts";
import type { Session } from "../sessions/session.ts";
import type { TermGroup, TermGroups } from "./group.ts";

// node では solid-js がサーバー用（反応しない作り）に解決されるので、ブラウザー用に向け直す（compose.test.ts と同じ）
registerHooks({
  resolve: (specifier, context, nextResolve) =>
    nextResolve(
      specifier === "solid-js" ? "solid-js/dist/solid.js" : specifier,
      context,
    ),
});
const { createRoot, createSignal } = await import("solid-js");
const { createTerminals } = await import("./controller.ts");

async function settle(): Promise<void> {
  for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
}

const ws = (over: Partial<Workspace> = {}): Workspace => ({
  id: "w1",
  folder: "/repo",
  kind: "git",
  name: "repo",
  primary: "t1",
  terms: ["t2"],
  primaryShj: null,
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

function setup(first: Workspace) {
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
              id === "w1" ? (group as unknown as TermGroup) : undefined,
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
  it("shj が動いていなくても隠せる。キーを向けているペインは変えない", () => {
    const { terminals, group, dispose } = setup(ws());
    group.activate("t2");
    assert.equal(terminals.canZoom(), true);
    assert.equal(terminals.setZoom(), true);
    assert.equal(terminals.zoomed(), true);
    assert.equal(group.activeId, "t2");
    assert.equal(terminals.setZoom(), false);
    assert.equal(terminals.zoomed(), false);
    dispose();
  });

  it("ペインが 1 つなら何もしない", () => {
    const { terminals, dispose } = setup(ws({ terms: [] }));
    assert.equal(terminals.canZoom(), false);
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

  it("隠れているペインにキーを向けるときは、全部を戻す", () => {
    const { terminals, group, dispose } = setup(ws());
    terminals.setZoom(true);
    assert.equal(terminals.focusPane("t1"), true); // いま出しているペイン
    assert.equal(terminals.zoomed(), true);
    assert.equal(terminals.focusPane("t2"), true);
    assert.equal(terminals.zoomed(), false);
    assert.equal(group.activeId, "t2");
    dispose();
  });

  it("shj が端末のコマンドのペインを隠したら、その shj のペインにキーを向けて、そのペインだけを出す", () => {
    const { terminals, group, focused, dispose } = setup(ws());
    terminals.paneHide("local", "w1", "t2");
    assert.equal(group.activeId, "t2");
    assert.equal(terminals.zoomed(), true);
    assert.equal(focused(), 1);
    // すでに隠していても、出すペインを替えて、キーを向け直す
    terminals.paneHide("local", "w1", "t1");
    assert.equal(group.activeId, "t1");
    assert.equal(terminals.zoomed(), true);
    assert.equal(focused(), 2);
    // もう無いペインなら何もしない
    terminals.setZoom(false);
    terminals.paneHide("local", "w1", "t9");
    assert.equal(terminals.zoomed(), false);
    assert.equal(group.activeId, "t1");
    dispose();
  });

  it("古い kisui serve（ペインを知らせない）の頼みは、プライマリターミナルだけを出す", () => {
    const { terminals, group, dispose } = setup(ws());
    group.activate("t2");
    terminals.paneHide("local", "w1");
    assert.equal(group.activeId, "t1");
    assert.equal(terminals.zoomed(), true);
    dispose();
  });
});
