// マシン 1 台と、その kisui serve のワークスペース（ターミナルのタブ）1 つずつの、画面に出す名前・色・つながり。
// GUI のワークスペースごとの行は rows.ts、マシンごとの色の決め方と保存は sessions/colors.ts。
// 画面の仕組み（Solid）には依存しない。

import { T } from "../../i18n/index.ts";
import type {
  Workspace,
  WorkspaceId,
} from "../../infrastructure/rpc/protocol.ts";
import { MACHINE_COLORS } from "../sessions/colors.ts";
import { localLabel } from "../sessions/machines.ts";
import { LOCAL } from "../sessions/native.ts";
import type { SessionState } from "../sessions/session.ts";
import type { WorkspaceFocus } from "./rows.ts";

/** 見出しの横の丸。つながっている・つなぎ直している・それ以外。 */
export type Health = "up" | "pending" | "down";

/** フォルダが決まっていない Workspace band の名前。 */
export const unsetTitle = (): string => T("sidebar.noFolder");

/** ワークスペース 1 つ分の帯に出すもの。 */
export interface Band {
  id: WorkspaceId;
  /** 帯の名前。目印（.git / .shijimi-editor/）が無いワークスペースはフォルダのパス。フォルダ未定なら unsetTitle() */
  title: string;
  /** ユーザーがつけた名前（無ければ ""。title は、あればこれになる） */
  label: string;
  /** 名前をつけていないときの title（名前のその場の入力欄の「空なら」に出す） */
  autoTitle: string;
  /** title がパスなら true（等幅で出す） */
  path: boolean;
  /** フォルダ未定か */
  unset: boolean;
  /** 2 行目の全文（ディレクトリ名 · ブランチ (sha)、「git なし」、同じフォルダの 2 つ目からの番号をつなげたもの）。画面は下の dir / branch / sha / note / num を別々に描くので、これはテストでの確かめ用 */
  detail: string;
  /** 2 行目の先頭に出すディレクトリ名。名前を変えた帯だけ（名前を変えていない帯は、1 行目がディレクトリ名）。無ければ "" */
  dir: string;
  /** ブランチ名。detached HEAD・git なしなら "" */
  branch: string;
  /** HEAD の short sha。読めなければ "" */
  sha: string;
  /** 「git なし」（git の無いフォルダ）。それ以外は "" */
  note: string;
  /** 同じフォルダの 2 つ目からの番号（「#2」）。無ければ "" */
  num: string;
  /** ツールチップに出すフォルダのパス（未定なら ""） */
  root: string;
  focused: boolean;
}

/** マシン 1 台分（見出しと、その下の帯）に出すもの。 */
export interface MachineGroup {
  target: string;
  /** 見出しの文字（ローカル / 付けた名前 / ssh の行き先） */
  label: string;
  /** 名前を変えたり外したり切ったりできるか（「ローカル」はできない） */
  removable: boolean;
  /** config.toml にだけ書いたマシンか（Dialog は config.toml に書かない）。外せず、名前も変えられない */
  fixed: boolean;
  /** マシンの色（D4）。見出しと帯の左端の線などに使う */
  color: string;
  health: Health;
  bands: Band[];
}

/** つなぎ先の表示名（名前を付けていないとき）。 */
const machineLabel = (t: string): string => (t === LOCAL ? localLabel() : t);

/** 見出しの丸の色分け。 */
export function health(s: SessionState | undefined): Health {
  switch (s?.kind) {
    case "connected":
      return "up";
    case "connecting":
    case "reconnecting":
    case "installing":
      return "pending";
    default:
      return "down";
  }
}

/**
 * ワークスペース 1 つを帯にする。nth は、同じマシンで同じフォルダを指す何番目のワークスペースか（1 から）。
 * 同じフォルダのワークスペースは名前が同じになるので、2 つ目からは番号を付けて見分ける。
 * ユーザーがつけた名前（w.label）があれば、帯の名前はそれになる（番号は付けない。ブランチなどはそのまま出す）。
 */
export function band(w: Workspace, focused: boolean, nth = 1): Band {
  const label = w.label ?? "";
  const auto = autoBand(w, focused, label ? 1 : nth);
  if (!label) return auto;
  // 名前を変えた帯は、1 行目がディレクトリ名でなくなるので、2 行目の先頭にディレクトリ名を足す
  const dir = w.folder === null ? "" : w.name || w.folder;
  return {
    ...auto,
    title: label,
    label,
    path: false,
    unset: false,
    dir,
    detail: detailText(dir, auto.branch, auto.sha, auto.note, auto.num),
  };
}

/** ブランチと short sha を「main (9e11274)」の形にする。ブランチが無ければ「(9e11274)」、sha が無ければブランチだけ。 */
function branchText(branch: string, sha: string): string {
  if (!sha) return branch;
  return branch ? `${branch} ${shaText(sha)}` : shaText(sha);
}

/** 名前を変えた帯の 2 行目で、ディレクトリ名とその後ろを分ける字。 */
const DIR_SEP = "·";

/** short sha を「(9e11274)」の形にする。 */
const shaText = (sha: string): string => `(${sha})`;

/** 2 行目の全文。ディレクトリ名は「 · 」で区切り、残りは空白でつなぐ。 */
function detailText(
  dir: string,
  branch: string,
  sha: string,
  note: string,
  num: string,
): string {
  const rest = [branchText(branch, sha), note, num].filter(Boolean).join(" ");
  return dir && rest ? `${dir} ${DIR_SEP} ${rest}` : dir || rest;
}

function autoBand(w: Workspace, focused: boolean, nth: number): Band {
  const num = nth > 1 ? `#${nth}` : "";
  if (w.folder === null) {
    return {
      id: w.id,
      title: unsetTitle(),
      label: "",
      autoTitle: unsetTitle(),
      path: false,
      unset: true,
      detail: "",
      dir: "",
      branch: "",
      sha: "",
      note: "",
      num: "",
      root: "",
      focused,
    };
  }
  const shown = w.display || w.folder;
  const title = w.kind === "cwd" ? shown : w.name || shown;
  const branch = w.kind === "cwd" ? "" : (w.branch ?? "");
  const sha = w.kind === "cwd" ? "" : (w.sha ?? "");
  const note = w.kind === "cwd" ? T("sidebar.noGit") : "";
  return {
    id: w.id,
    title,
    label: "",
    autoTitle: title,
    path: w.kind === "cwd" || !w.name,
    unset: false,
    detail: detailText("", branch, sha, note, num),
    dir: "",
    branch,
    sha,
    note,
    num,
    root: w.folder,
    focused,
  };
}

/**
 * 一覧を組み立てる。targets はつないだ（つなごうとしている）つなぎ先で、この順に並べる。
 * 帯は kisui serve の workspace.list と同じく作った順。
 * colors はつなぎ先 → 色（colors.ts の machineColors）。無いつなぎ先は候補の最初の色にする。
 * labelOf は見出しの文字（省くと machineLabel）。
 * fixedOf は config.toml にだけ書いたマシンか（省くと全部 false）。
 */
export function buildSidebar(
  targets: string[],
  states: Record<string, SessionState | undefined>,
  workspaces: Record<string, Workspace[] | undefined>,
  focus: WorkspaceFocus | null,
  colors: Record<string, string> = {},
  labelOf: (target: string) => string = machineLabel,
  fixedOf: (target: string) => boolean = () => false,
): MachineGroup[] {
  return targets.map((target) => {
    const ws = workspaces[target] ?? [];
    const seen = new Map<string, number>();
    const nth = ws.map((w) => {
      if (w.folder === null || w.label) return 1; // 名前をつけたものは、番号を数えない（帯にも付けない）
      const n = (seen.get(w.folder) ?? 0) + 1;
      seen.set(w.folder, n);
      return n;
    });
    return {
      target,
      label: labelOf(target),
      removable: target !== LOCAL,
      fixed: fixedOf(target),
      color: colors[target] ?? MACHINE_COLORS[0],
      health: health(states[target]),
      bands: ws.map((w, i) =>
        band(w, focus?.target === target && focus.id === w.id, nth[i]),
      ),
    };
  });
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  const ws = (
    folder: string | null,
    over: Partial<Workspace> = {},
  ): Workspace => ({
    id: "w1",
    folder,
    kind: folder === null ? null : "git",
    name: folder === null ? null : (folder.split("/").at(-1) ?? ""),
    terms: ["p1"],
    ...over,
  });
  const git = { branch: "main", sha: "9e11274" };
  const noGit = T("sidebar.noGit");

  describe("band（ターミナルのタブ 1 つの名前と 2 行目）", () => {
    it.each<[string, Workspace, string, string]>([
      ["ブランチと sha", ws("/src/x", git), "x", "main (9e11274)"],
      ["sha が読めない", ws("/src/x", { branch: "main" }), "x", "main"],
      ["detached HEAD", ws("/src/x", { sha: "9e11274" }), "x", "(9e11274)"],
      ["どちらも無い", ws("/src/x"), "x", ""],
      ["目印の無いフォルダ", ws("/etc/x", { kind: "cwd" }), "/etc/x", noGit],
      [
        "目印の無いフォルダの、短く書いたパス",
        ws("/home/me/x", { kind: "cwd", display: "~/x" }),
        "~/x",
        noGit,
      ],
      ["フォルダ未定", ws(null), unsetTitle(), ""],
      // 名前を付けると 1 行目がディレクトリ名でなくなるので、2 行目の先頭に足す
      [
        "付けた名前",
        ws("/src/x", { ...git, label: "作業" }),
        "作業",
        "x · main (9e11274)",
      ],
      [
        "目印の無いフォルダに付けた名前",
        ws("/etc/x", { kind: "cwd", label: "設定" }),
        "設定",
        `x · ${noGit}`,
      ],
      ["フォルダ未定に付けた名前", ws(null, { label: "メモ" }), "メモ", ""],
    ])("%s", (_, w, title, detail) => {
      const b = band(w, false);
      expect([b.title, b.detail]).toStrictEqual([title, detail]);
      // 名前を外したときに戻る名前
      expect(b.autoTitle).toBe(band({ ...w, label: undefined }, false).title);
      expect(b.label).toBe(w.label ?? "");
    });
  });

  describe("マシン 1 台分", () => {
    it("つながりの状態を 3 つに分ける", () => {
      const connected: SessionState = { kind: "connected", hello: {} as never };
      expect(health(connected)).toBe("up");
      expect(
        health({ kind: "reconnecting", attempt: 1, max: 3, reason: "" }),
      ).toBe("pending");
      expect(health({ kind: "failed", message: "x" })).toBe("down");
      expect(health(undefined)).toBe("down");
    });

    it("同じフォルダの 2 つ目からは番号を付けて見分ける。名前を付けたものとフォルダ未定は数えない", () => {
      const app = (over: Partial<Workspace> = {}) => ws("/src/app", over);
      const [g] = buildSidebar(
        ["a"],
        {},
        { a: [app({ label: "作業" }), app(), app(git), ws(null), app()] },
        null,
      );
      expect(g.bands.map((b) => [b.title, b.detail])).toStrictEqual([
        ["作業", "app"],
        ["app", ""],
        ["app", "main (9e11274) #2"],
        [unsetTitle(), ""],
        ["app", "#3"],
      ]);
    });

    it("つなぎ先の順に並べ、フォーカスは、そのマシンのそのワークスペースだけに付ける", () => {
      const groups = buildSidebar(
        ["a", "b"],
        { b: { kind: "connected", hello: {} as never } },
        { a: [ws("/x")], b: [ws("/x"), ws("/y", { id: "w2" })] },
        { target: "b", id: "w1" },
      );
      expect(
        groups.map((g) => [
          g.target,
          g.health,
          ...g.bands.map((b) => b.focused),
        ]),
      ).toStrictEqual([
        ["a", "down", false],
        ["b", "up", true, false],
      ]);
    });

    it("見出し：名前と色は渡したもの（無ければ、つなぎ先の名前と、候補の最初の色）。「ローカル」は外せない", () => {
      const head = (
        ...rest: [
          Record<string, string>?,
          ((t: string) => string)?,
          ((t: string) => boolean)?,
        ]
      ) =>
        buildSidebar([LOCAL, "dev"], {}, {}, null, ...rest).map((g) => [
          g.label,
          g.color,
          g.removable,
          g.fixed,
        ]);
      expect(head()).toStrictEqual([
        [localLabel(), MACHINE_COLORS[0], false, false],
        ["dev", MACHINE_COLORS[0], true, false],
      ]);
      expect(
        head(
          { dev: "#e5b567" },
          (t) => `名前 ${t}`,
          (t) => t === "dev",
        )[1],
      ).toStrictEqual(["名前 dev", "#e5b567", true, true]);
    });
  });
}
