import { expect, it } from "vitest";
import { readFileSync } from "node:fs";

const read = (rel: string) =>
  readFileSync(new URL(rel, import.meta.url), "utf8");

it("字の土台は、どの Window の画面も読む index.tsx が読む（1 つの画面の CSS に置くと、ほかの Window の字が明朝系になる）", () => {
  expect(read("./base.css")).toMatch(/body \{\n\s*font: .*var\(--font-ui\);/);
  expect(read("../../desktop/src/index.tsx")).toMatch(
    /import "#ui-kit\/styles\/base\.css";/,
  );
});
