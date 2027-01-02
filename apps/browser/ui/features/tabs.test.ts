import { describe, expect, it } from "vitest";

import {
  addTab,
  closeTab,
  EMPTY_TABS,
  fromStored,
  newTabId,
  normalizeUrl,
  urlOrSearch,
  tabTitle,
  toStored,
  updateTab,
  validTabId,
  type BrowserTab,
  type TabsState,
} from "./tabs.ts";

const tab = (id: string, workspace = "w1", target = "@local"): BrowserTab => ({
  id,
  target,
  workspace,
  url: `https://${id}.example/`,
  title: "",
});

/** a・b・c・d。 */
const three = (): TabsState =>
  [tab("a"), tab("b"), tab("c"), tab("d", "w2")].reduce(addTab, EMPTY_TABS);

describe("内蔵ブラウザのタブ", () => {
  it("閉じると外れる。無いタブなら、同じものを返す", () => {
    const s = closeTab(three(), "b");
    expect(s.tabs.map((t) => t.id)).toStrictEqual(["a", "c", "d"]);
    expect(closeTab(s, "nope")).toBe(s);
  });

  it("URL と題を書き換える。変わらなければ同じものを返す", () => {
    const s = three();
    const t = updateTab(s, "a", { url: "https://x.example/", title: "X" });
    expect(t.tabs[0].url).toBe("https://x.example/");
    expect(t.tabs[0].title).toBe("X");
    expect(updateTab(t, "a", { title: "X" })).toBe(t);
    expect(updateTab(t, "nope", { title: "Y" })).toBe(t);
  });

  it("favicon を書き換え、消す。覚える形には書かない（#237）", () => {
    const icon = "data:image/png;base64,AAAA";
    const t = updateTab(three(), "a", { favicon: icon });
    expect(t.tabs[0].favicon).toBe(icon);
    expect(updateTab(t, "a", { favicon: icon })).toBe(t);
    expect(
      updateTab(t, "a", { favicon: undefined }).tabs[0].favicon,
    ).toBeUndefined();
    expect(!JSON.stringify(toStored(t)).includes(icon)).toBeTruthy();
  });

  it("読み込みの失敗を持たせ、消す。覚える形には書かない（#432）", () => {
    const error = {
      url: "https://bad.example/secret?token=1",
      reason: "cert-untrusted" as const,
      detail: "x",
    };
    const t = updateTab(three(), "a", { loadError: error });
    expect(t.tabs[0].loadError).toBe(error);
    expect(updateTab(t, "a", { loadError: error })).toBe(t);
    expect(
      updateTab(t, "a", { loadError: undefined }).tabs[0].loadError,
    ).toBeUndefined();
    expect(!JSON.stringify(toStored(t)).includes("secret")).toBeTruthy();
  });

  it("Detached Window にあるかを書き換える。覚える形には書かない（#608。再起動したら Main Window のタブに戻る）", () => {
    const t = updateTab(three(), "a", { detached: "detached-1" });
    expect(t.tabs[0].detached).toBe("detached-1");
    expect(updateTab(t, "a", { detached: "detached-1" })).toBe(t);
    expect(!JSON.stringify(toStored(t)).includes("detached")).toBeTruthy();
    const back = updateTab(t, "a", { detached: undefined });
    expect(back.tabs[0].detached).toBeUndefined();
    // 知らないタブ（もう閉じたタブ）の知らせは、何も変えない
    expect(updateTab(t, "nope", { detached: "detached-1" })).toBe(t);
  });

  it("タブの名前は、つけた名前、無ければページの題、それも無ければ host", () => {
    const t = { ...tab("a"), title: "Page" };
    expect(tabTitle(t, "Mine")).toBe("Mine");
    expect(tabTitle(t, "")).toBe("Page");
    expect(tabTitle({ ...t, title: "" })).toBe("a.example");
  });

  it("覚える形に直して戻すと、タブが戻る。畳んだ印は native 側に書かない", () => {
    const s = three();
    const stored = toStored(s);
    expect(stored.collapsed).toStrictEqual([]);
    const back = fromStored(JSON.parse(JSON.stringify(stored)));
    expect(back.tabs).toStrictEqual(s.tabs);
  });

  it("表示の大きさ（#205）はタブごとに覚え、百分率で書く。元の大きさと選べない値は書かない・読まない", () => {
    let s = updateTab(three(), "a", { zoom: 1.25 });
    s = updateTab(s, "b", { zoom: 0.7 });
    expect(updateTab(s, "a", { zoom: 1.25 })).toBe(s);
    const stored = toStored(s);
    expect(stored.tabs[0].zoom).toBe(125);
    expect(stored.tabs[1].zoom).toBe(70);
    expect(!("zoom" in stored.tabs[2])).toBeTruthy();
    const back = fromStored(JSON.parse(JSON.stringify(stored)));
    expect(back.tabs.map((t) => t.zoom)).toStrictEqual([
      1.25,
      0.7,
      undefined,
      undefined,
    ]);
    const odd = fromStored({
      tabs: [
        {
          id: "a",
          target: "@local",
          workspace: "w",
          url: "https://a/",
          zoom: 133,
        },
        {
          id: "b",
          target: "@local",
          workspace: "w",
          url: "https://b/",
          zoom: 100,
        },
        {
          id: "c",
          target: "@local",
          workspace: "w",
          url: "https://c/",
          zoom: "2",
        },
      ],
    });
    expect(odd.tabs.map((t) => t.zoom)).toStrictEqual([
      undefined,
      undefined,
      undefined,
    ]);
  });

  it("覚えていたものの、形の違うもの・重なり・使えない id は捨てる", () => {
    const got = fromStored({
      tabs: [
        { id: "a", target: "@local", workspace: "w", url: "https://a/" },
        { id: "a", target: "@local", workspace: "w", url: "https://b/" },
        { id: "bad id", target: "@local", workspace: "w", url: "https://c/" },
        { id: "n", target: 1, workspace: "w", url: "https://d/" },
        "x",
      ],
    });
    expect(got.tabs.map((t) => [t.id, t.url, t.title])).toStrictEqual([
      ["a", "https://a/", ""],
    ]);
    expect(fromStored(null)).toStrictEqual(EMPTY_TABS);
    expect(fromStored({ tabs: "x" }).tabs).toStrictEqual([]);
  });

  it("シークレットのタブは覚えない（#204）", () => {
    let s = addTab(EMPTY_TABS, tab("a"));
    s = addTab(s, { ...tab("b"), incognito: true });
    s = addTab(s, { ...tab("c"), opener: "b", incognito: true, made: true });
    expect(toStored(s).tabs.map((t) => t.id)).toStrictEqual(["a"]);
    // 覚える形に、シークレット・開いた元・作ってあるかは入れない
    expect(Object.keys(toStored(s).tabs[0]).sort()).toStrictEqual([
      "id",
      "target",
      "title",
      "url",
      "workspace",
    ]);
  });

  it("新しいタブの id は、native 側のラベルに使える形", () => {
    for (let i = 0; i < 20; i++) expect(validTabId(newTabId())).toBeTruthy();
    expect(newTabId(() => 0)).toBe("t000000000000");
    expect(validTabId("a/b")).toBe(false);
    expect(validTabId("")).toBe(false);
  });
});

describe("URL の入力欄", () => {
  it("scheme を省くと https。localhost などは http", () => {
    expect(normalizeUrl("example.com")).toBe("https://example.com/");
    expect(normalizeUrl("  github.com/mm1995tk?q=1 ")).toBe(
      "https://github.com/mm1995tk?q=1",
    );
    expect(normalizeUrl("localhost:3000")).toBe("http://localhost:3000/");
    expect(normalizeUrl("127.0.0.1:8080/x")).toBe("http://127.0.0.1:8080/x");
    expect(normalizeUrl("[::1]:5173")).toBe("http://[::1]:5173/");
    expect(normalizeUrl("localhost")).toBe("http://localhost/");
    expect(normalizeUrl("dev-vm.localhost:3000/a")).toBe(
      "http://dev-vm.localhost:3000/a",
    );
    // localhost で始まる・終わるだけの名前は https
    expect(normalizeUrl("notlocalhost.com")).toBe("https://notlocalhost.com/");
    expect(normalizeUrl("localhost.example.com")).toBe(
      "https://localhost.example.com/",
    );
    expect(normalizeUrl("http://a.example/")).toBe("http://a.example/");
    expect(normalizeUrl("HTTPS://A.example")).toBe("https://a.example/");
  });

  it("http と https 以外、host の無いもの、ユーザー名とパスワード入り、空白入りは開かない", () => {
    for (const bad of [
      "",
      "   ",
      "javascript:alert(1)",
      "file:///etc/passwd",
      "data:text/html,hi",
      "tauri://localhost/",
      "kisui-key://key?n=x",
      "ftp://a.example/",
      "https://user:pw@a.example/",
      "user@a.example",
      "a b.example",
      "https://a.example/\nx",
    ])
      expect(normalizeUrl(bad), JSON.stringify(bad)).toBeNull();
  });
});

describe("URL バー（#232）：URL か検索語か", () => {
  it("URL は normalizeUrl と同じに開く", () => {
    expect(urlOrSearch("example.com")).toBe("https://example.com/");
    expect(urlOrSearch(" github.com/mm1995tk?q=1 ")).toBe(
      "https://github.com/mm1995tk?q=1",
    );
    expect(urlOrSearch("localhost:3000")).toBe("http://localhost:3000/");
    expect(urlOrSearch("127.0.0.1:8080/x")).toBe("http://127.0.0.1:8080/x");
    expect(urlOrSearch("[::1]:5173")).toBe("http://[::1]:5173/");
    expect(urlOrSearch("localhost")).toBe("http://localhost/");
    expect(urlOrSearch("app.dev-vm.localhost:3000")).toBe(
      "http://app.dev-vm.localhost:3000/",
    );
    expect(urlOrSearch("http://a.example/")).toBe("http://a.example/");
  });

  it("空白を含む・「.」の無い一語・「.」で終わるものは Google で検索する", () => {
    expect(urlOrSearch("tauri webview 使い方")).toBe(
      "https://www.google.com/search?q=tauri%20webview%20%E4%BD%BF%E3%81%84%E6%96%B9",
    );
    expect(urlOrSearch("foo")).toBe("https://www.google.com/search?q=foo");
    expect(urlOrSearch("hello.")).toBe(
      "https://www.google.com/search?q=hello.",
    );
    expect(urlOrSearch("a&b=c")).toBe(
      "https://www.google.com/search?q=a%26b%3Dc",
    );
    // 空白があれば、URL に見える語を含んでいても検索
    expect(urlOrSearch("example.com foo")).toBe(
      "https://www.google.com/search?q=example.com%20foo",
    );
    expect(urlOrSearch("user@example.com")).toBe(
      "https://www.google.com/search?q=user%40example.com",
    );
  });

  it("最後の「.」の後ろが英字でないもの（1.5）は検索、IPv4 の 4 つ組は URL。長すぎる検索語は切り詰める", () => {
    expect(urlOrSearch("1.5")).toBe("https://www.google.com/search?q=1.5");
    expect(urlOrSearch("192.168.0.1:8080")).toBe("https://192.168.0.1:8080/");
    expect(urlOrSearch("example.dev")).toBe("https://example.dev/");
    const long = urlOrSearch("a ".repeat(3000));
    expect(long?.startsWith("https://www.google.com/search?q=")).toBeTruthy();
    expect(long!.length < 7000).toBeTruthy();
  });

  it("開けないもの・空は null", () => {
    for (const bad of [
      "",
      "  ",
      "javascript:alert(1)",
      "file:///etc/passwd",
      "data:text/html,hi",
      "https://user:pw@a.example/",
    ])
      expect(urlOrSearch(bad), JSON.stringify(bad)).toBeNull();
  });
});
