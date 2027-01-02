// リーダーの案内（leader_menu.tsx）と `?` の一覧（key_list_dialog.tsx）に出す行。コマンドの表（commands.ts）と、今効く Shortcut
// （shortcuts.ts）から作るので、実際に受けるキーとずれない。DOM には触らない。

import { T } from "../../i18n/index.ts";
import {
  childrenAt,
  LEADER,
  outsideLeaves,
  type Command,
  type Layer,
  type Node,
  type Path,
} from "./commands.ts";
import { addedShortcuts, commandName, defaultShortcut } from "./shortcuts.ts";

/** リーダーの案内の 1 行。 */
interface MenuRow {
  keys: string;
  label: string;
  group: boolean;
  /** この行から始まる層の見出し（1 段目で、層が替わる最初の行だけ） */
  heading?: string;
}

/** 層の見出し。 */
function layerTitle(layer: Layer): string {
  return T(`leader.layer.${layer}`);
}

/**
 * 案内に出す行。この OS で出さないもの（hideInMenuOn）は除き、range が同じ葉の並びは 1 行にまとめる。
 * `?` の一覧（helpRows）は、この OS で出さないものも含めて全部出す（range のまとめ方は同じ）。
 * hidden が真を返すコマンドの葉も除く（今は動かない操作。Dialog の無い App での `a`）。押したときの動きは変えない。
 */
export function menuRows(
  path: Path,
  mac: boolean,
  root: Node[] = LEADER,
  hidden: (run: Command) => boolean = () => false,
): MenuRow[] {
  const out: MenuRow[] = [];
  let lastRange: string | undefined;
  let layer: Layer | undefined;
  const add = (n: Node, row: MenuRow) => {
    out.push(
      n.layer && n.layer !== layer
        ? { ...row, heading: layerTitle(n.layer) }
        : row,
    );
    layer = n.layer;
  };
  for (const n of childrenAt(path, root) ?? []) {
    if (mac && n.hideInMenuOn === "mac") continue;
    if (n.type === "leaf" && hidden(n.run)) continue;
    const range = n.type === "leaf" ? n.range : undefined;
    if (range) {
      if (lastRange !== range.keys)
        add(n, { keys: range.keys, label: range.label, group: false });
      lastRange = range.keys;
      continue;
    }
    lastRange = undefined;
    add(n, { keys: nodeKeys(n), label: n.label, group: n.type === "group" });
  }
  return out;
}

/** 表示用：一覧の 1 行のキー（葉が複数のキーを持つなら「+ =」のように並べる）。 */
function nodeKeys(n: Node): string {
  return n.type === "group" ? n.key : n.keys.join(" ");
}

/** 一覧の 1 行。 */
export interface HelpRow {
  /** リーダーを押してから押すキー（"v" "+ ="）。見出しの行と、木の外の操作（Shortcut だけの操作）の行は [] */
  path: string[];
  label: string;
  group: boolean;
  /** 見出しの行（層の名前か「Shortcuts only」。押すキーは無い） */
  heading?: boolean;
  /** この OS の Shortcut（Cmd+D など）。無ければ undefined */
  shortcut?: string;
  depth: number;
}

/**
 * 木を上から順に平らにした一覧。設定で足した Shortcut は、そのコマンドの最初の行に添える。
 * 案内（menuRows）と同じく、range が同じ葉の並び（`h` `j` `k` `l` など）は 1 行にまとめる（キーは `h|j|k|l`）。
 * まとめた行の Shortcut は、葉ごとの Shortcut に、どのキーのものかを添えて並べる。
 * 1 段目は、層ごとに見出しの行を付けて並べる。
 * 木のあとに、木の外の操作のうち Shortcut（既定か、設定で足したもの）があるものを、見出しの行を付けて並べる
 * （ペインを分ける Cmd+D など。リーダーのあとに押すキーは無いので、path は []）。
 */
export function helpRows(mac: boolean): HelpRow[] {
  const used = new Set<string>();
  const out: HelpRow[] = [];
  let layer: Layer | undefined;
  let nodes: Node[] = [];
  const flush = () => {
    if (layer && nodes.length > 0)
      out.push(
        {
          path: [],
          label: layerTitle(layer),
          group: true,
          heading: true,
          depth: 0,
        },
        ...rowsOf(mac, nodes, [], used),
      );
    nodes = [];
  };
  for (const n of LEADER) {
    if (n.layer !== layer) flush();
    layer = n.layer;
    nodes.push(n);
  }
  flush();
  const outside = outsideLeaves().flatMap((n): HelpRow[] => {
    const shortcut = shortcutsFor(n, mac, used).join(", ");
    return shortcut
      ? [{ path: [], label: n.label, group: false, shortcut, depth: 1 }]
      : [];
  });
  if (outside.length > 0)
    out.push(
      {
        path: [],
        label: T("leader.direct.group"),
        group: true,
        heading: true,
        depth: 0,
      },
      ...outside,
    );
  return out;
}

/**
 * 1 つのノードの Shortcut（この OS のもの）の並び。
 * 設定で足した Shortcut は、そのコマンドの最初の 1 回（used に無いとき）だけ、既定の Shortcut のあとに添える。
 */
function shortcutsFor(n: Node, mac: boolean, used: Set<string>): string[] {
  if (n.type === "group") return [];
  const own = defaultShortcut(n, mac);
  const name = commandName(n.run);
  const added = used.has(name) ? [] : addedShortcuts(name);
  used.add(name);
  return own ? [own, ...added] : added;
}

function rowsOf(
  mac: boolean,
  list: Node[],
  path: string[],
  used: Set<string>,
): HelpRow[] {
  const out: HelpRow[] = [];
  /** いま 1 行にまとめている range（連続する葉だけをまとめる）。Shortcut は 1 つずつ、どのキーのものかを添える */
  let merging: { keys: string; row: HelpRow; shortcuts: string[] } | undefined;
  const flush = () => {
    if (merging)
      merging.row.shortcut = merging.shortcuts.join(", ") || undefined;
    merging = undefined;
  };
  for (const n of list) {
    const shortcuts = shortcutsFor(n, mac, used);
    if (n.type === "leaf" && n.range) {
      if (merging?.keys !== n.range.keys) {
        flush();
        const row: HelpRow = {
          path: [...path, n.range.keys],
          label: n.range.label,
          group: false,
          depth: path.length,
        };
        out.push(row);
        merging = { keys: n.range.keys, row, shortcuts: [] };
      }
      merging.shortcuts.push(...shortcuts.map((s) => `${s} (${nodeKeys(n)})`));
      continue;
    }
    flush();
    out.push({
      path: [...path, nodeKeys(n)],
      label: n.label,
      group: n.type === "group",
      shortcut: shortcuts.join(", ") || undefined,
      depth: path.length,
    });
    if (n.type === "group")
      out.push(...rowsOf(mac, n.children, [...path, n.key], used));
  }
  flush();
  return out;
}

if (import.meta.vitest) {
  const { afterEach, describe, expect, it } = import.meta.vitest;
  const { setBrowserEnabled } = await import("./commands.ts");
  const { setUserShortcuts } = await import("./shortcuts.ts");

  afterEach(() => {
    setBrowserEnabled(false);
    setUserShortcuts([], false);
  });

  describe("menuRows（リーダーの案内）", () => {
    const headings = (rows: MenuRow[]) =>
      rows.flatMap((r) => (r.heading ? [[r.heading, r.keys]] : []));

    it("層が替わる行に見出しを付ける。今は動かない操作（Dialog の無い App の a）は出さず、見出しは次の行に付く", () => {
      const above = [
        ["Window", "b"],
        ["Workspace", "w"],
        ["Tab", "p"],
      ];
      expect(headings(menuRows([], false))).toStrictEqual([
        ...above,
        ["App", "a"],
      ]);
      const rows = menuRows([], false, LEADER, (c) => c.id === "app.window");
      expect(headings(rows)).toStrictEqual([...above, ["App", "x"]]);
      expect(rows.map((r) => r.keys)).not.toContain("a");
    });

    it("一段下の一覧には、見出しが無い。キーが複数の葉は並べて出す", () => {
      expect(menuRows(["v"], false)).toStrictEqual([
        { keys: "+ =", label: T("leader.scale.in"), group: false },
        { keys: "-", label: T("leader.scale.out"), group: false },
        { keys: "0", label: T("leader.scale.reset"), group: false },
      ]);
      // 葉の下には、何も無い
      expect(menuRows(["w"], false)).toStrictEqual([]);
    });

    it("Mac では、共通の操作 Cmd+= などのある表示の大きさのグループ（v）を出さない", () => {
      const keys = (mac: boolean) => menuRows([], mac).map((r) => r.keys);
      expect(keys(false)).toContain("v");
      expect(keys(true)).toStrictEqual(keys(false).filter((k) => k !== "v"));
    });
  });

  describe("helpRows（`?` の一覧）", () => {
    const shortcutAt = (path: string, mac = false) =>
      helpRows(mac).find((r) => r.path.join(" ") === path)?.shortcut;
    /** 木のあとの、Shortcut だけの操作の行 */
    const direct = (mac = false) => {
      const rows = helpRows(mac);
      const at = rows.findIndex((r) => r.label === T("leader.direct.group"));
      expect(rows[at]?.heading).toBe(true);
      return rows.slice(at + 1).map((r) => [r.label, r.shortcut]);
    };

    it("木を、層ごとに見出しを付けて、グループの中まで並べる。案内に出さない Mac の v も出す", () => {
      const rows = helpRows(true);
      expect(
        rows.filter((r) => r.heading).map((r) => [r.label, r.path]),
      ).toStrictEqual(
        ["Window", "Workspace", "Tab", "App", T("leader.direct.group")].map(
          (label) => [label, []],
        ),
      );
      const at = rows.findIndex((r) => r.path[0] === "v");
      expect(
        rows.slice(at, at + 4).map((r) => [r.path, r.depth, r.shortcut]),
      ).toStrictEqual([
        [["v"], 0, undefined],
        [["v", "+ ="], 1, "Cmd+="],
        [["v", "-"], 1, "Cmd+-"],
        [["v", "0"], 1, "Cmd+0"],
      ]);
    });

    it("木の外の操作は、この OS の Shortcut があるものだけを、最後に並べる", () => {
      expect(direct(true)).toStrictEqual([
        [T("leader.pane.split.right"), "Cmd+D"],
        [T("leader.pane.split.down"), "Cmd+Shift+D"],
        [T("leader.pane.close"), "Cmd+W"],
        [T("leader.pane.zoom"), "Cmd+Shift+Enter"],
        [T("leader.pane.resize"), "Cmd+R"],
      ]);
      // Linux には、ペインを閉じる Shortcut も、表示を小さくする Shortcut も無い
      const linux = [
        [T("leader.pane.split.right"), "Ctrl+Shift+D"],
        [T("leader.pane.split.down"), "Ctrl+Shift+E"],
        [T("leader.pane.zoom"), "Ctrl+Shift+M"],
        [T("leader.pane.resize"), "Ctrl+Shift+R"],
      ];
      expect(direct()).toStrictEqual(linux);
      expect(shortcutAt("v -")).toBeUndefined();
      setBrowserEnabled(true);
      expect(direct()).toStrictEqual([
        ...linux,
        [T("leader.browser.reload"), "Ctrl+Shift+R"],
        [T("leader.browser.find"), "Ctrl+F"],
        [T("leader.browser.zoomIn"), "Ctrl+="],
        [T("leader.browser.zoomReset"), "Ctrl+0"],
      ]);
    });

    it("設定で足した Shortcut は、既定のものに並べる。消した・ほかの操作に替えた既定のものは出さない", () => {
      setUserShortcuts(
        [
          { key: "Ctrl+Alt+A", command: "tab.panes" },
          { key: "Ctrl+Alt+J", command: "pane.zoom" },
          { key: "Ctrl+Alt+H", command: "pane.split:left" },
          { key: "Ctrl+Shift+D", command: "pane.close" },
          { key: "Ctrl+Shift+E", command: "none" },
        ],
        false,
      );
      expect(shortcutAt("p")).toBe("Ctrl+Shift+P, Ctrl+Alt+A");
      expect(direct()).toStrictEqual([
        [T("leader.pane.split.left"), "Ctrl+Alt+H"],
        [T("leader.pane.close"), "Ctrl+Shift+D"],
        [T("leader.pane.zoom"), "Ctrl+Shift+M, Ctrl+Alt+J"],
        [T("leader.pane.resize"), "Ctrl+Shift+R"],
      ]);
    });
  });
}
