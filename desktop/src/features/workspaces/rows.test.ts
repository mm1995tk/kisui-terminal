import { assert, describe, expect, it } from "vitest";
import { addPage, reconcile } from "./membership.ts";
import { paneKey, renameMixed } from "./mixed.ts";
import { browserKey } from "./refs.ts";

import type { Workspace } from "../../infrastructure/rpc/protocol.ts";
import { LOCAL } from "../sessions/native.ts";
import { MACHINE_COLORS } from "../sessions/colors.ts";
import {
  addEmptyWorkspace,
  addWorkspace,
  dbKey,
  EMPTY_GWS,
  termKey,
  type GwsState,
} from "./model.ts";
import type { SessionState } from "../sessions/session.ts";
import {
  tabToReveal,
  band,
  buildSidebar,
  health,
  gwsRows,
  isTermless,
  machineLabel,
  type Row,
  stepRow,
  rowNear,
  gwsOfServeFocus,
  gwsWithoutServeFocus,
  focusedRow,
  unsetTitle,
} from "./rows.ts";
import { setLang } from "../../i18n/index.ts";

// 日本語の文で確かめる（画面の言葉の既定は英語）
setLang("ja");

/** root はフォルダ（省くか null ならフォルダ未定）。 */
const ws = (
  w: Partial<Workspace> & { id: string; root?: string | null },
): Workspace => {
  const { root, ...rest } = w;
  const folder = root ?? null;
  return {
    folder,
    kind: folder === null ? null : "git",
    name: folder === null ? null : (folder.split("/").at(-1) ?? ""),
    terms: [`p-${w.id}`],
    ...rest,
  };
};

/**
 * マシンの一覧から、サイドバーの行を作る（ワークスペース 1 つ = ターミナルのタブ 1 つ = GUI のワークスペース 1 つ）。
 * state を渡すと、その GUI のワークスペースで作る。
 */
function rowsOf(
  targets: string[],
  lists: Record<string, Workspace[]>,
  focus: { target: string; id: string } | null,
  opts: {
    states?: Record<string, SessionState | undefined>;
    colors?: Record<string, string>;
    legacy?: { target: string; id: string }[];
    state?: GwsState;
  } = {},
): Row[] {
  const groups = buildSidebar(
    targets,
    opts.states ?? {},
    lists,
    focus,
    opts.colors ?? {},
  );
  const state =
    opts.state ??
    reconcile(EMPTY_GWS, {
      lists: Object.fromEntries(
        Object.entries(lists).map(([t, l]) => [
          t,
          l.map((w) => ({ id: w.id, title: band(w, false).title })),
        ]),
      ),
      legacyOrder: opts.legacy,
    }).state;
  const group = (t: string) => groups.find((g) => g.target === t)!;
  return gwsRows(state, {
    groups,
    workspaces: lists,
    focus,
    pageNameOf: (t) => t.title,
    browser: new Map(),
    views: {},
    labelOf: machineLabel,
    colorOf: (t) => group(t).color,
    healthOf: (t) => group(t).health,
    appTitleOf: () => "",
  });
}

describe("band", () => {
  it("git のワークスペースは名前とブランチ", () => {
    const b = band(
      ws({ id: "a", root: "/src/shijimi-editor", branch: "main" }),
      false,
    );
    expect(b.title).toBe("shijimi-editor");
    expect(b.detail).toBe("main");
    expect(b.path).toBe(false);
    expect(b.root).toBe("/src/shijimi-editor");
  });

  it("2 行目は「ブランチ (short sha)」。detached HEAD なら「(sha)」、sha が読めなければブランチだけ", () => {
    const b = band(
      ws({ id: "a", root: "/src/x", branch: "main", sha: "9e11274" }),
      false,
    );
    expect(b.detail).toBe("main (9e11274)");
    expect(b.dir).toBe("");
    expect(b.branch).toBe("main");
    expect(b.sha).toBe("9e11274");
    expect(
      band(ws({ id: "d", root: "/src/x", sha: "9e11274" }), false).detail,
    ).toBe("(9e11274)");
    expect(
      band(ws({ id: "u", root: "/src/x", branch: "main" }), false).detail,
    ).toBe("main");
    expect(band(ws({ id: "e", root: "/src/x" }), false).detail).toBe("");
  });

  it("名前を変えた帯は、2 行目の先頭にディレクトリ名を足す。変えていない帯は足さない", () => {
    const l = band(
      ws({
        id: "a",
        root: "/src/shijimi-editor",
        branch: "main",
        sha: "9e11274",
        label: "エディタ",
      }),
      false,
    );
    expect(l.title).toBe("エディタ");
    expect(l.dir).toBe("shijimi-editor");
    expect(l.detail).toBe("shijimi-editor · main (9e11274)");
    const d = band(
      ws({ id: "b", root: "/src/x", sha: "9e11274", label: "名前" }),
      false,
    );
    expect(d.detail).toBe("x · (9e11274)");
    const n = band(
      ws({
        id: "c",
        root: "/src/x",
        kind: "cwd",
        sha: "9e11274",
        label: "名前",
      }),
      false,
    );
    expect(n.detail).toBe("x · git なし");
    expect(n.sha).toBe("");
    const plain = band(
      ws({ id: "p", root: "/src/x", branch: "main", sha: "9e11274" }),
      false,
      2,
    );
    expect(plain.dir).toBe("");
    expect(plain.detail).toBe("main (9e11274) #2");
    expect(band(ws({ id: "u", label: "メモ" }), false).dir).toBe("");
  });

  it("目印が無いワークスペースはルートのパスと「git なし」", () => {
    const b = band(
      ws({ id: "n", root: "/etc/nginx", kind: "cwd", name: "nginx" }),
      true,
    );
    expect(b.title).toBe("/etc/nginx");
    expect(b.path).toBe(true);
    expect(b.detail).toBe("git なし");
    expect(b.focused).toBe(true);
  });

  it("display があれば、パスの帯はそれを出す（root は絶対パスのまま）", () => {
    const b = band(
      ws({
        id: "h",
        root: "/Users/me/x",
        kind: "cwd",
        display: "~/x",
      }),
      false,
    );
    expect(b.title).toBe("~/x");
    expect(b.root).toBe("/Users/me/x");
  });

  it("つけた名前（label）があれば、自動の名前の代わりに出す。ブランチと「git なし」はそのまま、2 つ目の番号は付けない", () => {
    const g = band(
      ws({ id: "a", root: "/src/x", branch: "main", label: "作業用" }),
      false,
      2,
    );
    expect(g.title).toBe("作業用");
    expect(g.label).toBe("作業用");
    expect(g.autoTitle).toBe("x");
    expect(g.path).toBe(false);
    expect(g.detail).toBe("x · main");
    const n = band(
      ws({ id: "n", root: "/etc/nginx", kind: "cwd", label: "設定" }),
      false,
    );
    expect(n.title).toBe("設定");
    expect(n.path).toBe(false);
    expect(n.detail).toBe("nginx · git なし");
    expect(n.autoTitle).toBe("/etc/nginx");
  });

  it("フォルダ未定でも、つけた名前を出す。名前が無ければ label は空で、autoTitle が title と同じ", () => {
    const u = band(ws({ id: "u", label: "メモ" }), false);
    expect(u.title).toBe("メモ");
    expect(u.unset).toBe(false);
    expect(u.autoTitle).toBe(unsetTitle());
    const a = band(ws({ id: "a", root: "/src/x" }), false);
    expect(a.label).toBe("");
    expect(a.autoTitle).toBe(a.title);
  });

  it("フォルダ未定のワークスペースは「（フォルダ未定）」", () => {
    const b = band(ws({ id: "u" }), false);
    expect(b.title).toBe(unsetTitle());
    expect(b.unset).toBe(true);
    expect(b.path).toBe(false);
    expect(b.detail).toBe("");
    expect(b.root).toBe("");
  });

  it("同じフォルダの 2 つ目からは番号を付けて見分ける", () => {
    const g = buildSidebar(
      ["a"],
      {},
      {
        a: [
          ws({ id: "1", root: "/src/app", branch: "main" }),
          ws({ id: "2", root: "/src/app", branch: "main" }),
          ws({ id: "3" }),
          ws({ id: "4", root: "/src/app", branch: "main" }),
        ],
      },
      null,
    )[0];
    expect(g.bands.map((b) => [b.title, b.detail])).toStrictEqual([
      ["app", "main"],
      ["app", "main #2"],
      [unsetTitle(), ""],
      ["app", "main #3"],
    ]);
  });

  it("名前をつけたワークスペースは、同じフォルダの番号を数えない", () => {
    const g = buildSidebar(
      ["a"],
      {},
      {
        a: [
          ws({ id: "1", root: "/src/app", branch: "main", label: "作業用" }),
          ws({ id: "2", root: "/src/app", branch: "main" }),
        ],
      },
      null,
    )[0];
    expect(g.bands.map((b) => [b.title, b.detail])).toStrictEqual([
      ["作業用", "app · main"],
      ["app", "main"],
    ]);
  });

  it("ブランチが無ければ右は空", () => {
    const b = band(ws({ id: "s", root: "/x/notes", kind: "shijimi" }), false);
    expect(b.detail).toBe("");
  });
});

describe("health", () => {
  it("状態を 3 つに分ける", () => {
    expect(health({ kind: "connected", hello: {} as never })).toBe("up");
    expect(
      health({ kind: "reconnecting", attempt: 1, max: 3, reason: "" }),
    ).toBe("pending");
    expect(health({ kind: "failed", message: "x" })).toBe("down");
    expect(health(undefined)).toBe("down");
  });
});

describe("buildSidebar", () => {
  it("つなぎ先の順に見出しを並べ、帯は作った順、フォーカス中の帯に印を付ける", () => {
    const groups = buildSidebar(
      [LOCAL, "dev-vm"],
      { "dev-vm": { kind: "connected", hello: {} as never } },
      {
        "dev-vm": [
          ws({ id: "p", root: "/src/platform" }),
          ws({ id: "s", root: "/src/app" }),
        ],
      },
      { target: "dev-vm", id: "p" },
    );
    expect(groups.map((g) => [g.label, g.health])).toStrictEqual([
      ["ローカル", "down"],
      ["dev-vm", "up"],
    ]);
    expect(groups[0].bands).toStrictEqual([]);
    expect(groups[1].bands.map((b) => [b.id, b.focused])).toStrictEqual([
      ["p", true],
      ["s", false],
    ]);
  });

  it("マシンの色を付ける。決まっていなければ候補の最初の色", () => {
    const groups = buildSidebar(["a", "b"], {}, {}, null, { b: "#e5b567" });
    expect(groups.map((g) => g.color)).toStrictEqual([
      MACHINE_COLORS[0],
      "#e5b567",
    ]);
  });

  it("同じ id でも別のマシンの帯には印を付けない", () => {
    const groups = buildSidebar(
      ["a", "b"],
      {},
      { a: [ws({ id: "x", root: "/x" })], b: [ws({ id: "x", root: "/x" })] },
      { target: "b", id: "x" },
    );
    expect(groups[0].bands[0].focused).toBe(false);
    expect(groups[1].bands[0].focused).toBe(true);
  });
});

describe("gwsOfServeFocus（今いるワークスペースが無いときに入る先）", () => {
  const state: GwsState = {
    list: [
      {
        id: "g1",
        name: "",
        num: 1,
        tabs: [{ kind: "term", target: "a", ws: "x", title: "" }],
      },
      {
        id: "g2",
        name: "",
        num: 2,
        tabs: [{ kind: "term", target: "b", ws: "y", title: "" }],
      },
      { id: "g3", name: "", num: 3, tabs: [] },
    ],
  };

  it("kisui serve のフォーカスのターミナルのタブを持つワークスペースと、そのタブ（マシンの順で最初のもの）", () => {
    expect(gwsOfServeFocus(state, { a: null, b: "y" })).toStrictEqual({
      gws: state.list[1],
      term: { target: "b", ws: "y" },
    });
    expect(gwsOfServeFocus(state, { a: "x", b: "y" })?.gws.id).toBe("g1");
  });

  it("どのワークスペースにも入っていない・フォーカスが無ければ undefined", () => {
    expect(gwsOfServeFocus(state, { a: "gone", b: null })).toBeUndefined();
    expect(gwsOfServeFocus(state, {})).toBeUndefined();
  });
});

describe("gwsWithoutServeFocus（kisui serve のフォーカスがどこにも無いときに入る先）", () => {
  const up: SessionState = { kind: "connected", hello: {} as never };
  const lists = {
    a: [ws({ id: "a1", root: "/a" })],
    b: [ws({ id: "b1", root: "/b" })],
  };

  it("フォーカスが無いマシンだけなら、並びで最初の行と、そのタブに入る", () => {
    const rows = rowsOf(["a", "b"], lists, null, { states: { a: up, b: up } });
    expect(
      gwsWithoutServeFocus(
        rows,
        [
          { health: "up", focusKnown: true },
          { health: "up", focusKnown: true },
        ],
        true,
      ),
    ).toStrictEqual({ gws: rows[0].gws, term: { target: "a", ws: "a1" } });
  });

  it("いくつかのマシンのタブがあり、最後に使ったタブのマシンがつながっていなければ、つながっているマシンのタブを渡す", () => {
    const state: GwsState = {
      list: [
        {
          id: "g1",
          name: "",
          num: 1,
          term: { target: "a", ws: "a1" },
          tabs: [
            { kind: "term", target: "a", ws: "a1", title: "" },
            { kind: "term", target: "b", ws: "b1", title: "" },
          ],
        },
      ],
    };
    const rows = rowsOf(["a", "b"], lists, null, {
      state,
      states: { b: up },
    });
    expect(
      gwsWithoutServeFocus(
        rows,
        [
          { health: "down", focusKnown: false },
          { health: "up", focusKnown: true },
        ],
        true,
      ),
    ).toStrictEqual({ gws: "g1", term: { target: "b", ws: "b1" } });
  });

  it("つながる途中のマシンや、フォーカスを尋ね終えていないマシンがあるうちは待つ。失敗・切断したマシンは待たない", () => {
    const rows = rowsOf(["a", "b"], lists, null, { states: { a: up } });
    expect(
      gwsWithoutServeFocus(
        rows,
        [
          { health: "up", focusKnown: true },
          { health: "pending", focusKnown: false },
        ],
        true,
      ),
    ).toBe("wait");
    expect(
      gwsWithoutServeFocus(
        rows,
        [
          { health: "up", focusKnown: false },
          { health: "down", focusKnown: false },
        ],
        true,
      ),
    ).toBe("wait");
    expect(
      gwsWithoutServeFocus(
        rows,
        [
          { health: "up", focusKnown: true },
          { health: "down", focusKnown: false },
        ],
        true,
      ),
    ).toStrictEqual({ gws: rows[0].gws, term: { target: "a", ws: "a1" } });
  });

  it("マシン以外に待つものがあるうち（つなぎを始め終えていない・ブラウザのタブを読み終えていない）は待つ", () => {
    const rows = rowsOf(["a"], { a: lists.a }, null, { states: { a: up } });
    expect(
      gwsWithoutServeFocus(rows, [{ health: "up", focusKnown: true }], false),
    ).toBe("wait");
  });

  it("つながっている行が無ければ undefined", () => {
    const rows = rowsOf(["a"], { a: lists.a }, null, {});
    expect(
      gwsWithoutServeFocus(rows, [{ health: "down", focusKnown: false }], true),
    ).toBeUndefined();
  });
});

describe("gwsRows", () => {
  const lists = {
    a: [ws({ id: "a1", root: "/a1" }), ws({ id: "a2", root: "/a2" })],
    b: [ws({ id: "b1", root: "/b1" }), ws({ id: "b2", root: "/b2" })],
  };
  const up = { b: { kind: "connected", hello: {} as never } } as const;
  const ids = (rows: { band: { id: string } }[]) => rows.map((r) => r.band.id);

  it("GUI のワークスペースの順に 1 列にする。マシンの名前・色・状態を添え、名前の無いものは ws1・ws2…", () => {
    const rows = rowsOf(["a", "b"], lists, null, {
      states: up,
      colors: { b: "#e5b567" },
    });
    expect(ids(rows)).toStrictEqual(["a1", "a2", "b1", "b2"]);
    expect(rows.map((r) => [r.target, r.machine, r.health])).toStrictEqual([
      ["a", "a", "down"],
      ["a", "a", "down"],
      ["b", "b", "up"],
      ["b", "b", "up"],
    ]);
    expect(rows[2].color).toBe("#e5b567");
    expect(rows.map((r) => r.band.title)).toStrictEqual([
      "ws1",
      "ws2",
      "ws3",
      "ws4",
    ]);
    expect(rows[0].band.label).toBe("");
    expect(rows[0].band.autoTitle).toBe("ws1");
    // タブが 1 つのワークスペースも、タブの行を 1 つ出す。最後のタブにも ✕ を出す（閉じると、ワークスペースも閉じる）
    expect(rows[0].tabs.items.map((i) => [i.kind, i.closable])).toStrictEqual([
      ["term", true],
    ]);
  });

  it("ターミナルのタブの行：フォルダの行も git の行も出さず（#550）、マシンとフォルダはツールチップで見られる。ターミナルのタブが 2 つ以上なら ✕ を出す", () => {
    const l = {
      a: [
        ws({
          id: "a1",
          root: "/home/u/src/x",
          display: "~/src/x",
          branch: "main",
          sha: "9e11274",
        }),
        ws({ id: "a2", root: "/tmp/y", display: "/tmp/y", kind: "cwd" }),
      ],
    };
    const state: GwsState = {
      list: [
        {
          id: "g1",
          name: "",
          num: 1,
          tabs: [
            { kind: "term", target: "a", ws: "a1", title: "x" },
            { kind: "term", target: "a", ws: "a2", title: "y" },
          ],
        },
      ],
    };
    const [r] = rowsOf(["a"], l, null, {
      state,
      states: { a: { kind: "connected", hello: {} as never } },
      colors: { a: "#123456" },
    });
    expect(r.tabs.items.map((i) => [i.path, i.tip, i.closable])).toStrictEqual([
      ["", "a：/home/u/src/x", true],
      ["", "a：/tmp/y", true],
    ]);
    expect(r.tabs.items[0].machine).toStrictEqual({
      name: "a",
      color: "#123456",
      health: "up",
    });
    expect(r.tabs.items[0].term).toStrictEqual({ target: "a", ws: "a1" });
  });

  it("前の並び順の記録（#88）があれば、新しく作るワークスペースをその順に並べる", () => {
    const rows = rowsOf(["a", "b"], lists, null, {
      legacy: [
        { target: "b", id: "b2" },
        { target: "a", id: "a1" },
        { target: "gone", id: "x" },
      ],
    });
    expect(ids(rows)).toStrictEqual(["b2", "a1", "a2", "b1"]);
  });

  it("名前を付けたワークスペースは、その名前を帯に出し、フォルダ名を 2 行目に出す", () => {
    let state = reconcile(EMPTY_GWS, {
      lists: { a: [{ id: "a1", title: "a1" }] },
    }).state;
    state = { list: [{ ...state.list[0], name: "調査" }] };
    const [r] = rowsOf(["a"], { a: [lists.a[0]] }, null, { state });
    expect(r.band.title).toBe("調査");
    expect(r.band.label).toBe("調査");
    expect(r.band.dir).toBe("a1");
  });

  it("ターミナルのタブとブラウザのタブを、開いた順の 1 つの並びにして出す。切れているマシンのタブは薄く出す。ブラウザのタブは favicon も出す", () => {
    const state: GwsState = {
      list: [
        {
          id: "g1",
          name: "",
          num: 1,
          tabs: [
            { kind: "term", target: "a", ws: "a1", title: "a1" },
            { kind: "browser", id: "t1", name: "メモ" },
            { kind: "term", target: "b", ws: "b9", title: "古い名前" },
            { kind: "browser", id: "gone" },
          ],
        },
      ],
    };
    const groups = buildSidebar(["a", "b"], up, { a: [lists.a[0]] }, null);
    const [r] = gwsRows(state, {
      groups,
      workspaces: { a: [lists.a[0]] },
      focus: { target: "a", id: "a1" },
      pageNameOf: (t) => t.title,
      browser: new Map([
        [
          "t1",
          {
            id: "t1",
            target: "a",
            workspace: "a1",
            url: "https://x.example/p",
            title: "題",
            favicon: "data:image/png;base64,AAAA",
          },
        ],
      ]),
      views: { g1: "t1" },
      labelOf: machineLabel,
      colorOf: () => "#000",
      healthOf: (t) => groups.find((g) => g.target === t)!.health,
      appTitleOf: () => "",
    });
    expect(r.band.focused).toBe(true);
    expect(
      r.tabs.items.map((i) => [i.kind, i.title, i.path, i.health, i.favicon]),
    ).toStrictEqual([
      ["term", "a1", "", "down", undefined],
      [
        "browser",
        "メモ",
        "https://x.example/p",
        undefined,
        "data:image/png;base64,AAAA",
      ],
      ["term", "古い名前", "", "up", undefined],
    ]);
    expect(r.tabs.shown).toBe(JSON.stringify(["b", "t1"]));
    expect(r.tabs.focused).toBe(true);
  });

  it("ターミナルのタブが無いワークスペース（ブラウザのタブだけ）は、マシンの名前を出さずに行にする。出すブラウザのタブが 1 つも無ければ行を出さない（#257）", () => {
    const state: GwsState = {
      list: [
        {
          id: "g1",
          name: "調べもの",
          num: 1,
          tabs: [
            { kind: "browser", id: "t1" },
            { kind: "browser", id: "t2" },
          ],
        },
        { id: "g2", name: "", num: 2, tabs: [{ kind: "browser", id: "gone" }] },
      ],
    };
    const groups = buildSidebar(["a"], up, { a: [lists.a[0]] }, null);
    const tab = (id: string) => ({
      id,
      target: "a",
      workspace: "",
      url: `https://${id}.example/`,
      title: "",
    });
    const rows = gwsRows(state, {
      groups,
      workspaces: { a: [lists.a[0]] },
      focus: { target: "a", id: "a1" },
      current: "g1",
      pageNameOf: (t) => t.title,
      browser: new Map([
        ["t1", tab("t1")],
        ["t2", tab("t2")],
      ]),
      views: { g1: "t2" },
      labelOf: machineLabel,
      colorOf: () => "#000",
      healthOf: () => "up",
      appTitleOf: () => "",
    });
    expect(rows.length).toBe(1);
    const [r] = rows;
    expect(r.gws).toBe("g1");
    expect(r.target).toBe("");
    expect(r.machine).toBe("");
    expect(r.band.title).toBe("調べもの");
    expect(r.band.focused).toBe(true);
    expect(r.tabs.items.map((i) => [i.kind, i.closable])).toStrictEqual([
      ["browser", true],
      ["browser", true],
    ]);
    expect(r.tabs.shown).toBe(JSON.stringify(["b", "t2"]));
    // 出しているタブが決まっていなければ、最初のタブ
    const [r2] = gwsRows(state, {
      groups,
      workspaces: {},
      focus: null,
      pageNameOf: (t) => t.title,
      browser: new Map([["t1", tab("t1")]]),
      views: {},
      labelOf: machineLabel,
      colorOf: () => "#000",
      healthOf: () => "up",
      appTitleOf: () => "",
    });
    expect(r2.tabs.shown).toBe(JSON.stringify(["b", "t1"]));
    expect(r2.band.focused).toBe(false);
  });

  it("種類の違う Pane を並べた Tab は、1 行にまとめる。どの中身を出していても、その行が出しているタブになる（#753）", () => {
    const term = { kind: "term", target: "a", ws: "a1", title: "" } as const;
    const state: GwsState = {
      list: [
        {
          id: "g1",
          name: "",
          num: 1,
          tabs: [term, { kind: "browser", id: "t1" }],
          mixed: [
            {
              id: "m1",
              tree: {
                dir: "right",
                ratio: 0.5,
                a: { pane: paneKey("a", "a1", "x") },
                b: { pane: browserKey("t1") },
              },
            },
          ],
          term: { target: "a", ws: "a1" },
        },
      ],
    };
    const at = (view: string | undefined, name?: string) => {
      const s = name ? renameMixed(state, "m1", name) : state;
      const [r] = gwsRows(s, {
        groups: buildSidebar(["a"], up, { a: [lists.a[0]] }, null),
        workspaces: { a: [lists.a[0]] },
        focus: { target: "a", id: "a1" },
        pageNameOf: (t) => t.title,
        browser: new Map([
          [
            "t1",
            {
              id: "t1",
              target: "a",
              workspace: "a1",
              url: "https://x.example/",
              title: "題",
            },
          ],
        ]),
        views: view ? { g1: view } : {},
        labelOf: machineLabel,
        colorOf: () => "#000",
        healthOf: () => "up",
        appTitleOf: () => "",
      });
      return r.tabs;
    };
    const t = at("t1");
    expect(
      t.items.map((i) => [
        i.key,
        i.title,
        i.split,
        i.members?.map((m) => m.kind),
      ]),
    ).toStrictEqual([[termKey("a", "a1"), "a1", true, ["term", "browser"]]]);
    // 行に出さない名前も、ツールチップで見られる
    expect(t.items[0].tip).toBe("a1: a：/a1\n題: https://x.example/");
    expect(t.shown).toBe(termKey("a", "a1"));
    expect(t.active).toBe(browserKey("t1"));
    expect(at(undefined).active).toBe(termKey("a", "a1"));
    expect(at("t1", "作業").items[0].title).toBe("作業");
  });

  it("ターミナルのタブは、Pane を 2 つ以上並べていれば split が付く。ターミナルの場所に出す App は数えない", () => {
    const extra = (id: string, over?: string) => ({
      id,
      kind: "app" as const,
      path: "/a1",
      mime: "",
      size: 0,
      ...(over ? { over } : {}),
    });
    const splitOf = (w: Partial<Workspace>) =>
      rowsOf(["a"], { a: [ws({ id: "a1", root: "/a1", ...w })] }, null)[0].tabs
        .items[0].split;
    expect(splitOf({ terms: ["p1"] })).toBeUndefined();
    expect(
      splitOf({ terms: ["p1"], extras: [extra("x1", "p1")] }),
    ).toBeUndefined();
    expect(splitOf({ terms: ["p1", "p2"] })).toBe(true);
    expect(splitOf({ terms: ["p1"], extras: [extra("x1")] })).toBe(true);
  });

  it("タブが 1 つも無い空のワークスペースも、名前だけの行にする（#307）。内蔵ブラウザを使っていなくても出す", () => {
    const state: GwsState = {
      list: [
        { id: "g1", name: "", num: 1, tabs: [] },
        { id: "g2", name: "あとで", num: 2, tabs: [] },
      ],
    };
    const groups = buildSidebar(["a"], up, { a: [lists.a[0]] }, null);
    const rows = gwsRows(state, {
      groups,
      workspaces: { a: [lists.a[0]] },
      focus: { target: "a", id: "a1" },
      current: "g2",
      pageNameOf: (t) => t.title,
      browser: new Map(),
      views: { g2: "gone" },
      labelOf: machineLabel,
      colorOf: () => "#000",
      healthOf: () => "up",
      appTitleOf: () => "",
    });
    expect(
      rows.map((r) => [r.gws, r.target, r.band.id, r.band.title]),
    ).toStrictEqual([
      ["g1", "", "g1", "ws1"],
      ["g2", "", "g2", "あとで"],
    ]);
    expect(rows.every(isTermless)).toBeTruthy();
    const r = rows[1];
    expect(r.band.focused).toBe(true);
    expect(r.tabs.items).toStrictEqual([]);
    expect(r.tabs.shown).toBe("");
    expect(r.tabs.focused).toBe(true);
  });

  it("今出しているターミナルのタブが切れているマシンのものなら、最後に分かった名前で薄く出す", () => {
    const state: GwsState = {
      list: [
        {
          id: "g1",
          name: "",
          num: 1,
          tabs: [{ kind: "term", target: "a", ws: "a1", title: "前の名前" }],
        },
      ],
    };
    const [r] = rowsOf(["a"], {}, null, { state });
    expect(r.health).toBe("down");
    expect(r.band.title).toBe("ws1");
    expect(r.band.dir).toBe("前の名前");
    expect(r.band.id).toBe("a1");
  });
});

describe("focusedRow", () => {
  const lists = {
    a: [ws({ id: "a1", root: "/a1" }), ws({ id: "a2", root: "/a2" })],
    b: [
      ws({ id: "b1", root: "/b1" }),
      ws({ id: "b2", root: "/b2" }),
      ws({ id: "b3", root: "/b3" }),
    ],
  };
  const rows = (focus: { target: string; id: string } | null) =>
    rowsOf(["a", "b"], lists, focus);

  it("フォーカスしている行と、並びの何番目か（1 から）・全部でいくつかを返す", () => {
    const f = focusedRow(rows({ target: "b", id: "b1" }));
    expect(f?.row.band.id).toBe("b1");
    expect(f?.index).toBe(3);
    expect(f?.total).toBe(5);
  });

  it("最後の行は、最後の番号", () => {
    const f = focusedRow(rows({ target: "b", id: "b3" }));
    expect(f?.index).toBe(5);
    expect(f?.total).toBe(5);
  });

  it("フォーカスが無ければ null", () => {
    expect(focusedRow(rows(null))).toBeNull();
    expect(focusedRow([])).toBeNull();
  });
});

describe("buildSidebar の見出し", () => {
  it("labelOf で名前を差し替え、「ローカル」だけ外せない", () => {
    const groups = buildSidebar([LOCAL, "dev"], {}, {}, null, {}, (t) =>
      t === "dev" ? "開発" : "ローカル",
    );
    expect(groups.map((g) => [g.label, g.removable])).toStrictEqual([
      ["ローカル", false],
      ["開発", true],
    ]);
  });
});

describe("buildSidebar の fixed", () => {
  it("fixedOf が true のマシンだけ fixed になる（省くと全部 false）", () => {
    const g = buildSidebar(
      [LOCAL, "dev"],
      {},
      {},
      null,
      {},
      undefined,
      (t) => t === "dev",
    );
    expect(g.map((x) => x.fixed)).toStrictEqual([false, true]);
    expect(
      buildSidebar([LOCAL, "dev"], {}, {}, null).map((x) => x.fixed),
    ).toStrictEqual([false, false]);
  });
});

describe("stepRow（キーで移る）", () => {
  const rows = ["a", "c", "b", "d"].map((gws) => ({ gws }));

  it("1 列の並びで、下へ・上へ（ターミナルのタブの有無やマシンによらず、並びのとおり）", () => {
    expect(stepRow(rows, "a", "next")).toBe("c");
    expect(stepRow(rows, "c", "prev")).toBe("a");
    const many = Array.from({ length: 12 }, (_, i) => ({ gws: `g${i}` }));
    expect(stepRow(many, "g9", "next")).toBe("g10");
  });

  it("返事を待つあいだに続けて押しても、向かっている先を起点にして進む", () => {
    let from = "a";
    const seen: string[] = [];
    for (let n = 0; n < 3; n++) {
      const next = stepRow(rows, from, "next");
      assert(next);
      from = next;
      seen.push(next);
    }
    expect(seen).toStrictEqual(["c", "b", "d"]);
  });

  it("端で反対の端へ回る。1 つだけなら自分に戻る", () => {
    expect(stepRow(rows, "d", "next")).toBe("a");
    expect(stepRow(rows, "a", "prev")).toBe("d");
    expect(stepRow([{ gws: "x" }], "x", "next")).toBe("x");
  });

  it("今のワークスペースが無ければ次は先頭・前は末尾。並びに無ければ同じ。1 つも無ければ null", () => {
    expect(stepRow(rows, null, "next")).toBe("a");
    expect(stepRow(rows, null, "prev")).toBe("d");
    expect(stepRow(rows, "gone", "next")).toBe("a");
    expect(stepRow([], null, "next")).toBeNull();
  });
});

describe("tabToReveal（#284）", () => {
  const snap = (gws: string, keys: string[], shown: string) => ({
    gws,
    keys,
    shown,
  });
  it("初めて描いたとき・別のワークスペースに移ったとき・空から一度に埋まったときは、出しているタブ", () => {
    expect(tabToReveal(undefined, snap("a", ["x", "y"], "y"))).toBe("y");
    expect(tabToReveal(snap("a", ["x"], "x"), snap("b", ["p", "q"], "q"))).toBe(
      "q",
    );
    expect(
      tabToReveal(snap("a", [], ""), snap("a", ["x", "y", "z"], "x")),
    ).toBe("x");
  });
  it("出しているタブが替わったら、出しているタブ（足したタブより先）", () => {
    expect(
      tabToReveal(snap("a", ["x", "y"], "x"), snap("a", ["x", "y", "z"], "z")),
    ).toBe("z");
    expect(
      tabToReveal(snap("a", ["x", "y"], "x"), snap("a", ["x", "y"], "y")),
    ).toBe("y");
  });
  it("出しているタブが同じでタブが増えたら、増えた最後のタブ", () => {
    expect(
      tabToReveal(snap("a", ["x"], "x"), snap("a", ["x", "y", "z"], "x")),
    ).toBe("z");
  });
  it("減った・並べ替えただけなら、スクロールしない", () => {
    expect(
      tabToReveal(snap("a", ["x", "y"], "x"), snap("a", ["x"], "x")),
    ).toBeUndefined();
    expect(
      tabToReveal(snap("a", ["x", "y"], "x"), snap("a", ["y", "x"], "x")),
    ).toBeUndefined();
  });
});

describe("rowNear（行に出なくなった・閉じたワークスペースから移る先）", () => {
  const list = ["g1", "g2", "g3", "g4"].map((id) => ({ id }));

  it("並びで後ろの行、無ければ前の行。自分の行は選ばない", () => {
    const rows = [{ gws: "g1" }, { gws: "g3" }, { gws: "g4" }];
    // g2 は行に出ていない（隠れた）
    expect(rowNear(list, rows, "g2")?.gws).toBe("g3");
    expect(rowNear(list, rows, "g4")?.gws).toBe("g3");
    expect(rowNear(list, [{ gws: "g1" }, { gws: "g2" }], "g4")?.gws).toBe("g2");
  });

  it("ほかに行が無ければ undefined", () => {
    expect(rowNear(list, [{ gws: "g2" }], "g2")).toBeUndefined();
    expect(rowNear(list, [], "g2")).toBeUndefined();
  });
});

describe("DB のタブの行（#347）", () => {
  const lists = { a: [ws({ id: "a1", root: "/a1" })] };
  const db = (id: string, name?: string) =>
    ({
      kind: "db",
      id,
      target: "b",
      connection: "prod",
      ...(name ? { name } : {}),
    }) as const;
  function rows(views: Record<string, string>, name?: string): Row[] {
    let s = addWorkspace(EMPTY_GWS, "a", "a1", "a1", "g1");
    s = addPage(s, "g1", db("d1", name));
    s = addEmptyWorkspace(s, "", "g2");
    s = addPage(s, "g2", db("d2"));
    const groups = buildSidebar(["a", "b"], {}, lists, null, {});
    return gwsRows(s, {
      groups,
      workspaces: lists,
      focus: null,
      pageNameOf: (t) => t.title,
      browser: new Map(),
      views,
      labelOf: (t) => `M-${t}`,
      colorOf: (t) => `#${t}`,
      healthOf: (t) => (t === "b" ? "up" : "down"),
      appTitleOf: (key) => (key === dbKey("d1") ? "prod" : ""),
    });
  }

  it("名前は App が知らせた名前（付けた名前があればそれで、2 行目に App の名前）。マシンは接続を書いたマシン", () => {
    const item = rows({})[0].tabs.items[1];
    expect(item.kind).toBe("db");
    expect(item.key).toBe(dbKey("d1"));
    expect(item.title).toBe("prod");
    expect(item.path).toBe("");
    expect(item.machine).toStrictEqual({
      name: "M-b",
      color: "#b",
      health: "up",
    });
    expect(item.tip).toBe("M-b の prod");
    const named = rows({}, "main")[0].tabs.items[1];
    expect([named.title, named.path]).toStrictEqual(["main", "prod"]);
  });

  it("出しているタブ：views が DB のタブならそれ。ターミナルのタブが無いワークスペースは DB のタブ", () => {
    const r = rows({ g1: "d1" });
    expect(r[0].tabs.shown).toBe(dbKey("d1"));
    expect(r[1].tabs.shown).toBe(dbKey("d2"));
    const t = rows({})[0];
    expect(t.tabs.shown).toBe(termKey("a", "a1"));
  });
});
