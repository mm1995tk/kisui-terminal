// Workspace context の一覧の Dialog（リーダーの `r`。views/main_window/dialogs/workspace_context/workspace_context_dialog.tsx）の中のキーの判定。

import { isComposingKey } from "#support/ui/ime.ts";
import type { KeyLike } from "../commands/gui_keys.ts";
import { listStep } from "../commands/place_keys.ts";
import type { ContextAction } from "./actions.ts";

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
  const { expect, it } = import.meta.vitest;
  const { composing, press, presses } =
    await import("../../../tests/support/keys.ts");

  it("一覧のキー：選ぶ行を動かす・選んでいる項目への操作・足す・キーの一覧", () => {
    const move = (to: "next" | "prev" | "first" | "last") => ({
      kind: "move",
      to,
    });
    const action = (action: ContextAction) => ({ kind: "action", action });
    const table: [string, object][] = [
      ["j", move("next")],
      ["ArrowUp Ctrl+k", move("prev")],
      ["g", move("first")],
      ["G", move("last")],
      ["Enter", action("open")],
      ["p", action("pane")],
      ["o", action("external")],
      ["w", action("window")],
      ["e", action("edit")],
      ["y", action("copy")],
      ["d", action("remove")],
      ["a", { kind: "add" }],
      ["m", { kind: "addMemo" }],
      ["?", { kind: "help" }],
    ];
    for (const [keys, want] of table)
      for (const [k, e] of presses(keys))
        expect(contextKey(e), k).toStrictEqual(want);
  });

  it("修飾キーを重ねたものと、変換の確定の Enter は受けない。足す区画を決める大文字も無い", () => {
    for (const [k, e] of presses("A M x Shift+Enter Cmd+Enter Ctrl+d Alt+y"))
      expect(contextKey(e), k).toBeNull();
    for (const e of composing("Enter")) expect(contextKey(e)).toBeNull();
  });

  it("メモの中身を出している間は、書く e だけを受ける", () => {
    expect(memoViewKey(press("e"))).toBe("edit");
    for (const [k, e] of presses("Cmd+e j"))
      expect(memoViewKey(e), k).toBeNull();
  });

  it("足す入力欄は、修飾キーの無い Enter（変換の確定ではないもの）で登録する", () => {
    expect(contextEntryKey(press("Enter"))).toBe("submit");
    for (const e of [press("Shift+Enter"), press("a"), ...composing("Enter")])
      expect(contextEntryKey(e)).toBeNull();
  });
}
