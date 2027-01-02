// ssh 先のマシンから手元の PC への頼み（`kisui pane … --machine local`）を、Window の前の人に聞いて通す門。
// 人が時間を決めて許している間（pane_grant.ts）だけ通し、ペインを作る頼みは、そのたびに人に聞く（pane_approval.ts）。人が「毎回聞く」と
// 決めたペインと、そこから作られたペインへの send・keys・read・close も、そのたびに聞く。頼みを受けて行うのは pane_relay.ts。
import { T } from "../../i18n/index.ts";
import type {
  PaneRunReply,
  PaneRunRequest,
} from "../../infrastructure/rpc/protocol.ts";
import type { OpenDecision, PaneApproval } from "./pane_approval.ts";

/**
 * ssh 先のマシンから手元の PC への頼みを通すかを決めるもの（本物は pane_grant.ts と pane_approval.ts。compose.ts が渡す）。
 * 渡さなければ、ssh 先のマシンから手元の PC へは中継しない。
 */
export interface LocalGate {
  /** マシン from に、今、時間を決めて許しているか */
  granted(from: string): boolean;
  /** ペインを作ってよいかを人に聞く */
  askOpen(
    ask: Omit<Extract<PaneApproval, { kind: "open" }>, "resolve">,
  ): Promise<OpenDecision>;
  /** ペインへの操作をしてよいかを人に聞く */
  askOp(
    ask: Omit<Extract<PaneApproval, { kind: "op" }>, "resolve">,
  ): Promise<boolean>;
  /** 「毎回聞く」ペインが 1 つでもあるか */
  anyAskEach(): boolean;
  /** 手元の PC のペイン pane か、それを作った側（openedFrom）が「毎回聞く」ペインか */
  mustAskEach(
    server: string,
    pane: string,
    openedFrom: readonly string[],
  ): boolean;
  /** 手元の PC のペイン pane を「毎回聞く」ペインにする */
  markAskEach(server: string, pane: string): void;
}

/** list の答えの 1 行から、id・名前・作った側（手元の PC のペインの id）を読む。形が違えば undefined。 */
function paneOf(
  x: unknown,
): { id: string; name?: string; openedFrom: string[] } | undefined {
  if (typeof x !== "object" || x === null) return undefined;
  const { id, name, openedFrom } = x as Record<string, unknown>;
  if (typeof id !== "string") return undefined;
  return {
    id,
    ...(typeof name === "string" && name !== "" ? { name } : {}),
    openedFrom: Array.isArray(openedFrom)
      ? openedFrom.filter((p): p is string => typeof p === "string")
      : [],
  };
}

/**
 * マシン from の頼み rq（待ちの id）を、人に聞いて通す。断るなら理由。通すなら、行う頼み run（聞いたペインは id で指し直す）と、
 * 作ったペインを「毎回聞く」ペインにするか（askEach）。
 */
export async function passLocalGate(
  gate: LocalGate,
  { from, id, rq }: { from: string; id: string; rq: PaneRunRequest },
  local: {
    /** 手元の PC の serve の serverId */
    server: string;
    /** 手元の PC のペインの一覧を引く（list の答え。投げない） */
    list(): Promise<PaneRunReply>;
    /** 頼んだマシンに、まだつながっているか */
    up(): boolean;
  },
): Promise<{ error: string } | { run: PaneRunRequest; askEach: boolean }> {
  const refused = { error: T("paneRelay.err.refused") };
  // 聞いている間に許可が終わった・頼んだマシンが切れたら、答えによらず断る
  const still = () => gate.granted(from) && local.up();
  if (rq.cmd === "open-tab") {
    const d = await gate.askOpen({
      kind: "open",
      id,
      from,
      workspace: rq.workspace ?? "",
      isNew: rq.new === true,
      name: rq.name ?? "",
      cwd: rq.cwd ?? "",
      argv: rq.argv ?? [],
    });
    return d === "deny" || !still()
      ? refused
      : { run: rq, askEach: d === "allow-ask" };
  }
  const pass = { run: rq, askEach: false };
  if (rq.cmd === "list" || !gate.anyAskEach()) return pass;
  // 相手のペインを id で引き、「毎回聞く」ペイン（か、そこから作られたペイン）なら聞く。あとは id で指す
  // （聞いたペインと、操作するペインが食い違わないように）
  const listed = await local.list();
  if (listed.error !== undefined) return { error: listed.error };
  const pane = (("panes" in listed ? listed.panes : undefined) ?? [])
    .map(paneOf)
    .find((p) => p && (p.name === rq.to || p.id === rq.to));
  if (!pane || !gate.mustAskEach(local.server, pane.id, pane.openedFrom))
    return pass;
  const ok = await gate.askOp({
    kind: "op",
    id,
    from,
    cmd: rq.cmd as "send" | "keys" | "read" | "close",
    pane: pane.name ?? pane.id,
    ...(rq.text !== undefined ? { text: rq.text } : {}),
    ...(rq.keys !== undefined ? { keys: rq.keys } : {}),
  });
  return ok && still()
    ? { run: { ...rq, to: pane.id }, askEach: false }
    : refused;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const PANES = [
    { id: "t8", name: "a", openedFrom: [] },
    { id: "t9", name: "child", openedFrom: ["t8"] },
    { id: "t5", name: "other", openedFrom: [] },
  ];

  /** dev からの頼み rq を門に通す。answer は人の答え、each は「毎回聞く」ペイン。 */
  async function ask(
    rq: PaneRunRequest,
    o: {
      answer?: OpenDecision | boolean;
      each?: string[];
      listed?: PaneRunReply;
      /** 聞いている間に起きること */
      meanwhile?: "許可が終わる" | "切れる";
    } = {},
  ) {
    const asked: unknown[] = [];
    let listed = 0;
    const each = new Set(o.each ?? []);
    const answer = async (a: unknown) => {
      asked.push(a);
      return o.answer as never;
    };
    const r = await passLocalGate(
      {
        granted: () => !asked.length || o.meanwhile !== "許可が終わる",
        askOpen: answer,
        askOp: answer,
        anyAskEach: () => each.size > 0,
        mustAskEach: (server, pane, from) =>
          [pane, ...from].some((p) => each.has(`${server}/${p}`)),
        markAskEach() {},
      },
      { from: "dev", id: "r7", rq },
      {
        server: "sid",
        list: async () => (listed++, o.listed ?? { ok: true, panes: PANES }),
        up: () => !asked.length || o.meanwhile !== "切れる",
      },
    );
    return { r, asked, listed: () => listed };
  }

  const open: PaneRunRequest = {
    cmd: "open-tab",
    workspace: "w",
    new: true,
    name: "a",
    cwd: "/src",
    argv: ["/bin/sh", "-c", "echo hi"],
  };
  const refused = { error: T("paneRelay.err.refused") };

  describe("ペインを作る頼み", () => {
    it.each([
      ["deny", refused],
      ["allow", { run: open, askEach: false }],
      ["allow-ask", { run: open, askEach: true }],
    ] as const)("中身を全部見せて聞く。答えが %s", async (answer, want) => {
      const { r, asked } = await ask(open, { answer });
      expect(r).toStrictEqual(want);
      expect(asked).toStrictEqual([
        {
          kind: "open",
          id: "r7",
          from: "dev",
          workspace: "w",
          isNew: true,
          name: "a",
          cwd: "/src",
          argv: ["/bin/sh", "-c", "echo hi"],
        },
      ]);
    });
  });

  describe("ペインへの操作", () => {
    const each = ["sid/t8"];

    it("「毎回聞く」ペインが無ければ、調べも聞きもせずに通す。list はいつも聞かない", async () => {
      for (const [rq, o] of [
        [{ cmd: "send", to: "a", text: "x" }, {}],
        [{ cmd: "list" }, { each }],
      ] as const) {
        const { r, asked, listed } = await ask(rq, o);
        expect(r).toStrictEqual({ run: rq, askEach: false });
        expect(asked).toStrictEqual([]);
        expect(listed()).toBe(0);
      }
    });

    it("「毎回聞く」ペインと、そこから作られたペインは、中身を見せて聞き、聞いたペインを id で指す。ほかのペインは聞かない", async () => {
      const send = { cmd: "send", to: "a", text: "ls" };
      const a = await ask(send, { each, answer: true });
      expect(a.r).toStrictEqual({
        run: { ...send, to: "t8" },
        askEach: false,
      });
      const op = { kind: "op", id: "r7", from: "dev" };
      expect(a.asked).toStrictEqual([
        { ...op, cmd: "send", pane: "a", text: "ls" },
      ]);

      const keys = { cmd: "keys", to: "child", keys: ["ctrl+c"] };
      const child = await ask(keys, { each, answer: false });
      expect(child.r).toStrictEqual(refused);
      expect(child.asked).toStrictEqual([
        { ...op, cmd: "keys", pane: "child", keys: ["ctrl+c"] },
      ]);

      const read = { cmd: "read", to: "other" };
      const other = await ask(read, { each });
      expect(other.r).toStrictEqual({ run: read, askEach: false });
      expect(other.asked).toStrictEqual([]);
    });

    it("一覧に無いペインへの頼みは、聞かずに通す（断るのは kisui serve）", async () => {
      const rq = { cmd: "read", to: "nothing" };
      const { r, asked } = await ask(rq, { each });
      expect(r).toStrictEqual({ run: rq, askEach: false });
      expect(asked).toStrictEqual([]);
    });

    it("相手のペインを引けなければ、聞かずにその理由で断る", async () => {
      const { r, asked } = await ask(
        { cmd: "read", to: "a" },
        { each, listed: { error: "gone" } },
      );
      expect(r).toStrictEqual({ error: "gone" });
      expect(asked).toStrictEqual([]);
    });
  });

  it.each(["許可が終わる", "切れる"] as const)(
    "聞いている間に%sと、許すと答えても断る",
    async (meanwhile) => {
      expect((await ask(open, { answer: "allow", meanwhile })).r).toStrictEqual(
        refused,
      );
      const op = { cmd: "close", to: "a" };
      const each = ["sid/t8"];
      expect(
        (await ask(op, { answer: true, each, meanwhile })).r,
      ).toStrictEqual(refused);
    },
  );
}
