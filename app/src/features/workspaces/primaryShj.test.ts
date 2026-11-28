// ツリー・CHANGES の行を押したあと、キーを向けるペイン（#551：開かせた shj のペイン）を確かめる。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { Workspace } from "../../infrastructure/rpc/protocol.ts";
import type { Session } from "../sessions/session.ts";
import type { TermGroup } from "../terminal/group.ts";
import { createPrimaryShj, shjPaneOf } from "./primaryShj.ts";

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

async function settle(): Promise<void> {
  for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
}

function setup(w: Workspace) {
  const asked: unknown[] = [];
  const activated: string[] = [];
  let focused = 0;
  const ask = createPrimaryShj({
    sessions: () => ({
      local: {
        focus: "w1",
        request: async (method: string, params: unknown) => {
          asked.push([method, params]);
          return {};
        },
      } as unknown as Session,
    }),
    workspaces: () => ({ local: [w] }),
    isSwitching: () => false,
    extraShown: () => 0,
    termGroup: () =>
      ({
        activate: (id: string) => {
          activated.push(id);
          return true;
        },
      }) as unknown as TermGroup,
    focusTerminal: () => {
      focused++;
    },
    setFocusError: () => {},
  });
  const open = (path: string) =>
    ask(
      "shj.open",
      "local",
      "w1",
      path,
      (shj) => !!shj,
      "open",
      () => "failed",
    );
  return { open, asked, activated, focused: () => focused };
}

describe("shjPaneOf", () => {
  it("shj が動いているペイン。古い kisui serve は知らせないので、プライマリターミナル", () => {
    assert.equal(shjPaneOf(ws()), undefined);
    assert.equal(shjPaneOf(undefined), undefined);
    assert.equal(
      shjPaneOf(ws({ primaryShj: { socket: "/s", pid: 1, pane: "t2" } })),
      "t2",
    );
    assert.equal(shjPaneOf(ws({ primaryShj: { socket: "/s", pid: 1 } })), "t1");
  });
});

describe("askPrimaryShj", () => {
  it("通ったら、開かせた shj のペインにキーを向ける", async () => {
    const f = setup(ws({ primaryShj: { socket: "/s", pid: 1, pane: "t2" } }));
    f.open("a.go");
    await settle();
    assert.deepEqual(f.asked, [
      ["shj.open", { workspaceId: "w1", path: "a.go" }],
    ]);
    assert.deepEqual(f.activated, ["t2"]);
    assert.equal(f.focused(), 1);
  });

  it("フォーカスしているペインに shj がいなければ、送らない", async () => {
    const f = setup(ws());
    f.open("a.go");
    await settle();
    assert.deepEqual(f.asked, []);
    assert.deepEqual(f.activated, []);
  });
});
