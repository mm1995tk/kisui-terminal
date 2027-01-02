// `kisui pane open`（#343）：ペインの中のコマンドが頼んだ、GUI のワークスペースへのターミナルのタブの追加。
// serve の pane.open を受け、ワークスペースを名前で探し（--new なら作り）、タブを作るマシンの serve に workspace.create
// （argv・env・name つき）を送って、できたタブをそのワークスペースの一番後ろに入れる。フォーカスは移さない（今いるワークスペースも、
// そのワークスペースで最後に使っていたタブも変えない）。答え（pane.opened）は呼ぶ側が送る。
// タブを作るマシン（target）は呼ぶ側が決める。頼んだ serve のマシンか、`--machine` で指したマシン（#344。sessions/paneRelay.ts）。
// 画面にも Tauri にも触らない。
import { T } from "../../../i18n/index.ts";
import { untrack, type Accessor } from "solid-js";

import type {
  PaneOpenReport,
  PaneOpenRequest,
  WorkspaceId,
} from "../../../infrastructure/rpc/protocol.ts";
import type { Sessions } from "../../sessions/controller.ts";
import { addTerm } from "../membership.ts";
import {
  addEmptyWorkspace,
  gwsByName,
  gwsByRef,
  gwsNameErrorText,
  hiddenGws,
  isGwsIdLike,
  newGwsId,
  termKey,
  type GwsState,
} from "../model.ts";

/** タブを入れる先：あるワークスペース（id）か、新しく作るワークスペース（名前）か、断る理由か。 */
export type PaneOpenPlan =
  | { kind: "into"; gid: string }
  | { kind: "new"; name: string }
  | { kind: "error"; error: string };

/**
 * `--workspace name`（isNew は `--new`）から、タブを入れる先を決める。name は、サイドバーに出ている名前（名前を付けていなければ「ws1」）か、
 * ワークスペースの id（`kisui pane list` に出る。id の形の値は、先に id として探す。gwsByRef）。
 * --new が無ければ、その名前のワークスペースが 1 つだけあればそこ。無い・2 つ以上なら断る（どちらに入れるか決められない）。
 * id で指せば、同じ名前のワークスペースが 2 つあっても 1 つに決まる。
 * --new なら、その名前のワークスペースがもうあれば断る（同じ名前が 2 つになると、後で名前で指せなくなる）。名前の決まりに合わなくても断る
 * （id の形の名前も。gwsNameErrorText）。
 * browser は内蔵ブラウザを使うか。使わないとき、ブラウザのタブしか持たないワークスペース（hiddenGws）はサイドバーに出ないので、
 * 入れ先には選ばない（--new の重なりには数える。内蔵ブラウザを有効に戻すと、同じ名前が 2 つ出てしまうため）。
 */
export function planPaneOpen(
  s: GwsState,
  name: string,
  isNew: boolean,
  browser = true,
): PaneOpenPlan {
  const n = name.trim();
  // --new の name は作る名前なので、id としては探さない
  const all = isNew ? gwsByName(s, n) : gwsByRef(s, n);
  const found = all.filter((g) => !hiddenGws(g, browser));
  // 隠れたワークスペースとだけ重なるときは、--new を付けても外しても開けないので、別の名前を勧める
  if (found.length === 0 && all.length > 0)
    return { kind: "error", error: T("paneOpen.err.hidden", { name: n }) };
  if (isNew) {
    if (all.length > 0)
      return { kind: "error", error: T("paneOpen.err.exists", { name: n }) };
    const bad = gwsNameErrorText(n);
    return bad ? { kind: "error", error: bad } : { kind: "new", name: n };
  }
  if (found.length === 0)
    return { kind: "error", error: T("paneOpen.err.noWorkspace", { name: n }) };
  if (found.length > 1)
    return {
      kind: "error",
      error: T("paneOpen.err.ambiguous", { name: n, count: found.length }),
    };
  return { kind: "into", gid: found[0].id };
}

/**
 * 作ったタブ（target のマシンのワークスペース ws）を、plan の先の一番後ろに入れる（最後に使っていたタブは変えない）。
 * 作るのを待つ間に、入れる先のワークスペースが閉じられていたら、その名前で作り直す（id で指していたら、同じ id では作り直せず、
 * id の形の名前も付けられないので、番号の名前で作る）。--new で、待つ間に同じ名前のものが 1 つできていたら、そこに入れる。
 */
export function placeOpenedTab(
  s: GwsState,
  plan: Exclude<PaneOpenPlan, { kind: "error" }>,
  workspace: string,
  target: string,
  ws: WorkspaceId,
  id: string = newGwsId(),
): GwsState {
  let gid: string | undefined;
  if (plan.kind === "into") {
    if (s.list.some((g) => g.id === plan.gid)) gid = plan.gid;
  } else {
    const found = gwsByName(s, plan.name);
    if (found.length === 1) gid = found[0].id;
  }
  let next = s;
  if (gid === undefined) {
    gid = id;
    const asked = workspace.trim();
    next = addEmptyWorkspace(
      s,
      plan.kind === "new" ? plan.name : isGwsIdLike(asked) ? "" : asked,
      gid,
    );
  }
  return addTerm(next, gid, target, ws, "", false);
}

/** pane.open を受けてタブを開く関数を作る。 */
export function createPaneOpen(deps: {
  sessions: Pick<Sessions, "serveOf" | "states" | "workspaces" | "labelOf">;
  gws: Accessor<GwsState>;
  setGws: (f: (g: GwsState) => GwsState) => void;
  /** 内蔵ブラウザを使うか（設定の [gui.browser] enabled。使わなければ、ブラウザのタブだけのワークスペースは入れ先にしない） */
  browser: boolean;
  /** 作ったばかりで、マシンの一覧の知らせがまだ届いていないターミナルのタブ（reconcile が外さない） */
  justCreated: Set<string>;
}) {
  const { serveOf, states, workspaces, labelOf } = deps.sessions;
  /** target のマシンに、rq のタブを開く。開けたら作ったペインの id、開けなければ理由を返す（投げない）。 */
  return async function openTab(
    target: string,
    rq: PaneOpenRequest,
  ): Promise<PaneOpenReport> {
    const plan = planPaneOpen(
      untrack(deps.gws),
      rq.workspace,
      rq.new === true,
      deps.browser,
    );
    if (plan.kind === "error") return { error: plan.error };
    const s = serveOf(target);
    if (!s || states()[target]?.kind !== "connected")
      return {
        error: T("err.session.notConnected", { machine: labelOf(target) }),
      };
    let made: { id: WorkspaceId; termId: string };
    try {
      made = await s.createWorkspace(rq.dir, {
        argv: rq.argv,
        env: rq.env,
        name: rq.name,
        // 頼んだペインの系譜（作ったタブに、頼んだペインから届くように。serve が決めて渡したものを、そのまま返す）
        ...(rq.ancestry?.length ? { ancestry: rq.ancestry } : {}),
      });
    } catch (e) {
      return { error: e instanceof Error ? e.message : String(e) };
    }
    // 一覧の知らせが返事より先に届いていれば、整理はもう済んでいる（workspaces/controller.ts の createMachineWorkspace と同じ）
    if (!untrack(workspaces)[target]?.some((w) => w.id === made.id))
      deps.justCreated.add(termKey(target, made.id));
    deps.setGws((g) => placeOpenedTab(g, plan, rq.workspace, target, made.id));
    return { termId: made.termId };
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { addBrowserWorkspace, addWorkspace, EMPTY_GWS, gwsOfTerm, rename } =
    await import("../model.ts");

  // g1「review」（a の w1）・g2「ws2」（a の w2）・g3「x」・g4「x」
  function state(): GwsState {
    let s = addWorkspace(EMPTY_GWS, "a", "w1", "w1", "g1");
    s = addWorkspace(s, "a", "w2", "w2", "g2");
    s = rename(s, "g1", "review");
    s = addEmptyWorkspace(s, "x", "g3");
    return addEmptyWorkspace(s, "x", "g4");
  }

  describe("kisui pane open の入れ先", () => {
    it("名前のワークスペースが 1 つだけならそこ。番号の名前でも指せる", () => {
      expect(planPaneOpen(state(), " review ", false)).toStrictEqual({
        kind: "into",
        gid: "g1",
      });
      expect(planPaneOpen(state(), "ws2", false)).toStrictEqual({
        kind: "into",
        gid: "g2",
      });
    });

    it("無い・2 つ以上なら断る。--new で、もうあれば断る。名前の決まりに合わなければ断る", () => {
      const err = (p: ReturnType<typeof planPaneOpen>) =>
        p.kind === "error" ? p.error : "";
      expect(err(planPaneOpen(state(), "nope", false))).toMatch(/nope/);
      expect(err(planPaneOpen(state(), "x", false))).toMatch(/2/);
      expect(err(planPaneOpen(state(), "review", true))).toMatch(/review/);
      expect(err(planPaneOpen(state(), "ws2", true))).toMatch(/ws2/);
      expect(planPaneOpen(state(), "a".repeat(101), true).kind).toBe("error");
      expect(planPaneOpen(state(), " new ", true)).toStrictEqual({
        kind: "new",
        name: "new",
      });
    });

    it("id の形の値は id として探す。同じ名前が 2 つあっても、id なら 1 つに決まる（#502）", () => {
      // 「dup」が 2 つ（gaaaaaaaaaa・gbbbbbbbbbb）
      let s = addEmptyWorkspace(EMPTY_GWS, "dup", "gaaaaaaaaaa");
      s = addEmptyWorkspace(s, "dup", "gbbbbbbbbbb");
      expect(planPaneOpen(s, "dup", false).kind).toBe("error");
      expect(planPaneOpen(s, " gbbbbbbbbbb ", false)).toStrictEqual({
        kind: "into",
        gid: "gbbbbbbbbbb",
      });
      // 無い id は断る（--new を付けても、id の形の名前では作らない）
      const err = (p: ReturnType<typeof planPaneOpen>) =>
        p.kind === "error" ? p.error : "";
      expect(err(planPaneOpen(s, "gcccccccccc", false))).toMatch(/gcccccccccc/);
      expect(err(planPaneOpen(s, "gcccccccccc", true))).toMatch(/id/);
      // id の形の名前を付けられなくする前に付けた名前は、今までどおり名前で指せる（その id のワークスペースがあれば、id が先）
      const old = rename(s, "gaaaaaaaaaa", "gzzzzzzzzzz");
      expect(planPaneOpen(old, "gzzzzzzzzzz", false)).toStrictEqual({
        kind: "into",
        gid: "gaaaaaaaaaa",
      });
      expect(
        planPaneOpen(
          rename(s, "gaaaaaaaaaa", "gbbbbbbbbbb"),
          "gbbbbbbbbbb",
          false,
        ),
      ).toStrictEqual({
        kind: "into",
        gid: "gbbbbbbbbbb",
      });
    });

    it("id で指したワークスペースが待つ間に閉じられていたら、番号の名前で作り直す（id の形の名前にしない）", () => {
      const s = placeOpenedTab(
        state(),
        { kind: "into", gid: "ggggggggggg" },
        "ggggggggggg",
        "a",
        "w9",
        "g5",
      );
      expect(s.list.at(-1)?.id).toBe("g5");
      expect(s.list.at(-1)?.name).toBe("");
    });

    it("内蔵ブラウザを使わないとき、サイドバーに出ないワークスペース（ブラウザのタブだけ）は入れ先にしない", () => {
      const s = rename(
        addBrowserWorkspace(state(), "b1", "g5"),
        "g5",
        "review",
      );
      expect(planPaneOpen(s, "review", false, false)).toStrictEqual({
        kind: "into",
        gid: "g1",
      });
      expect(planPaneOpen(s, "review", false, true).kind).toBe("error");
      // --new の重なりには数える（内蔵ブラウザを有効に戻すと出てくる）
      const only = rename(addBrowserWorkspace(state(), "b1", "g5"), "g5", "b");
      // 隠れたものとだけ重なるときは、--new の有無によらず、別の名前を勧める（互いを勧め合わない）
      for (const isNew of [false, true]) {
        const p = planPaneOpen(only, "b", isNew, false);
        expect(p.kind === "error" ? p.error : "").toMatch(/hidden/);
      }
    });

    it("作ったタブを一番後ろに入れ、最後に使っていたタブは変えない", () => {
      const s = placeOpenedTab(
        state(),
        { kind: "into", gid: "g1" },
        "review",
        "a",
        "w9",
      );
      expect(
        s.list[0].tabs.map((r) => (r.kind === "term" ? r.ws : r.id)),
      ).toStrictEqual(["w1", "w9"]);
      expect(s.list[0].term).toStrictEqual({ target: "a", ws: "w1" });
      expect(s.list.length).toBe(4);
    });

    it("--new なら、その名前のワークスペースを並びの一番下に作って入れる", () => {
      const s = placeOpenedTab(
        state(),
        { kind: "new", name: "new" },
        "new",
        "a",
        "w9",
        "g5",
      );
      expect(s.list.length).toBe(5);
      expect(s.list[4].name).toBe("new");
      expect(gwsOfTerm(s, "a", "w9")?.id).toBe("g5");
    });

    it("待つ間に入れ先が閉じられていたら、その名前で作り直す", () => {
      const s = placeOpenedTab(
        state(),
        { kind: "into", gid: "gone" },
        " review2 ",
        "a",
        "w9",
        "g5",
      );
      expect(gwsOfTerm(s, "a", "w9")?.id).toBe("g5");
      expect(s.list[4].name).toBe("review2");
    });

    it("一覧の知らせが先に届いて別のワークスペースとして入っていたら、そこから移す", () => {
      const orphan = addWorkspace(state(), "a", "w9", "w9", "g9");
      const s = placeOpenedTab(
        orphan,
        { kind: "into", gid: "g1" },
        "review",
        "a",
        "w9",
      );
      expect(gwsOfTerm(s, "a", "w9")?.id).toBe("g1");
      expect(s.list.some((g) => g.id === "g9")).toBe(false);
    });
  });

  describe("kisui pane open の頼み", () => {
    const rq: PaneOpenRequest = {
      id: "o1",
      workspace: "review",
      name: "reviewer",
      dir: "/src",
      argv: ["/bin/claude"],
      env: ["PATH=/bin"],
    };

    function setup(opts: {
      connected?: boolean;
      create?: () => Promise<{ id: string; termId: string }>;
    }) {
      let gws = state();
      const calls: unknown[] = [];
      const justCreated = new Set<string>();
      const session = {
        createWorkspace: (dir?: string, cmd?: unknown) => {
          calls.push({ dir, cmd });
          return (opts.create ?? (async () => ({ id: "w9", termId: "t9" })))();
        },
      };
      const open = createPaneOpen({
        sessions: {
          serveOf: () => session as never,
          states: () =>
            ({
              a: {
                kind: opts.connected === false ? "connecting" : "connected",
              },
            }) as never,
          workspaces: () => ({ a: [] }) as never,
          labelOf: (t: string) => t,
        },
        gws: () => gws,
        setGws: (f) => {
          gws = f(gws);
        },
        browser: true,
        justCreated,
      });
      return { open, calls, justCreated, gws: () => gws };
    }

    it("マシンにタブを作らせ、ワークスペースに入れて、ペインの id を返す", async () => {
      const t = setup({});
      expect(await t.open("a", rq)).toStrictEqual({ termId: "t9" });
      expect(t.calls).toStrictEqual([
        {
          dir: "/src",
          cmd: { argv: ["/bin/claude"], env: ["PATH=/bin"], name: "reviewer" },
        },
      ]);
      expect(gwsOfTerm(t.gws(), "a", "w9")?.id).toBe("g1");
      expect(t.justCreated.has(termKey("a", "w9"))).toBeTruthy();
    });

    it("入れ先が決まらなければ、マシンに頼まずに断る", async () => {
      const t = setup({});
      const r = await t.open("a", { ...rq, workspace: "nope" });
      expect("error" in r).toBeTruthy();
      expect(t.calls).toStrictEqual([]);
    });

    it("マシンにつながっていない・マシンが断ったら、その理由を返す（ワークスペースは作らない）", async () => {
      const off = setup({ connected: false });
      expect("error" in (await off.open("a", rq))).toBeTruthy();
      const refused = setup({
        create: async () => {
          throw new Error("the name is already used by another pane");
        },
      });
      expect(
        await refused.open("a", { ...rq, new: true, workspace: "n" }),
      ).toStrictEqual({
        error: "the name is already used by another pane",
      });
      expect(refused.gws().list.length).toBe(4);
    });
  });
}
