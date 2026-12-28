// 箱に入れずに並べる文字（PLAIN と FULL）の送り幅を、同梱の等幅の字で確かめる。違う幅の文字が入ると、その後ろの文字の桁がずれる。
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { it } from "node:test";
import { brotliDecompressSync } from "node:zlib";

import { FULL, PLAIN } from "./cells.ts";

/** woff2 の表の番号（よく使う表は、名前でなく番号で書いてある）。 */
const CMAP = 0;
const HHEA = 2;
const HMTX = 3;
const GLYF = 10;
const LOCA = 11;
const NAMED = 63;

/** 字のファイル（woff2）にある文字と、その送り幅。 */
function advances(name: string): Map<number, number> {
  const file = readFileSync(
    new URL(`../../../../../../ui-kit/assets/${name}.woff2`, import.meta.url),
  );
  let at = 48;
  const number = () => {
    let n = 0;
    for (;;) {
      const b = file[at++]!;
      n = n * 128 + (b & 127);
      if (b < 128) return n;
    }
  };
  const tables = new Map<number, { from: number; packed: boolean }>();
  let from = 0;
  for (let i = file.readUInt16BE(12); i > 0; i--) {
    const flags = file[at++]!;
    const tag = flags & 63;
    if (tag === NAMED) at += 4;
    // glyf と loca は 3 が、ほかは 0 が、詰めていない印
    const packed = flags >> 6 !== (tag === GLYF || tag === LOCA ? 3 : 0);
    const size = number();
    tables.set(tag, { from, packed });
    from += packed ? number() : size;
  }
  const data = brotliDecompressSync(
    file.subarray(at, at + file.readUInt32BE(20)),
  );
  const table = (tag: number) => data.subarray(tables.get(tag)!.from);

  const last = table(HHEA).readUInt16BE(34) - 1;
  const { packed } = tables.get(HMTX)!;
  const advance = (glyph: number) =>
    table(HMTX).readUInt16BE(
      Math.min(glyph, last) * (packed ? 2 : 4) + (packed ? 1 : 0),
    );

  const out = new Map<number, number>();
  const cmap = table(CMAP);
  for (let i = 0; i < cmap.readUInt16BE(2); i++) {
    const map = cmap.subarray(cmap.readUInt32BE(8 + i * 8));
    if (map.readUInt16BE(0) !== 12) continue; // どの文字もある形だけを読む
    for (let g = 0; g < map.readUInt32BE(12); g++) {
      const first = map.readUInt32BE(16 + g * 12);
      const end = map.readUInt32BE(20 + g * 12);
      const glyph = map.readUInt32BE(24 + g * 12);
      for (let c = first; c <= end; c++) out.set(c, advance(glyph + c - first));
    }
  }
  return out;
}

const chars = (re: RegExp) => {
  const out: number[] = [];
  for (let c = 0x20; c < 0x40000; c++)
    if ((c < 0xd800 || c > 0xdfff) && re.test(String.fromCodePoint(c)))
      out.push(c);
  return out;
};
const show = (cs: number[]) =>
  cs.map((c) => `${c.toString(16)} ${String.fromCodePoint(c)}`);

for (const name of ["Regular", "Bold", "Italic", "BoldItalic"])
  it(`JetBrains Mono ${name}：PLAIN は 1 桁の幅で並び、FULL は無い（代わりの字の 1em で出る）`, () => {
    const has = advances(`JetBrainsMono-${name}`);
    const cell = has.get(0x30);
    assert.ok(cell);
    const plain = chars(PLAIN);
    assert.ok(plain.length > 600);
    assert.deepEqual(show(plain.filter((c) => has.get(c) !== cell)), []);
    assert.deepEqual(show(chars(FULL).filter((c) => has.has(c))), []);
  });
