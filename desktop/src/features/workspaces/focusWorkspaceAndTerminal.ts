// サイドバーの帯を押す・キーでワークスペースを移ったあと、そのワークスペースのペインにキーを向ける（#151）。
// 帯を押すとキーが外れる理由は、呼ぶ側（controller.ts の switchWorkspace）に書いてある。
// 依存は引数で受ける。

export interface WorkspaceRef {
  target: string;
  id: string;
}

export interface FocusWorkspaceAndTerminalDeps {
  /** kisui serve に移ると頼み、受け付けられたら GUI のフォーカスも移す（失敗や、あとの押下に上書きされたときは、例外を投げずに移らないまま返る） */
  focusWorkspace: (target: string, id: string) => Promise<void>;
  /** 今 GUI がフォーカスしているワークスペース */
  current: () => WorkspaceRef | null | undefined;
  /** 今使っているターミナルのペインにキーを向ける */
  focusTerminal: () => void;
}

/**
 * 移ったあと、頼んだワークスペースが GUI のフォーカスになっていれば、そこで最後に使っていたペインにキーを向ける。
 * 失敗したとき、返事を待つあいだに別の帯を押されたときは、向けない（キーは今のワークスペースのまま）。
 * focusWorkspace が例外を投げたときも、向けずにそのまま返す。
 */
export async function focusWorkspaceAndTerminal(
  deps: FocusWorkspaceAndTerminalDeps,
  target: string,
  id: string,
): Promise<void> {
  await deps.focusWorkspace(target, id);
  const f = deps.current();
  if (f?.target === target && f.id === id) deps.focusTerminal();
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  function setup(onFocus: (set: (f: WorkspaceRef) => void) => void) {
    let current: WorkspaceRef | undefined = { target: "local", id: "a" };
    const calls: string[] = [];
    const deps = {
      focusWorkspace: async (target: string, id: string) => {
        calls.push(`focus ${target}/${id}`);
        onFocus((f) => (current = f));
      },
      current: () => current,
      focusTerminal: () => calls.push("terminal"),
    };
    return { deps, calls };
  }

  describe("ワークスペースを開いたあとのフォーカス（#151）", () => {
    it("移れたら、そのワークスペースのペインにキーを向ける", async () => {
      const { deps, calls } = setup((set) => set({ target: "local", id: "b" }));
      await focusWorkspaceAndTerminal(deps, "local", "b");
      expect(calls).toStrictEqual(["focus local/b", "terminal"]);
    });
    it("戻る（A → B → A）ときも、戻った先のペインにキーを向ける", async () => {
      let at: WorkspaceRef = { target: "local", id: "a" };
      const calls: string[] = [];
      const deps = {
        focusWorkspace: async (target: string, id: string) => {
          at = { target, id };
        },
        current: () => at,
        focusTerminal: () => calls.push(`terminal ${at.id}`),
      };
      await focusWorkspaceAndTerminal(deps, "local", "b");
      await focusWorkspaceAndTerminal(deps, "local", "a");
      expect(calls).toStrictEqual(["terminal b", "terminal a"]);
    });
    it("あとの押下に上書きされて、GUI のフォーカスが頼んだ先でないときは向けない", async () => {
      const { deps, calls } = setup(() => {});
      await focusWorkspaceAndTerminal(deps, "local", "b");
      expect(calls).toStrictEqual(["focus local/b"]);
    });
    it("focusWorkspace が例外を投げても、向けずにそのまま返す", async () => {
      const calls: string[] = [];
      const deps = {
        focusWorkspace: async () => {
          throw new Error("no");
        },
        current: () => ({ target: "local", id: "a" }),
        focusTerminal: () => calls.push("terminal"),
      };
      await expect(
        focusWorkspaceAndTerminal(deps, "local", "b"),
      ).rejects.toThrow();
      expect(calls).toStrictEqual([]);
    });
  });
}
