// ワークスペースとタブの名前：画面に出す名前・付けられる名前の決まり・名前か id での指し方（`kisui` のコマンドが使う）。
// DOM も Tauri も Solid も使わない。

import { T } from "../../i18n/index.ts";
import type { GwsTab, WorkspaceId } from "../../infrastructure/rpc/protocol.ts";
import { gwsOfTerm, isGwsIdLike, type Gws, type GwsState } from "./model.ts";

/** 画面に出す名前。付けていなければ「ws1」。 */
export const displayName = (g: Pick<Gws, "name" | "num">): string =>
  g.name || autoName(g.num);

/** 名前を付けていないときの名前。 */
export const autoName = (num: number): string => `ws${num}`;

/** 画面に出す名前（displayName）が name（前後の空白は落とす）のワークスペース（並びの順。`kisui pane open --workspace`）。 */
export function gwsByName(s: GwsState, name: string): Gws[] {
  const n = name.trim();
  return n === "" ? [] : s.list.filter((g) => displayName(g) === n);
}

/**
 * `kisui pane open --workspace` の値 ref（前後の空白は落とす）が指すワークスペース（並びの順）。id の形（isGwsIdLike）で、
 * その id のワークスペースがあれば、それ 1 つ。そうでなければ、画面に出す名前が ref のもの（gwsByName）：id の形の名前を
 * 付けられなくする前（#502）に付けた名前のワークスペースも、今までどおり名前で指せる。
 */
export function gwsByRef(s: GwsState, ref: string): Gws[] {
  const r = ref.trim();
  const byId = isGwsIdLike(r) ? s.list.find((g) => g.id === r) : undefined;
  return byId ? [byId] : gwsByName(s, r);
}

/**
 * マシン target のターミナルのタブ ids（そのマシンの kisui serve のワークスペース）それぞれが入っているワークスペースの
 * id と画面に出す名前（gws.set でそのマシンに知らせる中身。ids の順）。どのワークスペースにも入っていないタブは載せない。
 */
export function gwsTabsOf(
  s: GwsState,
  target: string,
  ids: readonly WorkspaceId[],
): GwsTab[] {
  const out: GwsTab[] = [];
  for (const ws of ids) {
    const g = gwsOfTerm(s, target, ws);
    if (g) out.push({ workspaceId: ws, id: g.id, name: displayName(g) });
  }
  return out;
}

/** 名前の長さの上限（文字数。kisui serve のペインの名前と同じ）。 */
const MAX_NAME = 100;

/** 名前を付けられない理由。付けられるなら undefined。 */
function nameError(name: string): "too_long" | "control" | undefined {
  const n = name.trim();
  if ([...n].length > MAX_NAME) return "too_long";
  // eslint-disable-next-line no-control-regex
  if (/[\u0000-\u001f\u007f]/.test(n)) return "control";
  return undefined;
}

/** nameError の理由を、名前の入力欄に出す文にする。付けられる名前なら undefined。 */
export function nameErrorText(name: string): string | undefined {
  switch (nameError(name)) {
    case "too_long":
      return T("rename.err.tooLongMax", { max: MAX_NAME });
    case "control":
      return T("rename.err.control");
    default:
      return undefined;
  }
}

/**
 * ワークスペースの名前を付けられない理由を、名前の入力欄に出す文にする。付けられる名前なら undefined。
 * タブの名前の決まり（nameErrorText）に加えて、ワークスペースの id の形（isGwsIdLike）を断る：`kisui pane open --workspace` が
 * id として探す形なので、名前に使うと、名前で指せなくなる（kisui serve がペインの名前に id の形を断るのと同じ）。
 */
export function gwsNameErrorText(name: string): string | undefined {
  const n = name.trim();
  return (
    nameErrorText(n) ??
    (isGwsIdLike(n) ? T("rename.err.likeWorkspaceId", { name: n }) : undefined)
  );
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { workspaces } = await import("../../../tests/support/workspaces.ts");

  describe("名前", () => {
    it("付けていなければ番号の名前（ws1・ws2…）、付ければその名前を出す", () => {
      expect(displayName({ name: "", num: 7 })).toBe("ws7");
      expect(displayName({ name: "調査", num: 7 })).toBe("調査");
    });

    it("長すぎる名前と、制御文字の入った名前は、別の理由で断る", () => {
      for (const ok of ["", "調査", "a".repeat(MAX_NAME)])
        expect(nameErrorText(ok), ok).toBeUndefined();
      expect(nameErrorText("a".repeat(MAX_NAME + 1))).toBe(
        T("rename.err.tooLongMax", { max: MAX_NAME }),
      );
      expect(nameErrorText("a\nb")).toBe(T("rename.err.control"));
    });

    it("ワークスペースの名前には、ワークスペースの id の形も使えない（#502）", () => {
      const id = "gaaaaaaaaaa";
      expect(nameErrorText(id)).toBeUndefined();
      expect(gwsNameErrorText(` ${id} `)).toBe(
        T("rename.err.likeWorkspaceId", { name: id }),
      );
      expect(gwsNameErrorText("a\nb")).toBe(nameErrorText("a\nb"));
      expect(gwsNameErrorText("review")).toBeUndefined();
    });
  });

  describe("ワークスペースを指す", () => {
    const A = "gaaaaaaaaaa";
    const B = "gbbbbbbbbbb";
    const s = workspaces(
      { [A]: [], [B]: [], g3: [], g4: [] },
      {
        [A]: { name: "dup" },
        [B]: { name: "dup" },
        g3: { name: "gzzzzzzzzzz" },
      },
    );

    it.each([
      [" dup ", [A, B]],
      ["ws4", ["g4"]],
      ["ws1", []], // 名前を付けると、番号の名前では指せない
      ["", []],
      [B, [B]],
      ["gcccccccccc", []],
      ["gzzzzzzzzzz", ["g3"]], // 前の版で付けた、id の形の名前
    ])(
      "「%s」は、id の形なら id として、無ければ画面に出す名前で探す",
      (ref, ids) => {
        expect(gwsByRef(s, ref).map((g) => g.id)).toStrictEqual(ids);
      },
    );

    it("kisui serve には、そのマシンのタブごとに、入っているワークスペースの id と画面に出す名前を知らせる", () => {
      const t = workspaces(
        { g1: ["a:w1", "a:w2"], g2: ["b:w1"] },
        { g1: { name: "review" } },
      );
      expect(gwsTabsOf(t, "a", ["w2", "w1", "w9"])).toStrictEqual([
        { workspaceId: "w2", id: "g1", name: "review" },
        { workspaceId: "w1", id: "g1", name: "review" },
      ]);
      expect(gwsTabsOf(t, "b", ["w1"])).toStrictEqual([
        { workspaceId: "w1", id: "g2", name: "ws2" },
      ]);
    });
  });
}
