// Workspace context（#607）に覚える値（URL・パス・題・Machine の名前）の「正しい形」。人に見せる値・覚える値・`kisui workspace context` が
// 出す値は、同じ文字列にする。正しい形は、断る字を並べるのではなく、許す字を決める：Unicode の文字・結合記号・数字・句読点・記号の
// うち描かれる字（範囲は allowed_chars.ts。もとは app/core/contextrule/allowed.json）と、ただ 1 つの空白 U+0020（2 つ続かず、
// 先頭と末尾に無い）。URL は ASCII の見える字だけで、http:// か https:// で始まり、ユーザー名とパスワードが無い。
// 同じ決まりを 3 か所に書いている（kisui の app/core/contextrule・native 側の native/src/context_rule.rs・ここ）。3 か所とも、同じ表
// （app/core/contextrule/cases.json）でテストする。
// 値を正しい形に直す（URL を読んで書き戻した形にする・題の空白をそろえる）のは native 側だけ（saved.ts の fix。ここは直さない）。
// 入力欄に打ったもの・今見ているもの・`kisui workspace context add` の引数は、native 側に直してもらってから、人に見せて覚える。
// ここの判定は、native 側が直した値と、覚えたファイルから読んだ値が、正しい形かをもう一度確かめるのに使う（開くとき・
// `kisui workspace context` が出すとき・確認の欄に名前を出すとき）。

import { T } from "../../i18n/index.ts";
import { ALLOWED, LIMITS } from "./allowed_chars.ts";

/** 題の長さの上限（コードポイントの数。3 か所で同じ数え方）。 */
const MAX_TITLE = LIMITS.titleChars;

const bytes = (v: string): number => new TextEncoder().encode(v).length;

/** 許す字か（allowed_chars.ts の範囲にあるか。U+0020 は入らない）。 */
function isAllowed(c: string | undefined): boolean {
  if (c === undefined) return false;
  const cp = c.codePointAt(0)!;
  // ALLOWED は、始まりと終わりを交互に並べたもの。cp 以上の終わりを持つ最初の範囲を探す
  let lo = 0;
  let hi = ALLOWED.length / 2;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (ALLOWED[mid * 2 + 1]! < cp) lo = mid + 1;
    else hi = mid;
  }
  return lo < ALLOWED.length / 2 && ALLOWED[lo * 2]! <= cp;
}

/** 絵文字か文字かの出し方を選ぶ字（U+FE0E・U+FE0F）。 */
const isEmojiSelector = (c: string | undefined): boolean =>
  c === "\ufe0e" || c === "\ufe0f";

/**
 * 許す字と、その間の 1 つずつの U+0020 だけでできているか（先頭と末尾に空白は無い）。だめなら、chars（許す字でない字がある）か
 * spaces（空白が続いている・先頭か末尾にある）。
 * 絵文字に要る 3 つの字は、どの範囲にも無いが、決まった場所にだけ書ける：出し方を選ぶ字（U+FE0E・U+FE0F）は許す字の直後、
 * ゼロ幅の接合子（U+200D）は、許す字の直後か、そういう出し方を選ぶ字の直後。
 */
function textProblem(v: string): "chars" | "spaces" | undefined {
  const cs = [...v];
  let spaces = false;
  for (const [i, c] of cs.entries()) {
    if (c === " ") {
      spaces ||= i === 0 || i === cs.length - 1 || cs[i - 1] === " ";
    } else if (isEmojiSelector(c)) {
      if (!isAllowed(cs[i - 1])) return "chars";
    } else if (c === "\u200d") {
      if (
        !isAllowed(cs[i - 1]) &&
        !(isEmojiSelector(cs[i - 1]) && isAllowed(cs[i - 2]))
      )
        return "chars";
    } else if (!isAllowed(c)) return "chars";
  }
  return spaces ? "spaces" : undefined;
}

/**
 * 値が正しい形でない理由（native 側の context_rule.rs の Problem と同じ名前。native 側が直せなかったときも、これで答える）。
 */
export type Problem =
  | "url"
  | "userinfo"
  | "path"
  | "chars"
  | "spaces"
  | "long"
  | "titleLong"
  | "form";

/** 理由を、人に出す文にする。 */
export function problemText(p: Problem): string {
  switch (p) {
    case "url":
      return T("workspaceContext.err.url");
    case "userinfo":
      return T("workspaceContext.err.userinfo");
    case "path":
      return T("workspaceContext.err.path");
    case "chars":
      return T("workspaceContext.err.chars");
    case "spaces":
      return T("workspaceContext.err.spaces");
    case "long":
      return T("workspaceContext.err.long");
    case "titleLong":
      return T("workspaceContext.err.titleLong", { max: MAX_TITLE });
    case "form":
      return T("workspaceContext.err.form");
  }
}

const PROBLEMS: readonly string[] = [
  "url",
  "userinfo",
  "path",
  "chars",
  "spaces",
  "long",
  "titleLong",
  "form",
] satisfies Problem[];

/** native 側の答えの理由か（知らない名前は、理由として受けない）。 */
export const isProblem = (v: unknown): v is Problem =>
  typeof v === "string" && PROBLEMS.includes(v);

function urlShape(v: string): Problem | undefined {
  if (bytes(v) > LIMITS.urlBytes) return "long";
  if (!/^[\x21-\x7e]*$/.test(v)) return "chars";
  const host = /^https?:\/\/([^/?#\\]*)/.exec(v)?.[1];
  if (host === undefined || host === "") return "url";
  return host.includes("@") ? "userinfo" : undefined;
}

function pathShape(v: string): Problem | undefined {
  if (!(v.startsWith("/") || v === "~" || v.startsWith("~/"))) return "path";
  return textProblem(v) ?? (bytes(v) > LIMITS.pathBytes ? "long" : undefined);
}

function titleShape(v: string): Problem | undefined {
  return (
    textProblem(v) ?? ([...v].length > MAX_TITLE ? "titleLong" : undefined)
  );
}

const told = (p: Problem | undefined): string | undefined =>
  p === undefined ? undefined : problemText(p);

/**
 * URL が、字の決まりに合わなければ理由：ASCII の見える字（U+0021〜U+007E）だけ、小文字の http:// か https:// で始まり、
 * ホストの部分（次の `/`・`?`・`#`・`\` まで）が空でなく、`@` が無い（ユーザー名とパスワードが無い）。
 * 読んで書き戻した形（href）と同じかは、native 側だけが確かめる（覚えるとき。ここは、字の決まりだけ）。
 */
export const urlProblem = (v: string): string | undefined => told(urlShape(v));

/**
 * パスが正しい形でなければ理由：絶対パスか ~・~/…（相対パスと ~user の形は断る）で、許す字と 1 つずつの空白だけ、末尾に空白は無い。
 */
export const pathProblem = (v: string): string | undefined =>
  told(pathShape(v));

/** 題が正しい形でなければ理由（空の題は正しい形）。 */
export const titleProblem = (v: string): string | undefined =>
  told(titleShape(v));

/**
 * 名前（Machine・Terminal tab・ワークスペース）が、出してよい形か（題と同じ字と空白の決まり。空の名前も形は正しい）。
 */
export const isShownName = (v: string): boolean =>
  textProblem(v) === undefined && bytes(v) <= LIMITS.nameBytes;

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { readFileSync } = await import("node:fs");

  const rule = (file: string) =>
    JSON.parse(readFileSync(`app/core/contextrule/${file}`, "utf8"));

  it("正しい形かを、kisui・native 側と同じ表のとおりに答える", () => {
    const judge: Record<string, (v: string) => boolean> = {
      url: (v) => urlProblem(v) === undefined,
      path: (v) => pathProblem(v) === undefined,
      title: (v) => titleProblem(v) === undefined,
      name: isShownName,
    };
    const { cases } = rule("cases.json") as {
      cases: { kind: string; note: string; in: string; ok: boolean }[];
    };
    for (const c of cases)
      expect(judge[c.kind]!(c.in), `${c.kind}: ${c.note}`).toBe(c.ok);
  });

  it("許す字の表の写し（allowed_chars.ts）は、もとの表と同じで、小さい順に並ぶ（二分探索で引くので）。違えば scripts/build-contextrule.sh で作り直す", () => {
    const table = rule("allowed.json") as { allowed: string[]; limits: object };
    const flat = table.allowed.flatMap((r) =>
      r.split("-").map((x) => parseInt(x, 16)),
    );
    expect(ALLOWED).toStrictEqual(flat);
    expect(LIMITS).toStrictEqual(table.limits);
    expect(ALLOWED).toStrictEqual([...ALLOWED].sort((a, b) => a - b));
  });
}
