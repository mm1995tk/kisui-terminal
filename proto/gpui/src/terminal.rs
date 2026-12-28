//! ターミナル 1 枚。coneko-term（Rust の crate）の画面を、GPUI で描く。

use crate::pty::{Output, Pty};
use coneko_term::{
    keyboard::{FunctionKey, Key, KeyEvent, Modifiers},
    mouse::{MouseAction, MouseButton, MouseEvent, WheelAction},
    screen::{AttrFlags, Attrs, Color, Content, Line, Screen, UnderlineStyle as Underlined},
    Terminal,
};
use gpui_kit::{
    canvas, div, fill, font, point, prelude::*, px, rgb, size, App, Bounds, Context,
    ElementInputHandler, EntityInputHandler, FocusHandle, Focusable, Font, FontStyle, FontWeight,
    Hsla, IntoElement, KeyDownEvent, Pixels, Point, Render, ScrollDelta, ScrollEvent, ShapedLine,
    StrikethroughStyle, TextAlign, TextRun, UTF16Selection, UnderlineStyle, Window,
};
use std::{
    collections::HashMap, fs::File, io::Write, ops::Range, rc::Rc, sync::Arc, time::Instant,
};

/// 字の大きさ。kisui の TERM_FONT_SIZE と同じ。
const FONT_SIZE: Pixels = px(11.);
const BACKGROUND: u32 = 0x0d1117;
const FOREGROUND: u32 = 0xc9d1d9;
const CURSOR: u32 = 0x58a6ff;
/// kisui の apps/terminal/ui/theme.ts と同じ 16 色。
const PALETTE: [u32; 16] = [
    0x484f58, 0xff7b72, 0x3fb950, 0xd29922, 0x58a6ff, 0xbc8cff, 0x39c5cf, 0xb1bac4, 0x6e7681,
    0xffa198, 0x56d364, 0xe3b341, 0x79c0ff, 0xd2a8ff, 0x56d4dd, 0xf0f6fc,
];

/// 1 行の描き方。中身が変わるまで使い回す。
struct RowPaint {
    backgrounds: Vec<(usize, usize, Hsla)>,
    texts: Vec<(usize, ShapedLine)>,
}

#[derive(Clone, Copy, PartialEq)]
struct Metrics {
    cell: Pixels,
    line: Pixels,
}

pub struct TerminalView {
    terminal: Terminal,
    pty: Option<Pty>,
    focus: FocusHandle,
    font: Font,
    /// いちばん下から上へ戻した量。
    scroll: Pixels,
    /// 描いた行。鍵は、捨てた行も数えた通し番号。
    rows: HashMap<u64, Rc<RowPaint>>,
    /// IME が変換している字。
    marked: String,
    frames: Option<FrameLog>,
}

impl TerminalView {
    pub fn new(window: &mut Window, cx: &mut Context<Self>) -> Self {
        let terminal = Terminal::new(24, 80);
        let command = std::env::var("KISUI_PROTO_COMMAND").ok();
        let pty = match Pty::spawn(command.as_deref(), 24, 80) {
            Ok((pty, output)) => {
                Self::read(output, window, cx);
                Some(pty)
            }
            Err(e) => {
                eprintln!("cannot start the shell: {e}");
                None
            }
        };
        Self {
            terminal,
            pty,
            focus: cx.focus_handle(),
            font: font("JetBrains Mono"),
            scroll: px(0.),
            rows: HashMap::new(),
            marked: String::new(),
            frames: FrameLog::from_env(),
        }
    }

    fn read(output: Arc<Output>, window: &mut Window, cx: &mut Context<Self>) {
        cx.spawn_in(window, async move |this, cx| {
            while let Some(bytes) = output.next().await {
                if this
                    .update(cx, |this, cx| this.receive(&bytes, cx))
                    .is_err()
                {
                    break;
                }
            }
        })
        .detach();
    }

    fn receive(&mut self, bytes: &[u8], cx: &mut Context<Self>) {
        let before = Place::of(self.terminal.screen());
        self.terminal.write(bytes);
        let after = Place::of(self.terminal.screen());
        if before.alt == after.alt {
            // 画面の行は書き換わりうる。履歴に入った行は、もう変わらない
            self.rows
                .retain(|id, _| *id >= after.trimmed && *id < before.top);
        } else {
            self.rows.clear();
        }
        for event in self.terminal.take_events() {
            self.terminal.decline(&event);
        }
        self.send();
        cx.notify();
    }

    /// 端末が作ったバイト列を PTY に書く。
    fn send(&mut self) {
        let bytes = self.terminal.take_output();
        if let Some(pty) = self.pty.as_mut().filter(|_| !bytes.is_empty()) {
            pty.write(&bytes);
        }
    }

    fn key_down(&mut self, event: &KeyDownEvent, _: &mut Window, cx: &mut Context<Self>) {
        let stroke = &event.keystroke;
        let held = &stroke.modifiers;
        if held.platform {
            let paste = (stroke.key == "v")
                .then(|| cx.read_from_clipboard())
                .flatten();
            if let Some(text) = paste.and_then(|item| item.text()) {
                self.terminal.paste(&text);
                self.typed(cx);
                cx.stop_propagation();
            }
            return;
        }
        let Some(key) = special_key(&stroke.key).or_else(|| {
            // 字は IME（replace_text_in_range）から受け取る
            let mut chars = stroke.key.chars();
            let c = chars.next().filter(|_| chars.next().is_none())?;
            held.control.then_some(Key::Char(c))
        }) else {
            return;
        };
        let modifiers = [
            (held.shift, Modifiers::SHIFT),
            (held.alt, Modifiers::ALT),
            (held.control, Modifiers::CTRL),
        ]
        .into_iter()
        .filter(|(on, _)| *on)
        .fold(Modifiers::NONE, |all, (_, m)| all | m);
        self.terminal
            .report_key(&KeyEvent::press(key).with_modifiers(modifiers));
        self.typed(cx);
        cx.stop_propagation();
    }

    fn typed(&mut self, cx: &mut Context<Self>) {
        self.scroll = px(0.);
        self.send();
        cx.notify();
    }

    fn wheel(&mut self, event: &ScrollEvent, metrics: Metrics, cx: &mut Context<Self>) {
        let delta = match event.delta {
            ScrollDelta::Pixels(d) => d.y,
            ScrollDelta::Lines(d) => metrics.line * d.y,
        };
        let button = if delta > px(0.) {
            MouseButton::WheelUp
        } else {
            MouseButton::WheelDown
        };
        let lines = (delta.abs() / metrics.line).ceil() as usize;
        let at = MouseEvent::new(button, MouseAction::Press, 0, 0);
        if self.terminal.report_wheel(&at, lines) == WheelAction::Scrollback {
            let max = metrics.line * self.terminal.screen().scrollback_len() as f32;
            let scroll = (self.scroll + delta).clamp(px(0.), max);
            if scroll == self.scroll {
                return;
            }
            self.scroll = scroll;
        }
        self.send();
        cx.notify();
    }

    fn metrics(&self, window: &Window) -> Metrics {
        let text = window.text_system();
        let id = text.resolve_font(&self.font);
        let cell = text
            .advance(id, FONT_SIZE, 'm')
            .map_or(FONT_SIZE * 0.6, |s| s.width);
        let line = text.ascent(id, FONT_SIZE) + text.descent(id, FONT_SIZE).abs();
        Metrics {
            cell,
            line: line.ceil(),
        }
    }

    fn fit(&mut self, bounds: Bounds<Pixels>, metrics: Metrics) {
        let rows = ((bounds.size.height / metrics.line) as usize).max(1);
        let cols = ((bounds.size.width / metrics.cell) as usize).max(2);
        let screen = self.terminal.screen();
        if (screen.rows(), screen.cols()) != (rows, cols) {
            self.terminal.resize(rows, cols);
            self.rows.clear();
            if let Some(pty) = &self.pty {
                pty.resize(rows as u16, cols as u16);
            }
        }
    }

    fn paint(
        &mut self,
        bounds: Bounds<Pixels>,
        metrics: Metrics,
        window: &mut Window,
        cx: &mut App,
    ) {
        let started = Instant::now();
        let place = Place::of(self.terminal.screen());
        let back = self.scroll / metrics.line;
        let shift = metrics.line * back.fract();
        let first = place.len.saturating_sub(back.floor() as usize + 1);
        // 上に半端に見える行の分、1 行上から描く
        let top = bounds.origin.y + shift
            - if place.len > back.floor() as usize {
                metrics.line
            } else {
                px(0.)
            };
        let total = place.len + self.terminal.screen().rows();
        let mut y = top;
        for row in first..total {
            if y >= bounds.bottom() {
                break;
            }
            let paint = self.row(place, row, window);
            for &(col, width, color) in &paint.backgrounds {
                window.paint_quad(fill(cells(bounds, y, col, width, metrics), color));
            }
            for (col, text) in &paint.texts {
                let at = point(bounds.origin.x + metrics.cell * *col as f32, y);
                if let Err(e) = text.paint(at, metrics.line, TextAlign::Left, None, window, cx) {
                    eprintln!("cannot paint a line: {e}");
                }
            }
            y += metrics.line;
        }
        self.paint_cursor(bounds, metrics, window, cx);
        if let Some(log) = &mut self.frames {
            log.frame(started);
        }
    }

    fn paint_cursor(
        &self,
        bounds: Bounds<Pixels>,
        metrics: Metrics,
        window: &mut Window,
        cx: &mut App,
    ) {
        let cursor = self.terminal.screen().cursor();
        if !cursor.visible {
            return;
        }
        let y = bounds.origin.y + self.scroll + metrics.line * cursor.y as f32;
        let mut color: Hsla = rgb(CURSOR).into();
        if self.marked.is_empty() {
            color.a = if self.focus.is_focused(window) {
                0.7
            } else {
                0.3
            };
            window.paint_quad(fill(cells(bounds, y, cursor.x, 1, metrics), color));
            return;
        }
        // 変換中の字は、カーソルの所に、下線を付けて重ねる
        let run = TextRun {
            len: self.marked.len(),
            font: self.font.clone(),
            color: rgb(FOREGROUND).into(),
            background_color: Some(rgb(0x264466).into()),
            underline: Some(UnderlineStyle {
                thickness: px(1.),
                color: Some(color),
                wavy: false,
            }),
            strikethrough: None,
        };
        let text =
            window
                .text_system()
                .shape_line(self.marked.clone().into(), FONT_SIZE, &[run], None);
        let at = point(bounds.origin.x + metrics.cell * cursor.x as f32, y);
        let _ = text.paint_background(at, metrics.line, TextAlign::Left, None, window, cx);
        let _ = text.paint(at, metrics.line, TextAlign::Left, None, window, cx);
    }

    /// 履歴の頭から数えて `row` 番目の行。
    fn row(&mut self, place: Place, row: usize, window: &Window) -> Rc<RowPaint> {
        let id = place.trimmed + row as u64;
        if let Some(paint) = self.rows.get(&id) {
            return paint.clone();
        }
        let screen = self.terminal.screen();
        let line = match row.checked_sub(place.len) {
            Some(y) => screen.row(y),
            None => screen.scrollback_row(row),
        };
        let paint = Rc::new(shape(line, &self.font, window));
        self.rows.insert(id, paint.clone());
        paint
    }
}

/// 画面が、履歴を含めた行のどこにあるか。
#[derive(Clone, Copy)]
struct Place {
    trimmed: u64,
    len: usize,
    /// 画面のいちばん上の行の通し番号
    top: u64,
    alt: bool,
}

impl Place {
    fn of(screen: &Screen) -> Self {
        let (trimmed, len) = (screen.scrollback_trimmed(), screen.scrollback_len());
        Self {
            trimmed,
            len,
            top: trimmed + len as u64,
            alt: screen.is_alt_screen(),
        }
    }
}

fn cells(
    bounds: Bounds<Pixels>,
    y: Pixels,
    col: usize,
    width: usize,
    m: Metrics,
) -> Bounds<Pixels> {
    Bounds::new(
        point(bounds.origin.x + m.cell * col as f32, y),
        size(m.cell * width as f32, m.line),
    )
}

/// 行を、色の付いた地と、同じ幅の字の続きに分ける。全角の字は、セルからずれないように 1 字ずつ置く。
fn shape(line: &Line, base: &Font, window: &Window) -> RowPaint {
    let mut paint = RowPaint {
        backgrounds: Vec::new(),
        texts: Vec::new(),
    };
    let mut run = Run::default();
    let mut flush = |run: &mut Run| {
        let Run {
            start,
            text,
            styles,
        } = std::mem::take(run);
        if !text.trim_end().is_empty() {
            let text = window
                .text_system()
                .shape_line(text.into(), FONT_SIZE, &styles, None);
            paint.texts.push((start, text));
        }
    };
    for (col, cell) in line.cells().iter().enumerate() {
        let (style, background) = style(&cell.attrs, base);
        if let Some(color) = background {
            match paint.backgrounds.last_mut() {
                Some((at, width, last)) if *last == color && *at + *width == col => *width += 1,
                _ => paint.backgrounds.push((col, 1, color)),
            }
        }
        let narrow = match &cell.content {
            Content::WideTail | Content::Sized { .. } => continue,
            Content::Empty => {
                run.push(col, " ", style);
                continue;
            }
            Content::Char(c) => c.is_ascii(),
            _ => false,
        };
        if narrow {
            run.push(col, &cell.text(), style);
        } else {
            flush(&mut run);
            run.push(col, &cell.text(), style);
            flush(&mut run);
        }
    }
    flush(&mut run);
    paint
}

#[derive(Default)]
struct Run {
    start: usize,
    text: String,
    styles: Vec<TextRun>,
}

impl Run {
    fn push(&mut self, col: usize, text: &str, style: TextRun) {
        if self.text.is_empty() {
            self.start = col;
        }
        self.text.push_str(text);
        match self.styles.last_mut() {
            Some(last)
                if (TextRun {
                    len: 0,
                    ..last.clone()
                }) == style =>
            {
                last.len += text.len()
            }
            _ => self.styles.push(TextRun {
                len: text.len(),
                ..style
            }),
        }
    }
}

fn style(attrs: &Attrs, base: &Font) -> (TextRun, Option<Hsla>) {
    let has = |flag| attrs.flags.contains(flag);
    let mut fg = color(attrs.fg);
    let mut bg = color(attrs.bg);
    if has(AttrFlags::INVERSE) {
        (fg, bg) = (
            bg.or(Some(rgb(BACKGROUND).into())),
            fg.or(Some(rgb(FOREGROUND).into())),
        );
    }
    let mut ink = fg.unwrap_or_else(|| rgb(FOREGROUND).into());
    if has(AttrFlags::DIM) {
        ink.a = 0.6;
    }
    if has(AttrFlags::INVISIBLE) {
        ink.a = 0.;
    }
    let run = TextRun {
        len: 0,
        font: Font {
            weight: if has(AttrFlags::BOLD) {
                FontWeight::BOLD
            } else {
                FontWeight::NORMAL
            },
            style: if has(AttrFlags::ITALIC) {
                FontStyle::Italic
            } else {
                FontStyle::Normal
            },
            ..base.clone()
        },
        color: ink,
        background_color: None,
        underline: (attrs.underline.style != Underlined::None).then(|| UnderlineStyle {
            thickness: px(1.),
            color: color(attrs.underline.color),
            wavy: attrs.underline.style == Underlined::Curly,
        }),
        strikethrough: has(AttrFlags::STRIKETHROUGH).then_some(StrikethroughStyle {
            thickness: px(1.),
            color: None,
        }),
    };
    (run, bg)
}

fn color(color: Color) -> Option<Hsla> {
    let hex = match color {
        Color::Palette(n @ 0..=15) => PALETTE[n as usize],
        Color::Palette(n @ 16..=231) => {
            let level = |v: u32| if v == 0 { 0 } else { 55 + 40 * v };
            let n = n as u32 - 16;
            level(n / 36) << 16 | level(n / 6 % 6) << 8 | level(n % 6)
        }
        Color::Palette(n) => (8 + 10 * (n as u32 - 232)) * 0x010101,
        Color::Rgb(r, g, b) => u32::from_be_bytes([0, r, g, b]),
        _ => return None,
    };
    Some(rgb(hex).into())
}

fn special_key(name: &str) -> Option<Key> {
    Some(match name {
        "enter" => Key::Enter,
        "tab" => Key::Tab,
        "backspace" => Key::Backspace,
        "escape" => Key::Escape,
        "delete" => Key::Delete,
        "left" => Key::Left,
        "right" => Key::Right,
        "up" => Key::Up,
        "down" => Key::Down,
        "home" => Key::Home,
        "end" => Key::End,
        "pageup" => Key::PageUp,
        "pagedown" => Key::PageDown,
        _ => {
            let n: usize = name.strip_prefix('f')?.parse().ok()?;
            Key::Function(*FunctionKey::ALL.get(n.checked_sub(1)?)?)
        }
    })
}

impl Focusable for TerminalView {
    fn focus_handle(&self, _: &App) -> FocusHandle {
        self.focus.clone()
    }
}

impl Render for TerminalView {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let metrics = self.metrics(window);
        let (fit, view) = (cx.entity(), cx.entity());
        div()
            .size_full()
            .track_focus(&self.focus)
            .on_mouse_down(
                gpui_kit::MouseButton::Left,
                cx.listener(|this, _, window, cx| {
                    window.focus(&this.focus, cx);
                }),
            )
            .on_key_down(cx.listener(Self::key_down))
            .on_scroll(cx.listener(move |this, event, _, cx| this.wheel(event, metrics, cx)))
            .child(
                canvas(
                    move |bounds, _, cx| fit.update(cx, |this, _| this.fit(bounds, metrics)),
                    move |bounds, _, window, cx| {
                        let focus = view.read(cx).focus.clone();
                        window.handle_input(
                            &focus,
                            ElementInputHandler::new(bounds, view.clone()),
                            cx,
                        );
                        window.with_content_mask(
                            Some(gpui_kit::ContentMask { bounds }),
                            |window| {
                                view.update(cx, |this, cx| this.paint(bounds, metrics, window, cx));
                            },
                        );
                    },
                )
                .size_full(),
            )
    }
}

/// IME と、字のキー。
impl EntityInputHandler for TerminalView {
    fn text_for_range(
        &mut self,
        range: Range<usize>,
        _: &mut Option<Range<usize>>,
        _: &mut Window,
        _: &mut Context<Self>,
    ) -> Option<String> {
        let text: Vec<u16> = self.marked.encode_utf16().collect();
        text.get(range).map(String::from_utf16_lossy)
    }

    fn selected_text_range(
        &mut self,
        _: bool,
        _: &mut Window,
        _: &mut Context<Self>,
    ) -> Option<UTF16Selection> {
        let end = self.marked.encode_utf16().count();
        Some(UTF16Selection {
            range: end..end,
            reversed: false,
        })
    }

    fn marked_text_range(&self, _: &mut Window, _: &mut Context<Self>) -> Option<Range<usize>> {
        (!self.marked.is_empty()).then(|| 0..self.marked.encode_utf16().count())
    }

    fn unmark_text(&mut self, _: &mut Window, cx: &mut Context<Self>) {
        self.marked.clear();
        cx.notify();
    }

    fn replace_text_in_range(
        &mut self,
        _: Option<Range<usize>>,
        text: &str,
        _: &mut Window,
        cx: &mut Context<Self>,
    ) {
        self.marked.clear();
        self.terminal.queue_output(text.as_bytes());
        self.typed(cx);
    }

    fn replace_and_mark_text_in_range(
        &mut self,
        _: Option<Range<usize>>,
        text: &str,
        _: Option<Range<usize>>,
        _: &mut Window,
        cx: &mut Context<Self>,
    ) {
        self.marked = text.to_owned();
        cx.notify();
    }

    /// 変換の候補を出す所。
    fn bounds_for_range(
        &mut self,
        range: Range<usize>,
        bounds: Bounds<Pixels>,
        window: &mut Window,
        _: &mut Context<Self>,
    ) -> Option<Bounds<Pixels>> {
        let metrics = self.metrics(window);
        let cursor = self.terminal.screen().cursor();
        // 変換中の字は、ほとんど全角
        let col = cursor.x + range.start * 2;
        let y = bounds.origin.y + self.scroll + metrics.line * cursor.y as f32;
        Some(cells(bounds, y, col, 1, metrics))
    }

    fn character_index_for_point(
        &mut self,
        _: Point<Pixels>,
        _: &mut Window,
        _: &mut Context<Self>,
    ) -> Option<usize> {
        None
    }
}

/// 描いた時刻と、描くのにかかった時間（マイクロ秒）を書き出す（KISUI_PROTO_FRAMES に、ファイルの場所）。
struct FrameLog {
    start: Instant,
    out: File,
}

impl FrameLog {
    fn from_env() -> Option<Self> {
        let path = std::env::var_os("KISUI_PROTO_FRAMES")?;
        match File::create(path) {
            Ok(file) => Some(Self {
                start: Instant::now(),
                out: file,
            }),
            Err(e) => {
                eprintln!("cannot write the frame log: {e}");
                None
            }
        }
    }

    fn frame(&mut self, started: Instant) {
        let at = started.duration_since(self.start).as_micros();
        let _ = writeln!(self.out, "{at}\t{}", started.elapsed().as_micros());
    }
}
