//! kisui serve の中で欄ごとに動かす coneko-term。Go から wazero で動かすための C ABI の殻。
//!
//! wasm のインスタンス 1 つが端末 1 つを持つ（`em_new` で作る）。Go とのやり取りはどれも
//! 数値だけで、バイト列は `em_alloc` で確保した領域に Go が書いてから `em_write` に渡す。
//!
//! 端末の問い合わせ（DA・DECRQM など）への返事は `take_output` に溜まるが、返事をするのは GUI の
//! coneko-term だけにするので、`em_write` が毎回捨てる。捨てた長さは `em_write` の戻り値で分かる。

use coneko_term::Terminal;

/// wasm のインスタンスが持つ端末。インスタンスごとに 1 つなので static で足りる（wasm は 1 スレッド）。
static mut TERM: Option<Terminal> = None;

#[allow(static_mut_refs)]
fn term() -> &'static mut Terminal {
    // SAFETY: wasm32-unknown-unknown は 1 スレッドで、Go 側も 1 つのインスタンスを 1 度に 1 つの呼び出しでしか動かさない
    unsafe { TERM.as_mut().expect("em_new が呼ばれていない") }
}

/// 端末を作る（作り直す）。
#[no_mangle]
pub extern "C" fn em_new(rows: u32, cols: u32) {
    // SAFETY: term() と同じ
    unsafe { TERM = Some(Terminal::new(rows.max(1) as usize, cols.max(1) as usize)) };
}

/// Go が書き込むための領域を確保する。`em_free` で返す。
#[no_mangle]
pub extern "C" fn em_alloc(len: u32) -> *mut u8 {
    let mut v = Vec::<u8>::with_capacity(len.max(1) as usize);
    let p = v.as_mut_ptr();
    std::mem::forget(v);
    p
}

/// `em_alloc` で確保した領域を返す。
///
/// # Safety
/// `ptr` は同じ `len` で `em_alloc` が返したもので、まだ返していないこと。
#[no_mangle]
pub unsafe extern "C" fn em_free(ptr: *mut u8, len: u32) {
    drop(Vec::from_raw_parts(ptr, 0, len.max(1) as usize));
}

/// PTY の出力を端末に書く。端末が返事を作った場合は捨て、捨てたバイト数を返す。
///
/// # Safety
/// `ptr` から `len` バイトが読めること。
#[no_mangle]
pub unsafe extern "C" fn em_write(ptr: *const u8, len: u32) -> u32 {
    let t = term();
    t.write(std::slice::from_raw_parts(ptr, len as usize));
    let dropped = t.take_output().len() as u32;
    // 通知・クリップボードなどのイベントも GUI が扱うので、溜め込まず捨てる
    drop(t.take_events());
    dropped
}

/// 欄の大きさを変える。
#[no_mangle]
pub extern "C" fn em_resize(rows: u32, cols: u32) {
    term().resize(rows.max(1) as usize, cols.max(1) as usize);
}

/// 端末の今の大きさ（上位 16 ビットが rows、下位 16 ビットが cols）。
#[no_mangle]
pub extern "C" fn em_size() -> u32 {
    let s = term().screen();
    ((s.rows() as u32) << 16) | (s.cols() as u32 & 0xffff)
}

/// カーソルの位置（上位 16 ビットが行、下位 16 ビットが列。どちらも 0 始まり）。
#[no_mangle]
pub extern "C" fn em_cursor() -> u32 {
    let c = term().screen().cursor();
    ((c.y as u32) << 16) | (c.x as u32 & 0xffff)
}

/// 端末を始めの状態に戻す（大きさは変えない）。
#[no_mangle]
pub extern "C" fn em_reset() {
    term().reset();
}
/// 書き出した画面の状態（`em_serialize` が作り、`em_snapshot_release` まで持つ）。
static mut SNAPSHOT: Vec<u8> = Vec::new();

/// 画面の状態を、新しい端末に書けば同じ画面になるバイト列に書き出して、その長さを返す。
/// 主画面の scrollback は新しいほうから `max_scrollback` 行まで。バイト列は `em_snapshot_ptr` から読み、
/// 読み終えたら `em_snapshot_release` で手放す。
#[no_mangle]
#[allow(static_mut_refs)]
pub extern "C" fn em_serialize(max_scrollback: u32) -> u32 {
    let bytes = term().serialize(max_scrollback as usize);
    // SAFETY: term() と同じ
    unsafe {
        SNAPSHOT = bytes;
        SNAPSHOT.len() as u32
    }
}

/// 画面の字（kisui pane read）を UTF-8 にして、その長さを返す。見えている画面に、その上の scrollback を
/// 新しいほうから `scrollback` 行まで足す（代替画面には scrollback が無いので、画面だけ）。
/// 折り返しでつながった行は改行を入れずにつなげ、行末の何も書かれていないセルは捨てる（`selection::text`）。
/// 色や装飾は入らない。バイト列は `em_serialize` と同じく `em_snapshot_ptr` から読み、`em_snapshot_release` で手放す。
#[no_mangle]
#[allow(static_mut_refs)]
pub extern "C" fn em_text(scrollback: u32) -> u32 {
    use coneko_term::screen::selection::{text, total_rows, Pos};
    let s = term().screen();
    let start = s.scrollback_len().saturating_sub(scrollback as usize);
    let bytes = text(s, Pos::new(start, 0), Pos::new(total_rows(s), 0)).into_bytes();
    // SAFETY: term() と同じ
    unsafe {
        SNAPSHOT = bytes;
        SNAPSHOT.len() as u32
    }
}

/// `em_serialize`・`em_text` が作ったバイト列の場所。
#[no_mangle]
#[allow(static_mut_refs)]
pub extern "C" fn em_snapshot_ptr() -> *const u8 {
    // SAFETY: term() と同じ
    unsafe { SNAPSHOT.as_ptr() }
}

/// `em_serialize`・`em_text` が作ったバイト列を手放す。
#[no_mangle]
pub extern "C" fn em_snapshot_release() {
    // SAFETY: term() と同じ
    unsafe { SNAPSHOT = Vec::new() };
}

#[cfg(test)]
mod tests {
    //! Go から呼ぶのと同じ関数（`em_*`）を通して、kisui serve が欄の画面を持ち、GUI に渡す流れを確かめる。
    //! 端末はインスタンスごとに 1 つ（static）なので、テストは 1 つずつ動かす（`LOCK`）。
    use super::*;
    use coneko_term::screen::{Cell, Cursor};
    use std::sync::Mutex;

    static LOCK: Mutex<()> = Mutex::new(());

    /// 1 つのテストが落ちても、ほかのテストは続けて動かす（毒されたロックも取る）。
    fn lock() -> std::sync::MutexGuard<'static, ()> {
        LOCK.lock().unwrap_or_else(|e| e.into_inner())
    }

    /// Go と同じく `em_alloc` の領域に書いてから `em_write` に渡す。捨てた返事のバイト数を返す。
    fn write(bytes: &[u8]) -> u32 {
        let len = bytes.len() as u32;
        let p = em_alloc(len);
        // SAFETY: p は len バイトを確保した領域で、書いたあと同じ len で返す
        unsafe {
            std::ptr::copy_nonoverlapping(bytes.as_ptr(), p, bytes.len());
            let dropped = em_write(p, len);
            em_free(p, len);
            dropped
        }
    }

    /// `em_serialize`・`em_text` が作ったバイト列を読んで手放す。
    fn take_snapshot(len: u32) -> Vec<u8> {
        // SAFETY: em_snapshot_ptr から len バイトは、em_snapshot_release まで読める
        let v = unsafe { std::slice::from_raw_parts(em_snapshot_ptr(), len as usize).to_vec() };
        em_snapshot_release();
        v
    }

    fn text(scrollback: u32) -> String {
        String::from_utf8(take_snapshot(em_text(scrollback))).unwrap()
    }

    /// scrollback と画面の、全部の行のセル（字・色・装飾）と折り返しの印、カーソル。
    fn state() -> (Vec<(Vec<Cell>, bool)>, Cursor) {
        let s = term().screen();
        let mut rows = Vec::new();
        for i in 0..s.scrollback_len() {
            let l = s.scrollback_row(i);
            rows.push((l.cells().to_vec(), l.is_wrapped()));
        }
        for y in 0..s.rows() {
            let l = s.row(y);
            rows.push((l.cells().to_vec(), l.is_wrapped()));
        }
        (rows, s.cursor())
    }

    /// PTY の出力（色・太字・下線・全角・折り返し・scrollback・カーソルの形と位置）。
    const OUTPUT: &[u8] =
        "l1\r\nl2\r\nl3\r\nl4\r\nl5\r\nl6\r\n\x1b[1;31mred\x1b[0m \x1b[4;38;5;208m下線\x1b[0m\r\n\
        \x1b[48;2;10;20;30m0123456789abcdef\x1b[0m\r\n\x1b[3 q\x1b[2;5H"
            .as_bytes();

    /// 書き込み・リサイズのあと、画面を書き出して新しい端末に書き戻す（再接続）と、
    /// scrollback を含むセル・カーソル・テキストが同じになり、書き戻しで返事が出ない。
    #[test]
    fn restore_reproduces_screen_without_replies() {
        let _g = lock();
        em_new(4, 12);
        write(OUTPUT);
        em_resize(5, 10);
        assert_eq!(em_size(), (5 << 16) | 10);
        write(b"\x1b[7mrev\x1b[0m");
        assert!(
            term().screen().scrollback_len() > 0,
            "scrollback が無いので、履歴の再現を確かめられない"
        );
        let before = state();
        let text_before = text(100);
        let snapshot = take_snapshot(em_serialize(1000));

        // 再接続: GUI は空の端末に書き出したバイト列を書く。サーバーも同じ手順で確かめる
        em_new(5, 10);
        assert_eq!(
            write(&snapshot),
            0,
            "書き戻しで返事が出た（返事を二重に送る）"
        );
        assert_eq!(state(), before);
        assert_eq!(em_cursor(), ((before.1.y as u32) << 16) | before.1.x as u32);
        assert_eq!(text(100), text_before);
        // 書き戻した画面をもう一度書き出しても同じ
        assert_eq!(take_snapshot(em_serialize(1000)), snapshot);
    }

    /// 履歴を含むテキスト: 頼んだ行数だけ scrollback を遡り、折り返しはつなげ、色は落とす。
    #[test]
    fn text_includes_requested_scrollback() {
        let _g = lock();
        em_new(3, 10);
        write(b"l1\r\nl2\r\n\x1b[31mred\x1b[0m\r\n0123456789abc");
        assert_eq!(text(0), "red\n0123456789abc");
        assert_eq!(text(1), "l2\nred\n0123456789abc");
        assert_eq!(text(100), "l1\nl2\nred\n0123456789abc");
    }

    /// 問い合わせへの返事は作られるが、`em_write` が捨てる（返事をするのは GUI だけ）。
    /// クリップボードの読み取りなど、聞き手を待つ要求にもサーバーは答えない。
    #[test]
    fn replies_and_requests_are_dropped() {
        let _g = lock();
        em_new(24, 80);
        for q in [
            &b"\x1b[c"[..],
            b"\x1b[?2026$p",
            b"\x1b[>c",
            b"\x1b[?u",
            b"\x1b[6n",
        ] {
            assert!(
                write(q) > 0,
                "{q:?} に返事が無いので、捨てることを確かめられない"
            );
        }
        // OSC 52 の読み取りはイベントになる（答えを待つ要求）
        term().write(b"\x1b]52;c;?\x07");
        assert!(!term().take_events().is_empty());
        // em_write はイベントを捨てるだけで、既定の答え（decline）も送らない
        assert_eq!(write(b"\x1b]52;c;?\x07"), 0);
        assert!(term().take_output().is_empty());
        assert!(term().take_events().is_empty());
        assert_eq!(write(b"x"), 0);
    }

    /// `em_reset` は画面を始めに戻し、大きさは変えない。
    #[test]
    fn reset_keeps_size() {
        let _g = lock();
        em_new(4, 8);
        write(b"abc\r\ndef");
        assert_eq!(em_cursor(), (1 << 16) | 3);
        em_reset();
        assert_eq!(em_size(), (4 << 16) | 8);
        assert_eq!(em_cursor(), 0);
        assert_eq!(text(100), "\n\n\n");
    }
}
