// Pane の中のプログラム（`kisui` コマンド）から、Detached Window を作る・閉じる・前に出すことはできない（#606）。
// Window を増やせるのは、利用者の操作だけにする。`kisui` コマンドの受け持ち（window.run）は features/ にあるので、
// features/ のどこにも Detached Window を作る口が無いことを、文面で確かめる。
// 口は import のほかに、引数で受け取る関数の名前としても入りうるので、oxlint の import の規則では足りない。
import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { files, read } from "./files.ts";

/** Detached Window の状態を持つファイル。命令は呼ばない */
const STATE = "desktop/src/features/workspaces/detachedWindow.ts";

describe("features/ は、Detached Window を作る口を持たない", () => {
  const features = [...files("ts"), ...files("tsx")].filter(
    (f) => /\/features\//.test(f) && !/\.test\.tsx?$/.test(f),
  );

  it("状態を持つファイルのほかに、Detached Window の口が出てこない", () => {
    assert.ok(features.includes(STATE));
    assert.deepEqual(
      features.filter(
        (f) => f !== STATE && /detached[_-]?window/i.test(read(f)),
      ),
      [],
    );
  });

  it("状態を持つファイルは、native 側の命令を呼ばない", () => {
    assert.doesNotMatch(read(STATE), /detached_window_|invoke|WindowCommand/);
  });
});
