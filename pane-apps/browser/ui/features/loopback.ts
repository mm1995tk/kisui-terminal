// 通信を記録するプロキシ（#409）に通しているタブで、ループバック（localhost・127.0.0.1 など）のページを開くときの、別名（設計は
// docs/design/browser-and-proxy.md の「localhost のページ」）。DOM も Tauri も使わない。
//
// macOS の WebView は、ループバック宛ての通信をプロキシに渡さない。そこでページは、プロキシだけが知っている別名のホスト
// （base。`k<でたらめな字>.localhost`。proxy.start が返す）で開く。プロキシが、別名を元のホストに戻して送る。
// 別名は人に見せない：タブは元の URL を覚え、ページから届いた URL は fromAlias で戻してから書く。
//
// 同じ対応を、プロキシ（Go の app/core/proxy/loopback.go）と、ページに入れるスクリプト（browser_loopback.js）も持つ。
// app/core/proxy/testdata/loopback.json の例で、Go とここの両方を確かめる。

/** host が、base の別名か。 */
const isAlias = (host: string, base: string) =>
  host === base || host.endsWith(`.${base}`);

/** ホスト（URL.hostname の形）の別名。ループバックでない・もう別名なら undefined。 */
function aliasOf(hostname: string, base: string): string | undefined {
  const h = hostname.replace(/\.$/, "");
  if (isAlias(h, base)) return undefined;
  if (h === "localhost") return base;
  if (h.endsWith(".localhost")) return h.replace(/localhost$/, base);
  if (/^127(\.\d+){3}$|^0\.0\.0\.0$/.test(h))
    return `ip4--${h.replaceAll(".", "-")}.${base}`;
  return h === "[::1]" ? `ip6--1.${base}` : undefined;
}

/** 別名のホストの、元のホスト。別名でなければ undefined。 */
function originalOf(host: string, base: string): string | undefined {
  if (!isAlias(host, base)) return undefined;
  const label = host.slice(0, -base.length).replace(/\.$/, "");
  if (label === "ip6--1") return "[::1]";
  const ip = /^ip4--(\d+-\d+-\d+-\d+)$/.exec(label)?.[1];
  if (ip !== undefined) return ip.replaceAll("-", ".");
  return label === "" ? "localhost" : `${label}.localhost`;
}

/** URL のホストだけを替える。ほかはそのまま。 */
function withHost(
  url: string,
  change: (hostname: string) => string | undefined,
): string {
  let u: URL;
  try {
    u = new URL(url);
  } catch {
    return url;
  }
  if (u.protocol !== "http:" && u.protocol !== "https:") return url;
  const to = change(u.hostname);
  if (to === undefined) return url;
  u.hostname = to;
  return u.href;
}

/** http(s) のループバックの URL か（どのマシンにつなぐかで、開くページが変わるもの）。 */
export const isLoopback = (url: string): boolean =>
  // base は、aliasOf がどのホストにも別名と取り違えない、使えないホスト名
  toAlias(url, "x.invalid") !== url;

/** ループバックの URL を、別名の URL にする。ほかの URL はそのまま返す。 */
export const toAlias = (url: string, base: string): string =>
  withHost(url, (h) => aliasOf(h, base));

/** 別名の URL を、元の URL に戻す。base は、使ったことのある別名の土台（どれの別名でもなければ、そのまま返す）。 */
export function fromAlias(url: string, bases: Iterable<string>): string {
  let out = url;
  for (const base of bases) out = withHost(out, (h) => originalOf(h, base));
  return out;
}

/** URL のポート（省いていれば、既定のポート）。 */
export function portOfUrl(url: string): number {
  const u = new URL(url);
  return u.port === "" ? (u.protocol === "https:" ? 443 : 80) : Number(u.port);
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;
  const { readFileSync } = await import("node:fs");

  /** プロキシ（Go）と同じ例。 */
  const cases = JSON.parse(
    readFileSync("app/core/proxy/testdata/loopback.json", "utf8"),
  ) as { base: string; aliases: [string, string][]; others: string[] };

  describe("ループバックの別名", () => {
    it("プロキシ（Go）と同じ別名を付け、元の URL に戻す", () => {
      for (const [original, alias] of cases.aliases) {
        expect(toAlias(original, cases.base)).toBe(alias);
        expect(fromAlias(alias, [cases.base])).toBe(original);
      }
    });

    it("ループバックでない URL・もう別名の URL は変えない", () => {
      for (const url of cases.others)
        expect(toAlias(url, cases.base)).toBe(url);
      expect(toAlias("about:blank", cases.base)).toBe("about:blank");
      expect(toAlias("not a url", cases.base)).toBe("not a url");
    });

    it("前に使った別名も戻す。知らない別名は変えない", () => {
      const url = "http://kold.localhost:3000/a?b=1#c";
      expect(fromAlias(url, ["knew.localhost", "kold.localhost"])).toBe(
        "http://localhost:3000/a?b=1#c",
      );
      expect(fromAlias(url, [])).toBe(url);
    });

    it("ループバックの URL かを見分ける", () => {
      for (const [original] of cases.aliases)
        expect(isLoopback(original), original).toBe(true);
      for (const url of [
        "https://example.com/",
        "about:blank",
        "",
        "not a url",
      ])
        expect(isLoopback(url), url).toBe(false);
    });

    it("省いたポートは、既定のポート", () => {
      expect(portOfUrl("http://localhost/")).toBe(80);
      expect(portOfUrl("https://localhost/")).toBe(443);
      expect(portOfUrl("http://localhost:3000/")).toBe(3000);
    });
  });
}
