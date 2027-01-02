// プロキシに通す流れ（#409）：ターミナルかページでパネルを開く → kisui serve が待ち受け口を用意する → 通信の知らせが一覧に出る → やめる。
// 一覧・下書きの決まりは、部品の単体テスト（features/proxy/model.ts）が確かめる。
import { assert, describe, expect, it } from "vitest";

import { LOCAL } from "../src/features/sessions/native.ts";
import { browserKey } from "../src/features/workspaces/model.ts";
import {
  launch,
  leafOf,
  onLocal,
  openPage,
  settle,
  showTerm,
  start,
  type Started,
} from "./support/features.ts";
import { proxyFlow as flow } from "./support/fake_serve-proxy.ts";

/** ペインごとにプロキシに通せる kisui serve の印。 */
const PROXY = ["proxy", "proxy.pane"];

type Id = Parameters<Started["f"]["commands"]["runCommand"]>[0]["id"];

/** つないだ Window の、プロキシまわり */
const tools = (x: Started) => {
  const { f } = x;
  const serve = x.serve(LOCAL);
  return {
    ...x,
    serve,
    proxy: f.proxy,
    /** リーダーの操作をして、済むのを待つ */
    run: async (id: Id) => {
      f.commands.runCommand({ id } as never);
      await settle();
    },
    /** kisui serve が通している単位 */
    scopes: () => [...serve.proxy.keys()],
    /** 要求 method を受けた回数 */
    asked: (method: string) => serve.methods.filter((m) => m === method).length,
    /** ブラウザのタブに付いた待ち受け口 */
    port: () => f.apps.pages.shownBrowserTab()?.proxy,
    /** パネルの一覧の、通信の id と値 */
    flows: <K extends "status" | "state">(k: K) =>
      f.proxy.panel()?.scope.flows.map((x) => [x.id, x[k]]),
  };
};

/** ターミナルのタブ a が 1 つある。プロキシの使える kisui serve につなぐ */
const begin = async (more: string[] = [], browser = false) =>
  tools(
    await start({
      serves: onLocal(["a"], { capabilities: [...PROXY, ...more] }),
      browser,
    }),
  );

/** ブラウザのタブ tab でパネルを開いた所 */
async function onPage(url?: string) {
  const x = await begin([], true);
  const tab = await openPage(x.f, url);
  await x.run("proxy.panel");
  return { ...x, tab, scope: `browser:${tab}` };
}

describe("ターミナル", () => {
  it("パネルを開くと、隣に通すターミナルを足し、キーをそこに置く。サイドバーの行に印が出る。通していないペインに移っても、パネルは出たまま", async () => {
    const { f, ui, serve, proxy, scopes, run } = await begin();
    expect(proxy.panel()).toBeUndefined();
    ui.length = 0;
    await run("proxy.panel");
    // 動いているシェルは、あとから通せない。下に、通すターミナルを足す
    expect(serve.split.at(-1)?.split).toStrictEqual({
      target: "t-a",
      dir: "down",
    });
    expect(scopes()).toStrictEqual(["pane:t1"]);
    expect(proxy.panel()?.subject.kind).toBe("term");
    expect(proxy.panel()?.scope.port).toBe(40000);
    // キーは、足したターミナルに置く（すぐに打てるように）
    expect(ui).not.toContain("focusProxyPanel");
    expect(f.terminals.termGroup()?.activeId).toBe("t1");
    expect(proxy.isProxiedPane(LOCAL, "t1")).toBe(true);
    expect(proxy.isProxiedPane(LOCAL, "t-a")).toBe(false);
    expect(f.workspaces.rows()[0]!.tabs.items[0]!.proxied).toBe(true);
    f.tabPanes.move("left");
    await settle();
    expect(proxy.proxied()).toBe(false);
    expect(proxy.panel()).toBeTruthy();
  });

  it("その単位の通信の知らせだけが一覧に入り、同じ id は置き換わる。選ぶと中身を読む", async () => {
    const { serve, proxy, flows, run } = await begin();
    await run("proxy.panel");
    for (const [scope, x] of [
      ["pane:t1", flow(1, { state: "pending", status: 0 })],
      ["pane:t1", flow(1)],
      ["ws:zzz", flow(9)],
    ] as const)
      serve.notify("proxy.flow", { scope, flow: x });
    await settle();
    expect(flows("status")).toStrictEqual([[1, 200]]);
    serve.proxy.get("pane:t1")!.flows.push(flow(1));
    proxy.step("next");
    await settle();
    expect(proxy.panel()?.selected).toBe(1);
    expect(proxy.panel()?.detail?.detail?.respBody.text).toBe("ok");
  });

  it("もう開いていればキーを向けるだけ。閉じても通したまま。やめると外れ、もう一度開くと、同じペインを通し直す", async () => {
    const { f, ui, serve, proxy, asked, run } = await begin();
    await run("proxy.panel");
    await run("proxy.panel");
    expect(ui).toContain("focusProxyPanel");
    expect(asked("proxy.start")).toBe(1);
    ui.length = 0;
    await run("proxy.close");
    expect(proxy.panel()).toBeUndefined();
    expect(proxy.proxied()).toBe(true);
    expect(ui).toContain("focusTerminal");
    expect(asked("proxy.stop")).toBe(0);
    await run("proxy.stop");
    expect(proxy.proxied()).toBe(false);
    expect(f.workspaces.rows()[0]!.tabs.items[0]!.proxied).toBeFalsy();
    expect(serve.proxy.get("pane:t1")?.layers).toStrictEqual([]);
    expect(f.focusError()).toBeNull();
    // 通していないタブで「やめる」は、できないと知らせる
    await run("proxy.stop");
    expect(f.focusError()).not.toBeNull();
    await run("proxy.panel");
    expect(proxy.panel()?.scope.scope).toBe("pane:t1");
    // ペインは増えない
    expect(serve.split.length).toBe(1);
  });
});

describe("ブラウザのタブ", () => {
  it("パネルを開くと、そのタブに待ち受け口が付く（画面が webview を作り直す）。パネルはタブごとに開く。タブを閉じると止める", async () => {
    const { f, proxy, scopes, port, scope, run } = await onPage(
      "https://example.com/",
    );
    expect(scopes()).toStrictEqual([scope]);
    // タブは、プロキシの認証局の証明書を持つ（native 側は、これに連なる証明書だけを受け入れる）
    expect(port()).toStrictEqual({
      scope,
      port: 40000,
      ca: "CA",
      loopback: "klocal.localhost",
      machine: LOCAL,
    });
    expect(proxy.panel()?.subject.kind).toBe("browser");
    await showTerm(f, "a");
    expect(proxy.panel()).toBeUndefined();
    expect(proxy.proxied()).toBe(false);
    f.tabs.goNthTab(1);
    await settle();
    expect(proxy.panel()).toBeTruthy();
    await run("browser.close");
    expect(scopes()).toStrictEqual([]);
    expect(proxy.panel()).toBeUndefined();
  });

  it("やめる・手元の kisui serve との接続が切れると、待ち受け口が外れる（画面がプロキシ無しで作り直す）", async () => {
    const stopped = await onPage();
    await stopped.run("proxy.stop");
    expect(stopped.port()).toBeUndefined();
    expect(stopped.scopes()).toStrictEqual([]);
    expect(stopped.proxy.panel()).toBeUndefined();
    // もう一度開くと、前の様子を使わず、初めから用意してもらう
    await stopped.run("proxy.panel");
    expect(stopped.asked("proxy.start")).toBe(2);
    expect(stopped.port()).toBeTruthy();

    const cut = await onPage();
    expect(cut.port()).toBeTruthy();
    await cut.f.sessions.disconnect(LOCAL);
    await settle();
    expect(cut.port()).toBeUndefined();
    expect(cut.proxy.panel()).toBeUndefined();
  });

  it("層 http をやめると、記録をやめて待ち受け口は残り、印が消える。入れ直すと、また記録する", async () => {
    const { f, serve, proxy, asked, scopes, port, tab, scope, run } =
      await onPage();
    const given = port();
    const toggle = async () => {
      proxy.toggleLayer("http");
      await settle();
    };
    expect(proxy.isProxiedPage(tab)).toBe(true);
    await toggle();
    expect(serve.proxy.get(scope)?.layers).toStrictEqual([]);
    expect(proxy.panel()?.scope.layers).toStrictEqual([]);
    expect(proxy.isProxiedPage(tab)).toBe(false);
    // ページは読み直さない（待ち受け口は同じ）
    expect(port()).toStrictEqual(given);
    // 記録していない間は、要求を止められない
    await run("proxy.hold");
    expect(asked("proxy.hold")).toBe(0);
    await toggle();
    expect(proxy.panel()?.scope.layers).toStrictEqual(["http"]);
    // 記録をやめてパネルを閉じたあとも、プロキシを通すのをやめられる
    f.setFocusError(null);
    await toggle();
    await run("proxy.close");
    await run("proxy.stop");
    expect(port()).toBeUndefined();
    expect(scopes()).toStrictEqual([]);
    expect(f.focusError()).toBeNull();
  });

  it("ページが開いた新しいタブは、同じ待ち受け口を使い、印も出る", async () => {
    const { f, proxy, tab } = await onPage();
    const child = {
      ...f.apps.pages.shownBrowserTab()!,
      id: "tchild",
      opener: tab,
    };
    f.apps.browserTabs.setTabs((s) => ({ ...s, tabs: [...s.tabs, child] }));
    expect(proxy.isProxiedPage(child.id)).toBe(true);
  });

  describe("localhost のページ", () => {
    const PAGE = "http://localhost:3000/a.html?b=1";
    async function onLocalhost() {
      const x = await begin([], true);
      const tab = await openPage(x.f, PAGE);
      const go = async (url: string) => {
        x.f.apps.pages.submitUrlBar(tab, url);
        await settle();
        return x.browserCalls.at(-1);
      };
      return {
        ...x,
        tab,
        go,
        shown: () => x.f.apps.pages.shownBrowserTab()?.url,
      };
    }

    it("別名で開き、タブには元の URL が残る。外のサイトは変えない", async () => {
      const { serve, browserCalls, send, tab, go, shown, port, run } =
        await onLocalhost();
      // 通していない間は、URL を替えない
      expect(browserCalls.at(-1)).toBe(`go ${tab} ${PAGE}`);
      await run("proxy.panel");
      expect(port()?.loopback).toBe("klocal.localhost");
      const alias = "http://klocal.localhost:3000/a.html?b=1";
      expect(await go(PAGE)).toBe(`go ${tab} ${alias}`);
      expect(shown()).toBe(PAGE);
      // ページから届く URL は、元の URL に戻す
      send.page({
        tab,
        url: "http://klocal.localhost:3001/next",
        loading: true,
      });
      expect(shown()).toBe("http://localhost:3001/next");
      expect(await go("https://example.com/")).toBe(
        `go ${tab} https://example.com/`,
      );
      expect(serve.relayed).toStrictEqual([]);
      // やめたあとに届いた、前のページの知らせも戻す
      await run("proxy.stop");
      send.page({ tab, url: alias, loading: false });
      expect(shown()).toBe(PAGE);
    });

    it("リモートのマシンのものは、中継をプロキシに伝える", async () => {
      const { f, serve, tab, go, run } = await onLocalhost();
      f.apps.browserTabs.setTabs((s) => ({
        ...s,
        tabs: s.tabs.map((t) => ({ ...t, target: "host1" })),
      }));
      await run("proxy.panel");
      expect(await go(PAGE)).toBe(
        `go ${tab} http://kremote.localhost:3000/a.html?b=1`,
      );
      expect(serve.relayed).toStrictEqual([
        { scope: `browser:${tab}`, port: 3000, local: 23456 },
      ]);
    });
  });
});

it("種類の違う Pane を並べた Tab では、選んだ Pane の通信だけを通す。パネルは Tab に 1 つで、別の Pane で開くと替わる", async () => {
  const { f, serve, proxy, scopes, run } = await begin([], true);
  await f.beside.port.add("browser", "right", leafOf("a"));
  await settle();
  const { id } = f.apps.pages.shownBrowserTab()!;
  expect(f.tabPanes.shown()?.active).toBe(browserKey(id));
  // ページで開く：ページだけが通る
  await run("proxy.panel");
  expect(scopes()).toStrictEqual([`browser:${id}`]);
  expect(serve.split).toStrictEqual([]);
  // 隣のターミナルに移っても、パネルはページのまま
  expect(f.tabPanes.move("left")).toBe(true);
  await settle();
  expect(proxy.proxied()).toBe(false);
  expect(proxy.panel()?.subject.kind).toBe("browser");
  // ターミナルで開くと、足したターミナルのパネルに替わる。ページは通したまま
  await run("proxy.panel");
  expect(proxy.panel()?.scope.scope).toBe("pane:t1");
  expect(proxy.isProxiedPage(id)).toBe(true);
  expect(proxy.isProxiedPane(LOCAL, "t-a")).toBe(false);
  // やめるのは、キーを向けている Pane だけ
  await run("proxy.stop");
  expect(proxy.isProxiedPane(LOCAL, "t1")).toBe(false);
  expect(proxy.isProxiedPage(id)).toBe(true);
  expect(proxy.panel()).toBeUndefined();
});

describe("要求を止める（#411）", () => {
  const begun = () => begin(["proxy.resend", "proxy.hold"]);

  it("入れるとパネルが開き、止めるようになる。パネルを閉じるとやめる。通していないタブでは、できないと知らせる", async () => {
    const { f, ui, serve, proxy, asked, run } = await begun();
    await run("proxy.hold");
    expect(f.focusError()).not.toBeNull();
    expect(asked("proxy.hold")).toBe(0);
    await run("proxy.panel");
    await run("proxy.close");
    // パネルを閉じていても、リーダーから入れられる
    ui.length = 0;
    await run("proxy.hold");
    const scope = serve.proxy.get("pane:t1")!;
    expect(scope.holding).toBe(true);
    expect(proxy.panel()?.scope.holding).toBe(true);
    expect(ui).toContain("focusProxyPanel");
    await run("proxy.close");
    expect(scope.holding).toBe(false);
    await run("proxy.panel");
    expect(proxy.panel()?.scope.holding).toBe(false);
  });

  it("止まった要求が選ばれ、流す・書き換えて流す・捨てるを kisui serve に頼むと、次に古いものが選ばれる", async () => {
    const { f, serve, proxy, asked, flows, run } = await begun();
    await run("proxy.panel");
    await run("proxy.hold");
    const arrive = async (...ids: number[]) => {
      for (const id of ids) {
        const held = flow(id, { status: 0, state: "held" });
        serve.proxy.get("pane:t1")!.flows.push(held);
        serve.notify("proxy.flow", { scope: "pane:t1", flow: { ...held } });
      }
      await settle();
    };
    const selected = () => proxy.panel()?.selected;
    await arrive(1);
    expect(selected()).toBe(1);
    // 止めている要求を選んでいる間は、次に止まった要求に選び直さない
    await arrive(2, 3);
    expect(selected()).toBe(1);

    await proxy.releaseHeld("forward");
    await settle();
    expect(selected()).toBe(2);

    // 書き換えて流す：欄を開いて送ると、送り直すのではなく、止めた要求を書き換えて流す
    await proxy.startEdit();
    expect(proxy.panel()?.edit?.held).toBe(true);
    proxy.editDraft({ url: "https://example.com/edited" });
    await proxy.sendEdit();
    await settle();
    expect(asked("proxy.resend")).toBe(0);
    expect(proxy.panel()?.edit).toBeUndefined();
    expect(proxy.panel()?.scope.flows[1]?.edited).toBe(true);
    expect(selected()).toBe(3);

    // 捨てる。ほかに止めている要求が無ければ、選んだまま
    await proxy.releaseHeld("drop");
    await settle();
    expect(selected()).toBe(3);
    expect(flows("state")).toStrictEqual([
      [1, "pending"],
      [2, "pending"],
      [3, "failed"],
    ]);
    // 止めていない通信は、流せないと知らせる
    f.setFocusError(null);
    await proxy.releaseHeld("forward");
    expect(f.focusError()).not.toBeNull();
    expect(serve.released).toStrictEqual([
      { scope: "pane:t1", id: 1, action: "forward" },
      {
        scope: "pane:t1",
        id: 2,
        action: "edit",
        method: "GET",
        url: "https://example.com/edited",
        headers: [["Accept", "*/*"]],
        body: "",
      },
      { scope: "pane:t1", id: 3, action: "drop" },
    ]);
  });
});

it("CLI（kisui proxy。#517）が指した、出していないタブは、通し始め・止め・やめても、パネルを出さず、キーを動かさない", async () => {
  const x = tools(
    await start({
      serves: onLocal(["a", "b"], { capabilities: [...PROXY, "proxy.hold"] }),
    }),
  );
  const { f, ui, proxy, scopes } = x;
  const ref = { kind: "term", target: LOCAL, ws: "b", title: "" } as const;
  const before = proxy.subjectOf(ref);
  assert(before);
  const fails: unknown[] = [];
  const fail = (p: unknown) => void fails.push(p);
  // 通していないタブを止める・やめるのは、理由を返してできない（画面には出さない）
  expect(await proxy.holdOf(before, true, fail)).toBe(false);
  expect(await proxy.stopOf(before, fail)).toBe(false);
  expect(fails.length).toBe(2);
  expect(f.focusError()).toBeNull();
  ui.length = 0;
  const s = await proxy.openPanelOf(before, fail);
  assert(s);
  await settle();
  expect(scopes()).toStrictEqual(["pane:t1"]);
  // タブを指し直すと、通しているペインに当たる（続けて呼んでも、ペインは増えない）
  expect(proxy.subjectOf(ref)?.scope).toBe("pane:t1");
  expect(proxy.stateOf(s)).toStrictEqual({
    port: 40000,
    holding: false,
    held: 0,
  });
  // 出しているのは a なので、パネルは出ず、キーも動かない
  expect(proxy.panel()).toBeUndefined();
  expect(await proxy.holdOf(s, true, fail)).toBe(true);
  expect(proxy.stateOf(s)?.holding).toBe(true);
  expect(proxy.closePanelOf(s)).toBe(true);
  await settle();
  expect(proxy.stateOf(s)?.holding).toBe(false);
  expect(await proxy.stopOf(s, fail)).toBe(true);
  expect(proxy.stateOf(s)).toBeUndefined();
  expect(ui).not.toContain("focusProxyPanel");
  expect(ui).not.toContain("focusTerminal");
  expect(fails.length).toBe(2);
  // Database tab は通せない
  expect(
    proxy.subjectOf({
      kind: "db",
      id: "d1",
      target: LOCAL,
      connection: "main",
    }),
  ).toBeUndefined();
});

describe("kisui serve とのつなぎ", () => {
  it("プロキシの印の無い古い kisui serve では、できないと知らせる", async () => {
    const x = tools(await start({ serves: onLocal(["a"]) }));
    await x.run("proxy.panel");
    expect(x.f.focusError()).not.toBeNull();
    expect(x.asked("proxy.start")).toBe(0);
    expect(x.proxy.panel()).toBeUndefined();
  });

  it("つないだとき、通しているターミナルは通したまま戻り、前の Window のブラウザのタブの残りと、タブごとに通す版の残りは止める", async () => {
    const x = tools(
      launch({ serves: onLocal(["a"], { capabilities: PROXY }) }),
    );
    for (const [scope, termId] of [
      ["pane:t-a", "t-a"],
      ["browser:gone", undefined],
      ["ws:a", undefined],
    ] as const)
      x.serve.proxy.set(scope, {
        port: 41000,
        layers: ["http"],
        ...(termId ? { termId } : {}),
        flows: [flow(3)],
      });
    await settle();
    expect(x.proxy.proxied()).toBe(true);
    expect(x.scopes()).toStrictEqual(["pane:t-a"]);
    // パネルは閉じたまま。開くと、通し直さずに、記録が出る
    expect(x.proxy.panel()).toBeUndefined();
    await x.run("proxy.panel");
    expect(x.asked("proxy.start")).toBe(0);
    expect(x.flows("status")).toStrictEqual([[3, 200]]);
  });

  it("記録を読んでいる間に届いた知らせは、答えの一覧より進んでいれば当て、古ければ戻さない", async () => {
    const { serve, flows, run } = await begin();
    const pending = flow(1, { state: "pending", status: 0 });
    await run("proxy.panel");
    for (const [answer, late] of [
      [pending, flow(1)],
      [flow(1), pending],
    ] as const) {
      await run("proxy.stop");
      serve.proxy.get("pane:t1")!.flows = [answer, flow(2)];
      serve.lateFlow = late;
      await run("proxy.panel");
      expect(flows("state")).toStrictEqual([
        [1, "done"],
        [2, "done"],
      ]);
    }
  });
});
