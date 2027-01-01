import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { it } from "node:test";

const read = (rel: string) =>
  readFileSync(new URL(rel, import.meta.url), "utf8");

it("字の土台は、どの Window の画面も読む index.tsx が読む（1 つの画面の CSS に置くと、ほかの Window の字が明朝系になる）", () => {
  assert.match(read("./base.css"), /body \{\n\s*font: .*var\(--font-ui\);/);
  assert.match(
    read("../../desktop/src/index.tsx"),
    /import "#ui-kit\/styles\/base\.css";/,
  );
});
