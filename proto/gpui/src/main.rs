//! kisui の Window を GPUI で描く試作。左に板、右にターミナルとブラウザのペインを 1 枚ずつ。
//!
//! - `KISUI_PROTO_URL`：ブラウザのペインで開くページ
//! - `KISUI_PROTO_COMMAND`：シェルの代わりに動かすコマンド
//! - `KISUI_PROTO_FONT`：読み込む字のファイル（`:` で区切る）
//! - `KISUI_PROTO_ONLY_TERMINAL`：ブラウザのペインを出さない（速さを測るとき）
//! - `KISUI_PROTO_FRAMES`：描いた時刻の書き出し先

#[cfg(target_os = "macos")]
mod native;
mod pty;
mod terminal;

use gpui_kit::{
    actions, anchored,
    component::{
        button::{Button, ButtonVariants},
        menu::DropdownMenu,
        Theme, ThemeMode,
    },
    deferred, div, point,
    prelude::*,
    px, rgb, rgba, size, App, Bounds, Context, Entity, Focusable, FontWeight, IntoElement,
    KeyBinding, NativeView, Render, Rgba, SharedString, TitlebarOptions, Window,
    WindowBackgroundAppearance, WindowBounds, WindowOptions,
};
use terminal::TerminalView;

actions!(kisui_proto, [ToggleGuide, Dismiss, Reload, Quit]);

const RADIUS: f32 = 18.;
const BAR: f32 = 34.;
/// kisui の --glass-veil-on-any（ダーク）。リキッドグラスの上に重ねて、字を読めるようにする色。
const VEIL: u32 = 0x14172494;

/// macOS の view。ほかの OS では、いつも無い。
type Native = Option<NativeView>;

struct Workspace {
    terminal: Entity<TerminalView>,
    url: SharedString,
    page: Native,
    side: Native,
    bars: [Native; 2],
    /// 重ねて出す一覧の、2 つの見せ方（ガラスを敷く・塗りつぶす）
    float: Native,
    guide: bool,
    only_terminal: bool,
}

impl Workspace {
    fn new(window: &mut Window, cx: &mut Context<Self>) -> Self {
        let terminal = cx.new(|cx| TerminalView::new(window, cx));
        let focus = terminal.focus_handle(cx);
        window.focus(&focus, cx);
        let url =
            std::env::var("KISUI_PROTO_URL").unwrap_or_else(|_| "https://example.com/".into());
        let only_terminal = std::env::var_os("KISUI_PROTO_ONLY_TERMINAL").is_some();

        #[cfg(target_os = "macos")]
        let (page, side, bars, float) = {
            use native::Corners::{All, Top};
            let r = RADIUS as f64;
            let page = (!only_terminal)
                .then(|| native::page(&url, r, window, cx))
                .flatten();
            if let Some(page) = &page {
                page.reserve_action::<ToggleGuide>();
            }
            let bars = [(); 2].map(|()| native::glass(r, Top, true, window, cx));
            let side = native::glass(r, All, true, window, cx);
            (page, side, bars, native::glass(14., All, false, window, cx))
        };
        #[cfg(not(target_os = "macos"))]
        let (page, side, bars, float) = (None, None, [None, None], None);

        Self {
            terminal,
            url: url.into(),
            page,
            side,
            bars,
            float,
            guide: false,
            only_terminal,
        }
    }

    fn toggle_guide(&mut self, _: &ToggleGuide, _: &mut Window, cx: &mut Context<Self>) {
        self.guide = !self.guide;
        cx.notify();
    }

    fn dismiss(&mut self, _: &Dismiss, _: &mut Window, cx: &mut Context<Self>) {
        if std::mem::take(&mut self.guide) {
            cx.notify();
        } else {
            // 一覧が出ていなければ、Esc はターミナルに渡す
            cx.propagate();
        }
    }

    fn bar(&self, index: usize, title: SharedString, dot: Rgba) -> impl IntoElement {
        div()
            .relative()
            .flex_none()
            .h(px(BAR))
            .child(
                div()
                    .absolute()
                    .inset_0()
                    .children(self.bars[index].clone()),
            )
            .child(
                div()
                    .absolute()
                    .inset_0()
                    .rounded_t(px(RADIUS))
                    .bg(rgba(VEIL))
                    .flex()
                    .items_center()
                    .gap(px(8.))
                    .px(px(14.))
                    .child(div().size(px(8.)).rounded_full().bg(dot))
                    .child(div().flex_1().truncate().child(title))
                    .child(
                        Button::new(("menu", index))
                            .ghost()
                            .compact()
                            .label("Menu")
                            .dropdown_menu(|menu, _, _| {
                                menu.menu("Reload", Box::new(Reload))
                                    .menu("Guide", Box::new(ToggleGuide))
                                    .separator()
                                    .menu("Quit", Box::new(Quit))
                            }),
                    ),
            )
    }

    fn pane(&self, bar: impl IntoElement, body: impl IntoElement) -> impl IntoElement {
        div()
            .flex_1()
            .min_w_0()
            .h_full()
            .flex()
            .flex_col()
            .child(bar)
            .child(body)
    }

    /// 2 つのペインにまたがって出す一覧。左半分はガラス、右半分は塗りつぶし。
    fn guide(&self, window: &Window) -> impl IntoElement {
        let view = window.viewport_size();
        let rows = |title: &'static str| {
            div()
                .p(px(14.))
                .flex()
                .flex_col()
                .gap(px(8.))
                .child(div().font_weight(FontWeight::BOLD).child(title))
                .children(
                    [
                        "w  Workspaces",
                        "t  Tabs",
                        "p  Panes",
                        "a  App",
                        "g  Global context",
                    ]
                    .map(|row| div().h(px(24.)).child(row)),
                )
        };
        let glass = div()
            .relative()
            .flex_1()
            .child(div().absolute().inset_0().children(self.float.clone()))
            .child(
                div()
                    .relative()
                    .rounded(px(14.))
                    .bg(rgba(0x14172440))
                    .child(rows("Glass")),
            );
        let solid = div()
            .flex_1()
            .rounded(px(14.))
            .bg(rgba(0x1c2030e8))
            .shadow_lg()
            .child(rows("Solid"));
        deferred(
            anchored()
                .position(point(view.width * 0.5 - px(160.), view.height * 0.35))
                .child(
                    div()
                        .occlude()
                        .w(px(560.))
                        .flex()
                        .gap(px(12.))
                        .child(glass)
                        .child(solid),
                ),
        )
        .with_priority(1)
    }
}

impl Render for Workspace {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let terminal = self.pane(
            self.bar(0, "Terminal".into(), rgb(0x3fb950)),
            div()
                .flex_1()
                .min_h_0()
                .rounded_b(px(RADIUS))
                .bg(rgb(0x0d1117))
                .pt(px(8.))
                .pb(px(10.))
                .px(px(14.))
                .child(self.terminal.clone()),
        );
        let browser = (!self.only_terminal).then(|| {
            let page = div().flex_1().min_h_0().children(self.page.clone());
            #[cfg(not(target_os = "macos"))]
            let page = page.rounded_b(px(RADIUS)).bg(rgb(0xffffff));
            self.pane(self.bar(1, self.url.clone(), rgb(0x58a6ff)), page)
        });
        let side = div()
            .relative()
            .flex_none()
            .w(px(200.))
            .h_full()
            .child(div().absolute().inset_0().children(self.side.clone()))
            .child(
                div()
                    .absolute()
                    .inset_0()
                    .rounded(px(RADIUS))
                    .bg(rgba(VEIL))
                    .pt(px(44.))
                    .px(px(14.))
                    .child("kisui × GPUI"),
            );
        div()
            .size_full()
            .text_size(px(12.))
            .text_color(rgb(0xf0f6fc))
            .on_action(cx.listener(Self::toggle_guide))
            .on_action(cx.listener(Self::dismiss))
            .on_action(|_: &Quit, _, cx| cx.quit())
            .flex()
            .gap(px(6.))
            .p(px(8.))
            .child(side)
            .child(terminal)
            .children(browser)
            .when(self.guide, |this| this.child(self.guide(window)))
    }
}

fn load_fonts(cx: &App) {
    let paths = std::env::var("KISUI_PROTO_FONT").unwrap_or_default();
    let fonts = paths
        .split(':')
        .filter(|path| !path.is_empty())
        .filter_map(|path| {
            std::fs::read(path)
                .map_err(|e| eprintln!("cannot read {path}: {e}"))
                .ok()
        })
        .map(Into::into)
        .collect();
    if let Err(e) = cx.text_system().add_fonts(fonts) {
        eprintln!("cannot load the fonts: {e:#}");
    }
}

fn main() {
    gpui_kit::application()
        .with_assets(gpui_kit::assets::Assets)
        .run(|cx| {
            gpui_kit::init(cx);
            Theme::change(ThemeMode::Dark, None, cx);
            // gpui-component の Root が Window の全体に塗る地。塗らないと、面とペインの間から後ろが透ける
            Theme::update(cx, |theme| {
                theme.colors.background = gpui_kit::transparent_black()
            });
            load_fonts(cx);
            cx.bind_keys([
                KeyBinding::new("cmd-k", ToggleGuide, None),
                KeyBinding::new("escape", Dismiss, None),
                KeyBinding::new("cmd-q", Quit, None),
            ]);
            let options = WindowOptions {
                window_bounds: Some(WindowBounds::Windowed(Bounds::centered(
                    None,
                    size(px(1280.), px(800.)),
                    cx,
                ))),
                titlebar: Some(TitlebarOptions {
                    title: Some("kisui-gpui-proto".into()),
                    appears_transparent: true,
                    traffic_light_position: Some(point(px(20.), px(20.))),
                }),
                window_background: WindowBackgroundAppearance::Transparent,
                ..Default::default()
            };
            gpui_kit::open_window(options, cx, |window, cx| {
                cx.new(|cx| Workspace::new(window, cx))
            })
            .detach();
            cx.on_window_closed(|cx, _| cx.quit()).detach();
            cx.activate(true);
        });
}
