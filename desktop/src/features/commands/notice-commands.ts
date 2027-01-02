// `kisui notice`（#517）：Pane の中のコマンドが Window に頼む、Notice の Command（notice.*）。window_run.ts の受け持ちの表を作る。
// 行うことはキー操作の Command と同じ（update と dismiss は runCommand に渡す）。キー操作では Notice に出す「できない」は、先に確かめて
// コマンドに返す。画面にも Tauri にも触らない。
//
// 届く範囲：どれも remote を書かず、手元の PC の Pane の頼みだけを受ける。人のキーの行き先を変えるもの（notice.focusNotified は
// Pane にキーを向ける）、手元の PC のファイルを開くもの（notice.openDownload）、新しい版を入れて起動し直すもの（notice.update）がある。
import { T } from "../../i18n/index.ts";
import type { DownloadNotices } from "../apps/downloads.ts";
import { focusLastNotified } from "../serve_panes/last_notified.ts";
import type { Updates } from "../updates/store.ts";
import type { Command } from "./commands.ts";
import {
  argString,
  WindowCommandError,
  type WindowCommandTable,
} from "./window_run.ts";

/** Notice の Command の受け持ちの表を作る。 */
export function createNoticeCommands(deps: {
  /** キー操作と同じ動き（commands/run.ts の runCommand） */
  runCommand(c: Command): void;
  updates: Pick<Updates, "checkNow" | "install">;
  downloads: Pick<DownloadNotices, "lastDownload" | "useDownload">;
  /** 最後に OS の通知を出した Pane を前に出す（無ければ false。terminal/last_notified.ts） */
  focusLastNotified?: () => boolean;
}): WindowCommandTable {
  const focusNotified = deps.focusLastNotified ?? focusLastNotified;

  return {
    "notice.update": {
      // `kisui update` と同じく調べ直してから入れる（キー操作の `i u` と同じ。store.ts の updateNow）。新しい版が無いことは
      // コマンドに返す。入れ替えは待たない（うまくいけば起動し直して戻らない）
      run: async () => {
        const r = await deps.updates.checkNow();
        if (r.status === "failed")
          throw new WindowCommandError(
            T("cannot.update.checkFailed", { error: r.error }),
          );
        if (r.status !== "available")
          throw new WindowCommandError(T("cannot.update.text"));
        void deps.updates.install();
      },
    },

    "notice.dismiss": {
      run: () => {
        deps.runCommand({ id: "notice.dismiss" });
      },
    },

    "notice.focusNotified": {
      run: () => {
        if (!focusNotified())
          throw new WindowCommandError(T("globalCli.err.noNotified"));
      },
    },

    // 開くファイルの名前を引数で受け、最後のダウンロードの名前と同じときだけ開く。内蔵ブラウザのページは、開けば動くファイル
    // （.command など）を、聞かれずにいつでも「最後のダウンロード」にできる。キー操作なら人が Notice の名前を見てから開くが、
    // CLI では、頼んだ側が思っているのと違うファイルが開くことがあるので
    "notice.openDownload": {
      run: async (args) => {
        const name = argString(args, "name");
        const d = deps.downloads.lastDownload();
        if (!d) throw new WindowCommandError(T("cannot.download.text"));
        if (d.name !== name)
          throw new WindowCommandError(
            T("globalCli.err.otherDownload", { name, last: d.name }),
          );
        if (!(await deps.downloads.useDownload(d, "open")))
          throw new WindowCommandError(
            T("err.download.open", { name: d.name }),
          );
        return { name: d.name };
      },
    },

    "notice.revealDownload": {
      run: async () => {
        const d = deps.downloads.lastDownload();
        if (!d) throw new WindowCommandError(T("cannot.download.text"));
        if (!(await deps.downloads.useDownload(d, "reveal")))
          throw new WindowCommandError(
            T("err.download.reveal", { name: d.name }),
          );
        return { name: d.name };
      },
    },
  };
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { askerOf } = await import("../../../tests/support/window_commands.ts");

  function setup(
    has: {
      /** 調べ直した結果 */
      update?: "available" | "latest" | "failed";
      download?: boolean;
      /** 開く・フォルダを出すのに失敗する */
      useFails?: boolean;
      notified?: boolean;
    } = {},
  ) {
    const calls: unknown[] = [];
    const table = createNoticeCommands({
      runCommand: (c) => void calls.push(c.id),
      updates: {
        checkNow: async () => {
          calls.push("checkNow");
          const status = has.update ?? "latest";
          return status === "available"
            ? { status, current: "1", version: "2" }
            : status === "failed"
              ? { status, current: "1", error: "offline" }
              : { status, current: "1" };
        },
        install: async () => void calls.push("install"),
      },
      downloads: {
        lastDownload: () =>
          has.download
            ? { id: 7, name: "report.pdf", dir: "/d", ok: true }
            : undefined,
        useDownload: async (d, how) => {
          calls.push([how, d.name]);
          return !has.useFails;
        },
      },
      focusLastNotified: () => {
        calls.push("focus");
        return !!has.notified;
      },
    });
    return { table, calls, ask: askerOf(table) };
  }
  const refused = (why: string) => ({ error: expect.stringContaining(why) });

  it("notice.update は、調べ直して、新しい版があるときだけ入れる。無い・調べられないなら、理由で断る", async () => {
    const some = setup({ update: "available" });
    expect(await some.ask("notice.update")).toStrictEqual({ result: {} });
    expect(some.calls).toStrictEqual(["checkNow", "install"]);
    for (const [update, why] of [
      ["latest", T("cannot.update.text")],
      ["failed", "offline"],
    ] as const) {
      const none = setup({ update });
      expect(await none.ask("notice.update")).toStrictEqual(refused(why));
      expect(none.calls).toStrictEqual(["checkNow"]);
    }
  });

  it("notice.dismiss は、キー操作と同じ。notice.focusNotified は、通知を出した Pane が無ければ断る", async () => {
    const { calls, ask } = setup({ notified: true });
    for (const name of ["notice.dismiss", "notice.focusNotified"])
      expect(await ask(name), name).toStrictEqual({ result: {} });
    expect(calls).toStrictEqual(["notice.dismiss", "focus"]);
    expect(await setup().ask("notice.focusNotified")).toHaveProperty("error");
  });

  describe("最後のダウンロード（notice.openDownload・notice.revealDownload）", () => {
    const name = "report.pdf";

    it("開く・フォルダを出して、その名前を返す", async () => {
      const { calls, ask } = setup({ download: true });
      const done = { result: { name } };
      expect(await ask("notice.openDownload", { name })).toStrictEqual(done);
      expect(await ask("notice.revealDownload")).toStrictEqual(done);
      expect(calls).toStrictEqual([
        ["open", name],
        ["reveal", name],
      ]);
    });

    it("開くのは、頼んだ名前が最後のダウンロードと同じときだけ。違えば、最後のものの名前を添えて断る", async () => {
      const { calls, ask } = setup({ download: true });
      expect(
        await ask("notice.openDownload", { name: "evil.command" }),
      ).toStrictEqual(refused(name));
      expect(await ask("notice.openDownload")).toHaveProperty("error");
      expect(calls).toStrictEqual([]);
    });

    it("ダウンロードしたものが無い・開けないなら、断る", async () => {
      for (const has of [{}, { download: true, useFails: true }])
        for (const command of ["notice.openDownload", "notice.revealDownload"])
          expect(
            await setup(has).ask(command, { name }),
            command,
          ).toHaveProperty("error");
    });
  });

  it("どれも、リモートの Machine の Pane の頼みは断る", async () => {
    const { table, calls, ask } = setup({
      update: "available",
      download: true,
      notified: true,
    });
    for (const command of Object.keys(table))
      expect(
        await ask(command, { name: "report.pdf" }, "dev-vm"),
        command,
      ).toHaveProperty("error");
    expect(calls).toStrictEqual([]);
  });
}
