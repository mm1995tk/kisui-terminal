// `kisui workspace context`（#613）と `kisui global-context`（#736）：Pane の中のコマンドの頼みを Window が受け（window_run.ts）、
// 覚えているもの（saved.ts。native 側は偽物）を読んで答え、人に聞いてから足すまで。
import { describe, expect, it } from "vitest";

import { createWindowRun } from "#desktop/features/commands/window_run.ts";
import { LOCAL } from "#desktop/features/sessions/native.ts";
import type { ContextAddAsk } from "#desktop/features/workspace_context/add_prompt.ts";
import {
  createContextCommands,
  MAX_ASKING_PER_MACHINE,
} from "#desktop/features/workspace_context/context-commands.ts";
import {
  GLOBAL,
  MAX_ITEMS,
  type ContextItem,
} from "#desktop/features/workspace_context/items.ts";
import { createSavedContext } from "#desktop/features/workspace_context/saved.ts";
import { isShownName } from "#desktop/features/workspace_context/shape.ts";
import type { GwsState } from "#desktop/features/workspaces/model.ts";
import { T } from "#desktop/i18n/index.ts";
import { dir, fakeContextOs, held, settle, url } from "./support/context_os.ts";

const SHARED = "gaaaaaaaaaa";
const LOCAL_ONLY = "gbbbbbbbbbb";
const DEV_ONLY = "gcccccccccc";

const workspace = (
  id: string,
  name: string,
  num: number,
  terms: [target: string, ws: string][],
): GwsState["list"][number] => ({
  id,
  name,
  num,
  tabs: terms.map(([target, ws]) => ({ kind: "term", target, ws, title: "" })),
});
/** 手元の PC と dev-vm の Terminal tab がある所・手元の PC だけの所・dev-vm だけの所 */
const WORKSPACES = [
  workspace(SHARED, "shared", 1, [
    [LOCAL, "wlocal"],
    ["dev-vm", "wdev"],
  ]),
  workspace(LOCAL_ONLY, "localonly", 2, [[LOCAL, "wlocal2"]]),
  workspace(DEV_ONLY, "", 3, [["dev-vm", "wdev2"]]),
];
const DESIGN = url("https://example.com/design", "設計");
const RULES = url("https://example.com/rules", "rules");
/** 足す頼みの引数と、答え・確認の Dialog に出る形 */
const NEW = { kind: "url", value: "https://example.com/new" };
const NEW_INFO = { kind: "url", title: "", url: "https://example.com/new" };

/** answer は、人の答え（無ければ答えず、待ったまま） */
function setup(
  opts: {
    answer?: boolean;
    list?: GwsState["list"];
    names?: { machine: string; tab: string };
    /** dev-vm の、CLI での名前 */
    cliName?: string;
  } = {},
) {
  const { os, saved: file } = fakeContextOs({
    [SHARED]: [DESIGN, dir("dev-vm", "~/src/app")],
    [DEV_ONLY]: [dir("dev-vm", "/srv/old")],
    [LOCAL_ONLY]: [url("https://example.com/private")],
    [GLOBAL]: [RULES],
  });
  const saved = createSavedContext({ os, setFocusError: () => {} });
  let list = opts.list ?? WORKSPACES;
  const asked: ContextAddAsk[] = [];
  const answers: ((ok: boolean) => void)[] = [];
  const table = createContextCommands({
    ...saved,
    sessions: {
      machines: () => [{ target: "dev-vm", name: opts.cliName ?? "dev" }],
    },
    gws: () => ({ list }),
    ask: (a) => {
      asked.push(a);
      let answer!: (ok: boolean) => void;
      const allowed = new Promise<boolean>((r) => (answer = r));
      answers.push(answer);
      if (opts.answer !== undefined) answer(opts.answer);
      return { allowed, cancel: () => answer(false) };
    },
    machineLabel: (t) => opts.names?.machine ?? `label of ${t}`,
    tabName: (c) =>
      opts.names?.tab ?? (c.tab === "wdev" ? "api server" : undefined),
  });
  const w = createWindowRun([table]);
  let id = 0;
  /** マシン from の Terminal tab tab の Pane が、command を頼む */
  const run = (
    from: string,
    tab: string,
    command: string,
    args: Record<string, unknown> = {},
    at = String(id++),
  ) => w.run(from, { id: at, pane: "p1", tab, command, args });
  return {
    run,
    add: (from: string, tab: string, args: Record<string, unknown>) =>
      run(from, tab, "workspace.context.add", args),
    cancel: w.cancel,
    table,
    os,
    file,
    saved,
    asked,
    answers,
    close: (gid: string) => (list = list.filter((g) => g.id !== gid)),
  };
}
const refused = (why: RegExp) => ({ error: expect.stringMatching(why) });
const DENIED = /not allow/;

describe("読む", () => {
  it("手元の PC からも、リモートの Machine からも、頼んだ Terminal tab のあるワークスペースのものを、聞かずに読む", async () => {
    const s = setup();
    for (const [from, tab] of [
      [LOCAL, "wlocal"],
      ["dev-vm", "wdev"],
    ] as const)
      expect(await s.run(from, tab, "workspace.context")).toStrictEqual({
        result: {
          workspace: { id: SHARED, name: "shared" },
          items: [
            { kind: "url", title: "設計", url: "https://example.com/design" },
            { kind: "path", title: "", machine: "dev", path: "~/src/app" },
          ],
          omitted: 0,
        },
      });
    expect(s.asked).toStrictEqual([]);
  });

  it("頼んだ Machine の Terminal tab が入っていないワークスペースのものは、読むのも足すのも断る（タブの id を名乗っても、引数で選んでも）", async () => {
    const s = setup({ answer: true });
    for (const command of ["workspace.context", "workspace.context.add"]) {
      // wlocal・wlocal2 は、手元の PC の Terminal tab の id
      for (const tab of ["wlocal", "wlocal2", "nothing", ""])
        expect(
          await s.run("dev-vm", tab, command, { ...NEW, workspace: SHARED }),
          tab,
        ).toMatchObject(refused(/in no workspace/));
      expect(await s.run("build", "wdev", command, NEW)).toMatchObject(
        refused(/in no workspace/),
      );
      expect(
        await s.run("dev-vm", "wdev2", command, {
          ...NEW,
          workspace: LOCAL_ONLY,
          tab: "wlocal2",
        }),
      ).toMatchObject({ result: { workspace: { id: DEV_ONLY, name: "ws3" } } });
    }
  });

  it("読めなければ、理由で断る", async () => {
    const s = setup();
    s.os.load = async () => {
      throw new Error("disk");
    };
    expect(await s.run(LOCAL, "wlocal", "workspace.context")).toMatchObject(
      refused(/disk/),
    );
  });

  it("足す頼みのほかに、書き込む頼み（変える・消す）は無い", () => {
    expect(Object.keys(setup().table).sort()).toStrictEqual([
      "global.context",
      "global.context.add",
      "workspace.context",
      "workspace.context.add",
    ]);
  });
});

describe("足す", () => {
  it("頼んだ Machine・Terminal tab・ワークスペースと、足すもの（正しい形に直したもの）を見せ、許したら頼んだ Machine のパスとして足す", async () => {
    const s = setup({ answer: true });
    const item = { kind: "path", title: "A B", machine: "dev", path: "/srv" };
    expect(
      await s.add("dev-vm", "wdev", {
        kind: "path",
        value: "/srv",
        title: " A  B ",
        // パスの Machine は、引数では選べない
        machine: LOCAL,
      }),
    ).toStrictEqual({
      result: {
        status: "added",
        workspace: { id: SHARED, name: "shared" },
        item,
      },
    });
    expect(s.asked).toStrictEqual([
      {
        machine: "label of dev-vm",
        tab: "api server",
        workspace: "shared",
        item,
      },
    ]);
    expect(s.file[SHARED]?.at(-1)).toStrictEqual(dir("dev-vm", "/srv", "A B"));
  });

  it("許さなければ、足さずに断る", async () => {
    const s = setup({ answer: false });
    expect(await s.add(LOCAL, "wlocal2", NEW)).toMatchObject(refused(DENIED));
    expect(s.file[LOCAL_ONLY]?.length).toBe(1);
  });

  it.each<[string, Record<string, unknown>, RegExp]>([
    ["kind が無い", {}, /argument kind/],
    ["メモ", { kind: "memo", value: "x" }, /argument kind/],
    ["値が字でない", { kind: "url", value: 1 }, /argument value/],
    ["題が字でない", { ...NEW, title: 1 }, /argument title/],
    ["空の値", { kind: "url", value: "  " }, /Type a URL or a path$/],
    [
      "正しい形でない URL",
      { kind: "url", value: "javascript:alert(1)" },
      /starts with http/,
    ],
    ["正しい形でないパス", { kind: "path", value: "src/app" }, /absolute path/],
    // 空白も、フォルダの名前のうち。削ると別のフォルダになる
    [
      "空白で終わるパス",
      { kind: "path", value: "/tmp/project " },
      /cannot end with a space/,
    ],
    [
      "正しい形でない題",
      { ...NEW, title: "moc.live\u202e" },
      /invisible character/,
    ],
  ])("人に聞かずに断る：%s", async (_, args, why) => {
    const s = setup({ answer: true });
    expect(await s.add(LOCAL, "wlocal", args)).toMatchObject(refused(why));
    expect(s.asked).toStrictEqual([]);
  });

  it("いっぱいなら、聞かずに断る", async () => {
    const s = setup({ answer: true });
    s.file[SHARED] = Array.from({ length: MAX_ITEMS }, (_, i) =>
      url(`https://example.com/${i}`),
    );
    expect(await s.add(LOCAL, "wlocal", NEW)).toMatchObject(
      refused(/at most 200/),
    );
    expect(s.asked).toStrictEqual([]);
  });

  it("Machine の名前を出せなければ、そのパスは聞かずに断る", async () => {
    const s = setup({ answer: true, cliName: "de\u202ev" });
    const path = { kind: "path", value: "/srv" };
    expect(await s.add("dev-vm", "wdev", path)).toMatchObject({
      error: T("contextCli.err.machine"),
    });
    expect(s.asked).toStrictEqual([]);
  });

  it("もう登録してあれば、聞かず、上書きせず（題も）、登録してあるものを答える。同じパスでも、別の Machine のものは別の項目", async () => {
    const s = setup({ answer: true });
    expect(
      await s.add(LOCAL, "wlocal", {
        kind: "url",
        value: "https://example.com/design",
        title: "別の題",
      }),
    ).toMatchObject({ result: { status: "had", item: { title: "設計" } } });
    expect(s.asked).toStrictEqual([]);
    expect(s.file[SHARED]?.[0]).toStrictEqual(DESIGN);
    expect(
      await s.add(LOCAL, "wlocal", { kind: "path", value: "~/src/app" }),
    ).toMatchObject({ result: { status: "added" } });
  });

  it("聞いている間にほかで足されていたら、覚えてある項目を答える。ワークスペースが閉じられていたら、許しても足さない", async () => {
    const s = setup();
    const had = s.add(LOCAL, "wlocal", { ...NEW, title: "あとの題" });
    const gone = s.add(LOCAL, "wlocal2", NEW);
    await settle();
    await s.saved.addTo(SHARED, url(NEW.value, "先の題"));
    s.close(LOCAL_ONLY);
    for (const answer of s.answers) answer(true);
    expect(await had).toMatchObject({
      result: { status: "had", item: { title: "先の題" } },
    });
    expect(await gone).toMatchObject(refused(/has been closed/));
    expect(s.file[LOCAL_ONLY]?.length).toBe(1);
  });

  it("覚えられなければ、理由で断る", async () => {
    const s = setup({ answer: true });
    s.os.save = async () => {
      throw new Error("disk full");
    };
    expect(await s.add(LOCAL, "wlocal", NEW)).toMatchObject(
      refused(/disk full/),
    );
  });
});

describe("確認の Dialog に出す名前", () => {
  const ask = async (opts: Parameters<typeof setup>[0], tab = "wdev") => {
    const s = setup({ answer: false, ...opts });
    await s.add("dev-vm", tab, NEW);
    return s.asked[0]!;
  };

  it("Tab の名前が分からなければ id を見せる", async () => {
    expect((await ask({}, "wdev2")).tab).toBe("wdev2");
  });

  it("文字の向きを変える字や制御文字のある名前は出さず、id を見せる。id も出せなければ、決まった文にする", async () => {
    const list = (ws: string) => [
      workspace(SHARED, "evil\u202eeman", 1, [["dev-vm", ws]]),
    ];
    const names = { machine: "dev\u001b[2J", tab: "api\u2066" };
    expect(await ask({ list: list("wdev"), names })).toStrictEqual({
      machine: "dev-vm",
      tab: "wdev",
      workspace: SHARED,
      item: NEW_INFO,
    });
    const bad = "w\u202edev";
    const { tab } = await ask({ list: list(bad), names }, bad);
    expect(tab).not.toBe(bad);
    expect(isShownName(tab)).toBe(true);
  });
});

describe("待つのをやめた頼みと、待てる数", () => {
  it("serve が待つのをやめたら、聞くのをやめて足さない。聞く前にやめていれば、聞かない", async () => {
    const s = setup();
    const asking = s.run(LOCAL, "wlocal", "workspace.context.add", NEW, "a");
    await settle();
    s.cancel(LOCAL, "a");
    expect(await asking).toMatchObject(refused(DENIED));
    const load = held(s.os.load);
    s.os.load = load.call;
    const reading = s.run(LOCAL, "wlocal", "workspace.context.add", NEW, "b");
    await settle();
    s.cancel(LOCAL, "b");
    load.release();
    expect(await reading).toMatchObject(refused(DENIED));
    expect(s.asked.length).toBe(1);
    expect(s.file[SHARED]?.length).toBe(2);
  });

  it("1 つの Machine から聞ける数には上限があり（Global context に足す頼みと合わせて）、超えれば聞かずに断る。答えが出れば、また聞く", async () => {
    const s = setup();
    const busy = { error: T("contextCli.err.busy") };
    for (let i = 0; i < MAX_ASKING_PER_MACHINE; i++)
      void s.run(
        "dev-vm",
        "wdev2",
        i === 0 ? "global.context.add" : "workspace.context.add",
        { kind: "url", value: `https://example.com/${i}` },
      );
    await settle();
    for (const command of ["global.context.add", "workspace.context.add"])
      expect(await s.run("dev-vm", "wdev2", command, NEW)).toMatchObject(busy);
    expect(s.asked.length).toBe(MAX_ASKING_PER_MACHINE);
    // ほかの Machine の頼みは、数に入れない
    void s.add(LOCAL, "wlocal", NEW);
    await settle();
    expect(s.asked.length).toBe(MAX_ASKING_PER_MACHINE + 1);
    s.answers[0]!(false);
    await settle();
    void s.add("dev-vm", "wdev2", NEW);
    await settle();
    expect(s.asked.length).toBe(MAX_ASKING_PER_MACHINE + 2);
  });
});

describe("Global context（#736）", () => {
  it("どのワークスペースの、どの Machine の Pane からも、聞かずに同じものを読む", async () => {
    const s = setup();
    for (const [from, tab] of [
      [LOCAL, "wlocal"],
      [LOCAL, "wlocal2"],
      ["dev-vm", "wdev2"],
    ] as const)
      expect(await s.run(from, tab, "global.context")).toStrictEqual({
        result: {
          items: [
            {
              kind: "url",
              title: "rules",
              url: "https://example.com/rules",
            },
          ],
          omitted: 0,
        },
      });
    expect(s.asked).toStrictEqual([]);
  });

  it("足すのは毎回人に聞き、許したら Global context に足す（足す先のワークスペースは見せない）。もうあれば、聞かない", async () => {
    const s = setup({ answer: true });
    const add = (value: string) =>
      s.run("dev-vm", "wdev", "global.context.add", { kind: "url", value });
    expect(await add(NEW.value)).toStrictEqual({
      result: { status: "added", item: NEW_INFO },
    });
    expect(s.asked).toStrictEqual([
      {
        machine: "label of dev-vm",
        tab: "api server",
        workspace: undefined,
        item: NEW_INFO,
      },
    ]);
    expect(s.file[GLOBAL]).toStrictEqual([RULES, url(NEW.value)]);
    expect(await add("https://example.com/rules")).toMatchObject({
      result: { status: "had", item: { title: "rules" } },
    });
    expect(s.asked.length).toBe(1);
  });

  it("許さなければ足さない。どのワークスペースにも入っていない Terminal tab からは、読むのも足すのも断る", async () => {
    const s = setup({ answer: false });
    expect(
      await s.run(LOCAL, "wlocal", "global.context.add", NEW),
    ).toMatchObject(refused(DENIED));
    for (const command of ["global.context", "global.context.add"])
      expect(await s.run("build", "wlocal", command, NEW)).toMatchObject(
        refused(/Global context/),
      );
    expect(s.file[GLOBAL]).toStrictEqual([RULES] satisfies ContextItem[]);
    expect(s.asked.length).toBe(1);
  });
});
