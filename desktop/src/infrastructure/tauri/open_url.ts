// URL を手元の外部ブラウザで開く（#96）、Tauri の native 側（native/src/open_url.rs）の命令。

import { invoke } from "@tauri-apps/api/core";

import type { OpenUrlExternally } from "../../features/url_open.ts";

/** OpenUrlExternally（features/url_open.ts）の本物。 */
export const openUrlExternally: OpenUrlExternally = (target, url) =>
  invoke("open_url_external", { target, url });
