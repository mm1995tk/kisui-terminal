// 新しいターミナルを始める要求（workspace.create・term.create・term.restart）に共通のこと：手元の設定の始め方を付けるかと、kisui serve に
// 断られた理由の文。何を付けるかは term_defaults.ts。
import { T } from "../../i18n/index.ts";
import { ErrorCode, RpcError } from "../../infrastructure/rpc/message.ts";
import type { Session } from "./session.ts";
import {
  TERM_DEFAULTS_CAPABILITY,
  type TermDefaults,
} from "./term_defaults.ts";

/**
 * マシンの、新しいターミナルが始まるフォルダとシェル（手元の設定）を読むもの。ターミナルを始める要求のたびに呼ぶ
 * （設定を変えた次のターミナルから効くように）。
 */
export type ReadTermDefaults = () => Promise<TermDefaults>;

/** s の先の kisui serve に渡す始め方。渡せない（設定を受け取っていない・古い serve）なら undefined で、設定も読まない。 */
export const defaultsFor = (
  s: Pick<Session, "has">,
  read: ReadTermDefaults | undefined,
): Promise<TermDefaults> | undefined =>
  read && s.has(TERM_DEFAULTS_CAPABILITY) ? read() : undefined;

/**
 * kisui serve が、始めるフォルダ dir を断った（invalid_params の data.reason が "dir"。workspace.create の requireDir・
 * term.create の dir）なら、その理由の文のエラー。ほかのエラーなら undefined。what は、開こうとしたもの（タブかペイン）。
 */
export function dirRefusal(
  e: unknown,
  dir: string,
  what: "tab" | "pane",
): Error | undefined {
  if (!(e instanceof RpcError) || e.code !== ErrorCode.InvalidParams)
    return undefined;
  const d = e.data as { reason?: unknown; why?: unknown } | undefined;
  if (d?.reason !== "dir") return undefined;
  const missing = d.why === "missing";
  if (what === "tab")
    return new Error(
      T(missing ? "err.term.dirMissing" : "err.term.dirForm", { dir }),
    );
  return new Error(
    T(missing ? "err.pane.dirMissing" : "err.pane.dirForm", { dir }),
  );
}

/**
 * シェルを付けた要求の返事。kisui serve がシェルを断った（そのマシンで実行できるファイルでない。invalid_params の data.reason が "shell"）
 * ときは、設定の直し方を添えた文にして投げ直す。
 */
export async function shellChecked<R>(reply: Promise<R>): Promise<R> {
  try {
    return await reply;
  } catch (e) {
    if (e instanceof RpcError && e.code === ErrorCode.InvalidParams) {
      const d = e.data as { reason?: unknown; shell?: unknown } | undefined;
      if (d?.reason === "shell")
        throw new Error(T("err.term.shell", { shell: String(d.shell ?? "") }));
    }
    throw e;
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const refusal = (data: object, code: number = ErrorCode.InvalidParams) =>
    new RpcError({ code, message: "no", data });

  it("始め方は、受けられる kisui serve にだけ、要求のたびに読み直して渡す", async () => {
    let reads = 0;
    const read = async () => ({ shell: `/bin/${++reads}` });
    const now = { has: (c: string) => c === TERM_DEFAULTS_CAPABILITY };
    expect(await defaultsFor(now, read)).toStrictEqual({ shell: "/bin/1" });
    expect(await defaultsFor(now, read)).toStrictEqual({ shell: "/bin/2" });
    expect(defaultsFor(now, undefined)).toBeUndefined();
    expect(defaultsFor({ has: () => false }, read)).toBeUndefined();
    expect(reads).toBe(2);
  });

  describe("断られた理由の文", () => {
    it("シェルを断られたら、直し方を添えた文で投げ、ほかの失敗はそのまま投げる", async () => {
      expect(await shellChecked(Promise.resolve(1))).toBe(1);
      const shell = refusal({ reason: "shell", shell: "/bin/none" });
      await expect(shellChecked(Promise.reject(shell))).rejects.toThrow(
        T("err.term.shell", { shell: "/bin/none" }),
      );
      const other = refusal({ reason: "dir" });
      await expect(shellChecked(Promise.reject(other))).rejects.toBe(other);
    });

    it.each([
      ["tab", "missing", "err.term.dirMissing"],
      ["tab", "form", "err.term.dirForm"],
      ["pane", "missing", "err.pane.dirMissing"],
      ["pane", "form", "err.pane.dirForm"],
    ] as const)("%s のフォルダを断られた（%s）", (what, why, key) => {
      const e = refusal({ reason: "dir", why });
      expect(dirRefusal(e, "/src", what)?.message).toBe(
        T(key, { dir: "/src" }),
      );
    });

    it("フォルダのことでない失敗は、フォルダのせいにしない", () => {
      for (const e of [
        new Error("dir"),
        refusal({ reason: "shell" }),
        refusal({ reason: "dir" }, ErrorCode.Busy),
      ])
        expect(dirRefusal(e, "/src", "tab")).toBeUndefined();
    });
  });
}
