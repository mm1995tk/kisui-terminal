// マシンの Dialog：ssh 先のマシンを足す・名前を変える・外す・ターミナルの始め方を決める → config.local.toml に書き、つなぐ・切る。
// 書けなければ、理由を出して何も変えない。
import { describe, expect, it } from "vitest";

import { LOCAL } from "../src/features/sessions/native.ts";
import { type F, gate, onLocal, settle, start } from "./support/features.ts";

/** 「ローカル」につながっていて、ssh の設定に host1 がある */
const begin = (capabilities: string[] = []) =>
  start({
    serves: {
      ...onLocal(["a"], { capabilities }),
      host1: { ids: ["r"], focus: "r", capabilities },
    },
  });

/** 足す Dialog で host1 を足す */
async function add(f: F, name = "") {
  f.sessions.openAdd();
  f.sessions.submitAdd("host1", name);
  await settle();
}

/** host1 が、足されていない（つながってもいない） */
function notAdded({ f, machines }: Awaited<ReturnType<typeof begin>>) {
  expect(machines).toStrictEqual([]);
  expect(f.sessions.targets()).toStrictEqual([LOCAL]);
  expect(f.sessions.sessions().host1).toBeUndefined();
}

describe("足す・外す", () => {
  it("足すと、つながってから書き、Dialog を閉じる。外すと、消して、接続を切る。フォーカスは「ローカル」のまま", async () => {
    const x = await begin();
    const { f, machines } = x;
    expect(f.sessions.hosts()).toStrictEqual(["host1"]);
    f.sessions.openAdd();
    f.sessions.submitAdd("host1", "");
    expect(f.sessions.addPending()?.target).toBe("host1");
    await settle();
    expect(f.sessions.adding()).toBe(false);
    expect(f.sessions.addPending()).toBeNull();
    expect(f.sessions.machines().map((m) => m.target)).toStrictEqual(["host1"]);
    expect(f.sessions.targets()).toStrictEqual([LOCAL, "host1"]);
    expect(f.sessions.states().host1?.kind).toBe("connected");
    expect(machines).toStrictEqual([{ ssh: "host1", name: null, local: true }]);
    // リモートのワークスペースも並ぶ
    expect(f.workspaces.rows().length).toBe(2);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });

    f.sessions.removeFromSidebar("host1");
    await settle();
    notAdded(x);
    expect(f.workspaces.focus()).toStrictEqual({ target: LOCAL, id: "a" });
  });

  it("書いている間にやめると、書き終わったものを消し、足さない。やめたあとも、同じマシンを足せる", async () => {
    const x = await begin();
    const { f, edit } = x;
    const written = gate();
    edit.wait = written.passed;
    await add(f);
    expect(f.sessions.addPending()?.target).toBe("host1");
    expect(f.sessions.states().host1?.kind).toBe("connected");

    f.sessions.cancelAdd();
    edit.wait = undefined;
    written.open();
    await settle();
    expect(f.sessions.adding()).toBe(false);
    notAdded(x);

    await add(f);
    expect(f.sessions.adding()).toBe(false);
    expect(f.sessions.targets()).toStrictEqual([LOCAL, "host1"]);
  });

  it("足す Dialog の入力を直したら、前に足せなかった理由を消す", async () => {
    const { f } = await begin();
    f.sessions.openAdd();
    f.sessions.submitAdd("-host1", "");
    expect(f.sessions.addError()).toBe(
      "An ssh destination cannot start with - or @",
    );
    f.sessions.editAdd();
    expect(f.sessions.addError()).toBeUndefined();
    expect(f.sessions.adding()).toBe(true);
  });
});

describe("config.local.toml に書けないとき", () => {
  it("足すのは、Dialog に理由を出して切る。書けるようになれば足せる", async () => {
    const x = await begin();
    const { f, edit } = x;
    edit.fail = true;
    await add(f);
    expect(f.sessions.adding()).toBe(true);
    expect(f.sessions.addPending()).toBeNull();
    expect(f.sessions.addError()).toBe(
      "Could not write config.local.toml: /c/config.local.toml: 書けません",
    );
    notAdded(x);
    edit.fail = false;
    f.sessions.submitAdd("host1", "");
    await settle();
    expect(f.sessions.adding()).toBe(false);
    expect(f.sessions.targets()).toStrictEqual([LOCAL, "host1"]);
  });

  it("名前を変えるのは、入力欄に理由を出して、変えない", async () => {
    const { f, machines, edit } = await begin();
    await add(f);
    const rename = async (name: string) => {
      f.sessions.openRename("host1");
      f.sessions.submitRename("host1", name);
      await settle();
    };
    await rename("ホスト");
    expect(f.sessions.renaming()).toBeNull();
    expect(machines).toMatchObject([{ ssh: "host1", name: "ホスト" }]);
    expect(f.sessions.labelOf("host1")).toBe("ホスト");
    edit.fail = true;
    await rename("別");
    expect(f.sessions.renaming()).toBe("host1");
    expect(f.sessions.renameError()).toMatch(/書けません/);
    expect(f.sessions.labelOf("host1")).toBe("ホスト");
    f.sessions.closeRename();
    expect(f.sessions.renaming()).toBeNull();
  });

  it("外すのは、右下の知らせに理由を出し、一覧にも残し、接続も切らない", async () => {
    const { f, machines, edit } = await begin();
    await add(f, "ホスト");
    edit.fail = true;
    f.sessions.removeFromSidebar("host1");
    await settle();
    expect(f.focusError()?.title).toBe("Could not remove ホスト");
    expect(f.focusError()?.error).toMatch(/書けません/);
    expect(f.sessions.targets()).toStrictEqual([LOCAL, "host1"]);
    expect(f.sessions.states().host1?.kind).toBe("connected");
    expect(machines.length).toBe(1);
  });
});

// 値の形・古い kisui serve に送らないことは、部品の単体テスト（sessions/ の term_defaults.ts・serve_workspaces.ts）が確かめる
describe("ターミナルの始め方", () => {
  const CAPABILITY = ["workspace.create.shell"];

  it("リモートは [[gui.machines]] の項目に書き、次に作るターミナルから kisui serve に渡す。開き直すと今の値が入り、空にすると消す", async () => {
    const { f, serve, machines } = await begin(CAPABILITY);
    await add(f);
    /** 新しいターミナルを作って、kisui serve に渡した始め方 */
    const created = async () => {
      await f.workspaces.createWorkspace("host1");
      return serve("host1").created.at(-1);
    };
    // 何も書いていなければ、空で渡す（そのマシンの設定のまま）
    expect(await created()).toStrictEqual({ startDir: "", shell: "" });
    await f.sessions.openTermEdit("host1");
    expect(f.sessions.termEditing()).toStrictEqual({
      target: "host1",
      values: {},
    });
    // 前後の空白は除く
    f.sessions.submitTermEdit(" ~/work ", "/usr/bin/fish");
    await settle();
    expect(f.sessions.termEditing()).toBeNull();
    const values = { startDir: "~/work", shell: "/usr/bin/fish" };
    expect(machines).toMatchObject([{ ssh: "host1", ...values }]);
    expect(await created()).toStrictEqual(values);

    await f.sessions.openTermEdit("host1");
    expect(f.sessions.termEditing()?.values).toStrictEqual(values);
    // 形の違う値は書かずに、理由を出す
    for (const [dir, shell] of [
      ["work", ""],
      ["", "fish -l"],
    ] as const) {
      f.sessions.submitTermEdit(dir, shell);
      expect(f.sessions.termEditError()).toMatch(/absolute path/);
      expect(machines).toMatchObject([values]);
    }
    f.sessions.submitTermEdit("", "");
    await settle();
    expect(f.sessions.termEditing()).toBeNull();
    expect(machines).toMatchObject([{ startDir: null, shell: null }]);
  });

  it("ローカルは [server] に書く。native 側が断れば、理由を出して Dialog を閉じない。手で書き換えた設定も、次のターミナルから効く", async () => {
    const { f, serve, localConfig, edit } = await begin(CAPABILITY);
    await f.sessions.openTermEdit(LOCAL);
    edit.fail = true;
    f.sessions.submitTermEdit("", "~/bin/none");
    await settle();
    expect(f.sessions.termEditing()?.target).toBe(LOCAL);
    expect(f.sessions.termEditError()).toBe(
      "~/bin/none is not a file that can be run on this computer",
    );
    edit.fail = false;
    const values = { startDir: "~/src", shell: "/bin/zsh" };
    f.sessions.submitTermEdit(values.startDir, values.shell);
    await settle();
    expect(f.sessions.termEditing()).toBeNull();
    expect(localConfig.terminal).toStrictEqual(values);
    await f.workspaces.createWorkspace(LOCAL);
    localConfig.terminal = { shell: "/bin/bash" };
    await f.workspaces.createWorkspace(LOCAL);
    expect(serve(LOCAL).created).toStrictEqual([
      values,
      { startDir: "", shell: "/bin/bash" },
    ]);
  });
});

it("ssh の質問の Dialog に出すマシンは、その質問を出した接続の行き先のマシン（サイドバーの名前・ssh の行き先・色）", async () => {
  const { f, ask } = await begin();
  await add(f, "本番");
  // 質問の文は、つなぎ先のサーバーが決められる（別のマシンの名前も書ける）。Dialog に出すマシンは、native 側が渡した行き先で決まる
  const prompt = "(other-host) Password:";
  ask({ requestId: 1, conn: "c1", target: "host1", prompt });
  const asked = f.sessions.asks()[0]!;
  expect(asked.prompt).toBe(prompt);
  const color = f.sessions.colors().host1;
  expect(color).toBeDefined();
  expect(f.sessions.askMachine(asked.target)).toStrictEqual({
    label: "本番",
    target: "host1",
    color,
  });
});
