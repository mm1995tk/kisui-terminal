// 使われていない import を、TypeScript の言語サーバー（tsc --lsp）の「Remove Unused Imports」で消す。
// エディタでこの操作をするのと同じ結果になる。scripts/autofix.sh から呼ぶ。
//
// 使い方: node scripts/ts-unused-imports.mjs <tsconfig.json>...
//
// TypeScript 7.0 の言語サーバーは、使われていない変数や関数を消す修正（Remove unused declaration）を
// まだ持たないので、消すのは import だけ。
import { execFileSync, spawn } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

// 公開の入口（bin/tsc）から動かす。lib/ の中のモジュールは、版が上がると呼び方が変わる
const tsc = fileURLToPath(new URL("../node_modules/typescript/bin/tsc", import.meta.url));
const configs = process.argv.slice(2);
const root = process.cwd();

// 直す対象: 各 tsconfig.json の中の、このリポジトリのファイル（node_modules と .d.ts を除く）
const files = new Set();
for (const config of configs) {
  const out = execFileSync(process.execPath, [tsc, "-p", config, "--listFilesOnly"], { encoding: "utf8" });
  for (const f of out.split("\n").map((l) => l.trim())) {
    if (!f || f.includes("/node_modules/") || f.endsWith(".d.ts")) continue;
    const abs = path.resolve(f);
    if (abs.startsWith(root + path.sep) && /\.(ts|tsx|js|mjs|jsx)$/.test(abs)) files.add(abs);
  }
}

const server = spawn(process.execPath, [tsc, "--lsp", "--stdio"], { stdio: ["pipe", "pipe", "inherit"] });
let buf = Buffer.alloc(0);
let nextId = 0;
const pending = new Map();
const send = (m) => {
  const s = JSON.stringify({ jsonrpc: "2.0", ...m });
  server.stdin.write(`Content-Length: ${Buffer.byteLength(s)}\r\n\r\n${s}`);
};
const request = (method, params) =>
  new Promise((resolve, reject) => {
    const id = ++nextId;
    pending.set(id, (m) => (m.error ? reject(new Error(`${method}: ${m.error.message}`)) : resolve(m.result)));
    send({ id, method, params });
  });
server.stdout.on("data", (d) => {
  buf = Buffer.concat([buf, d]);
  for (;;) {
    const end = buf.indexOf("\r\n\r\n");
    if (end < 0) return;
    const len = Number(/Content-Length: (\d+)/i.exec(buf.subarray(0, end).toString())[1]);
    if (buf.length < end + 4 + len) return;
    const m = JSON.parse(buf.subarray(end + 4, end + 4 + len).toString());
    buf = buf.subarray(end + 4 + len);
    if (m.id !== undefined && m.method) send({ id: m.id, result: null }); // サーバーからの問い合わせには何も返さない
    else if (m.id !== undefined) pending.get(m.id)?.(m);
  }
});

// 使われていないことを言う診断（6133: 読まれない、6192: import が全部使われない、6196: 使われない）
const UNUSED = new Set([6133, 6192, 6196]);

// import 文の範囲（文字列の位置の組）
function importSpans(text) {
  const spans = [];
  const re = /^import\b[\s\S]*?(?:from\s*)?["'][^"'\n]+["'][^\S\n]*;?/gm;
  for (let m; (m = re.exec(text)); ) spans.push([m.index, m.index + m[0].length]);
  return spans;
}

// LSP の位置（UTF-16 の列）を文字列の位置にする
function offset(text, { line, character }) {
  let i = 0;
  for (let l = 0; l < line; l++) i = text.indexOf("\n", i) + 1;
  return i + character;
}

const rootUri = pathToFileURL(root).href;
await request("initialize", {
  processId: process.pid,
  rootUri,
  workspaceFolders: [{ uri: rootUri, name: path.basename(root) }],
  capabilities: { textDocument: { codeAction: { codeActionLiteralSupport: { codeActionKind: { valueSet: ["source"] } } } } },
});
send({ method: "initialized", params: {} });

// 当てる修正の種類。サーバーは、言語を足した名前（source.removeUnusedImports.ts）で返すことがある
const KIND = "source.removeUnusedImports";

let changed = 0;
for (const file of [...files].sort()) {
  const uri = pathToFileURL(file).href;
  const text = fs.readFileSync(file, "utf8");
  const languageId = file.endsWith("x") ? (file.endsWith(".tsx") ? "typescriptreact" : "javascriptreact") : file.endsWith(".ts") ? "typescript" : "javascript";
  send({ method: "textDocument/didOpen", params: { textDocument: { uri, languageId, version: 1, text } } });
  // この修正は import を並べ替えもするので、使われていない import があるファイルにだけ当てる
  const report = await request("textDocument/diagnostic", { textDocument: { uri } });
  const imports = importSpans(text);
  const unused = (report?.items ?? []).some(
    (d) => UNUSED.has(Number(d.code)) && imports.some(([s, e]) => s <= offset(text, d.range.start) && offset(text, d.range.start) < e),
  );
  if (!unused) {
    send({ method: "textDocument/didClose", params: { textDocument: { uri } } });
    continue;
  }
  const actions =
    (await request("textDocument/codeAction", {
      textDocument: { uri },
      range: { start: { line: 0, character: 0 }, end: { line: 0, character: 0 } },
      context: { diagnostics: [], only: [KIND] },
    })) ?? [];
  send({ method: "textDocument/didClose", params: { textDocument: { uri } } });
  const action = actions.find((a) => a.kind === KIND || a.kind?.startsWith(`${KIND}.`));
  // 何も直さないまま成功に見えるのを防ぐ
  if (!action) throw new Error(`${path.relative(root, file)}: 使われていない import があるのに、消す修正が返ってきません`);
  const edits = [
    ...(action.edit?.changes?.[uri] ?? []),
    ...(action.edit?.documentChanges ?? []).filter((c) => c.textDocument?.uri === uri).flatMap((c) => c.edits),
  ];
  if (edits.length === 0) continue;
  let out = text;
  for (const e of edits.map((e) => ({ ...e, s: offset(text, e.range.start), t: offset(text, e.range.end) })).sort((a, b) => b.s - a.s)) {
    out = out.slice(0, e.s) + e.newText + out.slice(e.t);
  }
  if (out !== text) {
    fs.writeFileSync(file, out);
    console.log(`ts-unused-imports: ${path.relative(root, fileURLToPath(uri))}`);
    changed++;
  }
}
await request("shutdown");
send({ method: "exit" });
console.log(`ts-unused-imports: ${changed} 個のファイルを直した`);
