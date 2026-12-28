// 動かし方: node --test scripts/release-notes.test.mjs
import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { missingNote, parseNote, plainTitle } from "./release-notes.mjs";

const script = fileURLToPath(new URL("./release-notes.mjs", import.meta.url));

/** 使い捨てのリポジトリ。commit はファイルを書いてコミットし、sha を返す */
function repo(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "release-notes-"));
  t.after(() => fs.rmSync(dir, { recursive: true }));
  const git = (...args) =>
    execFileSync("git", ["-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", ...args], { cwd: dir, encoding: "utf8" }).trim();
  git("init", "-q");
  const commit = (title, files) => {
    for (const [file, text] of Object.entries(files)) {
      fs.mkdirSync(path.dirname(path.join(dir, file)), { recursive: true });
      fs.writeFileSync(path.join(dir, file), text);
    }
    git("add", "-A");
    git("commit", "-qm", title);
    return git("rev-parse", "HEAD");
  };
  const render = (from, to) =>
    execFileSync(process.execPath, [script, "render", "--from", from, "--to", to, "--repo", "o/r"], {
      cwd: dir,
      encoding: "utf8",
      stdio: ["ignore", "pipe", "ignore"],
    });
  return { commit, render };
}

test("足されたファイルを、アプリと種類ごとに並べ、PR の番号を付ける", (t) => {
  const { commit, render } = repo(t);
  const base = commit("始め", { "release-notes/old.md": "kisui new: 前の版で出したもの\n" });
  commit("SQL の欄を替える (#10)", { "ui/a.ts": "1", "release-notes/sql.md": "kisui fix: 欄を直した\nkisui new: 欄が増えた\n" });
  commit("スクロールを直す (#11)", { "apps/editor/a.go": "1", "release-notes/scroll.md": "shj fix: 飛ばなくなった\n" });
  commit("フォルダを分ける (#12)", { "ui/b.ts": "1" });
  const head = commit("v1.2.3", { "ui/c.ts": "1" });

  assert.equal(
    render(base, head),
    `## kisui-terminal

### 新しくできること

- 欄が増えた（#10）

### 直したこと

- 欄を直した（#10）

## shijimi-editor

### 直したこと

- 飛ばなくなった（#11）

<details>
<summary>ほかの変更（1 件）</summary>

- フォルダを分ける (#12)

</details>

[前の版からの全部の変更](https://github.com/o/r/compare/${base}...${head})
`,
  );
});

test("読めない行があっても止まらず、読める行だけを載せる", (t) => {
  const { commit, render } = repo(t);
  const base = commit("始め", { a: "1" });
  const head = commit("直す (#1)", { "release-notes/x.md": "書き方が違う\nkisui fix: 直した\n" });
  const out = render(base, head);
  assert.match(out, /- 直した（#1）/);
  assert.doesNotMatch(out, /書き方が違う/);
});

test("前に出したコミットが分からなければ、何も出さない", (t) => {
  const { commit, render } = repo(t);
  const head = commit("始め", { a: "1" });
  assert.equal(render("", head), "");
  assert.equal(render("0".repeat(40), head), "");
});

test("ほかの変更が多いときは、題を並べない", (t) => {
  const { commit, render } = repo(t);
  const base = commit("始め", { a: "0" });
  const shas = Array.from({ length: 101 }, (_, i) => commit(`変更 ${i}`, { a: `${i + 1}` }));
  assert.match(render(base, shas[99]), /ほかの変更（100 件）/);
  assert.doesNotMatch(render(base, shas[100]), /ほかの変更/);
});

test("書き方の間違いを見つける", () => {
  assert.deepEqual(parseNote("shj breaking: キーを変えた\n\n"), { entries: [{ app: "shj", kind: "breaking", text: "キーを変えた" }], errors: [] });
  for (const bad of ["", "\n", "直した", "kisui: 直した", "kisui bug: 直した", "kisui fix:", "- kisui fix: 直した"]) {
    assert.equal(parseNote(bad).errors.length, 1, JSON.stringify(bad));
  }
});

test("コミットの題のタグと @ を無害にする", () => {
  assert.equal(plainTitle("Bump @tauri-apps/api"), "Bump `@tauri-apps/api`");
  assert.equal(plainTitle("<details> を閉じる"), "&lt;details> を閉じる");
});

test("書き忘れを見つける", () => {
  const none = { added: [], body: "" };
  assert.equal(missingNote({ ...none, changed: ["ui/gui/src/a.ts"] }), true);
  assert.equal(missingNote({ ...none, changed: ["apps/editor/core/a.go", "docs/keys.md"] }), true);
  assert.equal(missingNote({ ...none, changed: ["ui/gui/src/a.ts"], added: ["release-notes/a.md"] }), false);
  assert.equal(missingNote({ ...none, changed: ["ui/gui/src/a.ts"], body: "説明\r\nリリースノート: なし（整理だけ）\r\n" }), false);
  assert.equal(
    missingNote({ ...none, changed: ["docs/keys.md", "scripts/a.sh", "ui/a.test.ts", "core/a_test.go", "ui-kit/a.stories.tsx", "apps/editor/website/x.html"] }),
    false,
  );
});
