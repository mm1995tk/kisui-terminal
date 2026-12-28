//! macOS：文字のキーを押し続けたとき、キーを繰り返す。
//!
//! macOS の初期設定では、`l` などを押し続けると、`ł` などを選ぶ小さな Window が出て、キーは 1 回しか届かない（小さな Window の無い `j` も
//! 繰り返さない）。ターミナルとエディタでは、押し続けてカーソルを動かせない。
//!
//! どちらにするかは、アプリごとの設定 `ApplePressAndHoldEnabled` で決まる。画面・Detached Window・内蔵ブラウザのページの入力は、
//! どれもこのプロセスの AppKit を通るので、分けては決められず、どの入力欄でも小さな Window は出なくなる。

use objc2::runtime::AnyObject;
use objc2_foundation::{ns_string, NSDictionary, NSNumber, NSUserDefaults};

/// 押し続けたキーを繰り返すのを、このアプリの既定にする。AppKit が設定を読む前（Window を作る前）に呼ぶ。
///
/// `registerDefaults` の値は、このプロセスの中だけにあり、設定のファイルには書かれない。ユーザーが `defaults write` で決めた値が
/// あれば、そちらが勝つ。
pub fn repeat_held_keys() {
    let off = NSNumber::new_bool(false);
    let off: &AnyObject = &off;
    let defaults = NSDictionary::from_slices(&[ns_string!("ApplePressAndHoldEnabled")], &[off]);
    // SAFETY: 値は、設定に置ける型（NSNumber）
    unsafe { NSUserDefaults::standardUserDefaults().registerDefaults(&defaults) };
}
