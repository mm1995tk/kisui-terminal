// サイドバーの中で選ぶ story（workspace_switcher.stories.tsx）の見本の行。アプリでは features/workspaces/rows.ts の gwsRows が作る。
import type { Row, TabItem } from "../../../../features/workspaces/rows.ts";
import type { Health } from "../../../../features/workspaces/machine_bands.ts";

const LOCAL = { name: "Local", color: "#58a6ff" };
const DEVBOX = { name: "devbox", color: "#d2a8ff" };
type Machine = typeof LOCAL;

const item = (
  key: string,
  kind: TabItem["kind"],
  title: string,
  more: Partial<TabItem> = {},
): TabItem => ({
  key,
  kind,
  title,
  path: "",
  tip: "",
  incognito: false,
  closable: true,
  ...more,
});

export const term = (
  key: string,
  title: string,
  m: Machine,
  h: Health = "up",
) => item(key, "term", title, { machine: { ...m, health: h }, health: h });
export const page = (key: string, title: string, url: string) =>
  item(key, "browser", title, { path: url });
export const db = (key: string, title: string, conn: string, m: Machine) =>
  item(key, "db", title, { path: conn, machine: { ...m, health: "up" } });
/** 種類の違う Pane を並べた Tab */
export const mixed = (key: string, title: string, members: TabItem[]) =>
  item(key, members[0]?.kind ?? "term", title, { split: true, members });

/** 空のタブ */
export const emptyTab = (key: string, title: string): TabItem =>
  item(key, "empty", title);

/** ワークスペースの行。フォーカスは、持ち主（story）が決める */
export function row(
  gws: string,
  title: string,
  tabs: TabItem[],
  m: Machine = LOCAL,
  health: Health = "up",
): Row {
  return {
    gws,
    target: m.name,
    machine: m.name,
    color: m.color,
    health,
    band: {
      id: gws,
      title,
      label: "",
      autoTitle: title,
      path: false,
      unset: false,
      detail: "",
      dir: "",
      branch: "main",
      sha: "81c705b",
      note: "",
      num: "",
      root: `~/workspaces/${title}`,
      focused: false,
    },
    tabs: {
      items: tabs,
      shown: tabs[0]?.key ?? "",
      active: tabs[0]?.key ?? "",
      focused: false,
    },
  };
}

/** 見本のワークスペース */
export const sampleRows = (): Row[] => [
  row("g1", "kisui-terminal", [
    term("a1", "claude", LOCAL),
    mixed("a2", "shj", [
      term("a21", "shj", LOCAL),
      page("a22", "Storybook", "http://localhost:6006/"),
    ]),
    term("a3", "go test ./...", DEVBOX),
    page("a4", "Pull requests", "https://github.com/mm1995tk/kisui-terminal"),
  ]),
  row("g2", "shijimi-editor", [
    term("b1", "shj", LOCAL),
    term("b2", "zsh", LOCAL),
  ]),
  row(
    "g3",
    "api-server",
    [
      term("c1", "server", DEVBOX),
      db("c2", "users", "app@devbox:5432", DEVBOX),
      page("c3", "API docs", "http://localhost:8080/docs"),
      term("c4", "logs", DEVBOX),
      term("c5", "claude", DEVBOX),
      term("c6", "zsh", DEVBOX, "down"),
    ],
    DEVBOX,
  ),
  row("g4", "homelab", [term("d1", "nixos-rebuild", DEVBOX)], DEVBOX),
  row("g5", "notes", [page("e1", "Calendar", "https://calendar.google.com/")]),
];
