// ペインの Dialog（リーダーの `p`。#457）に出す、ペインの地図。
// 今のターミナルのタブのペイン（分けたターミナルと、動画・画像・PDF のペイン）を、画面と同じ配置（app/desktop/src/panes/tree.ts の layoutRects）で並べる。
// Dialog は、この並びから 1 つを選んで操作する（選ぶだけでは、キーを向けているペインは変わらない）。
// DOM を使わない。

import type {
  ExtraPane,
  PaneLayout,
} from "../../infrastructure/rpc/protocol.ts";
import {
  layoutRects,
  type Direction,
  type Rect,
  type SplitDir,
} from "../../panes/tree.ts";
import type { PaneClosed } from "./group.ts";

/** 地図の 1 つのペイン。 */
export interface PaneCell {
  id: string;
  /** ターミナルか、ターミナルでないペインの種類。browser・db は、ターミナルと並べたページと DB（workspaces/tab_panes.ts） */
  kind: "terminal" | ExtraPane["kind"] | "browser" | "db";
  /** App のペインで動いている App の名前 */
  app?: string;
  /** ペインの名前（kisui pane title。ページは題、DB は接続の名前）。無ければ undefined */
  title?: string;
  /** ターミナルでないペインが出しているファイルの名前（パスの最後の部分） */
  file?: string;
  /** ペインが動いているマシンの名前。無ければ（ブラウザのページ・Detached Window）undefined */
  machine?: string;
  /** 位置。タブの場所の左上を原点にした割合（0〜1） */
  rect: Rect;
  /** キーを向けているペイン */
  active: boolean;
  /** フォーカスしているペインだけを出している間の、隠れているペイン */
  hidden: boolean;
  /** 並びの上に浮いているペイン */
  floating?: boolean;
}

/** ペインの Dialog が使う、Tab の Pane の操作（workspaces/tab_panes.ts の paneMapOf）。 */
export interface PaneMapPort {
  panes: () => PaneCell[];
  /** id から dir の向きの隣（Dialog で選ぶ Pane を動かす。浮いている Pane も返す） */
  paneNeighbor: (id: string, dir: Direction) => string | undefined;
  /** id を dir に分けてターミナルを足す。足せたら、足した Pane の id */
  splitPane: (dir: SplitDir, id: string) => Promise<string | undefined>;
  swapPane: (id: string, dir: Direction) => boolean;
  /** 閉じる。"asked" なら、App の Pane を閉じてよいか確かめている。人に聞く文が見えて、答えられるように、Dialog を閉じてその Pane にキーを向ける */
  closePane: (id: string) => PaneClosed;
  /** 浮かせる・浮いているなら元の並びに戻す。渡さなければできない（Detached Window） */
  floatPane?: (id: string) => boolean;
  setZoom: () => unknown;
  canZoom: () => boolean;
  /** 種類の違う Pane を並べる・外す。渡さなければできない（Detached Window） */
  beside?: Beside;
}

/** 選んだ Pane の隣に足すもの。tab は、同じワークスペースの別のタブ（選ぶ Dialog を出す）。 */
export type What = "terminal" | "browser" | "incognito" | "db" | "tab";

/** 足すものを決める字。ペインの Dialog で隣に足すときも、空のタブで Pane の種類を選ぶとき（workspaces/empty_tabs.ts）も同じ。 */
export const WHAT_KEYS: Readonly<Record<What, string>> = {
  terminal: "t",
  browser: "b",
  incognito: "B",
  db: "d",
  tab: "m",
};

/** 足す Pane を動かすマシンの候補 1 つ。 */
export interface SplitMachine {
  target: string;
  label: string;
  /** マシンの色（features/sessions/colors.ts） */
  color: string;
}

/** 足すときにマシンを選べるもの。DB は接続で、別のタブはその中身で、マシンが決まっている。 */
export const picksMachine = (what: What): boolean =>
  what !== "db" && what !== "tab";

/** 種類の違う Pane を、1 つの Tab に並べる・外す操作（workspaces/beside.ts）。 */
export interface Beside {
  /** 足せるもの（内蔵ブラウザを使わないときは、ブラウザが無い） */
  kinds: readonly What[];
  /**
   * id の dir の側に、what を足してキーを向ける。足せたら、足した Pane の id。db と tab は、どれにするかを選ぶ Dialog を出すので、
   * 呼ぶ前に、開いている Dialog を閉じる（足すのは選んだあとで、ここでは undefined を返す）
   */
  add: (
    what: What,
    dir: SplitDir,
    id: string,
    /** 動かすマシン（picksMachine のものだけ）。省くと、id と同じマシン */
    target?: string,
  ) => Promise<string | undefined>;
  /** 足す Pane を動かせるマシン（つながっているもの） */
  machines: () => readonly SplitMachine[];
  /** id のマシン。足すときに、初めに選んでおく */
  machineOf: (id: string) => string | undefined;
  /** id を、自分だけのタブに出せるか（種類の違う Pane と並んでいるか） */
  canLeave: (id: string) => boolean;
  /** id を、自分だけのタブに出す */
  leave: (id: string) => boolean;
}

/** 地図の元になる、ターミナルのタブのペインの並び（TermGroup が満たす）。 */
export interface PaneSource {
  readonly list: readonly { id: string }[];
  readonly extras: readonly ExtraPane[];
  readonly layout: PaneLayout | undefined;
  readonly titles: Readonly<Record<string, string>>;
  readonly activeId: string | undefined;
  /** ターミナル id の場所に出している App */
  coverOf(id: string): ExtraPane | undefined;
}

/** パスの最後の部分（ファイルの名前）。 */
function baseName(path: string): string {
  return (
    path
      .replace(/[/\\]+$/, "")
      .split(/[/\\]/)
      .pop() || path
  );
}

/**
 * ペインの地図。並びはターミナル、ターミナルでないペインの順（TermGroup の paneIds と同じ）。
 * zoomed（フォーカスしているペインだけを出している）なら、キーを向けているペインのほかに hidden が付く（隠していても、地図には全部出す）。
 * ペインを出せない（つながっていない）ときは []。
 */
export function paneCells(
  g: PaneSource | undefined,
  zoomed: boolean,
): PaneCell[] {
  if (!g) return [];
  const rects = layoutRects(g.layout);
  const out: PaneCell[] = [];
  const push = (
    cell: Omit<PaneCell, "rect" | "active" | "hidden" | "title">,
  ) => {
    const rect = rects.get(cell.id);
    if (!rect) return;
    out.push({
      ...cell,
      title: g.titles[cell.id] || undefined,
      rect,
      active: cell.id === g.activeId,
      hidden: zoomed && cell.id !== g.activeId,
    });
  };
  for (const l of g.list) {
    const x = g.coverOf(l.id);
    push(
      x
        ? { id: l.id, kind: x.kind, app: x.app, file: baseName(x.path) }
        : { id: l.id, kind: "terminal" },
    );
  }
  for (const x of g.extras)
    push({ id: x.id, kind: x.kind, app: x.app, file: baseName(x.path) });
  return out;
}

/**
 * Dialog で選んでいるペインの id。選んでいたペイン（want）がもう無ければ、キーを向けているペイン、それも無ければ最初のペイン。
 * ペインが無ければ undefined。
 */
export function selectedPane(
  cells: readonly PaneCell[],
  want: string | undefined,
): string | undefined {
  if (want !== undefined && cells.some((c) => c.id === want)) return want;
  return (cells.find((c) => c.active) ?? cells[0])?.id;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { appPane, videoPane } =
    await import("../../../tests/support/term_port.ts");
  const { down, right } = await import("../../../tests/support/layout_tree.ts");

  /** t1 | (t2 の下に動画 x1) と並ぶターミナルのタブ。キーは t2 に向いている。 */
  const source = (over: Partial<PaneSource> = {}): PaneSource => ({
    coverOf: () => undefined,
    list: [{ id: "t1" }, { id: "t2" }],
    extras: [videoPane()],
    layout: right("t1", down("t2", "x1")),
    titles: { t2: "logs" },
    activeId: "t2",
    ...over,
  });

  describe("paneCells（ターミナルのタブの Dialog に出すペインの地図）", () => {
    it("ターミナル、ターミナルでないペインの順に、画面と同じ位置で、名前とファイルの名前を持って並べる", () => {
      const cells = paneCells(source(), false);
      expect(
        cells.map((c) => [c.id, c.kind, c.title, c.file, c.active]),
      ).toStrictEqual([
        ["t1", "terminal", undefined, undefined, false],
        ["t2", "terminal", "logs", undefined, true],
        ["x1", "video", undefined, "x1.mp4", false],
      ]);
      expect([cells[0]!.rect, cells[2]!.rect]).toStrictEqual([
        { x: 0, y: 0, w: 0.5, h: 1 },
        { x: 0.5, y: 0.5, w: 0.5, h: 0.5 },
      ]);
    });

    it("フォーカスしているペインだけを出している間も全部出し、隠れているペインに hidden を付ける", () => {
      const hidden = (activeId: string, zoomed: boolean) =>
        paneCells(source({ activeId }), zoomed).map((c) => c.hidden);
      expect(hidden("t2", true)).toStrictEqual([true, false, true]);
      expect(hidden("x1", true)).toStrictEqual([true, true, false]);
      expect(hidden("t2", false)).toStrictEqual([false, false, false]);
    });

    it("ターミナルの場所に出している App は、そのターミナルの id のまま、App として出す", () => {
      const coverOf = (id: string) =>
        id === "t1" ? appPane("x9", "t1") : undefined;
      expect(paneCells(source({ coverOf }), false)[0]).toMatchObject({
        id: "t1",
        kind: "app",
        app: "editor",
        file: "a",
      });
    });

    it("ペインを出せない（つながっていない）ときは空", () => {
      expect(paneCells(undefined, false)).toStrictEqual([]);
    });
  });

  it("Dialog で選んでいるペインは、あればそのまま。無ければキーを向けているペイン、それも無ければ最初のペイン", () => {
    const cells = paneCells(source(), false);
    expect(
      ["x1", undefined, "gone"].map((want) => selectedPane(cells, want)),
    ).toStrictEqual(["x1", "t2", "t2"]);
    const none = paneCells(source({ activeId: undefined }), false);
    expect(selectedPane(none, "gone")).toBe("t1");
    expect(selectedPane([], "t1")).toBeUndefined();
  });
}
