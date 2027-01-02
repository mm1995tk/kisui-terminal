// 内蔵ブラウザの、URL の入力欄（URL バー・新しいタブのページの検索欄）に打ったものを、開く URL にする。DOM も Tauri も使わない。

/** `://` 付きの scheme で始まる（normalizeUrl と urlOrSearch が同じ判断をする）。 */
const HAS_SCHEME = /^[a-z][a-z0-9+.-]*:\/\//i;
/** `javascript:` などの、// の無い scheme（`localhost:3000` のようにポートが続くものは除く）。 */
const BARE_SCHEME = /^[a-z][a-z0-9+.-]*:(?!\d)/i;
/** scheme の無い入力が、localhost・`*.localhost`・127.0.0.1・[::1] で始まるか（http で開く）。 */
const isLocalHost = (s: string) =>
  /^((?:[a-z0-9-]+\.)*localhost|127\.0\.0\.1|\[::1\])(?=$|[:/?#])/i.test(s);

/**
 * URL の入力欄に打ったものを、開く URL にする。開けないもの（http と https 以外・host が無い・ユーザー名とパスワード入り・
 * 空白や制御文字を含む）は null。scheme を省くと https（localhost・`dev-vm.localhost`・127.0.0.1・[::1] は http）にする。
 */
function normalizeUrl(input: string): string | null {
  const s = input.trim();
  if (s === "" || s.length > 4096 || /[\s\u0000-\u001f\u007f]/.test(s))
    return null;
  let full = s;
  if (!HAS_SCHEME.test(s)) {
    if (BARE_SCHEME.test(s)) return null; // javascript: などの、// の無い scheme
    const local = isLocalHost(s);
    full = `${local ? "http" : "https"}://${s}`;
  }
  try {
    const u = new URL(full);
    if (u.protocol !== "http:" && u.protocol !== "https:") return null;
    if (!u.hostname || u.username || u.password) return null;
    return u.href;
  } catch {
    return null;
  }
}

/** URL バーで検索語を Google で探すときの URL の前の部分（#232。検索エンジンは選べない）。 */
const SEARCH_URL = "https://www.google.com/search?q=";
/** 検索語の長さの上限（これを超えた分は切り捨てる）。 */
const MAX_QUERY = 2048;

/**
 * URL バー（#232）に打ったものを、開く URL にする。URL なら normalizeUrl と同じに直し、URL でなければ Google の検索の URL にする。
 * 開けないもの（http と https 以外の scheme が明らかなもの・ユーザー名とパスワード入りなど）と空は null。
 * scheme を省いたものは、host に「.」がある（`example.com`）か、localhost・127.0.0.1・[::1] のときだけ URL と見なす。
 * 空白を含むもの・「.」の無い一語（`foo`）・`.` で終わるものなどは検索語にする。
 */
export function urlOrSearch(input: string): string | null {
  const s = input.trim();
  if (s === "") return null;
  // scheme が付いている（`://`）ものは、URL として開けるか開けないかだけ
  if (HAS_SCHEME.test(s)) return normalizeUrl(s);
  const oneWord = !/\s/.test(s);
  if (oneWord && looksLikeHost(s)) {
    const u = normalizeUrl(s);
    if (u !== null) return u;
  }
  // `javascript:` などの、// の無い scheme は検索語にしない（開けないものとして断る）
  if (oneWord && BARE_SCHEME.test(s)) return null;
  // 長すぎる検索語は切り詰めて探す（URL ではないので、URL の長さの上限で断らない）
  return SEARCH_URL + encodeURIComponent(s.slice(0, MAX_QUERY));
}

/** scheme の無い入力の host の部分が、URL らしいか（localhost 系か、「.」で区切った名前）。 */
function looksLikeHost(s: string): boolean {
  if (isLocalHost(s)) return true;
  const host = /^[^/?#]*/.exec(s)?.[0] ?? "";
  if (host.includes("@")) return false;
  const name = host.replace(/:\d*$/, "");
  if (!/^[^.\s:]+(\.[^.\s:]+)+$/.test(name)) return false;
  // 最後の「.」の後ろが、英字 2 字以上（com・dev・日本など）か xn-- で始まる名前か、IPv4 の 4 つ組のときだけ（`1.5` は検索）
  const last = name.slice(name.lastIndexOf(".") + 1);
  return (
    /^(\p{L}{2,}|xn--[a-z0-9-]+)$/iu.test(last) ||
    /^(\d{1,3}\.){3}\d{1,3}$/.test(name)
  );
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("urlOrSearch（URL か検索語か。#232）", () => {
    it.each([
      // scheme を省くと https。localhost などは http
      ["example.com", "https://example.com/"],
      ["example.dev", "https://example.dev/"],
      [" github.com/mm1995tk?q=1 ", "https://github.com/mm1995tk?q=1"],
      ["localhost", "http://localhost/"],
      ["localhost:3000", "http://localhost:3000/"],
      ["127.0.0.1:8080/x", "http://127.0.0.1:8080/x"],
      ["[::1]:5173", "http://[::1]:5173/"],
      ["app.dev-vm.localhost:3000/a", "http://app.dev-vm.localhost:3000/a"],
      ["192.168.0.1:8080", "https://192.168.0.1:8080/"],
      // localhost で始まる・終わるだけの名前は https
      ["notlocalhost.com", "https://notlocalhost.com/"],
      ["localhost.example.com", "https://localhost.example.com/"],
      ["http://a.example/", "http://a.example/"],
      ["HTTPS://A.example", "https://a.example/"],
    ])("URL として開く：%s は %s", (input, want) => {
      expect(urlOrSearch(input)).toBe(want);
    });

    it.each([
      ["空白を含む", "tauri 使い方", "tauri%20%E4%BD%BF%E3%81%84%E6%96%B9"],
      ["「.」の無い一語", "foo", "foo"],
      ["「.」で終わる", "hello.", "hello."],
      ["最後の「.」の後ろが英字でない", "1.5", "1.5"],
      ["URL の記号", "a&b=c", "a%26b%3Dc"],
      ["URL に見える語があっても、空白があれば", "a.com b", "a.com%20b"],
      ["メールアドレス", "user@example.com", "user%40example.com"],
    ])("Google で検索する：%s（%s）", (_, input, query) => {
      expect(urlOrSearch(input)).toBe(
        `https://www.google.com/search?q=${query}`,
      );
    });

    it("長すぎる検索語は切り詰める", () => {
      expect(urlOrSearch("あ".repeat(3000))).toBe(
        SEARCH_URL + encodeURIComponent("あ".repeat(MAX_QUERY)),
      );
    });

    it.each([
      "",
      "   ",
      "javascript:alert(1)",
      "localhost:abc",
      "data:text/html,hi",
      "file:///etc/passwd",
      "ftp://a.example/",
      "tauri://localhost/",
      "kisui-key://key?n=x",
      "https://user:pw@a.example/",
      "https://user@a.example/",
      "https://a.example/\nx",
    ])("開かない：%j", (input) => {
      expect(urlOrSearch(input)).toBeNull();
    });
  });
}
