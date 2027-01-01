import assert from "node:assert/strict";
import { describe, it } from "node:test";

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
    assert.equal(choiceKeyValue({ key: "m" }, KIND, "postgres"), "mysql");
    assert.equal(choiceKeyValue({ key: "v" }, TLS, "prefer"), "verify");
    assert.equal(choiceKeyValue({ key: "p" }, TLS, "verify"), "prefer");
  });

  it("h は左、l は右へ移り、端で止まる", () => {
    assert.equal(choiceKeyValue({ key: "l" }, TLS, "disable"), "require");
    assert.equal(choiceKeyValue({ key: "h" }, TLS, "disable"), "prefer");
    assert.equal(choiceKeyValue({ key: "h" }, TLS, "prefer"), "prefer");
    assert.equal(choiceKeyValue({ key: "l" }, TLS, "verify"), "verify");
  });

  it("選択肢の字が h・l なら、その選択肢が先", () => {
    const o: ChoiceOption[] = [
      { value: "a", key: "l" },
      { value: "b", key: "b" },
    ];
    assert.equal(choiceKeyValue({ key: "l" }, o, "b"), "a");
  });

  it("ほかの字・修飾キー・変換中のキーは受けない", () => {
    assert.equal(choiceKeyValue({ key: "x" }, KIND, "postgres"), null);
    assert.equal(choiceKeyValue({ key: "Enter" }, KIND, "postgres"), null);
    assert.equal(
      choiceKeyValue({ key: "m", ctrlKey: true }, KIND, "postgres"),
      null,
    );
    assert.equal(
      choiceKeyValue({ key: "m", metaKey: true }, KIND, "postgres"),
      null,
    );
    assert.equal(
      choiceKeyValue({ key: "M", shiftKey: true }, KIND, "postgres"),
      null,
    );
    assert.equal(
      choiceKeyValue({ key: "m", isComposing: true }, KIND, "postgres"),
      null,
    );
    assert.equal(
      choiceKeyValue({ key: "m", keyCode: 229 }, KIND, "postgres"),
      null,
    );
  });

  it("今の値が選択肢に無いとき、l は先頭・h は先頭へ", () => {
    assert.equal(choiceKeyValue({ key: "l" }, KIND, "?"), "postgres");
    assert.equal(choiceKeyValue({ key: "h" }, KIND, "?"), "postgres");
  });
});
