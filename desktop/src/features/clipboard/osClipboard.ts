// OS のクリップボード（E2）。shj の clipboard.write を OS のクリップボードに入れ、貼り付けのキーで読む。
//
// Web のクリップボード（navigator.clipboard）は、ユーザーの操作の中でないと断られることがある
// （WebKit は、キーを押したその場の処理の中でだけ書かせる）。clipboard.write は shj から遅れて届くので、
// 断られたら覚えておき、次にユーザーがキーかマウスを押したとき（flush）に書き直す。
// 覚えている間に貼り付けのキーを押したら、その文字を貼る（OS のクリップボードはまだ古いので）。
// ウィンドウがフォーカスを失ったら捨てる（ほかのアプリでコピーされうるので、もう新しいとは言えない）。

/** navigator.clipboard のうち、ここで使うもの（テストで差し替える）。 */
export interface ClipboardLike {
  writeText(text: string): Promise<void>;
  readText(): Promise<string>;
}

/**
 * OS のクリップボード。write で書き、断られたら覚えて flush で書き直す。read は貼り付ける文字を返す。
 * ウィンドウがフォーカスを失ったら discard を呼ぶ。
 */
export class OsClipboard {
  private readonly cb: () => ClipboardLike | undefined;
  private readonly onError: (e: unknown) => void;
  /** 書けなかった文字（次の操作で書き直す） */
  private pending?: string;

  constructor(
    cb: () => ClipboardLike | undefined,
    onError: (e: unknown) => void = () => {},
  ) {
    this.cb = cb;
    this.onError = onError;
  }

  /** text を OS のクリップボードに入れる。断られたら覚えておく。書けたら true。 */
  async write(text: string): Promise<boolean> {
    this.pending = text;
    return this.flush();
  }

  /** 書けていない文字（OS のクリップボードより新しい）。無ければ undefined。 */
  get unwritten(): string | undefined {
    return this.pending;
  }

  /** 書けていない文字を捨てる（ウィンドウがフォーカスを失ったとき。ほかのアプリの内容を上書きしないように）。 */
  discard(): void {
    this.pending = undefined;
  }

  /** 書けていない文字があれば、もう一度書く（ユーザーの操作の中で呼ぶ）。書けたら true。 */
  async flush(): Promise<boolean> {
    const text = this.pending;
    const cb = this.cb();
    if (text === undefined || !cb) return false;
    try {
      await cb.writeText(text);
      if (this.pending === text) this.pending = undefined;
      return true;
    } catch (e) {
      this.onError(e);
      return false;
    }
  }

  /** 貼り付ける文字。書けていない文字があればそれ、なければ OS のクリップボードを読む。読めなければ ""。 */
  async read(): Promise<string> {
    if (this.pending !== undefined) {
      const text = this.pending;
      void this.flush();
      return text;
    }
    const cb = this.cb();
    if (!cb) return "";
    try {
      return await cb.readText();
    } catch (e) {
      this.onError(e);
      return "";
    }
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  function fakeClipboard(initial = "") {
    let text = initial;
    let allow = true;
    const cb: ClipboardLike = {
      writeText: async (t) => {
        if (!allow) throw new Error("NotAllowedError");
        text = t;
      },
      readText: async () => text,
    };
    return {
      cb,
      get text() {
        return text;
      },
      set allow(v: boolean) {
        allow = v;
      },
    };
  }

  describe("OsClipboard", () => {
    it("書けたら OS のクリップボードに入り、読むとそれが返る", async () => {
      const f = fakeClipboard("old");
      const c = new OsClipboard(() => f.cb);
      await c.write("new");
      expect(f.text).toBe("new");
      expect(c.unwritten).toBeUndefined();
      expect(await c.read()).toBe("new");
    });

    it("断られたら覚えておき、flush で書き直す。覚えている間の貼り付けはその文字", async () => {
      const f = fakeClipboard("old");
      const errors: unknown[] = [];
      const c = new OsClipboard(
        () => f.cb,
        (e) => errors.push(e),
      );
      f.allow = false;
      await c.write("copied");
      expect(f.text).toBe("old");
      expect(c.unwritten).toBe("copied");
      expect(errors.length).toBe(1);
      expect(await c.read()).toBe("copied");

      f.allow = true;
      await c.flush();
      expect(f.text).toBe("copied");
      expect(c.unwritten).toBeUndefined();
    });

    it("discard したら書き直さず、OS のクリップボードの内容を貼る", async () => {
      const f = fakeClipboard("old");
      const c = new OsClipboard(() => f.cb);
      f.allow = false;
      await c.write("copied");
      f.allow = true;
      // ウィンドウを離れている間に、ほかのアプリでコピーした
      c.discard();
      await f.cb.writeText("other");
      await c.flush();
      expect(f.text).toBe("other");
      expect(c.unwritten).toBeUndefined();
      expect(await c.read()).toBe("other");
    });

    it("クリップボードが無ければ、読むと空", async () => {
      const c = new OsClipboard(() => undefined);
      expect(await c.read()).toBe("");
    });
  });

  describe("OsClipboard.write の戻り値", () => {
    it("書けたら true、断られたら false", async () => {
      const f = fakeClipboard();
      const c = new OsClipboard(() => f.cb);
      expect(await c.write("a")).toBe(true);
      f.allow = false;
      expect(await c.write("b")).toBe(false);
    });
  });
}
