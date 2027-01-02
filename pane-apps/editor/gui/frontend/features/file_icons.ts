// ツリーのアイコン（D2）。絵は vscode-icons のもの（アイコンの絵は CC BY-SA 4.0、app/desktop/src/assets/vscode-icons-LICENSE.txt）。
// ここではどのファイル・フォルダにどの絵を出すかだけを決め、絵の名前（vscode-icons の名前、例 "file-type-go"）を返す。
// 絵そのもの（SVG）は ui 側の pane-apps/editor/gui/frontend/views/vscode_icons.gen.ts が持ち、pane.tsx の TreePane が描く。
// shj の TUI（internal/core/internal/feature/explorer/icon.go）は Nerd Font の字で出すので、絵柄は GUI だけのもの。

export interface TreeIcon {
  /** vscode-icons の絵の名前（例 "file-type-go"、"default-folder-opened"） */
  name: TreeIconName;
}

const FILE = "default-file";
const FOLDER = "default-folder";

/** 名前（小文字）でそのまま決まるファイル。拡張子より先に見る。 */
const fileByName = {
  "go.mod": "go-package",
  "go.sum": "go-package",
  "go.work": "go-work",
  "go.work.sum": "go-work",
  "flake.lock": "nix",
  "cargo.toml": "cargo",
  "cargo.lock": "cargo",
  "rust-toolchain": "rust-toolchain",
  "rust-toolchain.toml": "rust-toolchain",
  "rustfmt.toml": "rustfmt",
  ".rustfmt.toml": "rustfmt",
  "package.json": "npm",
  "package-lock.json": "npm",
  ".npmrc": "npm",
  "yarn.lock": "yarn",
  "pnpm-lock.yaml": "pnpm",
  "pnpm-workspace.yaml": "pnpm",
  "bun.lock": "bun",
  "bun.lockb": "bun",
  "deno.json": "deno",
  "deno.jsonc": "deno",
  "tsconfig.json": "tsconfig",
  "jsconfig.json": "jsconfig",
  "vite.config.ts": "vite",
  "vite.config.js": "vite",
  "vitest.config.ts": "vitest",
  ".editorconfig": "editorconfig",
  ".envrc": "direnv",
  ".env": "dotenv",
  ".gitignore": "git",
  ".gitattributes": "git",
  ".gitmodules": "git",
  ".gitkeep": "git",
  dockerfile: "docker",
  ".dockerignore": "docker",
  "docker-compose.yml": "docker",
  "docker-compose.yaml": "docker",
  "compose.yml": "docker",
  "compose.yaml": "docker",
  license: "license",
  "license.md": "license",
  "license.txt": "license",
  copying: "license",
  "readme.md": "readme",
  readme: "readme",
  "changelog.md": "changelog",
  changelog: "changelog",
  "contributing.md": "contributing",
  "agents.md": "agents",
  "claude.md": "claude",
  justfile: "just",
  ".justfile": "just",
  "cmakelists.txt": "cmake",
  "wrangler.toml": "cloudflare",
  "wrangler.json": "cloudflare",
  "wrangler.jsonc": "cloudflare",
  codeowners: "codeowners",
  "renovate.json": "renovate",
  "dependabot.yml": "dependabot",
  ".prettierrc": "prettier",
  "eslint.config.js": "eslint",
  "eslint.config.mjs": "eslint",
} as const satisfies Record<string, string>;

/** 拡張子（小文字、点なし）で決まるファイル。 */
const fileByExt = {
  go: "go",
  nix: "nix",
  rs: "rust",
  hs: "haskell",
  lhs: "haskell",
  cabal: "cabal",
  ml: "ocaml",
  mli: "ocaml",
  purs: "purescript",
  idr: "idris",
  agda: "agda",
  lean: "lean",
  fs: "fsharp",
  fsx: "fsharp",
  scala: "scala",
  clj: "clojure",
  cljs: "clojure",
  erl: "erlang",
  ex: "elixir",
  exs: "elixir",
  elm: "elm",
  gleam: "gleam",
  zig: "zig",
  nim: "nim",
  jl: "julia",
  r: "r",
  tf: "terraform",
  tfvars: "terraform",
  ts: "typescript",
  mts: "typescript",
  cts: "typescript",
  tsx: "reactts",
  js: "js",
  mjs: "js",
  cjs: "js",
  jsx: "reactjs",
  json: "json",
  json5: "json5",
  jsonc: "json",
  vue: "vue",
  svelte: "svelte",
  astro: "astro",
  html: "html",
  htm: "html",
  css: "css",
  scss: "scss",
  sass: "sass",
  less: "less",
  md: "markdown",
  markdown: "markdown",
  mdx: "mdx",
  tex: "tex",
  py: "python",
  rb: "ruby",
  java: "java",
  kt: "kotlin",
  kts: "kotlin",
  gradle: "gradle",
  swift: "swift",
  c: "c",
  h: "cheader",
  cc: "cpp",
  cpp: "cpp",
  cxx: "cpp",
  hpp: "cppheader",
  m: "objectivec",
  dart: "dartlang",
  lua: "lua",
  vim: "vim",
  el: "emacs",
  sh: "shell",
  bash: "shell",
  zsh: "shell",
  fish: "shell",
  nu: "nushell",
  ps1: "powershell",
  toml: "toml",
  yaml: "yaml",
  yml: "yaml",
  xml: "xml",
  ini: "ini",
  sql: "sql",
  sqlite: "sqlite",
  db: "sqlite",
  graphql: "graphql",
  gql: "graphql",
  proto: "protobuf",
  wasm: "wasm",
  wat: "wasm",
  http: "http",
  ipynb: "jupyter",
  png: "image",
  jpg: "image",
  jpeg: "image",
  gif: "image",
  webp: "image",
  bmp: "image",
  ico: "image",
  avif: "image",
  svg: "svg",
  psd: "photoshop",
  mp4: "video",
  mov: "video",
  webm: "video",
  mkv: "video",
  mp3: "audio",
  wav: "audio",
  flac: "audio",
  ogg: "audio",
  m4a: "audio",
  ttf: "font",
  otf: "font",
  woff: "font",
  woff2: "font",
  pdf: "pdf2",
  csv: "csv",
  tsv: "csv",
  xlsx: "excel",
  xls: "excel",
  docx: "word",
  doc: "word",
  pptx: "powerpoint",
  ppt: "powerpoint",
  txt: "text",
  log: "log",
  zip: "zip",
  tar: "zip",
  gz: "zip",
  tgz: "zip",
  xz: "zip",
  zst: "zip",
  "7z": "zip",
  pem: "cert",
  crt: "cert",
  key: "key",
  gpg: "gpg",
  asc: "gpg",
  diff: "diff",
  patch: "patch",
} as const satisfies Record<string, string>;

/** 名前（小文字）で絵の決まるフォルダ（vscode-icons の "folder-type-" の後ろ）。無ければ素のフォルダ。 */
const folderByName = {
  ".github": "github",
  ".git": "git",
  ".vscode": "vscode",
  ".claude": "claude",
  ".devcontainer": "devcontainer",
  ".husky": "husky",
  workflows: "githubactions",
  src: "src",
  source: "src",
  app: "app",
  apps: "app",
  cmd: "cli",
  bin: "binary",
  lib: "library",
  libs: "library",
  pkg: "package",
  packages: "package",
  core: "common",
  common: "common",
  shared: "shared",
  server: "server",
  client: "client",
  api: "api",
  rpc: "api",
  proxy: "server",
  docs: "docs",
  doc: "docs",
  test: "test",
  tests: "test",
  __tests__: "test",
  e2e: "e2e",
  mock: "mock",
  mocks: "mock",
  scripts: "script",
  script: "script",
  tools: "tools",
  config: "config",
  configs: "config",
  ".config": "config",
  dist: "dist",
  build: "dist",
  out: "dist",
  target: "dist",
  node_modules: "node",
  public: "public",
  assets: "asset",
  images: "images",
  img: "images",
  fonts: "fonts",
  styles: "style",
  css: "css",
  components: "component",
  hooks: "hook",
  i18n: "locale",
  locales: "locale",
  plugins: "plugin",
  extension: "plugin",
  extensions: "plugin",
  skills: "skill",
  templates: "template",
  themes: "theme",
  logs: "log",
  tmp: "temp",
  temp: "temp",
  nix: "nix",
  docker: "docker",
  terraform: "package",
  db: "db",
  migrations: "db",
  schema: "schema",
  schemas: "schema",
  models: "model",
  services: "services",
  "src-tauri": "tauri",
  ".storybook": "story",
  stories: "story",
  wasm: "wasm",
  emulator: "wasm",
  packaging: "package",
} as const satisfies Record<string, string>;

type ValueOf<T> = T[keyof T];
type FileType = ValueOf<typeof fileByName> | ValueOf<typeof fileByExt>;

/** iconFor が返しうる絵の名前。絵の表（vscode_icons.gen.ts）の型がこれを使うので、表に足りない絵・余った絵があれば、型の検査が止める。 */
export type TreeIconName =
  | typeof FILE
  | typeof FOLDER
  | `${typeof FOLDER}-opened`
  | `file-type-${FileType}`
  | `folder-type-${ValueOf<typeof folderByName>}${"" | "-opened"}`;

/** 表が自分で持つキーだけを引く（"constructor" などの Object.prototype の名前を拾わないように）。 */
function lookup<V extends string>(
  table: Readonly<Record<string, V>>,
  key: string,
): V | undefined {
  return Object.hasOwn(table, key) ? table[key] : undefined;
}

/** 拡張子（Go の filepath.Ext と同じく、最後の「.」より後ろ。無ければ ""）。 */
function ext(name: string): string {
  const i = name.lastIndexOf(".");
  return i < 0 ? "" : name.slice(i + 1);
}

/** ツリーの 1 行のアイコン。 */
export function iconFor(
  name: string,
  dir: boolean,
  expanded: boolean,
): TreeIcon {
  const n = name.toLowerCase();
  if (dir) {
    const t = lookup(folderByName, n);
    const base = t === undefined ? FOLDER : (`folder-type-${t}` as const);
    return { name: expanded ? `${base}-opened` : base };
  }
  const t = lookup(fileByName, n) ?? lookup(fileByExt, ext(n));
  return { name: t === undefined ? FILE : `file-type-${t}` };
}

/** TreeIconName のすべて。絵の表（vscode_icons.gen.ts）を作るときに使う。 */
export function allIconNames(): TreeIconName[] {
  const names = new Set<TreeIconName>([FILE, FOLDER, `${FOLDER}-opened`]);
  for (const t of [...Object.values(fileByName), ...Object.values(fileByExt)])
    names.add(`file-type-${t}`);
  for (const t of Object.values(folderByName)) {
    names.add(`folder-type-${t}`);
    names.add(`folder-type-${t}-opened`);
  }
  return [...names].sort();
}
