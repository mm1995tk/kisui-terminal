// 続けて呼ばれる処理を間引く。最初の 1 回はすぐ実行し、間隔の間に来た分は、間隔が明けたとき 1 回にまとめて実行する
// （最後の呼び出しは必ず実行される）。サイドバーの幅をドラッグしている間、欄の列の数を測り直す頻度を抑えるのに使う。
// DOM を使わない。タイマーは差し替えられる。

/** 差し替えられるタイマー（テストで使う）。 */
export interface Timers {
  set(fn: () => void, ms: number): unknown;
  clear(id: unknown): void;
}

const realTimers: Timers = {
  set: (fn, ms) => setTimeout(fn, ms),
  clear: (id) => clearTimeout(id as ReturnType<typeof setTimeout>),
};

/** 間引いた関数。`cancel` で待っている実行を取り消せる。 */
export interface Throttled {
  (): void;
  /** 待っている実行を取り消す。 */
  cancel(): void;
}

/**
 * fn を間引く。最初の 1 回はすぐ実行し、間隔（ms）の間に来た呼び出しは、間隔が明けたとき 1 回にまとめて実行する。
 * 最後の呼び出しは必ず実行される。
 */
export function throttle(
  fn: () => void,
  ms: number,
  timers: Timers = realTimers,
): Throttled {
  let timer: unknown;
  let pending = false;
  const tick = () => {
    if (pending) {
      pending = false;
      timer = timers.set(tick, ms);
      fn();
    } else {
      timer = undefined;
    }
  };
  const call = (() => {
    if (timer === undefined) {
      timer = timers.set(tick, ms);
      fn();
    } else {
      pending = true;
    }
  }) as Throttled;
  call.cancel = () => {
    if (timer !== undefined) timers.clear(timer);
    timer = undefined;
    pending = false;
  };
  return call;
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  function fakeTimers() {
    let next = 1;
    const tasks = new Map<number, () => void>();
    const timers: Timers = {
      set: (fn) => {
        const id = next++;
        tasks.set(id, fn);
        return id;
      },
      clear: (id) => void tasks.delete(id as number),
    };
    const fire = () => {
      const [id, fn] = [...tasks][0] ?? [];
      if (id === undefined || !fn) return false;
      tasks.delete(id);
      fn();
      return true;
    };
    return { timers, fire };
  }

  describe("throttle", () => {
    it("最初の呼び出しはすぐ実行する", () => {
      const { timers } = fakeTimers();
      let n = 0;
      throttle(() => n++, 100, timers)();
      expect(n).toBe(1);
    });

    it("間隔の間の呼び出しは、明けたとき 1 回にまとめる", () => {
      const { timers, fire } = fakeTimers();
      let n = 0;
      const t = throttle(() => n++, 100, timers);
      t();
      t();
      t();
      expect(n).toBe(1);
      fire();
      expect(n).toBe(2);
      fire(); // 間隔の間に呼ばれなければ、もう実行しない
      expect(n).toBe(2);
      t();
      expect(n).toBe(3);
    });

    it("cancel すると待っていた実行をやめる", () => {
      const { timers, fire } = fakeTimers();
      let n = 0;
      const t = throttle(() => n++, 100, timers);
      t();
      t();
      t.cancel();
      expect(fire()).toBe(false);
      expect(n).toBe(1);
      t();
      expect(n).toBe(2);
    });
  });
}
