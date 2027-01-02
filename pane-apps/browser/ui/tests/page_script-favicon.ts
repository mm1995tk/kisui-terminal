// native 側が内蔵ブラウザのページの中で動かす、favicon のスクリプト（pane-apps/browser/native/src/browser_favicon.js。#237）の、候補の順。
// スクリプトは関数の本体として動く（モジュールではない）ので、同じように関数の本体にして candidates を取り出す。
import { readFileSync } from "node:fs";

import { expect, it } from "vitest";

interface Link {
  rel: string;
  sizes: string;
  type: string;
  href: string;
}

const src = readFileSync(
  "pane-apps/browser/native/src/browser_favicon.js",
  "utf8",
);
const candidates = new Function(`${src}\nreturn candidates;`)() as (
  links: Link[],
  base: string,
) => string[];

const link = (rel: string, href: string, more: Partial<Link> = {}): Link => ({
  rel,
  href,
  sizes: "",
  type: "",
  ...more,
});

it.each<[string, Link[], string[]]>([
  [
    "32×32 か SVG の icon を先に、残りの icon を後に書いたものから、apple-touch-icon、/favicon.ico の順",
    [
      link("icon", "/16.png", { sizes: "16x16" }),
      link("apple-touch-icon", "/touch.png"),
      link("shortcut icon", "/old.ico"),
      link("icon", "/32.png", { sizes: "32x32" }),
      link("icon", "/i.svg", { type: "image/svg+xml" }),
      link("stylesheet", "/s.css"),
    ],
    [
      "https://a.example/32.png",
      "https://a.example/i.svg",
      "https://a.example/old.ico",
      "https://a.example/16.png",
      "https://a.example/touch.png",
      "https://a.example/favicon.ico",
    ],
  ],
  [
    "相対の URL はページから解く。http・https・data: だけ。重なりは除く",
    [
      link("icon", "img/a.png"),
      link("icon", "javascript:alert(1)"),
      link("icon", "file:///etc/passwd"),
      link("icon", "data:image/png;base64,AAAA"),
      link("ICON", "/favicon.ico"),
    ],
    [
      "https://a.example/favicon.ico",
      "data:image/png;base64,AAAA",
      "https://a.example/dir/img/a.png",
    ],
  ],
  [
    "<link> が無ければ /favicon.ico だけ",
    [],
    ["https://a.example/favicon.ico"],
  ],
])("%s", (_, links, want) => {
  expect(candidates(links, "https://a.example/dir/page")).toStrictEqual(want);
});
