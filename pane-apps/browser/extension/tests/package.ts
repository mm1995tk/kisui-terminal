// 拡張機能の manifest・訳と、配る形（build.mjs が作るフォルダと zip）。
import { mkdtempSync, readdirSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { basename, join } from "node:path";
import { inflateRawSync } from "node:zlib";

import { afterAll, beforeAll, describe, expect, it } from "vitest";

// @ts-ignore 型の無い Node のスクリプト
import { build } from "../build.mjs";
import { dir, lib, read } from "./support/extension.ts";

const manifest = JSON.parse(read("manifest.json"));

describe("manifest", () => {
  const passkeyRs = readFileSync(
    "pane-apps/browser/native/src/passkey.rs",
    "utf8",
  );

  it("拡張機能の id と受け口の名前は、kisui-terminal の受け口（passkey.rs）と同じ", () => {
    const id = /FIREFOX_EXTENSION_ID: &str = "([^"]+)"/.exec(passkeyRs)?.[1];
    expect(manifest.browser_specific_settings.gecko.id).toBe(id);
    const hosts = passkeyRs.matchAll(
      /const (?:STABLE|NIGHTLY): &str = "([^"]+)"/g,
    );
    expect([...lib.HOSTS]).toStrictEqual([...hosts].map((m) => m[1]));
  });

  it("host の権限は https だけで、頼み直す権限（background.js の ORIGINS）と同じ", () => {
    // http は持たない。Secure の付かない Cookie も https の権限で読める（background.js の ORIGINS の説明）
    expect(manifest.host_permissions).toStrictEqual(["https://*/*"]);
    const origins = /const ORIGINS = (\[[^\]]*\]);/.exec(read("background.js"));
    expect(JSON.parse(origins![1]!)).toStrictEqual(manifest.host_permissions);
  });

  it("Firefox の形（background は scripts で、lib.js を先に読む）", () => {
    expect(manifest.background).toStrictEqual({
      scripts: ["lib.js", "background.js"],
    });
    expect(manifest.key).toBeUndefined();
  });
});

it("訳は en と ja で同じ鍵を持ち、使う鍵がすべてある", () => {
  const [en, ja] = ["en", "ja"].map((l) =>
    JSON.parse(read(`_locales/${l}/messages.json`)),
  );
  expect(Object.keys(en).sort()).toStrictEqual(Object.keys(ja).sort());
  const keys = (src: string, re: RegExp) =>
    [...src.matchAll(re)].map((m) => m[1]!);
  const used = [
    ...keys(read("manifest.json"), /__MSG_(\w+)__/g),
    ...keys(
      read("background.js"),
      /(?:getMessage\(|: )"((?:error|action)\w*)"/g,
    ),
  ];
  expect(Object.keys(en)).toEqual(expect.arrayContaining(used));
  // 名前と短い説明の長さの上限（長すぎるとストアが断る）
  for (const t of [en, ja]) {
    expect([...t.extensionName.message].length).toBeLessThanOrEqual(75);
    expect([...t.extensionDescription.message].length).toBeLessThanOrEqual(132);
  }
});

// AMO に出すとき、CI（.github/workflows/amo.yml）が release-notes.json から manifest の版のリリースノートを送る。
// 版を上げたのにノートが無いと公開のジョブが落ちるので、ここで先に止める
it("release-notes.json に manifest の版のリリースノートが英語と日本語である", () => {
  const notes = JSON.parse(read("release-notes.json"))[manifest.version];
  for (const locale of ["en-US", "ja"])
    expect(notes?.[locale], locale).toMatch(/\S/);
});

describe("build.mjs", () => {
  let out: string;
  beforeAll(() => {
    out = mkdtempSync(join(tmpdir(), "kisui-ext-"));
  });
  afterAll(() => rmSync(out, { recursive: true, force: true }));

  /** zip の中身。 */
  function unzip(buf: Buffer) {
    const files = new Map<string, string>();
    let p = 0;
    while (buf.readUInt32LE(p) === 0x04034b50) {
      const size = buf.readUInt32LE(p + 18);
      const nlen = buf.readUInt16LE(p + 26);
      const start = p + 30 + nlen + buf.readUInt16LE(p + 28);
      files.set(
        buf.toString("utf8", p + 30, p + 30 + nlen),
        inflateRawSync(buf.subarray(start, start + size)).toString("base64"),
      );
      p = start + size;
    }
    return files;
  }

  it("firefox/ と zip を作る。中身は同じで、拡張機能のファイルそのもの。manifest の指すファイルがそろい、リリースノートは入らない", () => {
    const made = build(join(out, "a"));
    const name = `kisui-terminal-firefox-${manifest.version}.zip`;
    expect(basename(made)).toBe(name);
    expect(readdirSync(join(out, "a")).sort()).toStrictEqual(["firefox", name]);
    const files = unzip(readFileSync(made));
    for (const [f, data] of files) {
      for (const from of [dir, join(out, "a/firefox")])
        expect(readFileSync(join(from, f), "base64"), f).toBe(data);
    }
    expect([...files.keys()]).toEqual(
      expect.arrayContaining([
        "manifest.json",
        ...Object.values(manifest.icons),
        ...Object.values(manifest.action.default_icon),
        ...manifest.background.scripts,
        "page.js",
        "relay.js",
        "_locales/en/messages.json",
        "_locales/ja/messages.json",
      ]),
    );
    expect(files.has("release-notes.json")).toBe(false);
  });

  it("同じソースからは同じ zip", () => {
    expect(readFileSync(build(join(out, "b")))).toStrictEqual(
      readFileSync(build(join(out, "c"))),
    );
  });
});
