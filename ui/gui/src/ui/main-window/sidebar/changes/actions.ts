// CHANGES の行のキーの操作（keys.ts の ChangesAction）を行う。DOM の行は引数で受ける。

import { openKeyList } from "../../../modules/commands/KeyListDialog.tsx";
import type { ChangesAction } from "../../../../features/changes/keys.ts";
import { moveIndex } from "../../../../features/changes/keys.ts";
import type { ChangeEntry } from "../../../../features/changes/model.ts";
import type { ChangesShjKey } from "../../../../infrastructure/rpc/protocol.ts";

/** 一覧のそとへ頼むこと（shj・端末・エクスプローラは呼ぶ側が知っている）。 */
export interface ChangesHandlers {
  /** 変更の行を押した・開いた（path は ChangeRow.path） */
  onSelect: (path: string) => void;
  /** shj の CHANGES のキー（s・r・R・Space・:） */
  onShjKey?: (key: ChangesShjKey) => void;
  /** エクスプローラに移る（Tab） */
  onExplorer?: () => void;
  /** 端末に戻る（Esc・q） */
  onLeave?: () => void;
  /** ファイルツリーと CHANGES の境目を動かすリサイズモードに入る（S。#706） */
  onResizeMode?: () => void;
}

/** 操作が使うもの。 */
export interface ChangesContext extends ChangesHandlers {
  /** いま見えている行（上から順） */
  entries: () => readonly ChangeEntry[];
  /** 見えている行の要素（entries と同じ並び） */
  rowEls: () => HTMLElement[];
  /** フォルダを開く（true）・閉じる（false） */
  setFolder: (key: string, open: boolean) => void;
}

/** 行 en（要素 el）で a をする。何かしたら true（ブラウザの既定の動き・スクロールを止める）。 */
export function runChangesAction(
  ctx: ChangesContext,
  en: ChangeEntry,
  el: HTMLElement,
  a: ChangesAction,
): boolean {
  switch (a.kind) {
    case "move": {
      // 端で動けなくても、↑ ↓ で一覧がスクロールしないように止める
      const els = ctx.rowEls();
      const next = els[moveIndex(ctx.entries(), els.indexOf(el), a.to)];
      next?.focus();
      next?.scrollIntoView({ block: "nearest" });
      return true;
    }
    case "folder":
      ctx.setFolder(en.key, a.op === "toggle" ? !en.expanded : a.op === "open");
      return true;
    case "open":
      if (en.row) ctx.onSelect(en.row.path);
      return true;
    case "shj":
      if (!ctx.onShjKey) return false;
      ctx.onShjKey(a.key);
      return true;
    case "explorer":
      if (!ctx.onExplorer) return false;
      ctx.onExplorer();
      return true;
    case "leave":
      if (!ctx.onLeave) return false;
      ctx.onLeave();
      return true;
    case "help":
      openKeyList("changes");
      return true;
    case "resize":
      if (!ctx.onResizeMode) return false;
      ctx.onResizeMode();
      return true;
  }
}
