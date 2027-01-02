// native 側（workspace_context.rs）の答えを読む：項目を直した答えと、覚えたファイルを読んだ答え。形の違うものは捨てる。

import { T } from "../../i18n/index.ts";
import { MAX_ITEMS, sameItem, type ContextItem } from "./items.ts";
import { isMemoId } from "./memo.ts";
import {
  isProblem,
  isShownName,
  pathProblem,
  problemText,
  titleProblem,
  urlProblem,
} from "./shape.ts";

/** native 側が読んだもの 1 つ。形の違うものは undefined（中身の決まりは native 側が確かめてある）。 */
function itemFromLoaded(v: unknown): ContextItem | undefined {
  if (typeof v !== "object" || v === null) return undefined;
  const { kind, url, machine, path, title, id } = v as Record<string, unknown>;
  const t = typeof title === "string" ? title : "";
  if (kind === "url" && typeof url === "string") {
    const { titleFrom } = v as Record<string, unknown>;
    if (titleFrom === undefined) return { kind, url, title: t };
    // 印は、題があるときの "page" だけを受ける。ほかの印の付いた題は、出どころが分からないので捨てる
    // （native 側の workspace_context.rs の fix と同じ決まり）
    return titleFrom === "page" && t !== ""
      ? { kind, url, title: t, titleFrom }
      : { kind, url, title: "" };
  }
  if (kind === "memo" && typeof id === "string" && isMemoId(id))
    return { kind, id, title: t };
  if (
    kind === "path" &&
    typeof machine === "string" &&
    typeof path === "string"
  )
    return { kind, machine, path, title: t };
  return undefined;
}

/**
 * native 側が項目を直した答え（workspace_context.rs の Fixed）を読む。直した項目か、直せなかった理由（人に出す文）。
 * 形の違う答えは、理由にする。直した項目は、ここの判定にもう一度通す（native 側と画面の決まりが食い違ったら、覚えない側に倒す）。
 */
export function fixedFrom(
  v: unknown,
): { item: ContextItem } | { error: string } {
  if (typeof v === "object" && v !== null) {
    const { item, problem } = v as Record<string, unknown>;
    if (isProblem(problem)) return { error: problemText(problem) };
    const got = itemFromLoaded(item);
    if (got) {
      const bad =
        (got.kind === "url"
          ? urlProblem(got.url)
          : got.kind === "path"
            ? (pathProblem(got.path) ??
              (got.machine !== "" && isShownName(got.machine)
                ? undefined
                : problemText("form")))
            : undefined) ?? titleProblem(got.title);
      return bad === undefined ? { item: got } : { error: bad };
    }
  }
  return { error: T("workspaceContext.err.fixAnswer") };
}

/** native 側が読んだもの（ワークスペースの id → 項目）。形の違うもの・同じものの 2 つ目は捨てる。 */
function workspacesFrom(v: unknown): Record<string, ContextItem[]> {
  const out: Record<string, ContextItem[]> = {};
  if (typeof v !== "object" || v === null || Array.isArray(v)) return out;
  for (const [id, raw] of Object.entries(v as Record<string, unknown>)) {
    if (!Array.isArray(raw)) continue;
    const items: ContextItem[] = [];
    for (const x of raw as unknown[]) {
      const item = itemFromLoaded(x);
      if (item && !items.some((y) => sameItem(y, item))) items.push(item);
    }
    if (items.length > 0) out[id] = items.slice(0, MAX_ITEMS);
  }
  return out;
}

/**
 * native 側が、覚えたファイルを読むとき・覚えるときに片付けた数（workspace_context.rs の TidyReport）。覚えたファイルに、今の決まりに
 * 合わない値があったとき（前の版が覚えたもの・手で書き換えたもの）に、native 側が直し、直せないものは外して控えのファイルに書く。
 */
export interface TidyReport {
  /** 直した項目の数（URL を読んで書き戻した形にした・題の空白をそろえた） */
  fixed: number;
  /** 項目ごと外した数 */
  dropped: number;
  /** 題だけを外した数（項目は残した） */
  untitled: number;
  /** 外したものを、元の値のまま書いた控えのファイル（外したものが無ければ undefined） */
  droppedFile: string | undefined;
}

/** native 側の答えから、片付けた数を読む（形の違うものは 0）。 */
export function tidyFrom(v: unknown): TidyReport {
  const o = (typeof v === "object" && v !== null ? v : {}) as Record<
    string,
    unknown
  >;
  const n = (x: unknown): number =>
    typeof x === "number" && Number.isSafeInteger(x) && x > 0 ? x : 0;
  return {
    fixed: n(o.fixed),
    dropped: n(o.dropped),
    untitled: n(o.untitled),
    droppedFile: typeof o.droppedFile === "string" ? o.droppedFile : undefined,
  };
}

/**
 * native 側が読んだもの（workspace_context.rs の Loaded）：片付けたあとの一覧（ワークスペースの id → 項目）、片付けた数、
 * 片付けたものをまだファイルに書けていないか（pending。この間、native 側は覚える頼みを断る）。
 */
export function fromLoaded(v: unknown): {
  workspaces: Record<string, ContextItem[]>;
  tidy: TidyReport;
  pending: boolean;
} {
  const o = (typeof v === "object" && v !== null ? v : {}) as Record<
    string,
    unknown
  >;
  return {
    workspaces: workspacesFrom(o.workspaces),
    tidy: tidyFrom(v),
    pending: o.pending === true,
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { dir, memo, url } =
    await import("../../../tests/support/context_os.ts");

  describe("項目を直した答え", () => {
    it("ここの判定にも通ったものだけを受ける", () => {
      for (const item of [
        url("https://a.example/", "A"),
        dir("dev", "/srv", "S"),
        memo("手順"),
      ])
        expect(fixedFrom({ item })).toStrictEqual({ item });
      for (const item of [
        url("https://a.example/a b"),
        url("https://a.example/", "a  b"),
        dir("dev", "srv"),
        dir("", "/srv"),
        dir("a\u202eb", "/srv"),
      ])
        expect(fixedFrom({ item }), JSON.stringify(item)).toHaveProperty(
          "error",
        );
    });

    it("直せなかった理由ごとに文が違う。知らない理由・形の違う答えも、理由にする", () => {
      const reason = (problem: string) => fixedFrom({ field: "url", problem });
      expect(reason("userinfo")).not.toStrictEqual(reason("chars"));
      for (const v of [
        { field: "url", problem: "userinfo" },
        { field: "x", problem: "y" },
        { item: { kind: "x" } },
        {},
        null,
        "x",
      ])
        expect(fixedFrom(v), JSON.stringify(v)).toStrictEqual({
          error: expect.stringMatching(/./),
        });
    });
  });

  describe("覚えたファイルを読んだ答え", () => {
    const ID = "g0123456789";
    const items = (...list: unknown[]) =>
      fromLoaded({ workspaces: { [ID]: list } }).workspaces[ID];
    const none = { fixed: 0, dropped: 0, untitled: 0, droppedFile: undefined };

    it("形の違う項目と、同じものの 2 つ目は捨てる", () => {
      const [a, b, m] = [
        url("https://a.example/", "A"),
        dir("dev", "~/work"),
        memo("手順"),
      ];
      expect(
        items(
          a,
          url("https://a.example/", "again"),
          { kind: "path", machine: "dev", path: "~/work" },
          m,
          memo("2 つ目"),
          { kind: "memo", id: "../../etc/passwd" },
          { kind: "memo", text: "x" },
          { kind: "url" },
          { kind: "path", path: "/srv" },
          "text",
          null,
        ),
      ).toStrictEqual([a, b, m]);
    });

    it('ページから取った題の印は、題のある "page" だけを受ける。ほかの印の付いた題は、出どころが分からないので捨てる', () => {
      const [a, b, c] = ["a", "b", "c"].map((h) => `https://${h}.example/`);
      expect(
        items(
          { ...url(a!, "A"), titleFrom: "page" },
          { ...url(b!, "B"), titleFrom: "x" },
          { ...url(c!), titleFrom: "page" },
        ),
      ).toStrictEqual([
        { ...url(a!, "A"), titleFrom: "page" },
        url(b!),
        url(c!),
      ]);
    });

    it("片付けた数と控えのファイル、まだ書けていないかを読む", () => {
      const tidy = {
        fixed: 1,
        dropped: 2,
        untitled: 3,
        droppedFile: "/d.json",
      };
      expect(
        fromLoaded({
          workspaces: {
            [ID]: [url("https://a.example/")],
            gabcdefghij: "x",
            gzzzzzzzzzz: [],
          },
          ...tidy,
          pending: true,
        }),
      ).toStrictEqual({
        workspaces: { [ID]: [url("https://a.example/")] },
        tidy,
        pending: true,
      });
    });

    it("形の違う答えは、何も無いものとして読む", () => {
      for (const v of [
        undefined,
        null,
        "x",
        1,
        [],
        { workspaces: [], fixed: -1, dropped: "2", pending: "yes" },
      ])
        expect(fromLoaded(v)).toStrictEqual({
          workspaces: {},
          tidy: none,
          pending: false,
        });
    });
  });
}
