import { afterAll, beforeAll, describe, expect, it } from "vitest";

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

beforeAll(() => setLang("ja"));
afterAll(() => setLang("en"));

const items = settingSections(["Basso", "Ping"]).flatMap((s) => s.items);
const setting = (id: SettingId) => items.find((s) => s.id === id)!;

describe("設定の項目", () => {
  it("区画の数は、番号のキーの数と合う（最後の 1 つは、ほかの Dialog を開く行）", () => {
    expect(settingSections([]).length + 1).toBe(SETTING_SECTIONS);
  });

  it("名前・説明・例の文が、表にある", () => {
    for (const s of items)
      for (const key of [s.name, s.about, s.example])
        if (key) expect(T(key)).not.toBe(key);
  });
});

describe("今効く値", () => {
  it("config.local.toml、無ければ config.toml、無ければ元の値", () => {
    const gap = setting("gui.panes.gap");
    expect(valueOf(gap, { base: 10, local: 0 })).toBe(0);
    expect(valueOf(gap, { base: 10 })).toBe(10);
    expect(valueOf(gap, {})).toBe(6);
    expect(changed({ base: 10 })).toBe(false);
    expect(changed({ local: 0 })).toBe(true);
  });

  it("並びは中身で比べる", () => {
    expect(sameValue(["a"], ["a"])).toBe(true);
    expect(sameValue(["a"], ["b"])).toBe(false);
    expect(sameValue(undefined, undefined)).toBe(true);
  });

  it("一覧に出す言葉", () => {
    expect(setting("ui-language").show("ja")).toBe("日本語");
    expect(setting("gui.notification.sound").show("")).toBe("鳴らさない");
    expect(setting("gui.notification.sound").show(undefined)).toBe("OS の音");
    expect(setting("server.idle_stop_days").show(0)).toBe("止めない");
    expect(setting("gui.browser.passkey_sites").show(["a.com", "b.com"])).toBe(
      "a.com b.com",
    );
  });
});

describe("前・次の値（h l）", () => {
  it("数は幅ずつ動き、端で止まる", () => {
    const h = setting("gui.sidebar.tabs-height");
    expect(stepValue(h, {}, 1)).toBe(45);
    expect(stepValue(h, { base: 88 }, 1)).toBe(90);
    expect(stepValue(h, { base: 90 }, 1)).toBeUndefined();
    expect(stepValue(h, { local: 10 }, -1)).toBeUndefined();
  });

  it("選ぶものは並びの順に動き、端で止まる。書いていない音からは、最初のもの（鳴らさない）へ", () => {
    const sound = setting("gui.notification.sound");
    expect(stepValue(sound, {}, 1)).toBe("");
    expect(stepValue(sound, { local: "" }, 1)).toBe("Basso");
    expect(stepValue(sound, { local: "Ping" }, 1)).toBeUndefined();
    expect(stepValue(sound, { local: "" }, -1)).toBeUndefined();
  });

  it("字で入れるものは動かない", () => {
    expect(stepValue(setting("server.shell"), {}, 1)).toBeUndefined();
  });
});

describe("入力欄の字を値にする", () => {
  it("空なら消す（null）。前後の空白は除く", () => {
    expect(readInput(setting("server.shell"), "  ")).toStrictEqual({
      value: null,
    });
    expect(readInput(setting("server.shell"), " /bin/zsh ")).toStrictEqual({
      value: "/bin/zsh",
    });
  });

  it("数は、範囲の中の整数だけ", () => {
    const gap = setting("gui.panes.gap");
    expect(readInput(gap, "12")).toStrictEqual({ value: 12 });
    for (const bad of ["41", "-1", "1.5", "x"])
      expect("error" in readInput(gap, bad), bad).toBeTruthy();
  });

  it("並びは、空白か , で区切る", () => {
    const sites = setting("gui.browser.passkey_sites");
    expect(readInput(sites, "a.com, b.com  c.com")).toStrictEqual({
      value: ["a.com", "b.com", "c.com"],
    });
    expect(inputText(["a.com", "b.com"])).toBe("a.com b.com");
  });
});
