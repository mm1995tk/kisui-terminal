// kisui serve との間で、ターミナルのバイト列を運ぶ字（base64）。

/** バイト列を base64 にする（term.input の data）。 */
export function encodeBase64(data: Uint8Array): string {
  let s = "";
  for (let i = 0; i < data.length; i += 0x8000)
    s += String.fromCharCode(...data.subarray(i, i + 0x8000));
  return btoa(s);
}

/** base64 をバイト列に戻す（term.output の data、term.attach の snapshot）。 */
export function decodeBase64(b64: string): Uint8Array {
  const s = atob(b64);
  const out = new Uint8Array(s.length);
  for (let i = 0; i < s.length; i++) out[i] = s.charCodeAt(i);
  return out;
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  it("どのバイトも、長いものも、行き来できる", () => {
    const all = Uint8Array.from({ length: 256 }, (_, i) => i);
    expect(decodeBase64(encodeBase64(all))).toStrictEqual(all);
    const big = new Uint8Array(100_000).fill(0x79);
    expect(decodeBase64(encodeBase64(big))).toStrictEqual(big);
  });
}
