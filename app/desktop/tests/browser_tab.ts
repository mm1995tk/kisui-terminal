// 内蔵ブラウザのタブ：足す・開く・閉じる → ワークスペースの並びとキー。native 側からの知らせ → タブの印。URL を開く頼み → タブか OS のブラウザ。
import { assert, describe, expect, it } from "vitest";

import { LOCAL } from "../src/features/sessions/native.ts";
import {
  type F,
  onLocal,
  openPage,
  settle,
  start,
} from "./support/features.ts";

const URL = "https://example.com/";

/** ターミナルのタブ a が 1 つあり、内蔵ブラウザを使う */
const withBrowser = () => start({ serves: onLocal(["a"]), browser: true });

/** URL のページを開いたタブ tab を出している */
async function onPage() {
  const x = await withBrowser();
  const tab = await openPage(x.f, URL);
  x.browserCalls.length = 0;
  x.ui.length = 0;
  return {
    ...x,
    tab,
    shown: () => x.f.apps.pages.shownBrowserTab(),
    /** 前に見てから、native 側に頼んだこと */
    calls: async () => {
      await settle();
      return x.browserCalls.splice(0);
    },
  };
}

const gwsList = (f: F) => f.workspaces.gws().list;
const run = async (
  f: F,
  id: Parameters<F["commands"]["runCommand"]>[0]["id"],
) => {
  f.commands.runCommand({ id } as Parameters<F["commands"]["runCommand"]>[0]);
  await settle();
};

describe("タブを足す・閉じる", () => {
  it("足すと新しいタブのページが出て、URL を開くとそのページになり、閉じるとターミナルに戻る", async () => {
    const { f, ui, browserCalls } = await withBrowser();
    expect(f.apps.browserTabs.tabsReady()).toBe(true);
    expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
    const tab = await openPage(f);
    // 新しいタブのページ（URL が空）。ワークスペースの並びにも入る
    expect(f.apps.pages.newTabPageId()).toBe(tab);
    expect(gwsList(f)[0]!.tabs.length).toBe(2);
    expect(f.tabs.currentTabKey()).toContain(tab);
    f.apps.pages.submitUrlBar(tab, URL);
    await settle();
    expect(f.apps.pages.pageTabId()).toBe(tab);
    expect(f.apps.pages.shownBrowserTab()?.url).toBe(URL);
    expect(browserCalls).toContain(`go ${tab} ${URL}`);
    ui.length = 0;
    await run(f, "browser.close");
    expect(f.apps.pages.shownBrowserTab()).toBeUndefined();
    expect(f.apps.browserTabs.tabs().tabs.length).toBe(0);
    expect(gwsList(f)[0]!.tabs.length).toBe(1);
    expect(ui).toContain("focusTerminal");
  });

  it.each<[string, (f: F) => unknown, number]>([
    [
      "タブの無い",
      (f) => {
        const made = f.workspaces.createEmptyWorkspace("empty");
        assert("id" in made);
        f.workspaces.showGws(made.id);
      },
      0,
    ],
    ["ブラウザのタブだけの", (f) => f.workspaces.createBrowserWorkspace(), 1],
  ])(
    "%sワークスペースで足すと、そのワークスペースに入り、ワークスペースは増えない（#416）",
    async (_, make, tabs) => {
      const { f } = await withBrowser();
      make(f);
      await settle();
      const gid = f.workspaces.currentId();
      const before = gwsList(f).length;
      expect(before).toBe(2);
      expect(f.workspaces.currentGws()!.tabs.length).toBe(tabs);
      await openPage(f);
      expect(gwsList(f).length).toBe(before);
      expect(f.workspaces.currentId()).toBe(gid);
      expect(f.workspaces.currentGws()!.tabs.map((t) => t.kind)).toStrictEqual(
        Array(tabs + 1).fill("browser"),
      );
    },
  );

  it("browser.rename・browser.close（設定の Shortcut）は、ブラウザのタブを出しているときだけ動く（#459）", async () => {
    const { f } = await withBrowser();
    await run(f, "browser.rename");
    await run(f, "browser.close");
    expect(f.tabs.renamingTab()).toBeNull();
    expect(gwsList(f)[0]!.tabs.length).toBe(1);
    const tab = await openPage(f);
    await run(f, "browser.rename");
    expect(f.tabs.renamingTab()?.key).toContain(tab);
    f.tabs.cancelTabRename();
    expect(f.tabs.renamingTab()).toBeNull();
    await run(f, "browser.close");
    expect(gwsList(f)[0]!.tabs.length).toBe(1);
  });
});

describe("ページへの操作", () => {
  it("ブラウザのタブの Dialog の操作（runBrowserOn）は、指したタブに行う。無いタブ・ページの無いタブには何もしない（#459）", async () => {
    const { f, tab, calls } = await onPage();
    // 出しているのは 2 つ目（新しいタブのページ）。指した 1 つ目に行う
    const blank = await openPage(f);
    await calls();
    const { runBrowserOn } = f.apps.browserKeys;
    runBrowserOn(tab, "reload");
    runBrowserOn(tab, "back");
    expect(await calls()).toStrictEqual([
      `nav ${tab} reload`,
      `nav ${tab} back`,
    ]);
    runBrowserOn(blank, "reload");
    runBrowserOn("gone", "reload");
    expect(await calls()).toStrictEqual([]);
  });

  it("読み込みが失敗したままのタブの「読み込み直す」は、前のページでなく、開けなかった URL を開き直す（#432）", async () => {
    const { f, tab, shown, send, calls } = await onPage();
    // 失敗していなければ、WebView の読み込み直し
    await run(f, "browser.reload");
    expect(await calls()).toStrictEqual([`nav ${tab} reload`]);
    // 別の URL がページの出る前に失敗した（WebView には example.com が残っている）
    const failed = "https://self-signed.badssl.com/";
    send.loadFailed({ tab, url: failed, reason: "cert-untrusted", detail: "" });
    await settle();
    expect(shown()?.loadError?.url).toBe(failed);
    // Dialog の r・Cmd+R も、失敗の表示の「もう一度開く」（navPage）も、開けなかった URL を開く
    await run(f, "browser.reload");
    f.apps.pages.navPage(tab, "reload");
    expect(await calls()).toStrictEqual(Array(2).fill(`go ${tab} ${failed}`));
    // 戻る・進むは、失敗していてもそのまま WebView に頼む
    f.apps.pages.navPage(tab, "back");
    expect(await calls()).toStrictEqual([`nav ${tab} back`]);
  });

  it("読み込み中は、コマンド・URL バーの「×」・ページの Esc のどれでも止まる。読み込み中でなければ何もしない（#449）", async () => {
    const { f, tab, shown, send, calls } = await onPage();
    // コマンドと Esc（Esc はページが受けるだけ）
    await run(f, "browser.stop");
    send.escape({ tab });
    expect(await calls()).toStrictEqual([]);
    for (const stop of [
      () => run(f, "browser.stop"),
      () => f.apps.pages.stopPage(tab),
      () => send.escape({ tab }),
    ]) {
      // 進み具合が入り、止めるとすぐ印が消える
      send.loading({ tab, loading: true, progress: 30 });
      await settle();
      expect(shown()?.loading).toStrictEqual({ progress: 30 });
      void stop();
      expect(await calls(), String(stop)).toStrictEqual([`stop ${tab}`]);
      expect(shown()?.loading).toBeUndefined();
    }
    // 読み込みが終われば印が消える
    send.loading({ tab, loading: true, progress: 80 });
    send.loading({ tab, loading: false, progress: 0 });
    await settle();
    expect(shown()?.loading).toBeUndefined();
  });
});

describe("native 側からの知らせ", () => {
  it("戻る先・進む先の有無が、タブに入る。開いた直後はどちらも無い（#450）", async () => {
    const { tab, shown, send } = await onPage();
    expect(shown()?.history).toBeUndefined();
    for (const history of [
      { back: true, forward: false },
      { back: false, forward: true },
    ]) {
      send.history({ tab, ...history });
      await settle();
      expect(shown()?.history).toStrictEqual(history);
    }
  });

  it("ページを Detached Window へ移した・戻したら、タブに印を書き、消す。タブは一覧に残る。その Window が閉じたら、タブも閉じる（#608）", async () => {
    const { f, tab, shown, send } = await onPage();
    expect(shown()?.detached).toBeUndefined();
    for (const label of ["detached-1", null, "detached-1"]) {
      send.detached({ tab, label });
      expect(shown()).toMatchObject({ id: tab });
      expect(shown()?.detached).toBe(label ?? undefined);
    }
    // もう無いタブの知らせは、何も変えない
    send.detached({ tab: "nope", label: "detached-1" });
    expect(f.apps.browserTabs.tabs().tabs.length).toBe(1);
    send.closed({ tab });
    await settle();
    expect(shown()).toBeUndefined();
    expect(f.apps.browserTabs.tabs().tabs).toStrictEqual([]);
  });

  it("ページの問い（confirm など）をタブに書き、人の答えだけを native 側に返す。答えたら片付けて、キーをページに戻す", async () => {
    const { f, ui, tab, shown, send, calls } = await onPage();
    const ask = (id: number) => ({
      id,
      kind: "confirm" as const,
      origin: "https://example.com",
      message: "消しますか？",
      text: "",
      again: false,
    });
    let focused = 0;
    f.apps.pages.setAskFocus(tab, () => focused++);
    // ページがキーを持っていたときだけ、問いにキーを向ける。出しただけでは、何も答えない
    send.ask({ tab, ask: ask(1), keys: false });
    expect(shown()?.ask).toStrictEqual(ask(1));
    expect(focused).toBe(0);
    send.ask({ tab, ask: ask(1), keys: true });
    expect(focused).toBe(1);
    expect(await calls()).toStrictEqual([]);
    // サイドバーの行に印が付く
    const mark = () =>
      f.workspaces.rows()[0]!.tabs.items.find((i) => i.tab === tab)?.pageAsk;
    expect(mark()).toBe(true);

    f.apps.pages.answerAsk(tab, { ok: false, text: "", block: false });
    expect(shown()?.ask).toBeUndefined();
    expect(mark()).toBeUndefined();
    expect(ui).toStrictEqual(["focusTerminal"]);
    // もう出ていない問いには答えない（続けて押した 2 回目）
    f.apps.pages.answerAsk(tab, { ok: true, text: "", block: false });
    expect(await calls()).toStrictEqual([`answer ${tab} 1 false  false`]);

    // ページが替わった（native 側が、問いは無くなったと知らせる）
    send.ask({ tab, ask: ask(2), keys: false });
    send.ask({ tab, ask: null, keys: false });
    expect(shown()?.ask).toBeUndefined();
    // Detached Window へ移したら、Main Window には出さない
    send.ask({ tab, ask: ask(3), keys: false });
    send.detached({ tab, label: "detached-1" });
    expect(shown()?.ask).toBeUndefined();
  });
});

describe("URL を開く頼み", () => {
  it("ペインの中のコマンドが頼んだ URL は、内蔵ブラウザの新しいタブで開く", async () => {
    const { f, serve } = await withBrowser();
    serve(LOCAL).notify("browser.open", { workspaceId: "a", url: URL });
    await settle();
    expect(f.apps.pages.shownBrowserTab()?.url).toBe(URL);
  });

  it("内蔵ブラウザを使わないときは、ブラウザのタブを読まず、OS のブラウザで開く", async () => {
    const { f, ui } = await start({ serves: onLocal(["a"]) });
    expect(f.apps.browserTabs.tabsReady()).toBe(false);
    f.apps.pages.openUrlFor(LOCAL, URL, "a");
    await settle();
    expect(ui).toContain(`openUrl ${LOCAL} ${URL}`);
    expect(f.apps.browserTabs.tabs().tabs.length).toBe(0);
  });

  it("開けないとき、openUrlFor は画面に出し、openUrlChecked は画面に出さずに理由で断る", async () => {
    const { f } = await start({ serves: onLocal(["a"]) });
    const { openUrlFor, openUrlChecked } = f.apps.pages;
    await expect(
      openUrlChecked(LOCAL, "https://unopenable.example/", "a"),
    ).rejects.toBe("no browser");
    await expect(
      openUrlChecked(LOCAL, "file:///etc/passwd", "a"),
    ).rejects.toThrow(/Only http and https URLs can be opened: file:/);
    openUrlFor(LOCAL, "file:///etc/passwd", "a");
    await settle();
    expect(f.focusError()).toBeNull();
    openUrlFor(LOCAL, "https://unopenable.example/", "a");
    await settle();
    expect(f.focusError()?.error).toBe("no browser");
  });
});
