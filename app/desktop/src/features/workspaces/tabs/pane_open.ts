// `kisui pane open`（#343）：ペインの中のコマンドが頼んだ、GUI のワークスペースへのターミナルのタブの追加。
// serve の pane.open を受け、ワークスペースを名前で探し（--new なら作り）、タブを作るマシンの serve に workspace.create
// （argv・env・name つき）を送って、できたタブをそのワークスペースの一番後ろに入れる。フォーカスは移さない（今いるワークスペースも、
// そのワークスペースで最後に使っていたタブも変えない）。答え（pane.opened）は呼ぶ側が送る。
// タブを作るマシン（target）は呼ぶ側が決める。頼んだ serve のマシンか、`--machine` で指したマシン（#344。sessions/pane_relay.ts）。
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
  isGwsIdLike,
  newGwsId,
  termKey,
  type GwsState,
} from "../model.ts";
import { gwsByName, gwsByRef, gwsNameErrorText } from "../names.ts";
import { hiddenGws } from "../shown_content.ts";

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
function planPaneOpen(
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
function placeOpenedTab(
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
  const { gwsOfTerm } = await import("../model.ts");
  const { gwsOf, order, workspaces } =
    await import("../../../../tests/support/workspaces.ts");

  const ID = "gaaaaaaaaaa";
  /** review（a の w1）・ws2（a の w2）・x が 2 つ・hidden（ブラウザのタブだけ）・名前の無い、id の形の id のもの */
  const state = () =>
    workspaces(
      { g1: ["a:w1"], g2: ["a:w2"], g3: [], g4: [], g5: ["page:b1"], [ID]: [] },
      {
        g1: { name: "review" },
        g3: { name: "x" },
        g4: { name: "x" },
        g5: { name: "hidden" },
      },
    );

  describe("kisui pane open の入れ先を決める（planPaneOpen）", () => {
    const into = (gid: string) => ({ kind: "into", gid });
    const error = (text: string) => ({ kind: "error", error: text });
    const hidden = error(T("paneOpen.err.hidden", { name: "hidden" }));

    it.each<[string, boolean, boolean, object]>([
      // --workspace・--new か・内蔵ブラウザを使うか
      [" review ", false, true, into("g1")],
      ["ws2", false, true, into("g2")],
      [ID, false, true, into(ID)],
      [
        "nope",
        false,
        true,
        error(T("paneOpen.err.noWorkspace", { name: "nope" })),
      ],
      [
        "x",
        false,
        true,
        error(T("paneOpen.err.ambiguous", { name: "x", count: 2 })),
      ],
      [" new ", true, true, { kind: "new", name: "new" }],
      ["ws2", true, true, error(T("paneOpen.err.exists", { name: "ws2" }))],
      // --new の名前は id としては探さないが、id の形の名前は付けられない（#502）
      [ID, true, true, error(gwsNameErrorText(ID)!)],
      // サイドバーに出ないものには入れない。--new の有無によらず、別の名前を勧める（互いを勧め合わない）
      ["hidden", false, true, into("g5")],
      ["hidden", false, false, hidden],
      ["hidden", true, false, hidden],
    ])(
      "「%s」（--new：%s、内蔵ブラウザ：%s）",
      (name, isNew, browser, want) => {
        expect(planPaneOpen(state(), name, isNew, browser)).toStrictEqual(want);
      },
    );
  });

  describe("作ったタブを入れる（placeOpenedTab）", () => {
    const place = (
      plan: Parameters<typeof placeOpenedTab>[1],
      asked: string,
      s = state(),
    ) => placeOpenedTab(s, plan, asked, "a", "w9", "made");

    it("一番後ろに入れ、最後に使っていたタブは変えない。--new なら、並びの一番下に作って入れる", () => {
      const s = place({ kind: "into", gid: "g1" }, "review");
      expect(order(s)[0]).toBe("g1 a:w1 a:w9");
      expect(gwsOf(s, "g1").term).toStrictEqual({ target: "a", ws: "w1" });
      const n = place({ kind: "new", name: "new" }, "new");
      expect(order(n).at(-1)).toBe("made a:w9");
      expect(gwsOf(n, "made").name).toBe("new");
    });

    it("待つ間に入れ先が閉じられていたら、その名前で作り直す。id で指していたら、番号の名前で作る", () => {
      const gone = { kind: "into", gid: "gone" } as const;
      expect(gwsOf(place(gone, " again "), "made").name).toBe("again");
      expect(gwsOf(place(gone, "gbbbbbbbbbb"), "made").name).toBe("");
    });

    it("--new で、待つ間に同じ名前のものが 1 つできていたら、そこに入れる", () => {
      const s = place({ kind: "new", name: "review" }, "review");
      expect(gwsOfTerm(s, "a", "w9")?.id).toBe("g1");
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

    function setup(
      opts: { connected?: boolean; refused?: string; listed?: boolean } = {},
    ) {
      let gws = state();
      const calls: unknown[] = [];
      const justCreated = new Set<string>();
      const session = {
        createWorkspace: async (...args: unknown[]) => {
          calls.push(args);
          if (opts.refused) throw new Error(opts.refused);
          return { id: "w9", termId: "t9" };
        },
      };
      const kind = opts.connected === false ? "connecting" : "connected";
      const open = createPaneOpen({
        sessions: {
          serveOf: () => session as never,
          states: () => ({ a: { kind } }) as never,
          workspaces: () => ({ a: opts.listed ? [{ id: "w9" }] : [] }) as never,
          labelOf: (t) => t,
        },
        gws: () => gws,
        setGws: (f) => void (gws = f(gws)),
        browser: true,
        justCreated,
      });
      return { open, calls, justCreated, gws: () => gws };
    }

    it("マシンにタブを作らせ、ワークスペースに入れて、ペインの id を返す。一覧の知らせがまだなら、整理が外さないように覚える", async () => {
      const t = setup();
      const ancestry = [{ pane: "t1" }];
      expect(await t.open("a", { ...rq, ancestry })).toStrictEqual({
        termId: "t9",
      });
      const { argv, env, name } = rq;
      expect(t.calls).toStrictEqual([["/src", { argv, env, name, ancestry }]]);
      expect(gwsOfTerm(t.gws(), "a", "w9")?.id).toBe("g1");
      expect([...t.justCreated]).toStrictEqual([termKey("a", "w9")]);

      const listed = setup({ listed: true });
      await listed.open("a", rq);
      expect(listed.justCreated.size).toBe(0);
    });

    it("入れ先が決まらない・マシンにつながっていないなら、頼まずに断る。マシンが断ったら、その理由を返し、ワークスペースは作らない", async () => {
      const ask = async (
        opts: Parameters<typeof setup>[0],
        more: Partial<PaneOpenRequest>,
      ) => {
        const t = setup(opts);
        const r = await t.open("a", { ...rq, ...more });
        expect(t.gws()).toStrictEqual(state());
        return [r, t.calls.length];
      };
      expect(await ask({}, { workspace: "nope" })).toStrictEqual([
        { error: T("paneOpen.err.noWorkspace", { name: "nope" }) },
        0,
      ]);
      expect(await ask({ connected: false }, {})).toStrictEqual([
        { error: T("err.session.notConnected", { machine: "a" }) },
        0,
      ]);
      expect(
        await ask({ refused: "used" }, { workspace: "n", new: true }),
      ).toStrictEqual([{ error: "used" }, 1]);
    });
  });
}
