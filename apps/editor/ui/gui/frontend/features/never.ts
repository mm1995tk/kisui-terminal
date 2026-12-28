/** switch で場合を分け切ったことを、型で確かめる。 */
export function never(x: never): never {
  throw new Error(`unexpected: ${JSON.stringify(x)}`);
}
