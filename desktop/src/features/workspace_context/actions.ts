// Workspace context の項目にできる操作と、今できない操作の理由。パスが今もフォルダかは、開くときに、そのマシンの kisui serve が
// 確かめる（session.ts の createWorkspaceAt。今のタブのペインで開くときは term.create の dir。#610）。

import { T } from "../../i18n/index.ts";
import type { ContextItem } from "./items.ts";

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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { dir, memo, url } =
    await import("../../../tests/support/context_os.ts");

  const up = { connected: true, canOpenDir: true, canOpenPane: true };
  const machines: Record<string, ContextMachine> = {
    dev: { ...up, label: "dev" },
    other: { ...up, label: "other" },
    down: { ...up, label: "down", connected: false },
    old: { ...up, label: "old", canOpenDir: false, canOpenPane: false },
    // フォルダを決めたタブは作れるが、フォルダを決めたペインは足せない kisui serve
    noPane: { ...up, label: "noPane", canOpenPane: false },
  };
  /** 今できる操作。shown は、今出している Terminal tab のマシン */
  const can = (item: ContextItem, shown?: string) =>
    (
      ["open", "pane", "external", "window", "edit", "copy", "remove"] as const
    ).filter((a) => cannotDo(item, a, (t) => machines[t], shown) === null);

  describe("項目に、今できる操作", () => {
    it("URL は、ペインのほかのどれでも。別の Window（window）に開けるのは URL だけ（#617）", () => {
      expect(can(url("https://a.example/"), "dev")).toStrictEqual([
        "open",
        "external",
        "window",
        "edit",
        "copy",
        "remove",
      ]);
    });

    it("メモ（#612）は、プレビュー・直す・消すだけ", () => {
      expect(can(memo(), "dev")).toStrictEqual(["open", "edit", "remove"]);
    });

    it.each([
      {
        why: "出している Terminal tab と同じマシンなら、ペインでも（#610）",
        machine: "dev",
        shown: "dev",
        opens: ["open", "pane"],
      },
      {
        why: "Terminal tab を出していなければ、新しいタブだけ",
        machine: "dev",
        shown: undefined,
        opens: ["open"],
      },
      {
        why: "違うマシンのタブを出していれば、新しいタブだけ",
        machine: "other",
        shown: "dev",
        opens: ["open"],
      },
      {
        why: "フォルダを決めたペインを足せない kisui serve なら、新しいタブだけ",
        machine: "noPane",
        shown: "noPane",
        opens: ["open"],
      },
      // 黙って別のフォルダで始めるので、開かない
      {
        why: "古い kisui serve なら、開けない",
        machine: "old",
        shown: "old",
        opens: [],
      },
      {
        why: "つながっていなければ、開けない",
        machine: "down",
        shown: "down",
        opens: [],
      },
      {
        why: "今のマシンの一覧に無ければ、開けない",
        machine: "gone",
        shown: "gone",
        opens: [],
      },
    ])(
      "パスを開けるのは、$why。直す・コピー・消すは、いつでも",
      ({ machine, shown, opens }) => {
        expect(can(dir(machine, "/srv"), shown)).toStrictEqual([
          ...opens,
          "edit",
          "copy",
          "remove",
        ]);
      },
    );

    it("違うマシンのパスをペインで開けない理由には、両方のマシンの名前を出す", () => {
      const why = cannotDo(
        dir("other", "/srv"),
        "pane",
        (t) => machines[t],
        "dev",
      );
      expect(why).toMatch(/other.*dev|dev.*other/);
    });
  });
}
