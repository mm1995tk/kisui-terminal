// 選択肢の数が決まっていて少ない欄（ChoiceField。DB の接続の Kind・TLS など）のキーと値の対応。
// 欄にキーがあるとき、選択肢の字（p・m など）でその選択肢を選び、h・l で左・右の選択肢へ移る（端で止まる）。
// Tab・Shift+Tab での欄の移動、Enter での保存は呼んだ側の入力欄と同じで、ここでは決めない。
// 画面の仕組み（Solid）に依らない。
import { isComposingKey, type ComposingKeyLike } from "#support/ui/ime.ts";

/** 選択肢 1 つ。value は欄の値、key は選ぶ字（1 字）。 */
export interface ChoiceOption {
  value: string;
  key: string;
}

/** キーの判定に使う項目。 */
export interface ChoiceKeyLike extends ComposingKeyLike {
  ctrlKey?: boolean;
  metaKey?: boolean;
  altKey?: boolean;
  shiftKey?: boolean;
}

/**
 * キー e で選ばれる選択肢の値。当たらなければ null（欄の値を変えない）。
 * 変換中のキーと、Alt・Cmd・Ctrl・Shift を重ねた字は受けない。選択肢の字が h・l のときは、その選択肢が先。
 */
export function choiceKeyValue(
  e: ChoiceKeyLike,
  options: readonly ChoiceOption[],
  current: string,
): string | null {
  if (isComposingKey(e)) return null;
  if (e.ctrlKey || e.metaKey || e.altKey || e.shiftKey) return null;
  const hit = options.find((o) => o.key === e.key);
  if (hit) return hit.value;
  if (e.key !== "h" && e.key !== "l") return null;
  const i = options.findIndex((o) => o.value === current);
  const next = e.key === "h" ? i - 1 : i + 1;
  return (
    options[Math.min(Math.max(next, 0), options.length - 1)]?.value ?? null
  );
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;
  const { composing, press } = await import("../../../tests/support/keys.ts");

  const options: ChoiceOption[] = [
    { value: "prefer", key: "p" },
    { value: "disable", key: "d" },
    { value: "require", key: "r" },
  ];

  it.each([
    // 選択肢の字
    ["r", "prefer", "require"],
    ["p", "require", "prefer"],
    // h は左、l は右へ移り、端で止まる
    ["l", "disable", "require"],
    ["h", "disable", "prefer"],
    ["h", "prefer", "prefer"],
    ["l", "require", "require"],
    // 今の値が選択肢に無ければ、先頭へ
    ["l", "?", "prefer"],
    ["h", "?", "prefer"],
    // ほかの字・修飾キーを重ねた字は受けない
    ["x", "prefer", null],
    ["Enter", "prefer", null],
    ["Ctrl+d", "prefer", null],
    ["Cmd+d", "prefer", null],
    ["Alt+d", "prefer", null],
    ["Shift+d", "prefer", null],
  ])("%s を押すと、%s から %s", (keys, current, want) => {
    expect(choiceKeyValue(press(keys), options, current)).toBe(want);
  });

  it("選択肢の字が h・l なら、その選択肢が先。変換中のキーは受けない", () => {
    const l = [...options, { value: "low", key: "l" }];
    expect(choiceKeyValue(press("l"), l, "prefer")).toBe("low");
    for (const e of composing("d"))
      expect(choiceKeyValue(e, options, "prefer")).toBeNull();
  });
}
