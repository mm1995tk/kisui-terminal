import { describe, expect, it } from "vitest";

import { LOCAL } from "./native.ts";
import {
  createParams,
  shellParam,
  shellProblem,
  startDirProblem,
  termDefaultsByTarget,
} from "./termDefaults.ts";

describe("マシンのターミナルの始め方（termDefaults）", () => {
  it("設定から、つなぎ先ごとの分を取り出す（「ローカル」は [server]、リモートは [[gui.machines]] の項目）", () => {
    expect(
      termDefaultsByTarget({
        localTerminal: { startDir: "~/src", shell: null },
        machines: [
          { ssh: "dev", name: "d", startDir: "~/work", shell: "/bin/fish" },
          { ssh: "build", shell: "~/bin/zsh" },
          { ssh: "plain", startDir: null, shell: null },
        ],
      }),
    ).toStrictEqual({
      [LOCAL]: { startDir: "~/src" },
      dev: { startDir: "~/work", shell: "/bin/fish" },
      build: { shell: "~/bin/zsh" },
      plain: {},
    });
    expect(termDefaultsByTarget({ machines: [] })).toStrictEqual({
      [LOCAL]: {},
    });
  });

  it("start_dir は、絶対パスか ~・~/… だけ（空は「書かない」）", () => {
    for (const ok of ["", "/", "/srv/app", "~", "~/work", "/a b/c"])
      expect(startDirProblem(ok), ok).toBeUndefined();
    for (const bad of [
      "work",
      "./work",
      "~user/x",
      "$HOME/x",
      "/a\nb",
      "C:\\x",
    ])
      expect(startDirProblem(bad), bad).toBeDefined();
  });

  it("shell は、ファイルの絶対パスか ~/… だけ（名前だけ・フォルダの形・制御文字は書けない）", () => {
    for (const ok of ["", "/bin/zsh", "~/.nix-profile/bin/fish"])
      expect(shellProblem(ok), ok).toBeUndefined();
    for (const bad of ["fish", "~", "/bin/", "~fish", "/bin/sh\t-l"])
      expect(shellProblem(bad), bad).toBeDefined();
  });

  it("書いていない項目も、空の文字列で渡す（serve が、前に渡したシェルを覚えたままにしない）", () => {
    expect(createParams({ startDir: "~/w", shell: "/bin/zsh" })).toStrictEqual({
      startDir: "~/w",
      shell: "/bin/zsh",
    });
    expect(createParams({})).toStrictEqual({ startDir: "", shell: "" });
    expect(shellParam({ startDir: "~/w" })).toStrictEqual({ shell: "" });
    expect(shellParam({ shell: "/bin/zsh" })).toStrictEqual({
      shell: "/bin/zsh",
    });
  });
});
