/**
 * マウスで文字を選び終えた（離した）ときに、コピーするかを決める。
 * この欄で押して、押している間に選択が変わったときだけコピーする
 * （前からある選択を、クリックや右クリックの離したときに入れ直さない）。
 */
export class SelectionCopy {
  private pressed = false;
  private changed = false;

  /** この欄で押した。 */
  press(): void {
    this.pressed = true;
    this.changed = false;
  }

  /** 選択が変わった。 */
  selectionChanged(): void {
    if (this.pressed) this.changed = true;
  }

  /** 離した。コピーするなら true。 */
  release(): boolean {
    if (!this.pressed) return false;
    this.pressed = false;
    return this.changed;
  }
}

if (import.meta.vitest) {
  const { describe, expect, it } = import.meta.vitest;

  describe("SelectionCopy", () => {
    it("押している間に選択が変わったら、離したときにコピーする", () => {
      const s = new SelectionCopy();
      s.press();
      s.selectionChanged();
      expect(s.release()).toBe(true);
    });

    it("クリックだけ（選択が変わらない）ならコピーしない", () => {
      const s = new SelectionCopy();
      s.press();
      expect(s.release()).toBe(false);
    });

    it("押していないときの選択の変化と離しはコピーしない", () => {
      const s = new SelectionCopy();
      s.selectionChanged();
      expect(s.release()).toBe(false);
    });

    it("前の選択の変化を引きずらない", () => {
      const s = new SelectionCopy();
      s.press();
      s.selectionChanged();
      s.release();
      s.press();
      expect(s.release()).toBe(false);
    });
  });
}
