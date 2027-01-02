/** 大きさを読みやすくする（1024 区切り）。 */
export function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  const units = ["KiB", "MiB", "GiB", "TiB"];
  let v = n / 1024;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v.toFixed(v < 10 ? 1 : 0)} ${units[i]}`;
}

if (import.meta.vitest) {
  const { expect, it } = import.meta.vitest;

  it("大きさに合う単位で、小さい数なら小数 1 桁まで書く", () => {
    expect(
      [0, 1023, 1536, 5 * 1024 ** 2, 300 * 1024 ** 3, 5000 * 1024 ** 4].map(
        formatBytes,
      ),
    ).toStrictEqual([
      "0 B",
      "1023 B",
      "1.5 KiB",
      "5.0 MiB",
      "300 GiB",
      "5000 TiB",
    ]);
  });
}
