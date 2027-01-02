// `kisui mascot`（#517）：Pane の中のコマンドが Window に頼む、キャラクターの Command（mascot.select・mascot.reload と、一覧）。
// window_run.ts の受け持ちの表を作る。行うことはキー操作と同じ（mascot-store.ts）で、mascot.select は Dialog を開かず、選ぶ
// キャラクターの名前を引数で受ける。画面にも Tauri にも触らない。
//
// 届く範囲：どれも remote を書かず、手元の PC の Pane の頼みだけを受ける（mascot.select は手元の設定 config.local.toml に書く）。
import { T } from "../../i18n/index.ts";
import {
  argString,
  WindowCommandError,
  type WindowCommandTable,
} from "../commands/window_run.ts";
import type { MascotStore } from "./mascot-store.ts";

/** `kisui mascot list --json` の答え（app/cli/global.go の mascotList と同じ形）。 */
export interface MascotListInfo {
  /** 今選んでいるキャラクターの名前。選んでいなければ null */
  current: string | null;
  /** 選べるキャラクター。使えないものは error に理由 */
  entries: { name: string; error: string | null }[];
}

/** キャラクターの Command の受け持ちの表を作る。 */
export function createMascotCommands(deps: {
  mascot: Pick<MascotStore, "choose" | "reloadCurrent" | "list">;
}): WindowCommandTable {
  /** キャラクターを替えた・読み直した結果。できなかったら断る。 */
  function failed(f: { title: string; error: string } | undefined) {
    if (f) throw new WindowCommandError(`${f.title}: ${f.error}`);
  }

  return {
    "mascot.list": {
      run: async (): Promise<MascotListInfo> => {
        const l = await deps.mascot.list();
        return {
          current: l.current,
          entries: l.entries.map((e) => ({ name: e.name, error: e.error })),
        };
      },
    },

    "mascot.select": {
      run: async (args) => {
        const name = argString(args, "name").trim();
        if (name === "")
          throw new WindowCommandError(
            T("windowRun.err.arg", { name: "name" }),
          );
        failed(await deps.mascot.choose(name));
        return { name };
      },
    },

    "mascot.reload": {
      run: async () => {
        failed(await deps.mascot.reloadCurrent());
      },
    },
  };
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { askerOf } = await import("../../../tests/support/window_commands.ts");

  /** failure は、キャラクターを替える・読み直すのに失敗した理由 */
  function setup(failure?: { title: string; error: string }) {
    const calls: unknown[] = [];
    const table = createMascotCommands({
      mascot: {
        choose: async (name) => {
          calls.push(["choose", name]);
          return failure;
        },
        reloadCurrent: async () => {
          calls.push("reload");
          return failure;
        },
        list: async () => ({
          root: "/home/u/.config/kisui-terminal/mascot",
          current: "cat",
          entries: [
            { name: "cat", error: null },
            { name: "dog", error: "no mascot.toml" },
          ],
        }),
      },
    });
    return { table, calls, ask: askerOf(table) };
  }

  it("mascot.list は、名前と使えない理由だけを返す（手元の置き場所は返さない）", async () => {
    expect(await setup().ask("mascot.list")).toStrictEqual({
      result: {
        current: "cat",
        entries: [
          { name: "cat", error: null },
          { name: "dog", error: "no mascot.toml" },
        ],
      },
    });
  });

  it("mascot.select は、引数の名前（前後の空白は除く）で選ぶ。名前が無ければ断る", async () => {
    const { calls, ask } = setup();
    expect(await ask("mascot.select", { name: " cat " })).toStrictEqual({
      result: { name: "cat" },
    });
    for (const args of [{ name: " " }, {}])
      expect(await ask("mascot.select", args)).toHaveProperty("error");
    await ask("mascot.reload");
    expect(calls).toStrictEqual([["choose", "cat"], "reload"]);
  });

  it("替えられない・読み直せないなら、その理由で断る", async () => {
    const { ask } = setup({ title: "Cannot", error: "broken" });
    for (const command of ["mascot.select", "mascot.reload"])
      expect(await ask(command, { name: "cat" }), command).toStrictEqual({
        error: "Cannot: broken",
      });
  });

  it("どれも、リモートの Machine の Pane の頼みは断る", async () => {
    const { table, calls, ask } = setup();
    for (const command of Object.keys(table))
      expect(
        await ask(command, { name: "cat" }, "dev-vm"),
        command,
      ).toHaveProperty("error");
    expect(calls).toStrictEqual([]);
  });
}
