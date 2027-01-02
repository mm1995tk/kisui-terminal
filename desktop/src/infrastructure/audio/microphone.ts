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

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("マイクの音を 16kHz の 16 bit にする", () => {
    it("48kHz を 3 つおきに間引き、続きの位置を持ち回る", () => {
      const input = Float32Array.from({ length: 12 }, (_, i) => i / 100);
      const a = resample(input, MIC_RATE * 3, { pos: 0, last: 0 });
      expect(Array.from(a.out)).toStrictEqual(
        [0, 3, 6, 9].map((i) => Math.round((i / 100) * 32767)),
      );
      // 次の塊は、前の続き（12 + 0 → 位置 0 から）
      expect(a.state.pos).toBe(0);
    });

    it("塊の境目は、前の塊の最後の値とつなぐ", () => {
      // 2 倍の速さを 1/2 に：1 つ目の塊は位置 0 だけ取り、次は位置 -0.5（前の塊の最後と、次の塊の最初の間）から
      const a = resample(Float32Array.from([0, 0.5]), MIC_RATE * 1.5, {
        pos: 0,
        last: 0,
      });
      expect(Array.from(a.out)).toStrictEqual([0]);
      expect(a.state.pos).toBe(-0.5);
      const b = resample(
        Float32Array.from([0.5, 0.5]),
        MIC_RATE * 1.5,
        a.state,
      );
      expect(Array.from(b.out)).toStrictEqual([Math.round(0.5 * 32767)]);
    });

    it("はみ出す値は 16 bit に収める", () => {
      const r = resample(Float32Array.from([2, 2, -2, -2]), MIC_RATE, {
        pos: 0,
        last: 0,
      });
      expect(Array.from(r.out)).toStrictEqual([32767, 32767, -32768]);
    });

    it("リトルエンディアンのバイト列にする", () => {
      expect(
        Array.from(toLittleEndian(Int16Array.from([1, -2]))),
      ).toStrictEqual([1, 0, 0xfe, 0xff]);
    });
  });
}
