import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { imageTypeOf, toneOf } from "./windowGround.ts";

const bytes = (s: string) => new TextEncoder().encode(s);

describe("Window に敷く画像", () => {
  it("平均の明るさで、明るい画像か暗い画像かを決める", () => {
    assert.equal(toneOf([255, 255, 255, 255, 200, 220, 240, 255]), "light");
    assert.equal(toneOf([10, 12, 40, 255, 90, 80, 120, 255]), "dark");
    assert.equal(toneOf([]), "dark");
  });

  it("中身の初めの字で、画像の種類を決める", () => {
    assert.equal(
      imageTypeOf(new Uint8Array([0x89, 0x50, 0x4e, 0x47])),
      "image/png",
    );
    assert.equal(imageTypeOf(new Uint8Array([0xff, 0xd8, 0xff])), "image/jpeg");
    assert.equal(imageTypeOf(bytes("RIFF0000WEBPVP8 ")), "image/webp");
    assert.equal(imageTypeOf(bytes("\0\0\0 ftypheic")), "image/heic");
    assert.equal(imageTypeOf(bytes("<svg xmlns=''/>")), "image/svg+xml");
    assert.equal(imageTypeOf(bytes("hello")), undefined);
    assert.equal(imageTypeOf(new Uint8Array()), undefined);
  });
});
