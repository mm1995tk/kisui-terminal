// 見本（案を決めるためのもの）：リサイズを関心ごとに分ける。
// 1. タブのリサイズモード（Terminal tab の Dialog の r・Cmd+R）：そのタブのペインどうしの境目だけ。ペインが 1 つなら r を出さない。
// 2. Sidebar resize（リーダーに足す）：サイドバーの幅（h l）と、タブの段とその下の欄の境目（j k）。
// 3. ファイルツリーと CHANGES の境目：その欄にフォーカスがあるときのエリアキー（S）。
// どれも、入っている間は Resize mode の帯（動かす境目と今効くキー）を出す。
// 画面を押して（クリックしてフォーカスを渡して）から、帯に出ているキーを押すと境目が動く。
import { createSignal, For, Show, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import { isComposingKey } from "../../features/commands/ime.ts";
import { KeyHints, type KeyHint } from "../components/KeyHints.tsx";
import "./layout.css";

type Mode = "tab" | "sidebar" | "area";

const TABS = ["coneko-term", "~/workspaces", "shijimi-editor"];
const FILES = ["cmd/", "core/", "docs/", "ui/", "go.mod", "README.md"];
const CHANGES = ["M core/server.go", "M ui/gui/src/index.tsx"];
const ACCENT = "var(--gh-accent-text)";

function Mock(props: {
  mode: Mode;
  panes: 1 | 2;
  title: string;
  note: string;
}): JSX.Element {
  const [on, setOn] = createSignal(true);
  const [side, setSide] = createSignal(220);
  const [tabsH, setTabsH] = createSignal(96);
  const [changesH, setChangesH] = createSignal(90);
  const [split, setSplit] = createSignal(50);

  function key(e: KeyboardEvent) {
    if (isComposingKey(e)) return;
    if (!on()) {
      setOn(true);
      return;
    }
    e.preventDefault();
    if (e.key === "Escape" || e.key === "q" || e.key === "Enter") {
      setOn(false);
      return;
    }
    const x = e.key === "h" ? -1 : e.key === "l" ? 1 : 0;
    const y = e.key === "k" ? -1 : e.key === "j" ? 1 : 0;
    if (props.mode === "tab") {
      if (e.key === "=") setSplit(50);
      else if (x) setSplit((s) => clamp(s + x * 4, 20, 80));
    } else if (props.mode === "sidebar") {
      if (e.key === "=") {
        setSide(220);
        setTabsH(96);
      } else if (x) setSide((w) => clamp(w + x * 20, 160, 360));
      else if (y) setTabsH((h) => clamp(h + y * 16, 48, 200));
    } else {
      if (e.key === "=") setChangesH(90);
      else if (y) setChangesH((h) => clamp(h - y * 16, 40, 200));
    }
  }

  const lit = (m: Mode) => on() && props.mode === m;
  const bar = (): { title: string; what: string; hints: KeyHint[] } => {
    const exit = { keys: ["Esc"], label: "exit" };
    const reset = { keys: ["="], label: "reset" };
    if (props.mode === "tab")
      return {
        title: "Resize mode",
        what: "このタブのペインどうしの境目",
        hints: [{ keys: ["h", "j", "k", "l"], label: "move" }, reset, exit],
      };
    if (props.mode === "sidebar")
      return {
        title: "Sidebar resize",
        what: "サイドバーの幅とタブの段の境目",
        hints: [
          { keys: ["h", "l"], label: "width" },
          { keys: ["j", "k"], label: "tabs height" },
          reset,
          exit,
        ],
      };
    return {
      title: "Resize",
      what: "ファイルツリーと CHANGES の境目",
      hints: [{ keys: ["j", "k"], label: "move" }, reset, exit],
    };
  };

  return (
    <figure style={{ margin: 0, width: "620px" }}>
      <figcaption
        style={{
          color: "var(--gh-text)",
          "font-size": "13px",
          margin: "0 0 6px",
        }}
      >
        {props.title}
      </figcaption>
      <div
        tabIndex={0}
        onKeyDown={key}
        style={{ outline: "none", height: "400px" }}
      >
        <main
          class="app"
          style={{
            "--sidebar-w": `${side()}px`,
            "--sidebar-w-eff": `${side()}px`,
            height: "100%",
            background: "var(--gh-bg)",
            border: "1px solid var(--gh-border)",
            "font-size": "11px",
          }}
        >
          <div
            style={{
              width: `${side()}px`,
              "flex-shrink": 0,
              display: "flex",
              "flex-direction": "column",
              background: "#010409",
              color: "var(--gh-text)",
              position: "relative",
            }}
          >
            <div style={{ height: `${tabsH()}px`, overflow: "hidden" }}>
              <For each={TABS}>
                {(t, i) => (
                  <div
                    style={{
                      padding: "5px 10px",
                      "border-left":
                        i() === 1
                          ? "2px solid #3fb950"
                          : "2px solid transparent",
                    }}
                  >
                    {t}
                  </div>
                )}
              </For>
            </div>
            <Border lit={lit("sidebar")} dashed />
            <div
              style={{
                flex: 1,
                display: "flex",
                "flex-direction": "column",
                "min-height": 0,
                outline:
                  props.mode === "area" ? `1px solid ${ACCENT}` : undefined,
                "outline-offset": "-1px",
              }}
            >
              <div style={{ flex: 1, overflow: "hidden", padding: "4px 10px" }}>
                <For each={FILES}>
                  {(f, i) => (
                    <div
                      style={{
                        padding: "1px 0",
                        background:
                          props.mode === "area" && i() === 1
                            ? "rgba(56,139,253,.2)"
                            : undefined,
                      }}
                    >
                      {f}
                    </div>
                  )}
                </For>
              </div>
              <Border lit={lit("area")} />
              <div
                style={{
                  height: `${changesH()}px`,
                  overflow: "hidden",
                  padding: "4px 10px",
                }}
              >
                <div style={{ color: "var(--color-text-dim)" }}>CHANGES</div>
                <For each={CHANGES}>{(c) => <div>{c}</div>}</For>
              </div>
            </div>
          </div>
          <div
            class="resizer"
            data-axis="x"
            data-border="sidebar"
            data-lit={lit("sidebar") ? "" : undefined}
          />
          <div
            style={{
              flex: 1,
              display: "flex",
              position: "relative",
              "min-width": 0,
              "border-left": "1px solid var(--gh-border)",
            }}
          >
            <Term flex={props.panes === 2 ? split() : 100} focused />
            <Show when={props.panes === 2}>
              <div
                style={{
                  width: "3px",
                  background: lit("tab") ? ACCENT : "var(--gh-border)",
                }}
              />
              <Term flex={100 - split()} />
            </Show>
            <Show when={on()}>
              <Bar {...bar()} />
            </Show>
          </div>
        </main>
      </div>
      <p
        style={{
          color: "var(--color-text-dim)",
          "font-size": "11px",
          margin: "6px 0 0",
          "white-space": "pre-line",
        }}
      >
        {props.note}
        {on() ? "" : "\n（出ている。何かキーを押すと入り直す）"}
      </p>
    </figure>
  );
}

function clamp(v: number, lo: number, hi: number): number {
  return Math.max(lo, Math.min(hi, v));
}

/** 境目の線。lit の間は色を付けて太くする */
function Border(props: { lit: boolean; dashed?: boolean }): JSX.Element {
  return (
    <div
      style={{
        height: "0",
        "border-top": props.lit
          ? `3px solid ${ACCENT}`
          : `1px ${props.dashed ? "dashed" : "solid"} var(--gh-border)`,
      }}
    />
  );
}

/** Resize mode の帯。動かす境目と、今効くキー */
function Bar(props: { title: string; what: string; hints: KeyHint[] }) {
  return (
    <div
      role="status"
      style={{
        position: "absolute",
        left: "50%",
        bottom: "12px",
        transform: "translateX(-50%)",
        padding: "8px 12px",
        background: "var(--gh-bg-raised, #161b22)",
        border: `1px solid ${ACCENT}`,
        "border-radius": "8px",
        display: "flex",
        "flex-direction": "column",
        gap: "4px",
        "white-space": "nowrap",
        width: "max-content",
        "box-shadow": "0 4px 16px rgba(0,0,0,.4)",
        "z-index": 6,
      }}
    >
      <div style={{ "font-size": "12px", color: "var(--gh-text)" }}>
        <strong>{props.title}</strong>
        <span style={{ color: "var(--color-text-dim)", "margin-left": "8px" }}>
          　{props.what}
        </span>
      </div>
      <KeyHints items={props.hints} />
    </div>
  );
}

function Term(props: { flex: number; focused?: boolean }): JSX.Element {
  return (
    <div
      style={{
        flex: `${props.flex} 1 0`,
        padding: "6px 8px",
        "font-family": "var(--font-mono)",
        "min-width": 0,
      }}
    >
      <div style={{ color: "#d2a8ff" }}>mm1995tk @standard</div>
      <div style={{ color: "#79c0ff" }}>~/workspaces</div>
      <div style={{ color: "var(--gh-text)" }}>
        ❯{" "}
        <span
          style={{
            background: props.focused ? "#58a6ff" : "transparent",
            border: "1px solid #58a6ff",
          }}
        >
          &nbsp;
        </span>
      </div>
    </div>
  );
}

/** Terminal tab の Dialog の Key footer の、タブの行（ペインが 1 つなら resize を出さない） */
function TabFooter(props: { panes: 1 | 2 }): JSX.Element {
  const items: KeyHint[] = [
    { keys: ["z"], label: "zoom" },
    ...(props.panes === 2 ? [{ keys: ["r"], label: "resize" }] : []),
    { keys: ["d"], label: "detach" },
  ];
  return (
    <div
      style={{
        display: "flex",
        gap: "12px",
        "align-items": "baseline",
        padding: "8px 12px",
        border: "1px solid var(--gh-border)",
        "border-radius": "8px",
        background: "var(--gh-bg-raised, #161b22)",
      }}
    >
      <span style={{ color: "var(--color-text-dim)", "font-size": "11px" }}>
        This terminal tab（ペイン {props.panes} つ）
      </span>
      <KeyHints items={items} />
    </div>
  );
}

function OnePane(): JSX.Element {
  return (
    <div style={{ display: "grid", gap: "10px", color: "var(--gh-text)" }}>
      <div style={{ "font-size": "13px" }}>
        1'. ペインが 1 つなら、Terminal tab の Dialog に r を出さない
      </div>
      <TabFooter panes={2} />
      <TabFooter panes={1} />
      <div style={{ color: "var(--color-text-dim)", "font-size": "11px" }}>
        ペインが 1 つのときに Cmd+R を押したら、入らずに右下の Notice
        で「このタブには動かせる境目がありません」と伝える。
      </div>
    </div>
  );
}

const meta = {
  title: "main-window/ResizeMode",
  parameters: { layout: "centered" },
} satisfies Meta;
export default meta;
type Story = StoryObj<typeof meta>;

const tabPanes = () => (
  <Mock
    mode="tab"
    panes={2}
    title="1. タブのリサイズモード（Dialog の r・Cmd+R）"
    note="ペインどうしの境目だけが光って動く。サイドバーには触らない。"
  />
);
const sidebar = () => (
  <Mock
    mode="sidebar"
    panes={1}
    title="2. Sidebar resize（リーダーの B）"
    note="サイドバーの幅（右の縁）と、タブの段とその下の欄の境目が光る。"
  />
);
const treeChanges = () => (
  <Mock
    mode="area"
    panes={1}
    title="3. ファイルツリーか CHANGES にフォーカス（エリアキー S）"
    note="帯の場所はほかと同じ。キーはファイルツリー・CHANGES の ? に載せる。"
  />
);

/** 1. タブのリサイズモード：そのタブのペインどうしの境目だけ */
export const TabPanes: Story = { render: tabPanes };

/** 1'. ペインが 1 つなら、Dialog に r を出さない */
export const TabOnePane: Story = { render: () => <OnePane /> };

/** 2. Sidebar resize（リーダーに足す）：幅は h l、タブの段の境目は j k */
export const SidebarResize: Story = { render: sidebar };

/** 3. ファイルツリーと CHANGES の境目：その欄にフォーカスがあるときのエリアキー */
export const TreeChanges: Story = { render: treeChanges };

/** 並べる */
export const All: Story = {
  render: () => (
    <div
      style={{
        display: "grid",
        "grid-template-columns": "620px 620px",
        gap: "28px 24px",
        "align-items": "start",
      }}
    >
      {tabPanes()}
      <OnePane />
      {sidebar()}
      {treeChanges()}
    </div>
  ),
};
