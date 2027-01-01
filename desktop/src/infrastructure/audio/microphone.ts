// マイクから録る本物（features/mic/mic.ts の MicCapture）。webview の getUserMedia と Web Audio で録り、
// 16kHz・16 bit・モノラルの raw（リトルエンディアン）にして渡す（#717）。
// macOS では、Tauri の native 側が kisui-terminal 自身の画面にだけマイクを許す（desktop/native/src/media_permission.rs）。
import type { MicCapture } from "../../features/mic/mic.ts";

/** 送る音の速さ（Claude Code が arecord に頼む形） */
export const MIC_RATE = 16000;
/** 1 回に渡す大きさ（0.1 秒ぶん） */
const CHUNK_SAMPLES = MIC_RATE / 10;

/** resample が塊をまたいで持ち回る位置（前の塊の最後の値と、次に取る位置。位置は -1 以上で、-1 は前の塊の最後の値）。 */
export interface ResampleState {
  pos: number;
  last: number;
}

/**
 * 速さ from の音 input を、速さ MIC_RATE の 16 bit の整数にする（間を直線でつなぐ）。
 * 塊をまたぐ続きは state で持ち回る（返す state を次に渡す。最初は { pos: 0, last: 0 }）。
 */
export function resample(
  input: Float32Array,
  from: number,
  state: ResampleState,
): { out: Int16Array; state: ResampleState } {
  const step = from / MIC_RATE;
  const at = (i: number) => (i < 0 ? state.last : input[i]!);
  const out: number[] = [];
  let p = state.pos;
  while (p < input.length - 1) {
    const i = Math.floor(p);
    const f = p - i;
    const v = at(i) * (1 - f) + at(i + 1) * f;
    out.push(Math.max(-32768, Math.min(32767, Math.round(v * 32767))));
    p += step;
  }
  return {
    out: Int16Array.from(out),
    state: {
      pos: p - input.length,
      last: input.length > 0 ? input[input.length - 1]! : state.last,
    },
  };
}

/** Int16Array をリトルエンディアンのバイト列にする。 */
export function toLittleEndian(samples: Int16Array): Uint8Array {
  const b = new Uint8Array(samples.length * 2);
  const v = new DataView(b.buffer);
  samples.forEach((s, i) => v.setInt16(i * 2, s, true));
  return b;
}

export const microphone: MicCapture = {
  async open(onChunk, onEnd) {
    const stream = await navigator.mediaDevices.getUserMedia({
      audio: {
        channelCount: 1,
        echoCancellation: true,
        noiseSuppression: true,
      },
    });
    const ctx = new AudioContext();
    const src = ctx.createMediaStreamSource(stream);
    // ScriptProcessorNode は古いが、AudioWorklet のように別のファイルを読み込まずに済む
    const node = ctx.createScriptProcessor(4096, 1, 1);
    let state: ResampleState = { pos: 0, last: 0 };
    let pending: number[] = [];
    node.onaudioprocess = (e) => {
      const r = resample(
        e.inputBuffer.getChannelData(0),
        ctx.sampleRate,
        state,
      );
      state = r.state;
      pending = pending.concat(Array.from(r.out));
      while (pending.length >= CHUNK_SAMPLES) {
        onChunk(
          toLittleEndian(Int16Array.from(pending.slice(0, CHUNK_SAMPLES))),
        );
        pending = pending.slice(CHUNK_SAMPLES);
      }
    };
    src.connect(node);
    // 出口につながないと onaudioprocess が呼ばれない（音は出さない：出力のバッファは書かないので無音）
    node.connect(ctx.destination);
    let closed = false;
    const close = () => {
      if (closed) return;
      closed = true;
      node.onaudioprocess = null;
      src.disconnect();
      node.disconnect();
      for (const t of stream.getTracks()) t.stop();
      void ctx.close();
    };
    for (const t of stream.getAudioTracks())
      t.addEventListener("ended", () => {
        if (closed) return;
        close();
        onEnd();
      });
    return close;
  },
};
