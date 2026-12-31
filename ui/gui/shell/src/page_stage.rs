//! Linux：内蔵ブラウザのページ（子の webview）を、画面（Window の画面の webview）の上に重ねて置く。
//!
//! tauri は、Window の webview を全部、1 つの縦に並べる箱（`gtk::Box`）に入れる（`add_child`・`reparent`）。箱は、渡した位置と大きさを
//! 使わないので、そのままではページが画面の下に並び、画面が半分に縮む。そこで、画面を `gtk::Overlay` の下地に入れ直し、ページは
//! その上に、位置と大きさを決めて重ねる。
//!
//! - 画面を入れ直すのは、Window を作ったあと、見せる前の 1 回だけ（`prepare`）。
//! - ページの角は丸めない。画面が、ページを Pane の角の丸みの内側に測る（apps/browser/ui/gui/frontend/ui/overlay.ts の `PAGE_INSET`）。
//! - ページは、作ったとき・ほかの Window へ移したときに、tauri が箱に入れる。次に置くとき（`put`）に、箱から出して重ねる。
//!
//! すべて GTK のメインスレッドで動く（`with_webview` の閉包）。

use std::cell::RefCell;

use gtk::prelude::*;

use crate::page_frame::Placement;

/// ページの四角（GTK の論理ピクセル。画面の左上が原点）。
#[derive(Debug, Clone, Copy, PartialEq)]
struct Area {
    x: i32,
    y: i32,
    w: i32,
    h: i32,
}

thread_local! {
    /// 重ねているページと、その四角。GTK に、重ねるものの場所を聞かれたとき（`get-child-position`）に答える。
    /// 余白と大きさの希望（`set_size_request`）では決めない：WebKitGTK は、ページが止まっている間（`confirm()` の答えを待つ間など）、
    /// 前の大きさを希望し続けるので、小さくならない。
    static AREAS: RefCell<Vec<(gtk::glib::WeakRef<gtk::Widget>, Area)>> = const { RefCell::new(Vec::new()) };
}

/// 画面が測った場所を、GTK の整数の四角にする。左上と右下をそれぞれ丸めて、隣との境目をずらさない。
fn area(p: &Placement) -> Area {
    let at = |n: f64| n.round().max(0.0) as i32;
    let (x, y) = (at(p.x), at(p.y));
    Area {
        x,
        y,
        w: (at(p.x + p.w) - x).max(1),
        h: (at(p.y + p.h) - y).max(1),
    }
}

/// 画面 `screen` を、ページを重ねられる下地に入れ直す。もう入っていれば何もしない。
pub fn prepare(screen: &impl IsA<gtk::Widget>) {
    let screen = screen.upcast_ref::<gtk::Widget>();
    let Some(parent) = screen.parent() else {
        eprintln!("kisui-terminal: cannot lay pages over the screen: it has no parent");
        return;
    };
    if parent.is::<gtk::Overlay>() {
        return;
    }
    let Ok(parent) = parent.downcast::<gtk::Box>() else {
        eprintln!("kisui-terminal: cannot lay pages over the screen: its parent is not a box");
        return;
    };
    let stage = gtk::Overlay::new();
    stage.connect_get_child_position(|_, page| {
        AREAS.with_borrow(|areas| {
            let (_, a) = areas
                .iter()
                .find(|(w, _)| w.upgrade().is_some_and(|w| &w == page))?;
            Some(gtk::gdk::Rectangle::new(a.x, a.y, a.w, a.h))
        })
    });
    parent.remove(screen);
    stage.add(screen);
    parent.pack_start(&stage, true, true, 0);
    stage.show();
}

/// ページ `page` を、同じ Window の画面の上の、場所 `p` に重ねる。
pub fn put(page: &impl IsA<gtk::Widget>, p: &Placement) -> Result<(), &'static str> {
    let page = page.upcast_ref::<gtk::Widget>();
    let parent = page.parent().ok_or("the page has no parent")?;
    if !parent.is::<gtk::Overlay>() {
        let parent = parent
            .downcast::<gtk::Container>()
            .map_err(|_| "the page's parent is not a container")?;
        let stage = parent
            .children()
            .into_iter()
            .find_map(|c| c.downcast::<gtk::Overlay>().ok())
            .ok_or("the window has no screen to lay the page over")?;
        parent.remove(page);
        stage.add_overlay(page);
    }
    AREAS.with_borrow_mut(|areas| {
        areas.retain(|(w, _)| w.upgrade().is_some_and(|w| &w != page));
        areas.push((page.downgrade(), area(p)));
    });
    page.queue_resize();
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;

    fn at(x: f64, y: f64, w: f64, h: f64) -> Area {
        area(&Placement::new(x, y, w, h, 1200.0, 800.0).unwrap())
    }

    #[test]
    fn the_page_goes_where_the_screen_measured_it() {
        assert_eq!(
            at(758.0, 62.0, 434.0, 726.0),
            Area {
                x: 758,
                y: 62,
                w: 434,
                h: 726
            }
        );
    }

    #[test]
    fn both_edges_are_rounded_so_neighbours_still_meet() {
        // 左の Pane の右の端と、右の Pane の左の端が、同じ 300.5 にある
        let left = at(0.0, 0.0, 300.5, 100.0);
        let right = at(300.5, 0.0, 300.5, 100.0);
        assert_eq!(left.x + left.w, right.x);
        assert_eq!(right.x + right.w, 601);
    }

    #[test]
    fn the_page_never_gets_an_empty_or_negative_area() {
        assert_eq!(
            at(-3.0, -2.0, 0.0, 0.0),
            Area {
                x: 0,
                y: 0,
                w: 1,
                h: 1
            }
        );
    }
}
