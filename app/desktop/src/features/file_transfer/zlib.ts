// ファイル転送で受け渡すデータの、zlib（RFC 1950）の圧縮・展開。届いた順に少しずつ流す。

/** 圧縮・展開の流れ。出てきたものは onData に順に渡す。 */
export class Pipe {
  private readonly writer: WritableStreamDefaultWriter<BufferSource>;
  private readonly pump: Promise<void>;
  private failure: unknown;

  constructor(
    stream: {
      readable: ReadableStream<Uint8Array>;
      writable: WritableStream<BufferSource>;
    },
    onData: (chunk: Uint8Array) => Promise<void>,
  ) {
    const writer = stream.writable.getWriter();
    this.writer = writer;
    const reader = stream.readable.getReader();
    this.pump = (async () => {
      try {
        for (;;) {
          const { done, value } = await reader.read();
          if (done) return;
          await onData(value);
        }
      } catch (e) {
        this.failure = e;
        // 書く側が待ち続けないよう、流れを止める
        await writer.abort(e).catch(() => undefined);
        await reader.cancel(e).catch(() => undefined);
      }
    })();
  }

  async write(chunk: Uint8Array): Promise<void> {
    try {
      await this.writer.write(chunk as Uint8Array<ArrayBuffer>);
    } catch (e) {
      await this.pump;
      throw this.failure ?? e;
    }
  }

  async close(): Promise<void> {
    try {
      await this.writer.close();
    } catch (e) {
      await this.pump;
      throw this.failure ?? e;
    }
    await this.pump;
    if (this.failure) throw this.failure;
  }

  async abort(): Promise<void> {
    await this.writer.abort().catch(() => undefined);
    await this.pump;
  }
}

/** 展開する流れ */
export const inflater = (onData: (c: Uint8Array) => Promise<void>) =>
  new Pipe(new DecompressionStream("deflate"), onData);

/** 圧縮する流れ */
export const deflater = (onData: (c: Uint8Array) => Promise<void>) =>
  new Pipe(new CompressionStream("deflate"), onData);
