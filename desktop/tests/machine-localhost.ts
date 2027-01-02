// ssh 先のマシンの localhost のページ：マシンの名前の付いた URL（http://dev.localhost:3000）で指し、手元の中継で開く。
// どのマシンの localhost かが紛れる遷移は、native 側が断り（refused）、画面の側が、開き直すか理由を出すかを決める。
import { beforeEach, describe, expect, it, onTestFinished, vi } from "vitest";

import { LOCAL } from "../src/features/sessions/native.ts";
import { onLocal, openPage, settle, start } from "./support/features.ts";

const DEV = "http://dev.localhost:3000";
/** 偽の native 側が用意する、dev の 3000 番への中継 */
const RELAY = "http://dev.localhost:23456";

/** 「ローカル」と ssh 先の dev があり、ブラウザのタブ tab を出している。target は、そのタブのマシン（省くと、今のワークスペースのもの） */
async function withTab(target?: string) {
  const x = await start({
    serves: {
      ...onLocal(["a"], { capabilities: ["proxy", "proxy.pane"] }),
      dev: { ids: ["d"], focus: "d" },
    },
    machines: ["dev"],
    browser: true,
  });
  const { f } = x;
  const tab = await openPage(f);
  const tabs = () => f.apps.browserTabs.tabs().tabs;
  if (target)
    f.apps.browserTabs.setTabs((s) => ({
      ...s,
      tabs: s.tabs.map((t) => ({ ...t, target })),
    }));
  return {
    ...x,
    tab,
    tabs,
    /** タブに出している URL */
    shown: () => f.apps.pages.shownBrowserTab()?.url,
    /** URL バーで開く */
    go: async (url: string) => {
      f.apps.pages.submitUrlBar(tab, url);
      await settle();
    },
    /** ページが url へ移った知らせ */
    moved: (url: string) => x.send.page({ tab, url, loading: true }),
    error: () => f.focusError()?.error ?? "",
  };
}

describe("マシンの名前の付いた URL", () => {
  it("手元のタブからでも開け、タブにはその URL を見せる。OS のブラウザには、名前の付かない URL とマシンを渡す", async () => {
    const { f, ui, tab, browserCalls, go, moved, shown } = await withTab(LOCAL);
    await go(`${DEV}/a`);
    expect(browserCalls.at(-1)).toBe(`go ${tab} ${RELAY}/a`);
    expect(shown()).toBe(`${DEV}/a`);
    moved(`${RELAY}/b`);
    expect(shown()).toBe(`${DEV}/b`);
    f.commands.runCommand({ id: "browser.external" });
    await settle();
    expect(ui).toContain("openUrl dev http://localhost:3000/b");
  });

  it("プロキシに通している間は別名で開き、そのページのマシンのものだけを開ける", async () => {
    const { f, tab, browserCalls, go, moved, shown, error } =
      await withTab(LOCAL);
    await go(`${DEV}/b`);
    f.commands.runCommand({ id: "proxy.panel" });
    await settle();
    await go(`${DEV}/c`);
    expect(browserCalls.at(-1)).toBe(
      `go ${tab} http://kremote.localhost:3000/c`,
    );
    moved("http://kremote.localhost:3000/d");
    expect(shown()).toBe(`${DEV}/d`);
    // 区切りがマシンの名前と同じでも、記録しているマシンのもの
    moved("http://dev.kremote.localhost:3000/e");
    expect(shown()).toBe("http://dev.dev.localhost:3000/e");
    await go("https://example.com/");
    expect(f.focusError()).toBeNull();
    await go("http://localhost:3000/");
    expect(error()).toMatch(/localhost of another machine/);
  });

  it("ssh 先のプログラムの頼みは、自分の localhost なら名前を付けて開き、ほかのマシンのものは断る", async () => {
    const { f, serve, tabs } = await withTab();
    serve("dev").notify("browser.open", {
      workspaceId: "d",
      url: "http://localhost:3000/",
    });
    await settle();
    expect(tabs().length).toBe(2);
    expect(tabs().at(-1)?.url).toBe(`${DEV}/`);
    await expect(
      f.apps.pages.openUrlChecked("other", `${DEV}/`, "x"),
    ).rejects.toThrow(/only the localhost of its own machine/);
    expect(tabs().length).toBe(2);
  });
});

describe("native 側が断った遷移", () => {
  // 開き直しは、10 秒の間に 5 回まで。時計だけを止める
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ["Date"] });
    onTestFinished(() => void vi.useRealTimers());
  });
  const muchLater = () => vi.advanceTimersByTime(60_000);

  /** dev のページ /a を出しているタブ。refuse は、断った知らせを送り、出た理由と、native 側に頼んだことを返す */
  async function onDevPage() {
    const x = await withTab();
    await x.go(`${DEV}/a`);
    const refuse = async (
      url: string,
      kind: "page" | "newWindow" | "other" = "page",
      tab = x.tab,
    ) => {
      x.f.setFocusError(null);
      x.browserCalls.length = 0;
      x.send.refused({ tab, url, kind });
      await settle();
      return { error: x.error(), calls: [...x.browserCalls] };
    };
    return { ...x, refuse };
  }

  it("native 側には、断れるようにマシンの名前を渡してある", async () => {
    const { machineHosts } = await withTab();
    expect(machineHosts.at(-1)?.hosts).toContainEqual(
      expect.objectContaining({ name: "dev", target: "dev" }),
    );
  });

  it("出しているページと同じ origin なら、正しい中継で開き直す。別のポート・iframe の中などの移動は、ページを替えずに理由を出す", async () => {
    const { tab, refuse, shown } = await onDevPage();
    expect(await refuse(`${DEV}/b`)).toStrictEqual({
      error: "",
      calls: [`go ${tab} ${RELAY}/b`],
    });
    expect(shown()).toBe(`${DEV}/b`);
    for (const [url, kind, why] of [
      ["http://dev.localhost:3001/", "page", /3001/],
      [`${DEV}/w`, "other", /URL/],
    ] as const) {
      const { error, calls } = await refuse(url, kind);
      expect(error).toMatch(why);
      expect(calls).toStrictEqual([]);
    }
  });

  it("ほかのサイトのページからは、同じ URL でも断る", async () => {
    const { refuse, moved, tabs } = await onDevPage();
    moved("https://example.com/");
    const { error, calls } = await refuse(`${DEV}/b`);
    expect(error).toMatch(/enter it in the URL bar/);
    expect(calls).toStrictEqual([]);
    expect(tabs().map((t) => t.url)).toStrictEqual(["https://example.com/"]);
  });

  it("開き直すたびに転送が返るサーバーでは、5 回で開き直すのをやめて理由を出す", async () => {
    const { tab, refuse } = await onDevPage();
    const got = [];
    for (let i = 0; i < 8; i++) got.push(await refuse(`${DEV}/loop`));
    expect(got.flatMap((g) => g.calls)).toStrictEqual(
      Array(5).fill(`go ${tab} ${RELAY}/loop`),
    );
    expect(got.at(-1)?.error).toMatch(/loop/);
    muchLater();
    expect((await refuse(`${DEV}/b`)).error).toBe("");
  });

  it("新しい Window は新しいタブで開く。開いたタブがまた開いても、合わせて 5 つまで", async () => {
    const { refuse, tabs } = await onDevPage();
    expect((await refuse(`${DEV}/new`, "newWindow")).error).toBe("");
    expect(tabs().map((t) => t.url)).toStrictEqual([`${DEV}/a`, `${DEV}/new`]);
    muchLater();
    for (let i = 0; i < 8; i++)
      await refuse(`${DEV}/new`, "newWindow", tabs().at(-1)!.id);
    expect(tabs().length).toBe(2 + 5);
  });

  it("プロキシに通しているタブでは、自分の名前は別名で開き直し、ほかの名前と、新しい Window は断る。native 側には別名を渡してある", async () => {
    const { f, tab, go, refuse, machineHosts } = await onDevPage();
    const proxy = {
      port: 1,
      scope: "s",
      ca: "",
      machine: "dev",
      loopback: "krec.localhost",
    };
    f.apps.browserTabs.setTabs((s) => ({
      ...s,
      tabs: s.tabs.map((t) => (t.id === tab ? { ...t, proxy } : t)),
    }));
    await go(`${DEV}/a`);
    expect(machineHosts.at(-1)?.aliases).toContain("krec.localhost");
    expect(await refuse("http://dev.krec.localhost:3000/r")).toStrictEqual({
      error: "",
      calls: [`go ${tab} http://krec.localhost:3000/r`],
    });
    expect((await refuse("http://other.krec.localhost:3000/")).error).toMatch(
      /http:\/\/other\.localhost:3000/,
    );
    expect(
      (await refuse("http://dev.krec.localhost:3000/", "newWindow")).error,
    ).toMatch(/URL/);
  });
});
