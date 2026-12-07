// Workspace context（#607）の項目と、その決まり。ワークスペースごとに覚える、作業に使う URL と、ほかのフォルダへのパス。
// 殻がデータのフォルダの `workspace-context.json` に覚える（src-tauri/src/workspace_context.rs。形は ContextItem と同じ）。
// 並びは足した順（新しいものが下）。同じ URL・同じマシンの同じパスは 1 つだけ持つ。
// 登録してよい形（http と https の URL、絶対パスか ~・~/…、制御文字が無い、長すぎない）は、ここと殻の両方で確かめる
// （殻は、覚えるときと読むときに確かめ、URL は開くときにも確かめる。保存したファイルは手で書き換えられるため）。
// パスが今もフォルダかは、開くときに、そのマシンの kisui serve が確かめる（session.ts の createWorkspaceAt）。
// リーダーの `r` で開く一覧の Dialog（ui/main-window/workspace-context/WorkspaceContextDialog.tsx）のキーの判定もここ。
// DOM も Tauri も使わない（node --test で確かめられる）。

import { T } from "../../i18n/index.ts";
import type { KeyLike } from "../commands/guiKeys.ts";
import { isComposingKey } from "../commands/ime.ts";
import { listStep } from "../commands/placeKeys.ts";

/** 項目 1 つ。 */
export type ContextItem =
  | {
      kind: "url";
      url: string;
      /** 題（付けていなければ空） */
      title: string;
    }
  | {
      kind: "path";
      /** そのパスがあるマシン（LOCAL か ssh の行き先） */
      machine: string;
      /** 絶対パスか、~・~/…（開くときに、そのマシンの kisui serve がホームに直す） */
      path: string;
      title: string;
    };

/** ワークスペース 1 つの項目の数の上限（workspace_context.rs の MAX_ITEMS と同じ）。 */
export const MAX_ITEMS = 200;
/** URL とパスの長さの上限（バイト。workspace_context.rs と同じ）。 */
const MAX_BYTES = 4096;
/** 題の長さの上限（字。workspace_context.rs の上限はバイトで 1024 なので、どの字でも収まる数にする）。 */
export const MAX_TITLE = 250;

const hasControl = (v: string): boolean => /\p{Cc}/u.test(v);
const bytes = (v: string): number => new TextEncoder().encode(v).length;

/** 登録してよい URL か（http と https だけ。open_url.rs の parse_url と同じ決まり）。だめなら理由。v は前後の空白を除いたもの。 */
export function urlProblem(v: string): string | undefined {
  if (hasControl(v)) return T("workspaceContext.err.control");
  if (bytes(v) > MAX_BYTES) return T("workspaceContext.err.long");
  let u: URL;
  try {
    u = new URL(v);
  } catch {
    return T("workspaceContext.err.url");
  }
  if ((u.protocol !== "http:" && u.protocol !== "https:") || !u.hostname)
    return T("workspaceContext.err.url");
  if (u.username !== "" || u.password !== "")
    return T("workspaceContext.err.userinfo");
  return undefined;
}

/** 登録してよいパスか（絶対パスか、~・~/…。相対パスと ~user の形は断る）。だめなら理由。v は前後の空白を除いたもの。 */
export function pathProblem(v: string): string | undefined {
  if (hasControl(v)) return T("workspaceContext.err.control");
  if (bytes(v) > MAX_BYTES) return T("workspaceContext.err.long");
  if (v.startsWith("/") || v === "~" || v.startsWith("~/")) return undefined;
  return T("workspaceContext.err.path");
}

/** 付けてよい題か。だめなら理由。v は前後の空白を除いたもの。 */
export function titleProblem(v: string): string | undefined {
  if (hasControl(v)) return T("workspaceContext.err.control");
  if ([...v].length > MAX_TITLE)
    return T("workspaceContext.err.titleLong", { max: MAX_TITLE });
  return undefined;
}

/** 入力欄に打ったものが、URL か、パスか（`/` か `~` で始まればパス。ほかは URL として確かめる）。 */
export function kindOfEntry(text: string): "url" | "path" {
  const v = text.trim();
  return v.startsWith("/") || v.startsWith("~") ? "path" : "url";
}

/**
 * 一覧の Dialog の入力欄に打ったもの（URL かパス・題・パスのマシン）から、項目を作る。登録できなければ理由。
 * machine は、パスのときだけ使う（選んでいなければ undefined）。
 */
export function itemFromEntry(
  text: string,
  title: string,
  machine: string | undefined,
): { item: ContextItem } | { error: string } {
  const v = text.trim();
  const t = title.trim();
  if (v === "") return { error: T("workspaceContext.err.empty") };
  const badTitle = titleProblem(t);
  if (kindOfEntry(v) === "url") {
    const bad = urlProblem(v) ?? badTitle;
    return bad ? { error: bad } : { item: { kind: "url", url: v, title: t } };
  }
  const bad = pathProblem(v) ?? badTitle;
  if (bad) return { error: bad };
  if (!machine) return { error: T("workspaceContext.err.noMachine") };
  return { item: { kind: "path", machine, path: v, title: t } };
}

/** 同じものを指す項目か（同じ URL、または同じマシンの同じパス。題は見ない）。 */
export function sameItem(a: ContextItem, b: ContextItem): boolean {
  if (a.kind === "url") return b.kind === "url" && a.url === b.url;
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

/** item と同じものを消す。 */
export function removeItem(
  list: readonly ContextItem[],
  item: ContextItem,
): ContextItem[] {
  return list.filter((x) => !sameItem(x, item));
}

/** コピーするもの・一覧に出すもの（URL か、パス）。 */
export const itemText = (item: ContextItem): string =>
  item.kind === "url" ? item.url : item.path;

/** 殻が読んだもの 1 つ。形の違うものは undefined（中身の決まりは殻が確かめてある）。 */
function itemFromLoaded(v: unknown): ContextItem | undefined {
  if (typeof v !== "object" || v === null) return undefined;
  const { kind, url, machine, path, title } = v as Record<string, unknown>;
  const t = typeof title === "string" ? title : "";
  if (kind === "url" && typeof url === "string") return { kind, url, title: t };
  if (
    kind === "path" &&
    typeof machine === "string" &&
    typeof path === "string"
  )
    return { kind, machine, path, title: t };
  return undefined;
}

/** 殻が読んだもの（ワークスペースの id → 項目）。形の違うもの・同じものの 2 つ目は捨てる。 */
export function fromLoaded(v: unknown): Record<string, ContextItem[]> {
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

/** 選んでいる項目への操作。open は開く、external は URL を OS のブラウザで開く、copy は URL かパスをコピーする、remove は消す。 */
export type ContextAction = "open" | "external" | "copy" | "remove";

/** パスのマシンの、今の状態。 */
export interface ContextMachine {
  /** 画面に出す名前 */
  label: string;
  /** つながっているか */
  connected: boolean;
  /** そのマシンの kisui serve が、フォルダを決めたターミナルのタブを作れるか（古い serve は作れない。session.ts の canRequireDir） */
  canOpenDir: boolean;
}

/**
 * 選んでいる項目に、操作 action が今できないなら、その理由（できるなら null）。
 * machineOf は、パスのマシンの今の状態（今のマシンの一覧に無ければ undefined）。
 * - URL は、いつでも開ける・コピーできる・消せる。
 * - パスは、OS のブラウザでは開けない。開く（そのマシンの新しい Terminal tab）のは、マシンが一覧にあり、つながっていて、
 *   その kisui serve が古くないときだけ（古い serve は、フォルダが無いと黙って別のフォルダで始めるので、開く操作を出さない）。
 */
export function cannotDo(
  item: ContextItem,
  action: ContextAction,
  machineOf: (target: string) => ContextMachine | undefined,
): string | null {
  if (item.kind === "url" || action === "copy" || action === "remove")
    return null;
  if (action === "external") return T("workspaceContext.cant.externalPath");
  const m = machineOf(item.machine);
  if (!m)
    return T("workspaceContext.cant.noMachine", { machine: item.machine });
  if (!m.connected)
    return T("workspaceContext.cant.disconnected", { machine: m.label });
  if (!m.canOpenDir)
    return T("workspaceContext.cant.oldServe", { machine: m.label });
  return null;
}

/** 一覧の Dialog で押したキーの動き。 */
export type ContextKey =
  | { kind: "move"; to: "next" | "prev" | "first" | "last" }
  | { kind: "action"; action: ContextAction }
  | { kind: "add" }
  | { kind: "help" };

/**
 * 一覧の Dialog の中のキー（一覧にキーがある間。入力欄が無いので、字をそのまま使える。Esc は ModalCard が閉じるのに使う）。
 * j k / ↓ ↑・Ctrl+J / Ctrl+K で選ぶ行を動かし、g G / Home End で先頭・最後へ。Enter で開き、o で OS のブラウザで開き、
 * y でコピーし、a で足し、d で消し、? でキーの一覧。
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
    case "o":
      return { kind: "action", action: "external" };
    case "y":
      return { kind: "action", action: "copy" };
    case "d":
      return { kind: "action", action: "remove" };
    case "a":
      return { kind: "add" };
    case "?":
      return { kind: "help" };
  }
  return null;
}

/**
 * 消してよいかを聞いている間のキー。y は消す、n はやめる（Esc も、ModalCard を通ってやめる）。ほかのキーは受けない
 * （聞いている間に、ほかの操作をしない）。
 */
export function contextConfirmKey(e: KeyLike): "yes" | "no" | null {
  if (isComposingKey(e) || e.ctrlKey || e.metaKey || e.altKey) return null;
  if (e.key === "y") return "yes";
  if (e.key === "n") return "no";
  return null;
}

/** 足す入力欄の中のキー。修飾キーの無い Enter（変換の確定ではないもの）で登録する。ほかは入力欄に任せる。 */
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
