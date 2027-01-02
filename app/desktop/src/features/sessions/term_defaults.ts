// マシンごとの、新しいターミナルが始まるフォルダとシェル（#485）。
//
// 決めるのは手元の設定ファイルだけ（リモートのマシンの設定ファイルは書き換えない）。リモートのマシンは [[gui.machines]] の項目の
// start_dir と shell、手元のマシン（「ローカル」）は [server] の start_dir と shell。Window は、ターミナルを始める要求
// （workspace.create・term.create・term.restart）に、そのマシンの分を付けて kisui serve に渡す（session.ts）。
// 設定は、要求のたびに読み直す（controller.ts）。kisui serve を止めずに、設定を変えた次のターミナルから効くようにするため。
//
// - どちらも、そのマシンでのパス。~ と ~/x は、そのマシンのホーム（開くのは、そのマシンの kisui serve）。
// - 手元では、リモートのパスが有るかを確かめられない。ここで確かめるのは形だけ（startDirProblem・shellProblem。native 側の config.rs と同じ決まり）。
//   有るかを確かめるのは kisui serve で、フォルダが無ければそのマシンの [server] start_dir（無ければホーム）で始め、
//   シェルが実行できなければ、別のシェルに替えずに断る（理由を知らせに出す）。
// - 書いていないマシンは、今までどおり（そのマシンの [server] start_dir、無ければホーム。シェルは、そのマシンの [server] shell、無ければ $SHELL）。
// - 受けられるのは、session.hello の capabilities に TERM_DEFAULTS_CAPABILITY がある kisui serve だけ。無い（古い）serve には、何も付けない。

import { T } from "../../i18n/index.ts";
import type { ConfigMachine } from "./machines.ts";
import { LOCAL } from "./native.ts";

/** マシン 1 台の分。書いていない項目は無い（null・undefined。native 側の config.rs の TermDefaults と同じ形）。 */
export interface TermDefaults {
  /** 始めるフォルダ（start_dir） */
  startDir?: string | null;
  /** シェル（shell。実行できるファイルのパス。引数は書けない） */
  shell?: string | null;
}

/** workspace.create の startDir・shell と、term.create・term.restart の shell を受けられる kisui serve の印。 */
export const TERM_DEFAULTS_CAPABILITY = "workspace.create.shell";

/** workspace.create の requireDir（dir のフォルダでだけ始め、使えなければ断る。Workspace context のパスを開く。#607）を受けられる kisui serve の印。 */
export const REQUIRE_DIR_CAPABILITY = "workspace.create.requireDir";

/**
 * workspace.create の closeOnExit（argv のコマンドが終わったらペインを閉じる。Workspace context のメモを書くエディタ）を受ける
 * kisui serve の印。無い（古い）serve は知らずにペインを残すだけなので、送らない。
 */
export const CLOSE_ON_EXIT_CAPABILITY = "workspace.create.closeOnExit";

/** term.create の dir（そのフォルダでだけ始めるペインを足し、使えなければ断る。Workspace context のパスを今のタブのペインで開く。#610）を受けられる kisui serve の印。 */
export const TERM_DIR_CAPABILITY = "term.create.dir";

/** pane.cwd（ペインのシェルの今の作業ディレクトリを答える。今のペインのフォルダを Workspace context に登録する。#610）を受けられる kisui serve の印。 */
export const PANE_CWD_CAPABILITY = "pane.cwd";

/** 設定のうち、ここで使う部分（native 側の config_gui の結果）。 */
export interface TermDefaultsConfig {
  machines: readonly ConfigMachine[];
  localTerminal?: TermDefaults | null;
}

/** 設定から、つなぎ先（LOCAL か ssh の行き先）ごとの分を取り出す。 */
export function termDefaultsByTarget(
  cfg: TermDefaultsConfig,
): Record<string, TermDefaults> {
  const out: Record<string, TermDefaults> = {
    [LOCAL]: pick(cfg.localTerminal ?? {}),
  };
  for (const m of cfg.machines) out[m.ssh] = pick(m);
  return out;
}

const pick = (d: TermDefaults): TermDefaults => ({
  ...(d.startDir ? { startDir: d.startDir } : {}),
  ...(d.shell ? { shell: d.shell } : {}),
});

const hasControl = (v: string): boolean => /\p{Cc}/u.test(v);

/** start_dir に書ける形か（絶対パスか、~・~/…）。書けなければ理由。v は前後の空白を除いたもの。空は「書かない」で、よい。 */
export function startDirProblem(v: string): string | undefined {
  if (v === "") return undefined;
  if (hasControl(v)) return T("termSettings.err.control");
  if (v === "~" || v.startsWith("~/") || v.startsWith("/")) return undefined;
  return T("termSettings.err.startDir");
}

/** shell に書ける形か（ファイルの絶対パスか、~/…。引数は書けない）。書けなければ理由。v は前後の空白を除いたもの。空は「書かない」で、よい。 */
export function shellProblem(v: string): string | undefined {
  if (v === "") return undefined;
  if (hasControl(v)) return T("termSettings.err.control");
  if ((v.startsWith("~/") || v.startsWith("/")) && !v.endsWith("/"))
    return undefined;
  return T("termSettings.err.shell");
}

/**
 * workspace.create に付ける引数（TERM_DEFAULTS_CAPABILITY のある kisui serve にだけ送る。確かめるのは session.ts）。
 * 書いていない項目は、空の文字列で送る（「そのマシンの既定」。前に渡したシェルを、serve が覚えたままにしないように）。
 */
export function createParams(d: TermDefaults): {
  startDir: string;
  shell: string;
} {
  return { startDir: d.startDir ?? "", shell: d.shell ?? "" };
}

/** term.create・term.restart に付ける引数（シェルだけ。フォルダは、分けるペイン・始め直すペインのシェルの cwd から serve が決める）。送る相手は createParams と同じ。 */
export function shellParam(d: TermDefaults): { shell: string } {
  return { shell: d.shell ?? "" };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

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
      expect(
        createParams({ startDir: "~/w", shell: "/bin/zsh" }),
      ).toStrictEqual({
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
}
