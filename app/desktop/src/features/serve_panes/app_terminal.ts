// App のペインの隣のターミナル：App（エディタなど）の頼みで出し、隠し、行を走らせる。Main Window と Detached Window の画面で使う。
import type { AppTerminalAct } from "../apps/port.ts";
import { closeRefusal } from "../sessions/closing.ts";
import { T } from "../../i18n/index.ts";
import type { TermId } from "../../infrastructure/rpc/protocol.ts";
import { RpcError } from "../../infrastructure/rpc/message.ts";
import type { TermGroup } from "./group.ts";
import type { PaneProgram } from "./program.ts";

/** 足したばかりのシェルが、設定ファイルのコマンドを終えるのを待つ間隔（ms）と回数。 */
const START_WAIT_MS = 100;
const START_TRIES = 20;

const running = (e: unknown) => closeRefusal(e, false) === "running";

/** ターミナル link のシェルに、フォルダ path へ移ってもらう。断られたら、人に見せる理由を持って投げる。 */
async function cd(
  link: PaneProgram | undefined,
  path: string,
  /** 足したばかりか */
  fresh: boolean,
): Promise<void> {
  for (let left = fresh ? START_TRIES : 1; link; left--)
    try {
      return await link.cd(path);
    } catch (e) {
      if (!running(e))
        throw new Error(
          T("err.cd.send", {
            error: e instanceof RpcError ? e.reason : String(e),
          }),
        );
      if (left <= 1) throw new Error(T("err.cd.running"));
      await new Promise((r) => setTimeout(r, START_WAIT_MS));
    }
}

/**
 * App のペイン pane（ターミナルの場所に出している App なら、そのターミナル）の隣のターミナルに頼む関数を作る。ペイン 1 つに 1 つ作り、
 * 使い続ける。cd が断られたら、理由を持って失敗する。
 */
export function createAppTerminal(deps: {
  pane: string;
  /** App のペインのあるタブ。無ければ undefined */
  group: () => TermGroup | undefined;
  /** キーを向けているペインだけを出しているか */
  zoomed: () => boolean;
  /** キーを向けているペインだけを出す */
  zoom: () => void;
  /** 隠しているペインを戻し、ターミナル id にキーを向ける */
  show: (id: TermId) => void;
  /** App のペインを下に分けて、環境変数 env を渡してターミナルを足し、キーを向ける。足せなければ undefined */
  split: (
    env: Readonly<Record<string, string>> | undefined,
  ) => Promise<TermId | undefined>;
}): (
  act: AppTerminalAct,
  text: string,
  env?: Readonly<Record<string, string>>,
) => Promise<void> {
  const { pane } = deps;
  /**
   * 足したターミナル。App のペイン 1 つに 1 つを、使い回す。画面を作り直したあとは、App のペインを下に分けて足したターミナルを、
   * それとみなす。App がターミナルの場所に出ているときは、人が前に分けたターミナルかもしれないので、字を打ち込む頼みではみなさない
   */
  let made: TermId | undefined;
  /** 最後の頼み。足し終わる前に次の頼みが来ても、2 つ足さないように、順に行う */
  let last: Promise<void> = Promise.resolve();

  async function run(
    act: AppTerminalAct,
    text: string,
    env: Readonly<Record<string, string>> | undefined,
  ): Promise<void> {
    const g = deps.group();
    if (!g) return;
    const types = act === "run" || act === "paste" || act === "cd";
    const sure = !types || g.extras.some((x) => x.id === pane);
    const link = () =>
      g.list.find((l) => l.id === made) ??
      (sure ? g.list : []).find((l) => {
        const p = g.placeOf(l.id);
        return p?.target === pane && p.dir === "down";
      });
    const used = link();
    const seen = !!used && !deps.zoomed();
    if (act === "hide" || (act === "toggle" && seen)) {
      // 隠すのは、App のペインだけを出すこと（ターミナルは止めない）
      if (!seen) return;
      g.activatePane(pane);
      deps.zoom();
      return;
    }
    // 断られたら、キーは App に残す
    if (used && act === "cd") await cd(used, text, false);
    if (used) deps.show(used.id);
    else {
      made = await deps.split(env);
      if (made === undefined) return;
    }
    if (act === "cd") {
      if (!used) await cd(link(), text, true);
    } else if (types)
      link()?.input(
        new TextEncoder().encode(act === "run" ? `${text}\r` : text),
      );
  }

  return (act, text, env) => {
    const work = last.then(() => run(act, text, env));
    last = work.catch(() => {});
    return work;
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { ErrorCode } = await import("../../infrastructure/rpc/message.ts");
  const { TermGroup } = await import("./group.ts");
  const { appPane, fakeProgram, fakeTermPort } =
    await import("../../../tests/support/term_port.ts");
  type FakeProgram = import("../../../tests/support/term_port.ts").FakeProgram;
  type TermLayout = import("./group.ts").TermLayout;

  /** App のペイン pane のあるタブ at と、その隣のターミナルに頼む関数。 */
  function setup(pane: string, at: Omit<TermLayout, "id">) {
    const f = fakeTermPort();
    const g = new TermGroup(
      f.port,
      fakeProgram,
      { id: "w1", focused: pane, ...at },
      () => {},
    );
    const state = { zoomed: false };
    const ask = createAppTerminal({
      pane,
      group: () => g,
      zoomed: () => state.zoomed,
      zoom: () => void (state.zoomed = true),
      show: (id) => {
        state.zoomed = false;
        g.activate(id);
      },
      split: async (env) =>
        (await g.add("down", pane, { env })) ? g.activeId : undefined,
    });
    return {
      f,
      g,
      state,
      ask,
      /** 足すのに頼んだ、分けたペインと環境変数 */
      splits: () =>
        f.params("term.create").map((p) => [p.split, p.env ?? null]),
      /** ターミナル id に打った字 */
      typed: (id: string) =>
        (g.list.find((l) => l.id === id) as FakeProgram).typed,
    };
  }
  const at = { terms: ["t1"], extras: [appPane()] };

  it("最初の頼みで下に分けて足し、次からは同じものを使う。続けて頼んでも、足すのは 1 つ", async () => {
    const { g, ask, splits, typed } = setup("x1", at);
    await ask("hide", ""); // まだ無いものは隠さない
    const env = { SOCKET: "/s" };
    await Promise.all([ask("run", "make", env), ask("paste", "x")]);
    expect(splits()).toStrictEqual([[{ target: "x1", dir: "down" }, env]]);
    expect(typed("t10")).toStrictEqual(["make\r", "x"]);
    expect(g.activeId).toBe("t10");
  });

  it("隠すと App のペインだけを出してキーを戻し、もう一度頼むと出す", async () => {
    const { g, state, ask } = setup("x1", at);
    await ask("toggle", "");
    for (const [zoomed, active] of [
      [true, "x1"],
      [false, "t10"],
    ] as const) {
      await ask("toggle", "");
      expect([state.zoomed, g.activeId]).toStrictEqual([zoomed, active]);
    }
  });

  describe("画面を作り直したあと", () => {
    it("App のペインを下に分けたターミナルを、また使う", async () => {
      const { ask, splits, typed } = setup("x1", {
        terms: ["t1", "t2"],
        extras: [appPane()],
        places: { t2: { target: "x1", dir: "down" } },
      });
      await ask("run", "ls");
      expect(splits()).toStrictEqual([]);
      expect(typed("t2")).toStrictEqual(["ls\r"]);
    });

    it("ターミナルの場所に出した App では、人が前に分けたターミナルかもしれないので、出すだけで、打ち込まない", async () => {
      const { g, state, ask, splits, typed } = setup("t1", {
        terms: ["t1", "t2"],
        extras: [appPane("x1", "t1")],
        places: { t2: { target: "t1", dir: "down" } },
      });
      await ask("show", "");
      expect(g.activeId).toBe("t2");
      expect(splits()).toStrictEqual([]);
      await ask("run", "make");
      expect(splits()).toStrictEqual([[{ target: "t1", dir: "down" }, null]]);
      expect([typed("t2"), typed("t10")]).toStrictEqual([[], ["make\r"]]);
      await ask("hide", "");
      expect([state.zoomed, g.activeId]).toStrictEqual([true, "t1"]);
    });
  });

  it("cd は、シェルが前面にいるときだけ移る。足したばかりのシェルは待つ。断られたら、キーを移さず、理由を持って失敗する", async () => {
    const { f, g, ask, typed } = setup("x1", at);
    /** この回数だけ、プログラムが動いていると断る */
    let refuse = 1;
    f.handlers["term.cd"] = () =>
      refuse-- > 0
        ? new RpcError({
            code: ErrorCode.Busy,
            message: "busy",
            data: { reason: "running" },
          })
        : {};
    await ask("cd", "/a/it's"); // 設定ファイルのコマンドを動かしている間は待つ
    const cd = { termId: "t10", path: "/a/it's" };
    expect(f.params("term.cd")).toStrictEqual([cd, cd]);
    expect(g.activeId).toBe("t10");

    g.activateExtra("x1");
    refuse = 1;
    await expect(ask("cd", "/b")).rejects.toThrow(T("err.cd.running"));
    expect(f.params("term.cd").length).toBe(3);
    expect(g.activeId).toBe("x1");
    f.handlers["term.cd"] = () => new Error("closed");
    await expect(ask("cd", "/b")).rejects.toThrow(
      T("err.cd.send", { error: "Error: closed" }),
    );

    // 断られたあとの頼みは、続けて行う
    delete f.handlers["term.cd"];
    await ask("cd", "/b");
    expect(g.activeId).toBe("t10");
    expect(typed("t10")).toStrictEqual([]);
  });
}
