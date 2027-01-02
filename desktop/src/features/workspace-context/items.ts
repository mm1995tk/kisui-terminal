// Workspace context（#607）の項目と、その決まり。ワークスペースごとに覚える、作業に使う URL と、ほかのフォルダへのパス。
// native 側がデータのフォルダの `workspace-context.json` に覚える（native/src/workspace_context.rs。形は ContextItem と同じ）。
// 並びは足した順（新しいものが下）。同じ URL・同じマシンの同じパスは 1 つだけ持つ。
// 覚える値（URL・パス・題・Machine の名前）は、どれも「正しい形」の文字列で、人に見せる値・覚える値・`kisui workspace context` が
// 出す値は同じ文字列にする。正しい形は、断る字を並べるのではなく、許す字を決める：Unicode の文字・結合記号・数字・句読点・記号の
// うち描かれる字（範囲は allowedChars.ts。もとは core/contextrule/allowed.json）と、ただ 1 つの空白 U+0020（2 つ続かず、
// 先頭と末尾に無い）。URL は ASCII の見える字だけで、http:// か https:// で始まり、ユーザー名とパスワードが無い。
// 同じ決まりを 3 か所に書いている（kisui の core/contextrule・native 側の native/src/context_rule.rs・ここ）。3 か所とも、同じ表
// （core/contextrule/cases.json）でテストする。
// 値を正しい形に直す（URL を読んで書き戻した形にする・題の空白をそろえる）のは native 側だけ（store.ts の fix。ここは直さない）。
// 入力欄に打ったもの・今見ているもの・`kisui workspace context add` の引数は、native 側に直してもらってから、人に見せて覚える。
// ここの判定（urlProblem・pathProblem・titleProblem・nameProblem）は、native 側が直した値と、覚えたファイルから読んだ値が、
// 正しい形かをもう一度確かめるのに使う（開くとき・`kisui workspace context` が出すとき・確認の欄に名前を出すとき）。
// パスが今もフォルダかは、開くときに、そのマシンの kisui serve が確かめる（session.ts の createWorkspaceAt。今のタブのペインで
// 開くときは term.create の dir。#610）。
// 今見ているもの（Browser tab のページ・今のペインの作業ディレクトリ）を、入力せずに登録するときの検査（itemFromSeen。#610）もここ。
// リーダーの `r` で開く一覧の Dialog（views/main-window/dialogs/workspace-context/WorkspaceContextDialog.tsx）のキーの判定もここ。
// メモ（#612）は Markdown のファイルで、項目は id（`m` と 16 進の 16 字。newMemoId）で指し、パスを持たない。ファイルは native 側が
// Window のある PC のデータのフォルダに置き、開くときに確かめる（workspace_context.rs）。メモの中身を一覧の中に出すときの
// 整え方（memoShownText）もここ。
// DOM も Tauri も使わない。

import { T } from "../../i18n/index.ts";
import { ALLOWED, LIMITS } from "./allowedChars.ts";
import type { KeyLike } from "../commands/guiKeys.ts";
import { isComposingKey } from "#ui-kit/ime.ts";
import { listStep } from "../commands/placeKeys.ts";

/** 項目 1 つ。 */
export type ContextItem =
  | {
      kind: "url";
      url: string;
      /** 題（付けていなければ空） */
      title: string;
      /**
       * 題の出どころ。`page` は、今見ているページを登録したとき（itemFromSeen）にページから取った題（ページが決めた文で、
       * 利用者が付けた題ではない）。無ければ、利用者が付けた題。題が空のときは付けない（native 側も確かめる。workspace_context.rs）
       */
      titleFrom?: "page";
    }
  | {
      kind: "path";
      /** そのパスがあるマシン（LOCAL か ssh の行き先） */
      machine: string;
      /** 絶対パスか、~・~/…（開くときに、そのマシンの kisui serve がホームに直す） */
      path: string;
      title: string;
    }
  | {
      /** Markdown のメモ（#612）。ファイルは、Window のある PC のメモのフォルダの `<id>.md`（native 側が id から決める） */
      kind: "memo";
      /** `m` と 16 進の 16 字（newMemoId） */
      id: string;
      title: string;
    };

/**
 * 項目がどこのものか。workspace は一覧を出しているワークスペース、global は Global context（#736。どのワークスペースにも属さず、
 * どのワークスペースからも読む）。
 */
export type ContextScope = "workspace" | "global";

/**
 * Global context を、ワークスペースの id の代わりに指す名前（native 側の workspace_context.rs の GLOBAL と同じ。ワークスペースの id は `g` と
 * 英数字 10 字なので重ならない）。
 */
export const GLOBAL = "global";

/** 人に出す名前（どちらの言語でも同じ）。 */
export const contextName = (scope: ContextScope): string =>
  T(
    scope === "global"
      ? "workspaceContext.name.global"
      : "workspaceContext.name.workspace",
  );

/** メモの id の形（workspace_context.rs の valid_memo_id と同じ）。 */
const MEMO_ID = /^m[0-9a-f]{16}$/;

/** メモの id の形か。 */
export const isMemoId = (v: string): boolean => MEMO_ID.test(v);

/** 新しいメモの id（`m` と、推し量れない 8 バイトの 16 進）。random はテストで差し替える。 */
export function newMemoId(
  random: (b: Uint8Array<ArrayBuffer>) => Uint8Array = (b) =>
    crypto.getRandomValues(b),
): string {
  const b = random(new Uint8Array(8));
  return `m${[...b].map((x) => x.toString(16).padStart(2, "0")).join("")}`;
}

/**
 * メモを足す入力欄に打った題から、メモの項目を作る（id は新しく振る）。題は打ったままで、正しい形に直すのは native 側（store.ts の fix）。
 */
export function memoFromEntry(
  title: string,
  id: string = newMemoId(),
): { item: ContextItem } {
  return { item: { kind: "memo", id, title } };
}

/**
 * メモを開くのに native 側が答えたもの（workspace_context.rs の MemoOpen）。run は、手元のマシンの新しい Terminal tab で動かす argv
 * （最初の語は絶対パス）と、終わればタブを閉じて元のタブへ戻るか（closeOnExit。エディタ：`$EDITOR` と `shj --preview`。
 * `[gui.context] preview` のコマンドは、出力を読めるように残すので false）。text は、一覧の中に出す中身。形の違うものは undefined。
 */
export type MemoOpen =
  | { kind: "run"; argv: string[]; closeOnExit: boolean }
  | { kind: "text"; text: string };

/** native 側の答えを MemoOpen として読む。 */
export function memoOpenFrom(v: unknown): MemoOpen | undefined {
  if (typeof v !== "object" || v === null) return undefined;
  const { kind, argv, text, closeOnExit } = v as Record<string, unknown>;
  if (kind === "text" && typeof text === "string") return { kind, text };
  if (
    kind === "run" &&
    Array.isArray(argv) &&
    argv.length > 0 &&
    argv.every((x) => typeof x === "string") &&
    (argv[0] as string).startsWith("/") &&
    typeof closeOnExit === "boolean"
  )
    return { kind, argv: argv as string[], closeOnExit };
  return undefined;
}

/** 一覧の中に出すメモの中身の長さの上限（字）。超えた分は出さない。 */
export const MAX_MEMO_SHOWN = 20000;

/**
 * メモの中身を、一覧の中に Markdown として描かずに出す形に整える（#612）。改行とタブのほかの制御文字（端末の色の指定など）と、
 * 文字の向きを変える字（U+202A〜U+202E・U+2066〜U+2069。見えている文と中身を食い違わせられる）を落とし、改行を \n にそろえ、
 * MAX_MEMO_SHOWN 字で切る（truncated は切ったか）。画面は、これを文字として出す（HTML として読ませない）。
 */
export function memoShownText(raw: string): {
  text: string;
  truncated: boolean;
} {
  const clean = raw
    .replace(/\r\n?/g, "\n")
    .replace(/[\p{Cc}‪-‮⁦-⁩]/gu, (c) => (c === "\n" || c === "\t" ? c : ""));
  const chars = [...clean];
  return chars.length > MAX_MEMO_SHOWN
    ? { text: chars.slice(0, MAX_MEMO_SHOWN).join(""), truncated: true }
    : { text: clean, truncated: false };
}

/** ワークスペース 1 つの項目の数の上限（workspace_context.rs の MAX_ITEMS と同じ）。 */
export const MAX_ITEMS = 200;
/** 題の長さの上限（コードポイントの数。3 か所で同じ数え方）。 */
export const MAX_TITLE = LIMITS.titleChars;

const bytes = (v: string): number => new TextEncoder().encode(v).length;

/** 許す字か（allowedChars.ts の範囲にあるか。U+0020 は入らない）。 */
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

/**
 * native 側が項目を直した答え（workspace_context.rs の Fixed）を読む。直した項目か、直せなかった理由（人に出す文）。
 * 形の違う答えは、理由にする。直した項目は、ここの判定にもう一度通す（native 側と画面の決まりが食い違ったら、覚えない側に倒す）。
 */
export function fixedFrom(
  v: unknown,
): { item: ContextItem } | { error: string } {
  if (typeof v === "object" && v !== null) {
    const { item, problem } = v as Record<string, unknown>;
    if (typeof problem === "string" && PROBLEMS.includes(problem))
      return { error: problemText(problem as Problem) };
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

/** 入力欄に打ったものが、URL か、パスか（`/` か `~` で始まればパス。ほかは URL として確かめる）。 */
export function kindOfEntry(text: string): "url" | "path" {
  const v = text.trim();
  return v.startsWith("/") || v.startsWith("~") ? "path" : "url";
}

/**
 * 一覧の Dialog の入力欄に打ったもの（URL かパス・題・パスのマシン）から、項目を作る。登録できなければ理由。
 * machine は、パスのときだけ使う（選んでいなければ undefined）。
 * URL かパスは、前後の空白を削る（人が打ったものなので）。題は打ったまま。正しい形かを確かめ、直すのは native 側（store.ts の fix。
 * URL は読んで書き戻した形に、題は空白をそろえる。パスは直さず、正しい形でなければ断る）。
 */
export function itemFromEntry(
  text: string,
  title: string,
  machine: string | undefined,
): { item: ContextItem } | { error: string } {
  const v = text.trim();
  if (v === "") return { error: T("workspaceContext.err.empty") };
  if (kindOfEntry(v) === "url") return { item: { kind: "url", url: v, title } };
  if (!machine) return { error: T("workspaceContext.err.noMachine") };
  return { item: { kind: "path", machine, path: v, title } };
}

/**
 * 今見ているもの（リーダーの `R` で、入力せずに登録する。#610）。
 * - page：出している Browser tab のページ（url は今のページの URL、title はページの題、incognito はシークレットのタブか）
 * - pane：出している Terminal tab の、キーを向けているペイン（machine はそのタブのマシン、cwd は kisui serve が答えた作業ディレクトリ）
 * どれも外から来た値（ページ・そのマシン）なので、itemFromSeen が、入力欄から足すときと同じ検査に通す。
 */
export type Seen =
  | { kind: "page"; url: string; title: string; incognito: boolean }
  | { kind: "pane"; machine: string; cwd: string };

/**
 * 今見ているものから、項目を作る。登録できなければ理由（登録しない）。値は見たままで、正しい形かを確かめ、直すのは native 側
 * （store.ts の fixSeen。URL は読んで書き戻した形に、ページの題は空白をそろえる）。
 * - シークレットのタブの URL は登録しない（閉じると消えるはずのものを、ファイルに残さない）。
 * - ページの題には、ページから取った題の印（titleFrom: "page"）を付ける。正しい形に直せない題は、native 側に直してもらうときに外す
 *   （題は無くてもよく、直せない題は覚えない）。
 * - 作業ディレクトリは、絶対パスだけ（kisui serve は OS から読んだ絶対パスを答える。~ で始まる答えは、ホームに直すと別の
 *   フォルダになるので受けない）。題は付けない。
 */
export function itemFromSeen(
  seen: Seen,
): { item: ContextItem } | { error: string } {
  if (seen.kind === "page") {
    if (seen.incognito) return { error: T("workspaceContext.err.private") };
    const url = seen.url.trim();
    if (url === "") return { error: T("workspaceContext.err.noPage") };
    // ページの題は利用者が付けたものではないので、出どころの印を付ける（読む側が見分けられるように）
    return {
      item:
        seen.title.trim() === ""
          ? { kind: "url", url, title: "" }
          : { kind: "url", url, title: seen.title, titleFrom: "page" },
    };
  }
  const path = seen.cwd;
  if (!path.startsWith("/")) return { error: T("workspaceContext.err.path") };
  if (!seen.machine) return { error: T("workspaceContext.err.noMachine") };
  return { item: { kind: "path", machine: seen.machine, path, title: "" } };
}

/** 項目の題（と、その出どころの印）を外したもの。 */
export function untitled(item: ContextItem): ContextItem {
  if (item.kind === "url") return { kind: "url", url: item.url, title: "" };
  return { ...item, title: "" };
}

/**
 * 一覧の `e` で直した項目 next に、直す前の項目 old の、題の出どころの印を引き継ぐ。ページから取った題（titleFrom: "page"）を、
 * 題を変えずに直したとき（URL だけを直したときなど）は、題はページの題のままなので印を残す。題を変えたら、利用者が付けた題なので
 * 印を付けない。
 */
export function keepTitleFrom(
  old: ContextItem,
  next: ContextItem,
): ContextItem {
  if (
    old.kind === "url" &&
    old.titleFrom === "page" &&
    next.kind === "url" &&
    next.title !== "" &&
    next.title === old.title
  )
    return { ...next, titleFrom: "page" };
  return next;
}

/** 同じものを指す項目か（同じ URL、同じマシンの同じパス、または同じ id のメモ。題は見ない）。 */
export function sameItem(a: ContextItem, b: ContextItem): boolean {
  if (a.kind === "url") return b.kind === "url" && a.url === b.url;
  if (a.kind === "memo") return b.kind === "memo" && a.id === b.id;
  return b.kind === "path" && a.machine === b.machine && a.path === b.path;
}

/**
 * 項目を足す（一番下に）。同じものがあれば、足さずに、その題を新しいものにする（場所は変えない）。
 * 上限を超えるなら、足さずに理由を返す（黙って古いものを捨てない）。
 */
export function addItem(
  list: readonly ContextItem[],
  item: ContextItem,
): { list: ContextItem[] } | { error: string } {
  const at = list.findIndex((x) => sameItem(x, item));
  if (at >= 0) return { list: list.map((x, i) => (i === at ? item : x)) };
  if (list.length >= MAX_ITEMS)
    return { error: T("workspaceContext.err.full", { max: MAX_ITEMS }) };
  return { list: [...list, item] };
}

/**
 * 項目 old を next に置き換える（一覧の `e`。場所は変えない）。old がもう無ければ、置き換えずに理由を返す
 * （ほかの所で消したもの）。next が、old でないほかの項目と同じものを指すなら、置き換えずに理由を返す（同じものを 2 つ持たない）。
 * メモは、同じメモ（同じ id）にだけ置き換える。ほかのものと置き換えると、メモのファイルが一覧から辿れないまま残るため
 * （ファイルを消すのは、一覧から消す `d` だけ）。数は変わらないので、上限は見ない。
 */
export function replaceItem(
  list: readonly ContextItem[],
  old: ContextItem,
  next: ContextItem,
): { list: ContextItem[] } | { error: string } {
  if ((old.kind === "memo" || next.kind === "memo") && !sameItem(old, next))
    return { error: T("workspaceContext.err.memoKind") };
  const at = list.findIndex((x) => sameItem(x, old));
  if (at < 0) return { error: T("workspaceContext.err.goneItem") };
  if (list.some((x, i) => i !== at && sameItem(x, next)))
    return { error: T("workspaceContext.err.dup") };
  return { list: list.map((x, i) => (i === at ? next : x)) };
}

/** 項目 item の題を title に替えたもの（メモの `e` で題を直す）。題は打ったままで、正しい形に直すのは native 側（store.ts の fix）。 */
export function retitled(
  item: ContextItem,
  title: string,
): { item: ContextItem } {
  if (item.kind === "url") {
    // 題を替えたら、利用者が付けた題なので、ページから取った題の印を外す（変えなければ残す）
    return {
      item: keepTitleFrom(item, { kind: "url", url: item.url, title }),
    };
  }
  return { item: { ...item, title } };
}

/** item と同じものを消す。 */
export function removeItem(
  list: readonly ContextItem[],
  item: ContextItem,
): ContextItem[] {
  return list.filter((x) => !sameItem(x, item));
}

/** コピーするもの・一覧に出すもの（URL か、パス。メモは題、無ければ「題の無いメモ」。メモはコピーできない）。 */
export const itemText = (item: ContextItem): string =>
  item.kind === "url"
    ? item.url
    : item.kind === "path"
      ? item.path
      : item.title || T("workspaceContext.memo.untitled");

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

/**
 * 選んでいる項目への操作。open は開く（URL は新しい Browser tab、パスは新しい Terminal tab、メモはプレビュー。#612）、
 * pane はパスを今のタブのペインで開く（#610）、external は URL を OS のブラウザで開く、edit は直す（メモは $EDITOR で中身を書く。#612。
 * まず題の入力欄で題を直す。URL とパスは、URL かパス・題・マシンを入力欄で直す）、
 * window は URL を新しい Browser tab で開き、それを Detached Window に出す（#617）、
 * copy は URL かパスをコピーする、remove は消す。
 */
export type ContextAction =
  | "open"
  | "pane"
  | "external"
  | "window"
  | "edit"
  | "copy"
  | "remove";

/** 開く操作（一覧の Enter・p・o・w）。直す（e）は開く操作ではない。 */
export type ContextOpen = Extract<
  ContextAction,
  "open" | "pane" | "external" | "window"
>;

/** パスのマシンの、今の状態。 */
export interface ContextMachine {
  /** 画面に出す名前 */
  label: string;
  /** つながっているか */
  connected: boolean;
  /** そのマシンの kisui serve が、フォルダを決めたターミナルのタブを作れるか（古い serve は作れない。session.ts の canRequireDir） */
  canOpenDir: boolean;
  /** そのマシンの kisui serve が、フォルダを決めたペインを足せるか（古い serve は足せない。session.ts の canTermDir。#610） */
  canOpenPane: boolean;
}

/**
 * 選んでいる項目に、操作 action が今できないなら、その理由（できるなら null）。
 * machineOf は、パスのマシンの今の状態（今のマシンの一覧に無ければ undefined）。
 * - URL は、いつでも開ける・コピーできる・消せる。別の Window（window）に開くのも URL だけ（内蔵ブラウザが無効なときに出さないのは store.ts）。
 * - パスは、OS のブラウザでは開けない。開く（そのマシンの新しい Terminal tab）のは、マシンが一覧にあり、つながっていて、
 *   その kisui serve が古くないときだけ（古い serve は、フォルダが無いと黙って別のフォルダで始めるので、開く操作を出さない）。
 * - 今のタブのペインで開く（pane。#610）のは、パスだけ。shownTerminal は、そのワークスペースで今出している Terminal tab のマシン
 *   （Terminal tab を出していなければ undefined）。パスのマシンが、そのタブのマシンと同じで（1 つのタブに 1 つのマシン、という決まり）、
 *   つながっていて、その kisui serve が古くない（term.create の dir を受ける）ときだけ。
 * - 直す（edit）・消すのは、どの種類でも、いつでもできる（入力欄で直すだけで、マシンには触らない）。
 * - メモ（#612）は、ほかに、プレビューする（open）だけ。ファイルは Window のある PC にあり、手元のマシンのペインで開く
 *   （つながっていない・古い kisui serve のときは、ペインを作るときに理由を伝える）。
 */
export function cannotDo(
  item: ContextItem,
  action: ContextAction,
  machineOf: (target: string) => ContextMachine | undefined,
  shownTerminal?: string,
): string | null {
  if (action === "remove" || action === "edit") return null;
  if (item.kind === "memo")
    return action === "open" ? null : T("workspaceContext.cant.memo");
  if (action === "copy") return null;
  if (item.kind === "url")
    return action === "pane" ? T("workspaceContext.cant.paneUrl") : null;
  if (action === "external") return T("workspaceContext.cant.externalPath");
  if (action === "window") return T("workspaceContext.cant.windowPath");
  const m = machineOf(item.machine);
  if (!m)
    return T("workspaceContext.cant.noMachine", { machine: item.machine });
  if (action === "pane") {
    if (shownTerminal === undefined)
      return T("workspaceContext.cant.paneNoTab");
    if (shownTerminal !== item.machine)
      return T("workspaceContext.cant.paneOtherMachine", {
        machine: m.label,
        tab: machineOf(shownTerminal)?.label ?? shownTerminal,
      });
  }
  if (!m.connected)
    return T("workspaceContext.cant.disconnected", { machine: m.label });
  if (action === "pane" ? !m.canOpenPane : !m.canOpenDir)
    return T(
      action === "pane"
        ? "workspaceContext.cant.paneOldServe"
        : "workspaceContext.cant.oldServe",
      { machine: m.label },
    );
  return null;
}

/** 一覧の Dialog で押したキーの動き。 */
export type ContextKey =
  | { kind: "move"; to: "next" | "prev" | "first" | "last" }
  | { kind: "action"; action: ContextAction }
  /** 選んでいる行の区画に足す */
  | { kind: "add" }
  | { kind: "addMemo" }
  | { kind: "help" };

/**
 * 一覧の Dialog の中のキー（一覧にキーがある間。入力欄が無いので、字をそのまま使える。Esc は ModalCard が閉じるのに使う）。
 * j k / ↓ ↑・Ctrl+J / Ctrl+K で選ぶ行を動かし、g G / Home End で先頭・最後へ。Enter で開き、p でパスを今のタブのペインで開き（#610）、
 * o で OS のブラウザで開き、e で直し（メモは題を直してから中身を書く。#612）、y でコピーし、a で足し、m でメモを足し（#612）、
 * A と M で Global context に足し（#736）、d で消し、? でキーの一覧。
 * Alt・Cmd・Ctrl を重ねたものは受けない。Enter は、修飾キーを何も重ねないときだけ受ける。変換を確定する Enter は受けない。
 */
export function contextKey(e: KeyLike): ContextKey | null {
  if (isComposingKey(e)) return null;
  if (e.key === "Enter")
    return e.ctrlKey || e.metaKey || e.altKey || e.shiftKey
      ? null
      : { kind: "action", action: "open" };
  const step = listStep(e);
  if (step !== 0) return { kind: "move", to: step === 1 ? "next" : "prev" };
  if (e.ctrlKey || e.metaKey || e.altKey) return null;
  switch (e.key) {
    case "j":
    case "ArrowDown":
      return { kind: "move", to: "next" };
    case "k":
    case "ArrowUp":
      return { kind: "move", to: "prev" };
    case "g":
    case "Home":
      return { kind: "move", to: "first" };
    case "G":
    case "End":
      return { kind: "move", to: "last" };
    case "p":
      return { kind: "action", action: "pane" };
    case "o":
      return { kind: "action", action: "external" };
    case "w":
      return { kind: "action", action: "window" };
    case "e":
      return { kind: "action", action: "edit" };
    case "y":
      return { kind: "action", action: "copy" };
    case "d":
      return { kind: "action", action: "remove" };
    case "a":
      return { kind: "add" };
    case "m":
      return { kind: "addMemo" };
    case "?":
      return { kind: "help" };
  }
  return null;
}

/**
 * メモの中身を一覧の中に出している間のキー（#612）。e でそのメモを書く。Esc は、ModalCard を通って一覧に戻る。ほかのキーは、
 * 出している文の中のスクロールに任せる（受けない）。
 */
export function memoViewKey(e: KeyLike): "edit" | null {
  if (isComposingKey(e) || e.ctrlKey || e.metaKey || e.altKey) return null;
  return e.key === "e" ? "edit" : null;
}

/** 足す・直す入力欄の中のキー。修飾キーの無い Enter（変換の確定ではないもの）で登録する。ほかは入力欄に任せる。 */
export function contextEntryKey(e: KeyLike): "submit" | null {
  if (isComposingKey(e)) return null;
  return e.key === "Enter" &&
    !e.ctrlKey &&
    !e.metaKey &&
    !e.altKey &&
    !e.shiftKey
    ? "submit"
    : null;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const assert: typeof import("vitest").assert = import.meta.vitest.assert;
  const { readFileSync } = await import("node:fs");

  // Workspace context（#607）の項目の決まりと、一覧の Dialog のキーの判定。

  const key = (k: string, mods: Partial<KeyLike> = {}): KeyLike => ({
    key: k,
    ctrlKey: false,
    shiftKey: false,
    altKey: false,
    metaKey: false,
    ...mods,
  });

  const url = (u: string, title = ""): ContextItem => ({
    kind: "url",
    url: u,
    title,
  });
  const dir = (machine: string, path: string, title = ""): ContextItem => ({
    kind: "path",
    machine,
    path,
    title,
  });
  /** native 側が読んだ一覧（ワークスペースの id → 項目）から、画面が受けるもの */
  const workspacesOf = (workspaces: unknown) =>
    fromLoaded({ workspaces }).workspaces;

  // 3 か所（kisui・native 側・ここ）で同じ答えを出す表（core/contextrule/cases.json）
  const CASES = (
    JSON.parse(readFileSync("core/contextrule/cases.json", "utf8")) as {
      cases: { kind: string; note: string; in: string; ok: boolean }[];
    }
  ).cases;

  describe("正しい形の決まり（kisui・native 側と同じ表で確かめる）", () => {
    it("URL・パス・題・名前のどれも、表のとおりに答える", () => {
      expect(CASES.length > 100).toBeTruthy();
      for (const c of CASES) {
        const ok =
          c.kind === "url"
            ? urlProblem(c.in) === undefined
            : c.kind === "path"
              ? pathProblem(c.in) === undefined
              : c.kind === "title"
                ? titleProblem(c.in) === undefined
                : c.kind === "name"
                  ? isShownName(c.in)
                  : expect.unreachable(`kind ${c.kind}`);
        expect(ok, `${c.kind}: ${c.note}: ${JSON.stringify(c.in)}`).toBe(c.ok);
      }
    });

    it("URL は、ASCII の見える字だけで、小文字の http:// か https:// で始まる", () => {
      for (const u of ["https://example.com/", "http://localhost:3000/a?b=1#c"])
        expect(urlProblem(u), u).toBeUndefined();
      for (const u of [
        "javascript:alert(1)",
        "file:///etc/passwd",
        "example.com",
        "https://",
        "HTTPS://example.com/",
        "https://user:pw@example.com/",
        "https://例え.テスト/",
        "https://example.com/a b",
        "https://example.com/\n",
        `https://example.com/${"x".repeat(4096)}`,
        "",
      ])
        expect(urlProblem(u), u).toBeDefined();
    });

    it("パスは、絶対パスか ~・~/… で、許す字と 1 つずつの空白だけ", () => {
      for (const p of ["/", "/srv/data", "~", "~/work/a b", "/日本語/パス"])
        expect(pathProblem(p), p).toBeUndefined();
      for (const p of [
        "work",
        "./work",
        "~root",
        "~root/work",
        "/a\nb",
        "/a  b",
        "/a ",
        "/a\u200bb",
        `/${"x".repeat(4096)}`,
      ])
        expect(pathProblem(p), JSON.stringify(p)).toBeDefined();
    });

    it("題は、許す字と 1 つずつの空白だけで、長さに上限がある（空の題は正しい形）", () => {
      for (const t of [
        "",
        "設計の資料",
        "a b",
        "👩\u200d💻 の資料",
        "❤\ufe0f",
        "あ".repeat(MAX_TITLE),
      ])
        expect(titleProblem(t), JSON.stringify(t)).toBeUndefined();
      for (const t of [
        "あ".repeat(MAX_TITLE + 1),
        "a\tb",
        " a",
        "a ",
        "a  b",
        "a\u3000b",
        "a\u202eb",
        "a\u200bb",
        "\ufe0fa",
        "a\u3164b",
        "a\u2800b",
      ])
        expect(titleProblem(t), JSON.stringify(t)).toBeDefined();
    });

    it("名前（Machine・Terminal tab・ワークスペース）は、題と同じ字と空白の決まり", () => {
      for (const n of ["", "dev", "my box", "開発機"])
        expect(isShownName(n), JSON.stringify(n)).toBeTruthy();
      for (const n of ["a\u202eb", "a\nb", " a", "a\u200b", "x".repeat(1025)])
        expect(!isShownName(n), JSON.stringify(n)).toBeTruthy();
    });
  });

  describe("native 側が項目を直した答えを読む", () => {
    it("直した項目は、ここの判定にも通ったものだけを受ける", () => {
      const a = url("https://a.example/", "A");
      expect(fixedFrom({ item: a })).toStrictEqual({ item: a });
      expect(fixedFrom({ item: dir("dev", "/srv", "S") })).toStrictEqual({
        item: dir("dev", "/srv", "S"),
      });
      for (const bad of [
        url("https://a.example/a b"),
        url("https://a.example/", "a  b"),
        dir("dev", "srv"),
        dir("", "/srv"),
        dir("a\u202eb", "/srv"),
      ])
        expect(
          "error" in fixedFrom({ item: bad }),
          JSON.stringify(bad),
        ).toBeTruthy();
    });

    it("直せなかった理由と、形の違う答えは、理由にする", () => {
      for (const v of [
        { field: "url", problem: "userinfo" },
        { field: "title", problem: "chars" },
        { field: "x", problem: "y" },
        { item: { kind: "x" } },
        {},
        null,
        "x",
      ]) {
        const r = fixedFrom(v);
        expect("error" in r && r.error !== "", JSON.stringify(v)).toBeTruthy();
      }
      const a = fixedFrom({ field: "url", problem: "userinfo" });
      const b = fixedFrom({ field: "url", problem: "chars" });
      expect("error" in a && "error" in b && a.error !== b.error).toBeTruthy();
    });
  });

  describe("native 側が片付けた数を読む", () => {
    it("数と、控えのファイルの場所を読む。形の違うものは 0", () => {
      expect(
        tidyFrom({ fixed: 1, dropped: 2, untitled: 3, droppedFile: "/d.json" }),
      ).toStrictEqual({
        fixed: 1,
        dropped: 2,
        untitled: 3,
        droppedFile: "/d.json",
      });
      for (const v of [undefined, null, "x", { fixed: -1, dropped: "2" }])
        expect(tidyFrom(v)).toStrictEqual({
          fixed: 0,
          dropped: 0,
          untitled: 0,
          droppedFile: undefined,
        });
    });
  });

  describe("入力欄に打ったものから項目を作る", () => {
    it("/ か ~ で始まればパス、ほかは URL として確かめる", () => {
      expect(kindOfEntry(" /srv ")).toBe("path");
      expect(kindOfEntry("~/work")).toBe("path");
      expect(kindOfEntry("~root")).toBe("path");
      expect(kindOfEntry("https://example.com/")).toBe("url");
      expect(kindOfEntry("work")).toBe("url");
    });

    it("URL かパスの前後の空白を除いて、項目にする。題は打ったまま（正しい形に直すのは native 側）", () => {
      expect(
        itemFromEntry(" https://example.com/ ", " Docs ", "m"),
      ).toStrictEqual({
        item: url("https://example.com/", " Docs "),
      });
      expect(itemFromEntry("~/work", "", "dev")).toStrictEqual({
        item: dir("dev", "~/work"),
      });
      // 正しい形かは、ここでは確かめない（native 側が確かめ、直せなければ断る）
      expect(itemFromEntry("javascript:alert(1)", "a\nb", "m")).toStrictEqual({
        item: url("javascript:alert(1)", "a\nb"),
      });
    });

    it("空のもの・マシンの無いパスは、理由を返す", () => {
      for (const [text, title, machine] of [
        ["", "", "m"],
        ["  ", "", "m"],
        // パスはマシンが要る
        ["/srv", "", undefined],
      ] as const)
        expect(
          "error" in itemFromEntry(text, title, machine),
          text,
        ).toBeTruthy();
    });
  });

  describe("足す・消す", () => {
    it("足したものは一番下に入る。同じものは足さずに、題を書き換える", () => {
      const a = url("https://a.example/", "A");
      const b = dir("dev", "/srv");
      let list: ContextItem[] = [];
      for (const item of [a, b]) {
        const r = addItem(list, item);
        assert("list" in r);
        list = r.list;
      }
      expect(list).toStrictEqual([a, b]);
      const again = addItem(list, url("https://a.example/", "New"));
      expect(again).toStrictEqual({
        list: [url("https://a.example/", "New"), b],
      });
      // 同じパスでも、マシンが違えば別のもの
      const other = addItem(list, dir("@local", "/srv"));
      expect("list" in other && other.list.length === 3).toBeTruthy();
    });

    it("上限を超えるなら、足さずに理由を返す（古いものを黙って捨てない）", () => {
      const full = Array.from({ length: MAX_ITEMS }, (_, i) =>
        url(`https://a.example/${i}`),
      );
      expect("error" in addItem(full, url("https://b.example/"))).toBeTruthy();
      // 同じものの題の書き換えは、上限でもできる
      expect(
        "list" in addItem(full, url("https://a.example/0", "t")),
      ).toBeTruthy();
    });

    it("消すのは、同じものだけ", () => {
      const a = url("https://a.example/", "A");
      const b = dir("dev", "/srv");
      expect(removeItem([a, b], url("https://a.example/"))).toStrictEqual([b]);
      expect(removeItem([a, b], dir("other", "/srv"))).toStrictEqual([a, b]);
      expect(itemText(a)).toBe("https://a.example/");
      expect(itemText(b)).toBe("/srv");
    });
  });

  describe("項目を直す（一覧の e）", () => {
    const a = url("https://a.example/", "A");
    const b = dir("dev", "/srv");
    const c = url("https://c.example/");

    it("同じ場所で置き換える（数は変わらない）", () => {
      expect(replaceItem([a, b, c], b, dir("dev", "/srv2", "S"))).toStrictEqual(
        {
          list: [a, dir("dev", "/srv2", "S"), c],
        },
      );
      // 題だけを替える（同じものを指す）
      expect(
        replaceItem([a, b], a, url("https://a.example/", "B")),
      ).toStrictEqual({
        list: [url("https://a.example/", "B"), b],
      });
    });

    it("ほかの項目と同じものになるなら、置き換えない", () => {
      const r = replaceItem([a, b, c], a, url("https://c.example/", "x"));
      expect("error" in r).toBeTruthy();
    });

    it("直す項目がもう無ければ、置き換えない（足しもしない）", () => {
      const r = replaceItem([b], a, url("https://z.example/"));
      expect("error" in r).toBeTruthy();
    });

    it("メモは、同じメモ（同じ id）にだけ置き換える", () => {
      const m: ContextItem = {
        kind: "memo",
        id: "m0123456789abcdef",
        title: "",
      };
      expect(
        "list" in replaceItem([a, m], m, { ...m, title: "x" }),
      ).toBeTruthy();
      expect(
        "error" in replaceItem([a, m], m, url("https://z.example/")),
      ).toBeTruthy();
      expect("error" in replaceItem([a, m], a, m)).toBeTruthy();
      expect(
        "error" in replaceItem([a, m], m, { ...m, id: "mfedcba9876543210" }),
      ).toBeTruthy();
    });

    it("上限まであっても直せる", () => {
      const full = Array.from({ length: MAX_ITEMS }, (_, i) =>
        url(`https://a.example/${i}`),
      );
      const r = replaceItem(full, full[3]!, url("https://b.example/"));
      expect("list" in r && r.list.length === MAX_ITEMS).toBeTruthy();
    });

    it("題を直す（e）。題は打ったまま（正しい形に直すのは native 側）。どの種類も、題のほかは変えない", () => {
      const memo: ContextItem = {
        kind: "memo",
        id: "m0123456789abcdef",
        title: "てじゅん",
      };
      expect(retitled(memo, "  手順 ")).toStrictEqual({
        item: { ...memo, title: "  手順 " },
      });
      expect(retitled(b, "")).toStrictEqual({ item: b });
      expect(retitled(a, "B")).toStrictEqual({ item: { ...a, title: "B" } });
    });
  });

  describe("native 側が読んだものの形を確かめる", () => {
    const none = { fixed: 0, dropped: 0, untitled: 0, droppedFile: undefined };

    it("形の違うもの・同じものの 2 つ目は捨てる", () => {
      expect(
        workspacesOf({
          g0123456789: [
            { kind: "url", url: "https://a.example/", title: "A" },
            { kind: "url", url: "https://a.example/", title: "again" },
            { kind: "path", machine: "dev", path: "~/work" },
            { kind: "memo", text: "x" },
            { kind: "url" },
            { kind: "path", path: "/srv" },
            "text",
            null,
          ],
          gabcdefghij: "not a list",
          gzzzzzzzzzz: [],
        }),
      ).toStrictEqual({
        g0123456789: [url("https://a.example/", "A"), dir("dev", "~/work")],
      });
      for (const v of [undefined, null, "x", 1, []]) {
        expect(workspacesOf(v)).toStrictEqual({});
        expect(fromLoaded(v)).toStrictEqual({
          workspaces: {},
          tidy: none,
          pending: false,
        });
      }
    });

    it("片付けた数と、片付けたものをまだ書けていないかを読む", () => {
      expect(
        fromLoaded({
          workspaces: { g0123456789: [url("https://a.example/")] },
          fixed: 1,
          dropped: 2,
          untitled: 3,
          droppedFile: "/d.json",
          pending: true,
        }),
      ).toStrictEqual({
        workspaces: { g0123456789: [url("https://a.example/")] },
        tidy: { fixed: 1, dropped: 2, untitled: 3, droppedFile: "/d.json" },
        pending: true,
      });
      expect(fromLoaded({ workspaces: {}, pending: "yes" }).pending).toBe(
        false,
      );
    });
  });

  describe("今できない操作と、その理由", () => {
    const up: ContextMachine = {
      label: "dev",
      connected: true,
      canOpenDir: true,
      canOpenPane: true,
    };
    const machines: Record<string, ContextMachine> = {
      dev: up,
      other: { ...up, label: "other" },
      down: { ...up, label: "down", connected: false },
      old: { ...up, label: "old", canOpenDir: false, canOpenPane: false },
      // フォルダを決めたタブは作れるが、フォルダを決めたペインは足せない kisui serve
      noPane: { ...up, label: "noPane", canOpenPane: false },
    };
    const of = (t: string) => machines[t];

    it("URL は、どの操作もできる", () => {
      for (const a of ["open", "external", "copy", "remove"] as const)
        expect(cannotDo(url("https://a.example/"), a, of), a).toBeNull();
    });

    it("別の Window（window）に開けるのは URL だけ（#617）", () => {
      expect(cannotDo(url("https://a.example/"), "window", of)).toBeNull();
      for (const m of ["dev", "down"])
        expect(cannotDo(dir(m, "/srv"), "window", of), m).not.toBeNull();
    });

    it("パスは、OS のブラウザでは開けない。コピーと消すのは、いつでもできる", () => {
      for (const m of ["dev", "down", "old", "gone"]) {
        expect(cannotDo(dir(m, "/srv"), "external", of), m).not.toBeNull();
        expect(cannotDo(dir(m, "/srv"), "copy", of), m).toBeNull();
        expect(cannotDo(dir(m, "/srv"), "remove", of), m).toBeNull();
      }
    });

    it("パスを開けるのは、マシンが一覧にあり、つながっていて、kisui serve が古くないときだけ", () => {
      expect(cannotDo(dir("dev", "/srv"), "open", of)).toBeNull();
      // 今のマシンの一覧に無い・つながっていない・古い kisui serve（黙って別のフォルダで始めるので、開かない）
      for (const m of ["gone", "down", "old"])
        expect(cannotDo(dir(m, "/srv"), "open", of), m).not.toBeNull();
      // フォルダを決めたペインを足せない kisui serve でも、新しいタブでは開ける
      expect(cannotDo(dir("noPane", "/srv"), "open", of)).toBeNull();
    });

    it("パスを今のタブのペインで開けるのは、出している Terminal tab と同じマシンのパスで、つながっていて、kisui serve が古くないときだけ（#610）", () => {
      expect(cannotDo(dir("dev", "/srv"), "pane", of, "dev")).toBeNull();
      // 違うマシンのパス（1 つのタブに 1 つのマシン）。理由に、両方のマシンの名前を出す
      const why = cannotDo(dir("other", "/srv"), "pane", of, "dev");
      expect(why ?? "").toMatch(/other/);
      expect(why ?? "").toMatch(/dev/);
      // Terminal tab を出していない（Browser tab・Database tab を出している・タブが無い）
      expect(
        cannotDo(dir("dev", "/srv"), "pane", of, undefined),
      ).not.toBeNull();
      expect(cannotDo(dir("dev", "/srv"), "pane", of)).not.toBeNull();
      // 同じマシンでも、一覧に無い・つながっていない・古い kisui serve
      for (const m of ["gone", "down", "old", "noPane"])
        expect(cannotDo(dir(m, "/srv"), "pane", of, m), m).not.toBeNull();
      // URL は、ペインでは開けない
      expect(
        cannotDo(url("https://a.example/"), "pane", of, "dev"),
      ).not.toBeNull();
    });
  });

  describe("一覧の Dialog のキー", () => {
    it("選ぶ・開く・OS のブラウザで開く・コピー・足す・消す・キーの一覧", () => {
      expect(contextKey(key("j"))).toStrictEqual({ kind: "move", to: "next" });
      expect(contextKey(key("ArrowUp"))).toStrictEqual({
        kind: "move",
        to: "prev",
      });
      expect(contextKey(key("G", { shiftKey: true }))).toStrictEqual({
        kind: "move",
        to: "last",
      });
      expect(contextKey(key("k", { ctrlKey: true }))).toStrictEqual({
        kind: "move",
        to: "prev",
      });
      expect(contextKey(key("Enter"))).toStrictEqual({
        kind: "action",
        action: "open",
      });
      expect(contextKey(key("o"))).toStrictEqual({
        kind: "action",
        action: "external",
      });
      expect(contextKey(key("p"))).toStrictEqual({
        kind: "action",
        action: "pane",
      });
      expect(contextKey(key("y"))).toStrictEqual({
        kind: "action",
        action: "copy",
      });
      expect(contextKey(key("d"))).toStrictEqual({
        kind: "action",
        action: "remove",
      });
      expect(contextKey(key("a"))).toStrictEqual({ kind: "add" });
      expect(contextKey(key("A"))).toStrictEqual(null);
      expect(contextKey(key("?", { shiftKey: true }))).toStrictEqual({
        kind: "help",
      });
    });

    it("修飾キーを重ねたもの・変換の確定の Enter は受けない", () => {
      expect(contextKey(key("Enter", { shiftKey: true }))).toBeNull();
      expect(contextKey(key("Enter", { metaKey: true }))).toBeNull();
      expect(contextKey(key("d", { ctrlKey: true }))).toBeNull();
      expect(contextKey(key("y", { altKey: true }))).toBeNull();
      expect(contextKey(key("Enter", { isComposing: true }))).toBeNull();
      expect(contextKey(key("Enter", { keyCode: 229 }))).toBeNull();
      expect(contextKey(key("x"))).toBeNull();
    });

    it("足す入力欄は、修飾キーの無い Enter（変換の確定ではないもの）で登録する", () => {
      expect(contextEntryKey(key("Enter"))).toBe("submit");
      expect(contextEntryKey(key("Enter", { isComposing: true }))).toBeNull();
      expect(contextEntryKey(key("Enter", { keyCode: 229 }))).toBeNull();
      expect(contextEntryKey(key("Enter", { shiftKey: true }))).toBeNull();
      expect(contextEntryKey(key("a"))).toBeNull();
    });
  });

  describe("今見ているものから作る項目（入力せずに登録する。#610）", () => {
    const page = (u: string, title = "", incognito = false) =>
      ({ kind: "page", url: u, title, incognito }) as const;
    const pane = (machine: string, cwd: string) =>
      ({ kind: "pane", machine, cwd }) as const;

    it("ページの URL と題を、そのまま項目にし、題にはページから取った印を付ける", () => {
      expect(
        itemFromSeen(page("https://example.com/a?b=1", "Docs")),
      ).toStrictEqual({
        item: {
          kind: "url",
          url: "https://example.com/a?b=1",
          title: "Docs",
          titleFrom: "page",
        },
      });
      // 題の無いページには、印を付けない
      expect(itemFromSeen(page("https://example.com/", "  "))).toStrictEqual({
        item: url("https://example.com/"),
      });
    });

    it("ページから取った題の印は、題を変えずに直すと残り、題を変えると外れる", () => {
      const seen: ContextItem = {
        kind: "url",
        url: "https://example.com/",
        title: "Docs",
        titleFrom: "page",
      };
      // 一覧の e（URL かパス・題を入力欄で直す）
      expect(
        keepTitleFrom(seen, url("https://example.com/b", "Docs")),
      ).toStrictEqual({ ...seen, url: "https://example.com/b" });
      expect(
        keepTitleFrom(seen, url("https://example.com/", "Mine")),
      ).toStrictEqual(url("https://example.com/", "Mine"));
      expect(keepTitleFrom(seen, url("https://example.com/"))).toStrictEqual(
        url("https://example.com/"),
      );
      // 印の無い項目は、そのまま
      expect(
        keepTitleFrom(
          url("https://a.example/", "A"),
          url("https://a.example/", "A"),
        ),
      ).toStrictEqual(url("https://a.example/", "A"));
      // 題だけを直す
      expect(retitled(seen, "Docs")).toStrictEqual({ item: seen });
      expect(retitled(seen, "Mine")).toStrictEqual({
        item: url("https://example.com/", "Mine"),
      });
    });

    it('native 側が読んだ項目の、ページから取った題の印を受ける（題のある "page" だけ。ほかの印の付いた題は捨てる）', () => {
      expect(
        workspacesOf({
          g0123456789: [
            {
              kind: "url",
              url: "https://a.example/",
              title: "A",
              titleFrom: "page",
            },
            {
              kind: "url",
              url: "https://b.example/",
              title: "B",
              titleFrom: "x",
            },
            {
              kind: "url",
              url: "https://c.example/",
              title: "",
              titleFrom: "page",
            },
          ],
        }),
      ).toStrictEqual({
        g0123456789: [
          {
            kind: "url",
            url: "https://a.example/",
            title: "A",
            titleFrom: "page",
          },
          url("https://b.example/"),
          url("https://c.example/"),
        ],
      });
    });

    it("ページの URL と題は見たまま（正しい形かを確かめ、直すのは native 側）", () => {
      expect(itemFromSeen(page("about:blank", "a\u0007b"))).toStrictEqual({
        item: {
          kind: "url",
          url: "about:blank",
          title: "a\u0007b",
          titleFrom: "page",
        },
      });
    });

    it("まだページを開いていないタブ（URL が空）・シークレットのタブは登録しない", () => {
      expect("error" in itemFromSeen(page("", "New tab"))).toBeTruthy();
      expect(
        "error" in itemFromSeen(page("https://example.com/", "t", true)),
      ).toBeTruthy();
    });

    it("題を外したものは、題の出どころの印も無い", () => {
      expect(
        untitled({
          kind: "url",
          url: "https://example.com/",
          title: "Docs",
          titleFrom: "page",
        }),
      ).toStrictEqual(url("https://example.com/"));
      expect(untitled(dir("dev", "/srv", "S"))).toStrictEqual(
        dir("dev", "/srv"),
      );
    });

    it("ペインの作業ディレクトリは、マシンと一緒に、題なしで項目にする", () => {
      expect(itemFromSeen(pane("dev", "/srv/app"))).toStrictEqual({
        item: dir("dev", "/srv/app"),
      });
    });

    it("作業ディレクトリは絶対パスだけ（~ で始まる答え・相対パスは登録しない）", () => {
      for (const p of ["", "srv/app", "~", "~/work"])
        expect(
          "error" in itemFromSeen(pane("dev", p)),
          JSON.stringify(p),
        ).toBeTruthy();
    });

    it("マシンが分からなければ登録しない", () => {
      expect("error" in itemFromSeen(pane("", "/srv/app"))).toBeTruthy();
    });
  });

  describe("メモ（#612）", () => {
    const ID = "m0123456789abcdef";
    const memo: ContextItem = { kind: "memo", id: ID, title: "手順" };
    const none = () => undefined;

    it("id は m と 16 進の 16 字", () => {
      expect(newMemoId((b) => b.map((_, i) => i * 17))).toBe(
        "m0011223344556677",
      );
      expect(newMemoId()).toMatch(/^m[0-9a-f]{16}$/);
      expect(newMemoId()).not.toBe(newMemoId());
    });

    it("題から作る。題は打ったまま（正しい形に直すのは native 側）", () => {
      expect(memoFromEntry("手順", ID)).toStrictEqual({ item: memo });
      expect(memoFromEntry("  手順 ", ID)).toStrictEqual({
        item: { ...memo, title: "  手順 " },
      });
      expect(memoFromEntry("", ID)).toStrictEqual({
        item: { kind: "memo", id: ID, title: "" },
      });
    });

    it("native 側が読んだもののうち、id の形が違うメモは捨てる。同じ id は 1 つ", () => {
      expect(
        workspacesOf({
          g0123456789: [
            { kind: "memo", id: ID, title: "手順" },
            { kind: "memo", id: ID, title: "2 つ目" },
            { kind: "memo", id: "../../etc/passwd" },
            { kind: "memo", id: "M0123456789ABCDEF" },
            { kind: "memo" },
          ],
        }),
      ).toStrictEqual({ g0123456789: [memo] });
    });

    it("メモはプレビュー（Enter）・直す（e）・消す（d）だけ。直す（e）はどの種類にも効く", () => {
      expect(cannotDo(memo, "open", none)).toBeNull();
      expect(cannotDo(memo, "edit", none)).toBeNull();
      expect(cannotDo(memo, "remove", none)).toBeNull();
      for (const a of ["pane", "external", "copy"] as const)
        expect(cannotDo(memo, a, none), a).not.toBeNull();
      for (const a of ["edit", "copy"] as const)
        expect(cannotDo(url("https://a.example/"), a, none), a).toBeNull();
      // マシンが一覧に無いパスも、直せる（開けないものを、直してから開けるように）
      expect(
        cannotDo(
          { kind: "path", machine: "gone", path: "/srv", title: "" },
          "edit",
          none,
        ),
      ).toBeNull();
    });

    it("一覧の e は書く、m はメモを足す。中身を出している間は e だけ", () => {
      expect(contextKey(key("e"))).toStrictEqual({
        kind: "action",
        action: "edit",
      });
      expect(contextKey(key("r"))).toBeNull();
      expect(contextKey(key("m"))).toStrictEqual({ kind: "addMemo" });
      expect(contextKey(key("M"))).toStrictEqual(null);
      expect(contextKey(key("m", { ctrlKey: true }))).toBeNull();
      expect(memoViewKey(key("e"))).toBe("edit");
      expect(memoViewKey(key("e", { metaKey: true }))).toBeNull();
      expect(memoViewKey(key("j"))).toBeNull();
    });

    it("一覧に出すのは題（無ければ「題の無いメモ」）", () => {
      expect(itemText(memo)).toBe("手順");
      expect(itemText({ ...memo, title: "" })).toBe("Untitled memo");
    });

    it("中身は、改行とタブのほかの制御文字と、文字の向きを変える字を落とし、長さを切る", () => {
      expect(
        memoShownText("a\r\nb\rc\td\u0000e\u001b[1mf\u202eg\u2066h"),
      ).toStrictEqual({
        text: "a\nb\nc\tde[1mfgh",
        truncated: false,
      });
      const long = memoShownText("あ".repeat(MAX_MEMO_SHOWN + 5));
      expect(long.truncated).toBe(true);
      expect([...long.text].length).toBe(MAX_MEMO_SHOWN);
    });

    it("native 側の答えは、run（最初の語が絶対パスで、closeOnExit がある）か text だけ", () => {
      expect(memoOpenFrom({ kind: "text", text: "x" })).toStrictEqual({
        kind: "text",
        text: "x",
      });
      expect(
        memoOpenFrom({
          kind: "run",
          argv: ["/bin/sh", "-c"],
          closeOnExit: true,
        }),
      ).toStrictEqual({
        kind: "run",
        argv: ["/bin/sh", "-c"],
        closeOnExit: true,
      });
      expect(
        memoOpenFrom({ kind: "run", argv: ["/bin/sh"], closeOnExit: false }),
      ).toStrictEqual({ kind: "run", argv: ["/bin/sh"], closeOnExit: false });
      for (const bad of [
        { kind: "run", argv: ["/bin/sh"] },
        { kind: "run", argv: ["/bin/sh"], closeOnExit: "yes" },
        { kind: "run", argv: ["sh"], closeOnExit: true },
        { kind: "run", argv: [] },
        { kind: "run", argv: "/bin/sh" },
        { kind: "text" },
        "x",
        null,
      ])
        expect(memoOpenFrom(bad)).toBeUndefined();
    });
  });
}
