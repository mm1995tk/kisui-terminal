// GitHub Release の説明の「変わったこと」を、release-notes/ のファイルから作る。書き方は release-notes/README.md。
//
// 使い方:
//   node scripts/release-notes.mjs render --from <前に出したコミット> --to <出すコミット> --repo <owner/name>
//     説明の本文を標準出力に出す。--from が空か、履歴に無ければ、変わったことを書けないので何も出さない
//   node scripts/release-notes.mjs check --from <PR の base> --to <PR の head> --body-file <PR の説明>
//     書き方と、書き忘れを確かめる（CI の検査）
//
// 依存は Node.js だけ（リリースのジョブは npm ci をしない）。
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import { fileURLToPath } from "node:url";
import { parseArgs } from "node:util";

const DIR = "release-notes";

/** 種類と見出し。説明にはこの順に並ぶ */
const KINDS = {
  breaking: "使い方を変える必要があること",
  new: "新しくできること",
  change: "変わったこと",
  fix: "直したこと",
};

/** 説明の節。Release は 1 つで、2 つのアプリの変更を分けて載せる */
const APPS = { kisui: "kisui-terminal", shj: "shijimi-editor" };

/** ほかの変更の題を並べる上限。超えたら差分へのリンクだけにする（Release の説明の長さには上限がある） */
const MAX_OTHERS = 100;

/** 配るものに入る場所 */
const SHIPPED = /^(apps|cmd|core|dict|emulator|extension|services|ui|ui-kit)\//;
const NOT_SHIPPED = /(_test\.go|\.test\.tsx?|\.stories\.tsx|\.md)$|\/(testdata|website)\//;

/** PR の説明にこの行があれば、release-notes/ のファイルは要らない */
const NONE = /^リリースノート[:：]\s*なし/m;

const ENTRY = new RegExp(`^(${Object.keys(APPS).join("|")}) (${Object.keys(KINDS).join("|")}): (\\S.*)$`);

/** 1 つのファイルを読む。1 行が 1 つの変更 */
export function parseNote(text) {
  const lines = text.split("\n").filter((l) => l.trim() !== "");
  const matched = lines.map((line) => ({ line, m: ENTRY.exec(line) }));
  return {
    entries: matched.filter(({ m }) => m).map(({ m }) => ({ app: m[1], kind: m[2], text: m[3].trim() })),
    errors: lines.length === 0 ? ["中身がありません"] : matched.filter(({ m }) => !m).map(({ line }) => `読めない行です: ${line}`),
  };
}

/** コミットの題を Markdown に置く。タグに見える字と、人への通知になる @ を無害にする */
export function plainTitle(title) {
  return title.replaceAll("<", "&lt;").replace(/(^|[^`\w])(@[\w./-]+)/g, "$1`$2`");
}

/**
 * 説明の本文を組み立てる。
 * entries: {app, kind, text, pr}、others: release-notes/ に書かれていないコミットの題
 */
export function render({ entries, others, compareUrl }) {
  const sections = Object.entries(APPS).flatMap(([app, title]) => {
    const kinds = Object.entries(KINDS).flatMap(([kind, heading]) => {
      const items = entries.filter((e) => e.app === app && e.kind === kind);
      return items.length === 0 ? [] : [`### ${heading}`, items.map((e) => `- ${e.text}${e.pr ? `（${e.pr}）` : ""}`).join("\n")];
    });
    return kinds.length === 0 ? [] : [`## ${title}`, ...kinds];
  });
  const list =
    others.length === 0 || others.length > MAX_OTHERS
      ? []
      : [`<details>\n<summary>ほかの変更（${others.length} 件）</summary>`, others.map((t) => `- ${plainTitle(t)}`).join("\n"), "</details>"];
  return [
    ...(sections.length === 0 ? ["使う人から見て変わることの説明はありません。"] : sections),
    ...list,
    `[前の版からの全部の変更](${compareUrl})`,
  ].join("\n\n");
}

/** 書き忘れか。PR が配るものを変えていて、release-notes/ のファイルを足さず、説明にも要らないと書いていない */
export function missingNote({ changed, added, body }) {
  return added.length === 0 && !NONE.test(body) && changed.some((f) => SHIPPED.test(f) && !NOT_SHIPPED.test(f));
}

const git = (...args) => execFileSync("git", args, { encoding: "utf8", maxBuffer: 1 << 28, stdio: ["ignore", "pipe", "pipe"] });
const lines = (out) => out.split("\n").filter((l) => l !== "");
const isNote = (f) => f.endsWith(".md") && f !== `${DIR}/README.md`;

const commitOf = (rev) => {
  try {
    return git("rev-parse", "--verify", "--quiet", "--end-of-options", `${rev}^{commit}`).trim();
  } catch {
    return "";
  }
};

/** from と to の間で足された release-notes/ のファイル */
const addedNotes = (from, to) =>
  lines(git("-c", "core.quotePath=false", "diff", "--no-renames", "--diff-filter=A", "--name-only", from, to, "--", DIR)).filter(isNote);

/** from から to までに main に入ったコミット。版を上げただけのコミットとマージは除く */
const commits = (from, to) =>
  lines(git("log", "--first-parent", "--no-merges", "--format=%H%x09%s", `${from}..${to}`))
    .map((l) => ({ sha: l.slice(0, l.indexOf("\t")), title: l.slice(l.indexOf("\t") + 1) }))
    .filter(({ title }) => !/^v\d/.test(title));

function runRender({ from, to, repo }) {
  const [base, head] = [from ? commitOf(from) : "", commitOf(to)];
  if (!head) throw new Error(`コミットがありません: ${to}`);
  if (!base) {
    console.error(`前に出したコミットが分からないので、変わったことを書きません: ${from || "（空）"}`);
    return;
  }
  const notes = addedNotes(base, head).map((file) => {
    const [sha, title] = git("log", "--first-parent", "-m", "-1", "--diff-filter=A", "--format=%H%x09%s", head, "--", file).trim().split("\t");
    const { entries, errors } = parseNote(git("show", `${head}:${file}`));
    // 検査を通らずに入ったファイルで、リリースは止めない
    errors.forEach((e) => console.error(`${file}: ${e}`));
    const pr = /\((#\d+)\)$/.exec(title ?? "")?.[1];
    return { sha, entries: entries.map((e) => ({ ...e, pr })) };
  });
  const entries = notes.flatMap((n) => n.entries);
  const shown = new Set(notes.filter((n) => n.entries.length > 0).map((n) => n.sha));
  const others = commits(base, head).filter((c) => !shown.has(c.sha));
  console.log(render({ entries, others: others.map((c) => c.title), compareUrl: `https://github.com/${repo}/compare/${base}...${head}` }));
}

function runCheck({ from, to, "body-file": bodyFile }) {
  const notes = lines(git("-c", "core.quotePath=false", "ls-tree", "-r", "--name-only", to, "--", `${DIR}/`)).filter((f) => f !== `${DIR}/README.md`);
  const broken = notes.flatMap((file) =>
    isNote(file) ? parseNote(git("show", `${to}:${file}`)).errors.map((e) => `${file}: ${e}`) : [`${file}: 名前は .md で終わらせてください`],
  );
  const missing = missingNote({
    changed: lines(git("-c", "core.quotePath=false", "diff", "--no-renames", "--name-only", from, to)),
    added: addedNotes(from, to),
    body: fs.readFileSync(bodyFile, "utf8"),
  });
  const errors = [
    ...broken,
    ...(missing
      ? [
          `使う人から見て変わることを ${DIR}/<名前>.md に書いてください。無ければ、PR の説明に「リリースノート: なし」の行を足して、このジョブを再実行してください`,
        ]
      : []),
  ];
  errors.forEach((e) => console.log(`::error::${e}（書き方は ${DIR}/README.md）`));
  if (errors.length > 0) process.exitCode = 1;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const { positionals, values } = parseArgs({
    allowPositionals: true,
    options: Object.fromEntries(["from", "to", "repo", "body-file"].map((o) => [o, { type: "string", default: "" }])),
  });
  const run = { render: runRender, check: runCheck }[positionals[0]];
  if (!run) throw new Error("render か check を指定してください");
  run(values);
}
