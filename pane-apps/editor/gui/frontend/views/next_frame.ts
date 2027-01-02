/** Window が描かれていない（隠れている）ときに、次の描画を待つのをやめるまでの時間（ms）。 */
const FRAME_WAIT_MS = 100;

/** 次の描画のときに f を呼ぶ。描画が来なければ、少し待って呼ぶ。返す関数で取り消す。 */
export function onNextFrame(f: () => void): () => void {
  const cancel = () => {
    cancelAnimationFrame(frame);
    clearTimeout(timer);
  };
  const run = () => {
    cancel();
    f();
  };
  const frame = requestAnimationFrame(run);
  const timer = setTimeout(run, FRAME_WAIT_MS);
  return cancel;
}
