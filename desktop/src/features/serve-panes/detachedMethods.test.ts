// Detached Window の画面が中継してもらう要求の項目と、native 側が通す項目（native/src/detached_term.rs の METHODS）が
// ずれていないことを確かめる。native 側が知らない項目を付けると、要求ごと断られ、画面は「もう無い」と受け取る（Cmd+W で閉じなくなった）。
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";

import type { Requests } from "../../infrastructure/rpc/protocol.ts";
import type { RelayMethod } from "./detachedRelay.ts";

/**
 * 中継する要求の、項目の全部。true は native 側が通すもの、false は Detached Window の画面から送ってはいけないもの。
 * 要求か項目を protocol.ts に足すと、ここに書くまで型の検査（tsc）が落ちる。true にしたら、native 側の METHODS と
 * detached_term_methods.json にも足す。
 */
const FIELDS: {
  [M in RelayMethod]: Record<keyof Requests[M]["params"], boolean>;
} = {
  "term.attach": { termId: true },
  "term.close": { termId: true, keepRunning: true },
  // シェルは、Main Window の画面が設定から付ける
  "term.restart": { termId: true, shell: false },
  "term.resize": { termId: true, cols: true, rows: true },
  "term.input": { termId: true, data: true },
  "term.cd": { termId: true, path: true },
  "term.putFile": {
    termId: true,
    name: true,
    path: true,
    data: true,
    more: true,
  },
  "term.list": {},
  "term.create": {
    workspaceId: true,
    cols: true,
    rows: true,
    split: true,
    // シェルと環境変数は、Main Window の画面だけが付ける
    shell: false,
    env: false,
    // Workspace context のパスを開く・プロキシに通して始めるのは、Main Window だけの操作
    dir: false,
    proxy: false,
  },
  "pane.focus": { workspaceId: true, pane: true },
  "layout.resize": { workspaceId: true, pane: true, ratio: true },
  "layout.swap": { workspaceId: true, pane: true, other: true },
  "extra.close": { workspaceId: true, id: true, force: true },
  "media.read": { workspaceId: true, id: true, offset: true, length: true },
  // App の中の欄は、Main Window の画面だけが始める
  "app.open": { workspaceId: true, id: true, field: false },
  "app.send": { workspaceId: true, id: true, messages: true },
};

describe("Detached Window の画面が送る項目と、native 側が通す項目", () => {
  it("native 側は、画面が送る項目を全部通し、送ってはいけない項目は通さない", () => {
    const shell = JSON.parse(
      readFileSync(
        new URL(
          "../../../native/src/detached_term_methods.json",
          import.meta.url,
        ),
        "utf8",
      ),
    ) as Record<string, string[]>;
    const sorted = (t: Record<string, string[]>) =>
      Object.fromEntries(
        Object.entries(t)
          .map(([m, keys]) => [m, [...keys].sort()] as const)
          .sort(([a], [b]) => (a < b ? -1 : 1)),
      );
    const screen = Object.fromEntries(
      Object.entries(FIELDS).map(([m, keys]) => [
        m,
        Object.entries(keys).flatMap(([k, sent]) => (sent ? [k] : [])),
      ]),
    );
    assert.deepEqual(sorted(shell), sorted(screen));
  });
});
