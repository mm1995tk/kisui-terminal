// 選択肢の数が決まっていて少ない欄（ChoiceField。DB の接続の Kind・TLS など）のキーと値の対応。
// 欄にキーがあるとき、選択肢の字（p・m など）でその選択肢を選び、h・l で左・右の選択肢へ移る（端で止まる）。
// Tab・Shift+Tab での欄の移動、Enter での保存は呼んだ側の入力欄と同じで、ここでは決めない。
// 画面の仕組み（Solid）に依らない。
import { isComposingKey, type ComposingKeyLike } from "#ui-kit/ime.ts";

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
  const { describe, expect, it } = import.meta.vitest;

  const KIND: ChoiceOption[] = [
    { value: "postgres", key: "p" },
    { value: "mysql", key: "m" },
  ];
  const TLS: ChoiceOption[] = [
    { value: "prefer", key: "p" },
    { value: "disable", key: "d" },
    { value: "require", key: "r" },
    { value: "verify", key: "v" },
  ];

  describe("choiceKeyValue", () => {
    it("選択肢の字で、その選択肢を選ぶ", () => {
      expect(choiceKeyValue({ key: "m" }, KIND, "postgres")).toBe("mysql");
      expect(choiceKeyValue({ key: "v" }, TLS, "prefer")).toBe("verify");
      expect(choiceKeyValue({ key: "p" }, TLS, "verify")).toBe("prefer");
    });

    it("h は左、l は右へ移り、端で止まる", () => {
      expect(choiceKeyValue({ key: "l" }, TLS, "disable")).toBe("require");
      expect(choiceKeyValue({ key: "h" }, TLS, "disable")).toBe("prefer");
      expect(choiceKeyValue({ key: "h" }, TLS, "prefer")).toBe("prefer");
      expect(choiceKeyValue({ key: "l" }, TLS, "verify")).toBe("verify");
    });

    it("選択肢の字が h・l なら、その選択肢が先", () => {
      const o: ChoiceOption[] = [
        { value: "a", key: "l" },
        { value: "b", key: "b" },
      ];
      expect(choiceKeyValue({ key: "l" }, o, "b")).toBe("a");
    });

    it("ほかの字・修飾キー・変換中のキーは受けない", () => {
      expect(choiceKeyValue({ key: "x" }, KIND, "postgres")).toBeNull();
      expect(choiceKeyValue({ key: "Enter" }, KIND, "postgres")).toBeNull();
      expect(
        choiceKeyValue({ key: "m", ctrlKey: true }, KIND, "postgres"),
      ).toBeNull();
      expect(
        choiceKeyValue({ key: "m", metaKey: true }, KIND, "postgres"),
      ).toBeNull();
      expect(
        choiceKeyValue({ key: "M", shiftKey: true }, KIND, "postgres"),
      ).toBeNull();
      expect(
        choiceKeyValue({ key: "m", isComposing: true }, KIND, "postgres"),
      ).toBeNull();
      expect(
        choiceKeyValue({ key: "m", keyCode: 229 }, KIND, "postgres"),
      ).toBeNull();
    });

    it("今の値が選択肢に無いとき、l は先頭・h は先頭へ", () => {
      expect(choiceKeyValue({ key: "l" }, KIND, "?")).toBe("postgres");
      expect(choiceKeyValue({ key: "h" }, KIND, "?")).toBe("postgres");
    });
  });
}
