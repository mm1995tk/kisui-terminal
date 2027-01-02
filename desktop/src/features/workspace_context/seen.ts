// 今見ているもの（Browser tab のページ・今のペインの作業ディレクトリ）を、入力せずに Workspace context に足す（リーダーの `R`。#610）。

import { T } from "../../i18n/index.ts";
import type { ContextMachine } from "./actions.ts";
import { itemText, untitled, type ContextItem } from "./items.ts";
import { errorText, saveError, type SavedContext } from "./saved.ts";

/**
 * 今見ているもの（リーダーの `R` で、入力せずに登録する。#610）。
 * - page：出している Browser tab のページ（url は今のページの URL、title はページの題、incognito はシークレットのタブか）
 * - pane：出している Terminal tab の、キーを向けているペイン（machine はそのタブのマシン、cwd は kisui serve が答えた作業ディレクトリ）
 * どれも外から来た値（ページ・そのマシン）なので、itemFromSeen が、入力欄から足すときと同じ検査に通す。
 */
type Seen =
  | { kind: "page"; url: string; title: string; incognito: boolean }
  | { kind: "pane"; machine: string; cwd: string };

/**
 * 今見ているものから、項目を作る。登録できなければ理由（登録しない）。値は見たままで、正しい形かを確かめ、直すのは native 側
 * （saved.ts の fix。URL は読んで書き戻した形に、ページの題は空白をそろえる）。
 * - シークレットのタブの URL は登録しない（閉じると消えるはずのものを、ファイルに残さない）。
 * - ページの題には、ページから取った題の印（titleFrom: "page"）を付ける。正しい形に直せない題は、native 側に直してもらうときに外す
 *   （題は無くてもよく、直せない題は覚えない）。
 * - 作業ディレクトリは、絶対パスだけ（kisui serve は OS から読んだ絶対パスを答える。~ で始まる答えは、ホームに直すと別の
 *   フォルダになるので受けない）。題は付けない。
 */
function itemFromSeen(seen: Seen): { item: ContextItem } | { error: string } {
  if (seen.kind === "page") {
    if (seen.incognito) return { error: T("workspaceContext.err.private") };
    const url = seen.url.trim();
    if (url === "") return { error: T("workspaceContext.err.noPage") };
    // ページの題は利用者が付けたものではないので、出どころの印を付ける（読む側が見分けられるように）
    return {
      item:
        seen.title.trim() === ""
          ? { kind: "url", url, title: "" }
          : { kind: "url", url, title: seen.title, titleFrom: "page" },
    };
  }
  const path = seen.cwd;
  if (!path.startsWith("/")) return { error: T("workspaceContext.err.path") };
  if (!seen.machine) return { error: T("workspaceContext.err.noMachine") };
  return { item: { kind: "path", machine: seen.machine, path, title: "" } };
}

/**
 * 今見ているもの（リーダーの `R` で登録するもの。#610）。出している Browser tab のページか、出している Terminal tab のキーを向けている
 * ペイン（作業ディレクトリは、そのマシンの kisui serve に聞くので、待てる形で受け取る）。どちらも出していなければ undefined。
 */
export type Looking =
  | Extract<Seen, { kind: "page" }>
  | { kind: "pane"; machine: string; cwd: () => Promise<string> };

/** 今見ているものを足す操作（リーダーの `R`）を作る。 */
export function createAddCurrent(deps: {
  saved: Pick<SavedContext, "fix" | "addTo">;
  /** 今いるワークスペース（無ければ undefined） */
  current: () => { id: string } | undefined;
  /** 今見ているもの。無ければ undefined */
  looking: () => Looking | undefined;
  /** マシン target の今の状態（一覧に無ければ undefined） */
  machineOf: (target: string) => ContextMachine | undefined;
  /** 短い知らせを出す（登録したものを見せる） */
  showToast: (text: string) => void;
  /** できないことを知らせる */
  cannot: (title: string, error: string) => void;
}): () => Promise<void> {
  const { fix, addTo } = deps.saved;

  /**
   * 今見ているものから作った項目を直す。ページから取った題が直せなければ、題を外して登録する（題は無くてもよく、ページが決めた
   * 文なので、直せない題は覚えない）。URL かパスが直せなければ理由。
   */
  async function fixSeen(
    item: ContextItem,
  ): Promise<{ item: ContextItem } | { error: string }> {
    const made = await fix(item);
    if (!("error" in made) || item.title === "") return made;
    const bare = await fix(untitled(item));
    return "error" in bare ? made : bare;
  }

  /** 知らせに出す、項目の中身（URL か、マシンの名前とパス）。 */
  const shownText = (item: ContextItem): string =>
    item.kind === "path"
      ? `${deps.machineOf(item.machine)?.label ?? item.machine}: ${item.path}`
      : itemText(item);

  /**
   * 今見ているものを、今いるワークスペースに足して覚える（リーダーの `R`。#610）。入力はしない。
   * Browser tab を出していれば、そのページの URL と題。Terminal tab を出していれば、キーを向けているペインの作業ディレクトリ
   * （そのマシンの kisui serve に聞く）と、そのタブのマシン。どちらも外から来た値なので、入力欄から足すときと同じ検査に通し、
   * 通らなければ登録せずに理由を伝える（itemFromSeen）。シークレットのタブの URL は登録しない。
   * 登録したら、登録した URL か、マシンとパスを、そのまま短い知らせに出す。もう登録してあれば、書き換えずにそう伝える
   * （付けてある題を、ページの題や空の題で上書きしない）。
   */
  return async () => {
    const title = T("cannot.workspaceContext.add.title");
    const g = deps.current();
    if (!g) {
      deps.cannot(title, T("cannot.workspaceContext.noWorkspace"));
      return;
    }
    const now = deps.looking();
    if (!now) {
      deps.cannot(title, T("cannot.workspaceContext.add.nothing"));
      return;
    }
    let seen: Seen;
    if (now.kind === "page") seen = now;
    else {
      try {
        seen = { kind: "pane", machine: now.machine, cwd: await now.cwd() };
      } catch (e) {
        deps.cannot(
          title,
          T("workspaceContext.err.cwd", { error: errorText(e) }),
        );
        return;
      }
    }
    const raw = itemFromSeen(seen);
    if ("error" in raw) {
      deps.cannot(title, raw.error);
      return;
    }
    const made = await fixSeen(raw.item);
    if ("error" in made) {
      deps.cannot(title, made.error);
      return;
    }
    try {
      const done = await addTo(g.id, made.item);
      if ("error" in done) {
        deps.cannot(title, done.error);
        return;
      }
      deps.showToast(
        T(
          done.status === "added"
            ? "toast.workspaceContext.added"
            : "toast.workspaceContext.had",
          { what: shownText(made.item) },
        ),
      );
    } catch (e) {
      deps.cannot(title, saveError("workspace", e));
    }
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { createSavedContext } = await import("./saved.ts");
  const { dir, fakeContextOs, url } =
    await import("../../../tests/support/context_os.ts");

  const GID = "g0123456789";
  const page = (url: string, title = "", incognito = false): Looking => ({
    kind: "page",
    url,
    title,
    incognito,
  });
  const pane = (machine: string, cwd: string): Looking => ({
    kind: "pane",
    machine,
    cwd: async () => cwd,
  });

  /** had を登録してあるワークスペースで、looking を見ているときに `R` を押す。list は登録してあるもの、said は出した知らせ */
  async function press(looking: Looking | undefined, had: ContextItem[] = []) {
    const { os, saved: file } = fakeContextOs({ [GID]: had });
    const said: string[] = [];
    await createAddCurrent({
      saved: createSavedContext({ os, setFocusError: () => {} }),
      current: () => ({ id: GID }),
      looking: () => looking,
      machineOf: (t) =>
        t === "dev"
          ? {
              label: "Dev box",
              connected: true,
              canOpenDir: true,
              canOpenPane: true,
            }
          : undefined,
      showToast: (text) => void said.push(`toast ${text}`),
      cannot: (_, error) => void said.push(`cannot ${error}`),
    })();
    return { list: file[GID], said };
  }

  describe("今見ているものを、入力せずに足す（リーダーの R。#610）", () => {
    const X = "https://docs.example/x";

    it.each<{
      what: string;
      looking: Looking;
      item: ContextItem;
      shown: string;
    }>([
      {
        what: "ページの URL と題（ページから取った印を付ける）",
        looking: page(X, "Docs"),
        item: { kind: "url", url: X, title: "Docs", titleFrom: "page" },
        shown: X,
      },
      {
        what: "題の無いページ（印は付けない）",
        looking: page(X, "  "),
        item: url(X),
        shown: X,
      },
      {
        what: "題が直せないページ（題を外す）",
        looking: page(X, "a\u0007b"),
        item: url(X),
        shown: X,
      },
      {
        what: "ペインの作業ディレクトリ（そのタブのマシンのもの）",
        looking: pane("dev", "/srv/app"),
        item: dir("dev", "/srv/app"),
        shown: "Dev box: /srv/app",
      },
    ])(
      "足して、足したものをそのまま知らせる：$what",
      async ({ looking, item, shown }) => {
        expect(await press(looking)).toStrictEqual({
          list: [item],
          said: [`toast Added to the Workspace context: ${shown}`],
        });
      },
    );

    it.each<[string, Looking | undefined]>([
      ["見ているものが無い（Database tab・タブが無い）", undefined],
      ["http・https でない URL", page("file:///etc/passwd", "x")],
      ["まだページを開いていないタブ", page("", "New tab")],
      ["シークレットのタブ", page(X, "x", true)],
      ["空の作業ディレクトリ", pane("dev", "")],
      ["相対パス", pane("dev", "srv/app")],
      ["~ で始まる答え", pane("dev", "~/work")],
      ["制御文字のあるパス", pane("dev", "/srv/\u001b[31m")],
      ["マシンが分からない", pane("", "/srv/app")],
    ])("登録せず、理由を伝える：%s", async (_, looking) => {
      const had = [url("https://a.example/")];
      expect(await press(looking, had)).toStrictEqual({
        list: had,
        said: [expect.stringMatching(/^cannot ./)],
      });
    });

    it("作業ディレクトリを聞けなければ（古い kisui serve・つながっていない）、登録せずに理由を伝える", async () => {
      const cwd = () => Promise.reject(new Error("too old"));
      expect(await press({ kind: "pane", machine: "dev", cwd })).toStrictEqual({
        list: [],
        said: ["cannot Could not read the folder of the pane: too old"],
      });
    });

    it("もう登録してあるものは書き換えない（付けてある題を、ページの題で上書きしない）", async () => {
      const had = [url(X, "My title")];
      expect(await press(page(X, "Page title"), had)).toStrictEqual({
        list: had,
        said: [`toast Already in the Workspace context: ${X}`],
      });
    });
  });
}
