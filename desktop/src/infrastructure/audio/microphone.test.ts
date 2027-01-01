import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { MIC_RATE, resample, toLittleEndian } from "./microphone.ts";

describe("マイクの音を 16kHz の 16 bit にする", () => {
  it("48kHz を 3 つおきに間引き、続きの位置を持ち回る", () => {
    const input = Float32Array.from({ length: 12 }, (_, i) => i / 100);
    const a = resample(input, MIC_RATE * 3, { pos: 0, last: 0 });
    assert.deepEqual(
      Array.from(a.out),
      [0, 3, 6, 9].map((i) => Math.round((i / 100) * 32767)),
    );
    // 次の塊は、前の続き（12 + 0 → 位置 0 から）
    assert.equal(a.state.pos, 0);
  });

  it("塊の境目は、前の塊の最後の値とつなぐ", () => {
    // 2 倍の速さを 1/2 に：1 つ目の塊は位置 0 だけ取り、次は位置 -0.5（前の塊の最後と、次の塊の最初の間）から
    const a = resample(Float32Array.from([0, 0.5]), MIC_RATE * 1.5, {
      pos: 0,
      last: 0,
    });
    assert.deepEqual(Array.from(a.out), [0]);
    assert.equal(a.state.pos, -0.5);
    const b = resample(Float32Array.from([0.5, 0.5]), MIC_RATE * 1.5, a.state);
    assert.deepEqual(Array.from(b.out), [Math.round(0.5 * 32767)]);
  });

  it("はみ出す値は 16 bit に収める", () => {
    const r = resample(Float32Array.from([2, 2, -2, -2]), MIC_RATE, {
      pos: 0,
      last: 0,
    });
    assert.deepEqual(Array.from(r.out), [32767, 32767, -32768]);
  });

  it("リトルエンディアンのバイト列にする", () => {
    assert.deepEqual(
      Array.from(toLittleEndian(Int16Array.from([1, -2]))),
      [1, 0, 0xfe, 0xff],
    );
  });
});
