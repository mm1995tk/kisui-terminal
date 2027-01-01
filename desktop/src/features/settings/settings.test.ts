import assert from "node:assert/strict";
import { after, before, describe, it } from "node:test";

import { setLang, T } from "../../i18n/index.ts";
import { SETTING_SECTIONS } from "./keys.ts";
import {
  changed,
  inputText,
  readInput,
  sameValue,
  settingSections,
  stepValue,
  valueOf,
  type SettingId,
} from "./settings.ts";

before(() => setLang("ja"));
after(() => setLang("en"));

const items = settingSections(["Basso", "Ping"]).flatMap((s) => s.items);
const setting = (id: SettingId) => items.find((s) => s.id === id)!;

describe("設定の項目", () => {
  it("区画の数は、番号のキーの数と合う（最後の 1 つは、ほかの Dialog を開く行）", () => {
    assert.equal(settingSections([]).length + 1, SETTING_SECTIONS);
  });

  it("名前・説明・例の文が、表にある", () => {
    for (const s of items)
      for (const key of [s.name, s.about, s.example])
        if (key) assert.notEqual(T(key), key);
  });
});

describe("今効く値", () => {
  it("config.local.toml、無ければ config.toml、無ければ元の値", () => {
    const gap = setting("gui.panes.gap");
    assert.equal(valueOf(gap, { base: 10, local: 0 }), 0);
    assert.equal(valueOf(gap, { base: 10 }), 10);
    assert.equal(valueOf(gap, {}), 6);
    assert.equal(changed({ base: 10 }), false);
    assert.equal(changed({ local: 0 }), true);
  });

  it("並びは中身で比べる", () => {
    assert.equal(sameValue(["a"], ["a"]), true);
    assert.equal(sameValue(["a"], ["b"]), false);
    assert.equal(sameValue(undefined, undefined), true);
  });

  it("一覧に出す言葉", () => {
    assert.equal(setting("ui-language").show("ja"), "日本語");
    assert.equal(setting("gui.notification.sound").show(""), "鳴らさない");
    assert.equal(setting("gui.notification.sound").show(undefined), "OS の音");
    assert.equal(setting("server.idle_stop_days").show(0), "止めない");
    assert.equal(
      setting("gui.browser.passkey_sites").show(["a.com", "b.com"]),
      "a.com b.com",
    );
  });
});

describe("前・次の値（h l）", () => {
  it("数は幅ずつ動き、端で止まる", () => {
    const h = setting("gui.sidebar.tabs-height");
    assert.equal(stepValue(h, {}, 1), 45);
    assert.equal(stepValue(h, { base: 88 }, 1), 90);
    assert.equal(stepValue(h, { base: 90 }, 1), undefined);
    assert.equal(stepValue(h, { local: 10 }, -1), undefined);
  });

  it("選ぶものは並びの順に動き、端で止まる。書いていない音からは、最初のもの（鳴らさない）へ", () => {
    const sound = setting("gui.notification.sound");
    assert.equal(stepValue(sound, {}, 1), "");
    assert.equal(stepValue(sound, { local: "" }, 1), "Basso");
    assert.equal(stepValue(sound, { local: "Ping" }, 1), undefined);
    assert.equal(stepValue(sound, { local: "" }, -1), undefined);
  });

  it("字で入れるものは動かない", () => {
    assert.equal(stepValue(setting("server.shell"), {}, 1), undefined);
  });
});

describe("入力欄の字を値にする", () => {
  it("空なら消す（null）。前後の空白は除く", () => {
    assert.deepEqual(readInput(setting("server.shell"), "  "), { value: null });
    assert.deepEqual(readInput(setting("server.shell"), " /bin/zsh "), {
      value: "/bin/zsh",
    });
  });

  it("数は、範囲の中の整数だけ", () => {
    const gap = setting("gui.panes.gap");
    assert.deepEqual(readInput(gap, "12"), { value: 12 });
    for (const bad of ["41", "-1", "1.5", "x"])
      assert.ok("error" in readInput(gap, bad), bad);
  });

  it("並びは、空白か , で区切る", () => {
    const sites = setting("gui.browser.passkey_sites");
    assert.deepEqual(readInput(sites, "a.com, b.com  c.com"), {
      value: ["a.com", "b.com", "c.com"],
    });
    assert.equal(inputText(["a.com", "b.com"]), "a.com b.com");
  });
});
