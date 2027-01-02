import { describe, expect, it } from "vitest";

import { choiceKeyValue, type ChoiceOption } from "./choiceKeys.ts";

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
