// ファイルツリーのアイコン（vscode-icons の絵）。アプリと同じ CSS（tree.css）と同じクラス名の並びで、よくあるリポジトリの形を出す。
import { For, type JSX } from "solid-js";
import type { Meta, StoryObj } from "storybook-solidjs-vite";

import { iconFor } from "../../../../features/file-tree/icons.ts";
import { TreeIconView } from "./TreeView.tsx";
import "../sidebar.css";
import "./tree.css";

/** [名前, 深さ, フォルダか, 開いているか] */
const ROWS: [string, number, boolean, boolean][] = [
  [".github", 0, true, false],
  ["app", 0, true, true],
  ["src", 1, true, true],
  ["index.tsx", 2, false, false],
  ["i18n.ts", 2, false, false],
  ["tree.css", 2, false, false],
  ["logo.png", 2, false, false],
  ["src-tauri", 1, true, false],
  ["cmd", 0, true, false],
  ["docs", 0, true, false],
  ["internal", 0, true, true],
  ["server.go", 1, false, false],
  ["lib.rs", 1, false, false],
  ["Main.hs", 1, false, false],
  ["main.tf", 1, false, false],
  ["query.sql", 1, false, false],
  ["build.sh", 1, false, false],
  ["scripts", 0, true, false],
  [".envrc", 0, false, false],
  [".gitignore", 0, false, false],
  ["Cargo.toml", 0, false, false],
  ["Dockerfile", 0, false, false],
  ["flake.lock", 0, false, false],
  ["flake.nix", 0, false, false],
  ["go.mod", 0, false, false],
  ["LICENSE", 0, false, false],
  ["Makefile", 0, false, false],
  ["package.json", 0, false, false],
  ["README.md", 0, false, false],
  ["tsconfig.json", 0, false, false],
  ["config.yaml", 0, false, false],
  ["manual.pdf", 0, false, false],
  ["notes.txt", 0, false, false],
  ["release.zip", 0, false, false],
];

function Tree(): JSX.Element {
  return (
    <div
      class="tree"
      style={{ width: "240px", background: "var(--gh-bg-side)" }}
    >
      <For each={ROWS}>
        {([name, depth, dir, expanded]) => (
          <div class="tree-row" style={{ "--tree-depth": String(depth) }}>
            <For each={Array.from({ length: depth })}>
              {() => <span class="tree-guide" />}
            </For>
            {dir ? (
              <svg
                class="tree-chevron"
                width="16"
                height="16"
                viewBox="0 0 16 16"
              >
                <path d={expanded ? "M4 6l4 4 4-4" : "M6 4l4 4-4 4"} />
              </svg>
            ) : (
              <span class="tree-chevron" />
            )}
            <TreeIconView icon={iconFor(name, dir, expanded)} />
            <span class="tree-name">{name}</span>
          </div>
        )}
      </For>
    </div>
  );
}

const meta: Meta = { title: "Main window/Sidebar/File icons" };
export default meta;

export const Repository: StoryObj = { render: () => <Tree /> };
