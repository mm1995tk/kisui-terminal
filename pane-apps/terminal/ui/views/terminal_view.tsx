import { createTerminal } from "coneko-term";
import {
  createEffect,
  createSignal,
  onCleanup,
  onMount,
  type JSX,
} from "solid-js";

import { monoFontsReady } from "#support/ui/styles/fonts.ts";
import {
  MONO_FONT_FAMILY,
  TERM_FONT_SIZE,
  TERM_SCROLLBAR_WIDTH,
} from "#support/ui/styles/mono_font.ts";
import { TermLink, type TermSink } from "../features/link.ts";
import { connectClipboard } from "#desktop/features/clipboard/clipboard_bridge.ts";
import { IS_MAC } from "#desktop/features/commands/gui_keys.ts";
import { matchSpec, parseSpec } from "#desktop/features/commands/keyspec.ts";
import { T } from "../i18n/index.ts";
import type { ProgramViewProps } from "#desktop/views/modules/apps/program_view.ts";
import { registerPasteTarget } from "#desktop/views/modules/clipboard_history/paste_target.ts";
import { macEditKey } from "./mac_edit_keys.ts";
import { SelectionCopy } from "./selection_copy.ts";
import { createTransfer } from "#desktop/features/file_transfer/transfer.ts";
import {
  collectDrop,
  droppedFiles,
  hasFiles,
  locate,
  offeredMimes,
  pastedPaths,
  resolveRequest,
  type DropItem,
} from "./dnd.ts";
import {
  notificationSupportFor,
  shouldNotify,
  toOsNotification,
} from "../features/notify.ts";
import { rememberNotified } from "#desktop/features/serve_panes/last_notified.ts";
import "./terminal.css";
import { terminalTheme } from "./theme.ts";
import { DRAWN_TIMEOUT_MS } from "#desktop/panes/app.ts";
import { throttle } from "#support/ui/behaviors/throttle.ts";

/** 欄の大きさが変わり続けるとき、列の数を測り直す間隔（ms）。 */
const REFIT_INTERVAL_MS = 80;

/** 貼り付けのキー（Linux）。webview の既定の動きが `paste` イベントを出し、coneko-term が受けて貼る。 */
const PASTE_KEY = parseSpec("Ctrl+Shift+V");
/** 選んである字をコピーするキー（Linux）。 */
const COPY_KEY = parseSpec("Ctrl+Shift+C");

/**
 * ターミナル 1 つの欄（F1）。coneko-term で描き、shj とのやりとりは TermLink に任せる。
 * 大きさは欄に合わせ（term.fit）、変わったら term.resize を送る。並べ方は PaneGrid（F4）が決める。
 */
export function TerminalView(props: ProgramViewProps): JSX.Element {
  // 登録（PROGRAM_APP）で自分が作ったものだけが届く
  const { program, outside: env } = props;
  if (!(program instanceof TermLink))
    throw new Error(`not a terminal: ${program.id}`);
  const link: TermLink = program;
  let host!: HTMLDivElement;
  const term = createTerminal({
    fontFamily: MONO_FONT_FAMILY,
    // macOS の kitty の既定（font_size 11pt）に合わせる。kitty は macOS で 1pt を 1 論理ピクセル（72dpi × 拡大率）として描くので、11pt は 11px。
    // Linux の kitty は 96dpi を基準にするので 11pt はおよそ 14.7px になる。Linux の kitty にはそろえていない
    fontSize: TERM_FONT_SIZE,
    cursorBlink: true,
    // macOS で Option を Alt として送る（ESC を前に付ける。kitty のキーの方式では Alt の修飾として送る）。シェルの Alt+B / F を使うため（kitty のキーの方式を使う shj にも、Option+字は US 配列の字に Alt の修飾を付けて届く。coneko-term 0.1.16 から）、Option で特殊な字（å、∂）を打てることは捨てる。戻す設定は作らない。Linux・Windows の Alt には効かない
    macOptionIsMeta: true,
    scrollback: 5000,
    // ファイルエクスプローラ（sidebar.css の .sidebar::-webkit-scrollbar）と同じ細さ
    scrollbarWidth: TERM_SCROLLBAR_WIDTH,
    theme: terminalTheme,
  });

  // 最初の画面を書き終えたか。それまでの coneko-term は空（カーソルだけ）なので、ペインを見せない（PaneGrid が前のペインを残す）
  let drawn = false;
  let drawnTimer: ReturnType<typeof setTimeout> | undefined;
  const markDrawn = () => {
    clearTimeout(drawnTimer);
    if (drawn) return;
    drawn = true;
    props.onDrawn();
  };
  onCleanup(() => clearTimeout(drawnTimer));

  const sink: TermSink = {
    write: (data, done) => term.write(data, done),
    notice: (text) => term.write(text),
    reset: () => term.reset(),
    drawn: markDrawn,
  };

  /** 選んである字を OS のクリップボードへ入れる。何も選んでいなければ何もしない */
  const copySelection = () => {
    if (!term.hasSelection()) return;
    const text = term.getSelection();
    if (!text) return;
    void env.clipboard.write({ kind: "text", text }).then(
      () => env.copied(),
      () => {},
    );
  };

  // Linux の貼り付けとコピーのキーは、coneko-term に渡さない（渡すと、`CSI u` の形でプログラムへ送り、webview の貼り付けを止める）。
  // macOS の Cmd+V は、coneko-term が元から送らない
  term.attachCustomKeyEventHandler((e) => {
    if (IS_MAC) {
      const edit = macEditKey(e, term.mouseReporting());
      if (!edit) return true;
      e.preventDefault();
      if (e.type === "keydown" && !e.repeat) {
        if (edit === "all") term.selectAll();
        else if (edit === "copy") copySelection();
      }
      return false;
    }
    if (matchSpec(e, COPY_KEY)) {
      if (e.type === "keydown") {
        e.preventDefault();
        if (!e.repeat) copySelection();
      }
      return false;
    }
    return !matchSpec(e, PASTE_KEY);
  });

  // キー・貼り付け・マウスの報告・問い合わせへの返事は、どれもバイト列で出てくる
  term.onData((b) => link.input(b));

  // URL のクリック（cmd / ctrl の判定と開く先は url_open.ts と呼ぶ側）
  term.onUrlClick((c) => props.onUrl?.(c));
  // ターミナルの通知（kitty の OSC 99）を OS の通知につなぐ。何に対応すると答えるかは notify.ts
  term.onNotificationQuery((id) =>
    term.replyNotificationQuery(
      id,
      notificationSupportFor(navigator.userAgent),
    ),
  );
  // 出した通知の取り消し関数。欄が無くなったら、あとで返ってきても欄を触らない
  const notifyCancels = new Set<() => void>();
  onCleanup(() => notifyCancels.forEach((c) => c()));
  term.onNotification((n) => {
    if (
      !shouldNotify(n.when, {
        // Window が前に無いときも、document.activeElement はこの欄の中に残るので、両方を見る
        cellFocused:
          document.hasFocus() && host.contains(document.activeElement),
        cellVisible: props.shown,
        pageVisible: document.visibilityState === "visible",
      })
    )
      return;
    void (async () => {
      try {
        const cancel = await env.notify(
          toOsNotification(n),
          n.actions.focus,
          (kind) => {
            notifyCancels.delete(cancel);
            if (kind === "activated") {
              // 欄を前に出す（Window は Rust 側が前に出す）。a=focus が無い通知は、欄を動かさない
              if (n.actions.focus) props.onFront();
              if (n.actions.report) term.notificationActivated(n.id);
            } else if (n.reportClose) {
              term.notificationClosed(n.id);
            }
          },
        );
        notifyCancels.add(cancel);
        // リーダーの i g で、この欄を前に出せるようにする（欄が無くなったら忘れる）
        const forget = rememberNotified(() => props.onFront());
        notifyCancels.add(forget);
      } catch {
        // 通知を出せなくても、ターミナルの動きには関わらない
      }
    })();
  });

  // ターミナルのクリップボード（kitty の OSC 5522 と xterm の OSC 52）を OS につなぐ（clipboard_bridge.ts）
  onCleanup(connectClipboard(term, env.clipboard, env.askClipboardRead));

  // ターミナルのファイル転送（kitty の OSC 5113）を OS につなぐ。聞いてから、許された範囲だけ読み書きする（transfer.ts）
  const transfer = createTransfer(
    term,
    env.transfer,
    env.askTransfer,
    `v${++viewSeq}`,
  );
  term.onFileTransfer((e) => transfer.handle(e));
  onCleanup(() => transfer.dispose());

  // ターミナルのドロップ（kitty の drag and drop protocol）を、WebView の HTML5 DnD につなぐ。
  // プログラムが受け付けると言っていない間は何もしない（今の動きを変えない）。
  // 受けるのは OS から落とされたテキストとファイルの中身だけ。ファイルは頼まれたときに読む（落としたものだけ）。
  // プログラムが始めるドラッグを OS に出すのはここではしない（Tauri に始める口が無い）
  let dropped: DropItem[] = [];
  // プログラムが、今の位置では受けないと答えたか（dropResponse の operation が null）
  let dropRefused = false;
  const dropPoint = (e: DragEvent) => {
    const cell = term.cellSize();
    if (!cell) return undefined;
    return locate(
      host.getBoundingClientRect(),
      cell,
      { cols: term.cols(), rows: term.rows() },
      { x: e.clientX, y: e.clientY },
    );
  };
  term.onDnd((e) => {
    if (e.type === "dropDisabled" || e.type === "dropFinished") dropped = [];
    if (e.type === "dropResponse") dropRefused = e.operation === null;
    if (e.type !== "dropRequest") return;
    const req = e.request;
    const r = resolveRequest(req, dropped);
    if (r.kind === "error") return term.replyDropError(req, r.error);
    if (r.kind === "data") {
      void r.item.read().then(
        (data) => term.replyDropData(req, { kind: "mime" }, data),
        () => term.replyDropError(req, "EIO"),
      );
    }
  });
  const onDragOver = (e: DragEvent) => {
    const dt = e.dataTransfer;
    if (!dt) return;
    if (!term.dropAccepting()) {
      if (!hasFiles(dt)) return;
      e.preventDefault();
      dt.dropEffect = "copy";
      return;
    }
    const at = dropPoint(e);
    if (!at) return;
    e.preventDefault();
    dt.dropEffect = dropRefused ? "none" : "copy";
    term.dropMove(at, offeredMimes(dt.types, Array.from(dt.items)), {
      copy: true,
    });
  };
  const onDragLeave = (e: DragEvent) => {
    if (e.relatedTarget instanceof Node && host.contains(e.relatedTarget)) {
      return;
    }
    dropRefused = false;
    term.dropLeave();
  };
  let gone = false;
  onCleanup(() => (gone = true));
  /** ドロップを自分では受けないプログラム（シェルや Claude Code）に、ファイルを、シェルが動いているマシンに置いたパスで渡す */
  const pasteFiles = async (files: File[] | "folder") => {
    try {
      if (files === "folder") throw new Error(T("terminal.drop.folder"));
      if (files.length === 0) return;
      props.onFocus();
      term.focus();
      const paths: string[] = [];
      for (const f of files) paths.push(await link.putFile(f));
      if (!gone) term.paste(pastedPaths(paths));
    } catch (e) {
      env.failed({
        title: T("terminal.drop.failed"),
        error: e instanceof Error ? e.message : String(e),
      });
    }
  };
  const onDrop = (e: DragEvent) => {
    const dt = e.dataTransfer;
    if (!dt) return;
    if (!term.dropAccepting()) {
      if (!hasFiles(dt)) return;
      e.preventDefault();
      void pasteFiles(droppedFiles(dt));
      return;
    }
    e.preventDefault();
    const at = dropPoint(e);
    const refused = dropRefused;
    dropRefused = false;
    const items = refused ? [] : collectDrop(dt);
    if (!at || items.length === 0) {
      term.dropLeave();
      return;
    }
    const sent = term.dropDrop(
      at,
      items.map((i) => i.mime),
      { copy: true },
    );
    // 送れなかった（受け付けをやめた直後など）ときは、ファイルを持ち越さない
    dropped = sent ? items : [];
  };

  // マウスで文字を選び終えた（離した）瞬間に、OS のクリップボードへ入れる（Cmd+C は使わない）。
  // プログラムがマウスを受けている間は選択が変わらないので、何もしない（判定は SelectionCopy）
  const selection = new SelectionCopy();
  term.onSelectionChange(() => selection.selectionChanged());
  const onPress = () => selection.press();
  const onRelease = () => {
    if (!selection.release()) return;
    // coneko-term も同じ mouseup で選択を確定するので、そのあとに読む
    setTimeout(copySelection, 0);
  };

  function refit() {
    if (!host.isConnected || host.clientWidth === 0) return;
    term.fit();
    link.resize(term.cols(), term.rows());
  }

  // 開いて欄に合わせ終えたか。それまでは link に大きさを送らず、bind もしない
  // （coneko-term の既定の 80×24 を送ると、動いているシェルが一度縮んでしまう）
  const [opened, setOpened] = createSignal(false);

  onMount(() => {
    // coneko-term は open のときに字の幅を測るので、JetBrains Mono を読み終えてから開く
    // （先に開くと代わりの字で測ってしまい、字の間が合わない）
    let disposed = false;
    let cellSub: { dispose: () => void } | undefined;
    props.focusRef(() => term.focus());
    onCleanup(registerPasteTarget(host, (text) => term.paste(text)));
    host.addEventListener("mousedown", onPress, true);
    document.addEventListener("mouseup", onRelease);
    host.addEventListener("dragenter", onDragOver);
    host.addEventListener("dragover", onDragOver);
    host.addEventListener("dragleave", onDragLeave);
    host.addEventListener("drop", onDrop);
    onCleanup(() => props.focusRef(undefined));
    // ドラッグでサイドバーの幅を変えている間は毎フレーム大きさが変わる。そのたびに列の数を測り直して
    // shj に送ると、shj の描き直しが追いつかず、中身が空になる。間引いて、最後の大きさは必ず測る
    const refitThrottled = throttle(refit, REFIT_INTERVAL_MS);
    /** 別の Tab を出している間に、大きさが変わった */
    let outdated = false;
    const ro = new ResizeObserver(() => {
      if (props.behind) outdated = true;
      else refitThrottled();
    });
    createEffect(() => {
      if (props.behind || !outdated) return;
      outdated = false;
      refitThrottled();
    });
    onCleanup(() => {
      host.removeEventListener("mousedown", onPress, true);
      document.removeEventListener("mouseup", onRelease);
      host.removeEventListener("dragenter", onDragOver);
      host.removeEventListener("dragover", onDragOver);
      host.removeEventListener("dragleave", onDragLeave);
      host.removeEventListener("drop", onDrop);
      disposed = true;
      cellSub?.dispose();
      ro.disconnect();
      refitThrottled.cancel();
    });
    void monoFontsReady.then(() => {
      if (disposed) return;
      term.open(host);
      // Cmd+A・C などを、macOS の Edit メニューより先に受ける（support/ui/behaviors/edit_keys.ts）
      if (IS_MAC)
        host.querySelector("textarea")?.setAttribute("data-edit-keys", "");
      // サイドバーの幅の上限（panes.ts）が、この字の幅で 20 列を残す
      const reportCell = () => {
        const c = term.cellSize();
        if (c) env.cellWidth(c.width);
      };
      reportCell();
      // 字の大きさは、ペインの大きさとは別に変わる（倍率の違う画面へ移った、フォントを読み直したときに coneko-term が
      // 測り直す）。ResizeObserver はペインの大きさしか見ないので、ここでも数え直さないと、古い字の大きさで数えた列と行の
      // 数が残り、ターミナルがペインより小さく（右と下が空く）、または大きく（はみ出す）なる
      cellSub = term.onCellSizeChange(() => {
        reportCell();
        refitThrottled();
      });
      refit();
      ro.observe(host);
      setOpened(true);
    });
  });

  createEffect(() => {
    if (!opened()) return;
    link.resize(term.cols(), term.rows());
    drawnTimer = setTimeout(markDrawn, DRAWN_TIMEOUT_MS);
    link.bind(sink);
    onCleanup(() => link.unbind());
  });

  onCleanup(() => term.dispose());

  return (
    <div
      class="terminal-view"
      onMouseDown={(e) => {
        // 端末のまわりの余白を押しても、この端末にキーを向ける（端末の中は、coneko-term が受ける）
        if (host.contains(e.target as Node)) return;
        e.preventDefault();
        term.focus();
      }}
    >
      {/* coneko-term の、打ったものを受ける見えない textarea がこの中に入る */}
      <div class="terminal-host" ref={host} data-keys-only="" />
    </div>
  );
}

// 欄ごとの印。ファイル転送のセッションの鍵が、欄どうしで混ざらないようにする
let viewSeq = 0;
