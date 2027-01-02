// 拡張機能の決まり（lib.js）：どのサイトの・どのタブの・どの Cookie を、いつ kisui-terminal に送るか。ブラウザの API は要らない。
import { describe, expect, it } from "vitest";

import { lib as K, plain } from "./support/extension.ts";

describe("サイト", () => {
  it.each([
    ["https://GitHub.com/login", "github.com"],
    ["http://localhost:3000/", "localhost"],
    ["about:blank", null],
    ["not a url", null],
  ])("hostOf は http(s) の host だけを小文字で返す：%s は %s", (url, want) => {
    expect(K.hostOf(url)).toBe(want);
  });

  it("combine は両方の受け口の答えをまとめ、待っているサイトに答えた受け口を覚える", () => {
    const sites = (sites: string[], waiting: object[]) => ({
      type: "sites",
      version: 1,
      sites,
      waiting,
    });
    const url = "https://github.com/login";
    const r = K.combine([
      { host: "a", reply: sites(["github.com"], []) },
      {
        host: "b",
        reply: sites(
          ["github.com", "dash.cloudflare.com"],
          [
            { site: "github.com", url },
            // sites に無いサイトの待ちは使わない
            { site: "evil.example", url: "https://evil.example/" },
          ],
        ),
      },
      { host: "c", reply: null },
      { host: "d", reply: { type: "error", code: "not-running" } },
    ]);
    expect([...r.sites]).toStrictEqual(["dash.cloudflare.com", "github.com"]);
    expect(plain([...r.waiting])).toStrictEqual([
      ["github.com", { host: "b", url }],
    ]);
  });

  it("matchPatterns は https のそのサイトだけ。.google.com はサブドメインも", () => {
    expect([...K.matchPatterns(["github.com", ".google.com"])]).toStrictEqual([
      "https://github.com/*",
      "https://*.google.com/*",
    ]);
  });

  // kisui-terminal の passkey.rs と同じ決まり
  it.each([
    ["github.com", "github.com", true],
    ["gist.github.com", "github.com", false],
    ["google.com", ".google.com", true],
    ["a.b.google.com", ".google.com", true],
    ["evilgoogle.com", ".google.com", false],
    ["google.com.evil.example", ".google.com", false],
  ])("inSite：%s は %s に当たるか：%s", (host, site, want) => {
    expect(K.inSite(host, site)).toBe(want);
  });

  it.each([
    // host と完全に同じもの、次に細かいもの
    ["accounts.google.com", "accounts.google.com"],
    ["x.mail.google.com", ".mail.google.com"],
    ["myaccount.google.com", ".google.com"],
    ["example.com", null],
    [null, null],
  ])("siteOf：%s に当たる項目は %s", (host, want) => {
    const sites = [".google.com", ".mail.google.com", "accounts.google.com"];
    expect(K.siteOf(host, sites)).toBe(want);
  });
});

describe("kisui-terminal が開いたタブ", () => {
  it("waitingSiteOf は、当たる項目のうち待っているものを選ぶ（2 つの版の passkey_sites が違うとき）", () => {
    // 普通の版が .google.com で待ち、nightly 版の設定に accounts.google.com がある
    const sites = [".google.com", "accounts.google.com"];
    const wait = { host: "h", url: "https://accounts.google.com/" };
    const waiting = new Map([[".google.com", wait]]);
    const of = (host: string, w = waiting) => K.waitingSiteOf(host, sites, w);
    expect(of("accounts.google.com")).toBe(".google.com");
    expect(of("example.com")).toBeNull();
    expect(of("accounts.google.com", new Map())).toBeNull();
    expect(
      plain(
        K.openedByKisui({
          url: "https://accounts.google.com/v3/signin",
          createdAt: 0,
          now: 1000,
          sites,
          waiting,
        }),
      ),
    ).toStrictEqual({ site: ".google.com", ...wait });
  });

  it("openedByKisui は、できたばかりのタブが待っているサイトを開いたときだけ", () => {
    const wait = { host: "h", url: "https://github.com/login" };
    const opened = (url: string, now: number) =>
      K.openedByKisui({
        url,
        now,
        createdAt: 0,
        sites: ["github.com"],
        waiting: new Map([["github.com", wait]]),
      });
    expect(plain(opened("https://github.com/session", 1000))).toStrictEqual({
      site: "github.com",
      ...wait,
    });
    expect(opened("https://gist.github.com/", 1000)).toBeNull();
    expect(opened("https://github.com/", K.NEW_TAB_MS + 1)).toBeNull();
  });
});

describe("送る Cookie", () => {
  it.each([
    ["host だけのもの", "dash.cloudflare.com", true, true],
    ["上のドメインのもの", ".cloudflare.com", false, true],
    ["上のドメインでも、host だけのもの", "cloudflare.com", true, false],
    ["下のドメインのもの", "x.dash.cloudflare.com", true, false],
    ["ほかのサイトのもの", "example.com", false, false],
    ["TLD だけのもの", ".com", false, false],
  ])(
    "appliesTo は kisui-terminal が受けるのと同じ決まり（dash.cloudflare.com）：%s",
    (_, domain, hostOnly, want) => {
      expect(K.appliesTo({ domain, hostOnly }, "dash.cloudflare.com")).toBe(
        want,
      );
    },
  );

  it.each([
    [".google.com", false, true],
    ["google.com", true, true],
    ["myaccount.google.com", true, true],
    ["evilgoogle.com", true, false],
    [".com", false, false],
  ])(
    "appliesTo の .google.com の書き方は、google.com とその下のドメインのもの：%s",
    (domain, hostOnly, want) => {
      expect(K.appliesTo({ domain, hostOnly }, ".google.com")).toBe(want);
    },
  );

  const cookie = { domain: "github.com", hostOnly: true, path: "/" };

  it("pickCookies は、サイトに送られるものを、重ねずに取り決めの形にする", () => {
    const session = {
      ...cookie,
      name: "user_session",
      value: "v",
      secure: true,
      httpOnly: true,
      sameSite: "lax",
      session: false,
      expirationDate: 1790000000.5,
    };
    const out = K.pickCookies(
      [
        { ...session, storeId: "0" },
        // url と domain の両方で読むと同じものが 2 回来る
        { ...cookie, name: "user_session", value: "v" },
        { ...cookie, name: "_gh", value: "s", domain: "gist.github.com" },
        {
          ...cookie,
          name: "_octo",
          value: "o",
          domain: ".github.com",
          hostOnly: false,
        },
      ],
      "github.com",
    );
    expect(plain(out[0])).toStrictEqual(session);
    expect(out.map((c: any) => c.name)).toEqual(["user_session", "_octo"]);
  });

  it("pickCookies は上限で切る", () => {
    const many = Array.from({ length: K.MAX_COOKIES + 1 }, (_, i) => ({
      ...cookie,
      name: `c${i}`,
      value: "v",
    }));
    expect(K.pickCookies(many, "github.com").length).toBe(K.MAX_COOKIES);
  });
});

describe("送るとき", () => {
  it("settled は、読み込みが済み、Cookie が止まってから。長く落ち着かなくても、上限で送る", () => {
    const settled = (now: number, over = {}) =>
      K.settled({
        successAt: 1000,
        lastCookieChange: 0,
        tabComplete: true,
        now,
        ...over,
      });
    // パスキーの直後は待つ
    const quiet = 1000 + K.SETTLE_MIN_MS;
    expect(settled(quiet - 1)).toBe(false);
    expect(settled(quiet)).toBe(true);
    expect(settled(quiet, { tabComplete: false })).toBe(false);
    // Cookie が変わったばかりなら待つ
    const changed = { lastCookieChange: 2500 };
    expect(settled(2500 + K.SETTLE_QUIET_MS - 1, changed)).toBe(false);
    expect(settled(2500 + K.SETTLE_QUIET_MS, changed)).toBe(true);
    const never = { tabComplete: false, lastCookieChange: 1e12 };
    expect(settled(1000 + K.SETTLE_MAX_MS, never)).toBe(true);
  });

  it.each([
    "https://github.com/login",
    "https://github.com/login?return_to=%2Fsettings",
    "https://github.com/session",
    "https://github.com/sessions/two-factor/app",
    "https://github.com/sessions/verified-device",
    "https://accounts.google.com/v3/signin/challenge/totp",
    "https://accounts.google.com/CheckCookie",
    "https://dash.cloudflare.com/two-factor",
    "https://example.com/u/mfa-otp-challenge",
    "https://example.com/oauth/authorize",
    "not a url",
  ])("loginLike：ログインの途中らしいページ（#438）：%s", (url) => {
    expect(K.loginLike(url)).toBe(true);
  });

  it.each([
    "https://github.com/",
    "https://github.com/settings/profile",
    "https://github.com/mm1995tk/kisui-terminal",
    "https://myaccount.google.com/",
    "https://mail.google.com/mail/u/0/",
    "https://dash.cloudflare.com/0123abcd/home",
  ])("loginLike：ログインの途中ではないページ（#438）：%s", (url) => {
    expect(K.loginLike(url)).toBe(false);
  });

  const LOGIN = "https://github.com/login";
  const SETTINGS = "https://github.com/settings";
  it.each([
    [LOGIN, "https://github.com/", false, "landed"],
    [LOGIN, LOGIN, false, "login"],
    [LOGIN, "https://github.com/sessions/two-factor/app", false, "login"],
    [LOGIN, "https://gist.github.com/", false, "outside"],
    [LOGIN, "https://example.com/", false, "outside"],
    // 開いた URL のまま（リーダーの `o s` で開いたページ）は送らない。ログインのページを通って戻ってきたら送る
    [SETTINGS, `${SETTINGS}#x`, false, "opened"],
    [SETTINGS, SETTINGS, true, "landed"],
  ])(
    "landing は、ログインを終えて着いたらしいページだけを landed にする（#438）：%s を開いて %s（ログインのページを通ったか %s）は %s",
    (openedUrl, url, passedLogin, want) => {
      expect(
        K.landing({ url, openedUrl, passedLogin, site: "github.com" }),
      ).toBe(want);
    },
  );

  it("landing は、.google.com で待っていれば、myaccount.google.com に着いたら landed", () => {
    expect(
      K.landing({
        url: "https://myaccount.google.com/",
        openedUrl: "https://accounts.google.com/v3/signin/identifier",
        site: ".google.com",
        passedLogin: true,
      }),
    ).toBe("landed");
  });
});
