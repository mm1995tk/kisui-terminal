//! シェルを PTY で動かし、その出力をためる。

use std::{
    collections::VecDeque,
    fs::File,
    future::poll_fn,
    io::{self, Read, Write},
    os::{
        fd::{AsRawFd, FromRawFd, OwnedFd},
        unix::process::CommandExt,
    },
    process::{Child, Command, Stdio},
    ptr,
    sync::{Arc, Condvar, Mutex, PoisonError},
    task::{Poll, Waker},
    thread,
};

/// ためておく量の上限。超えたら、画面が読むまで PTY を読まない。
const MAX_BUFFERED: usize = 1 << 20;

#[derive(Default)]
struct Queue {
    bytes: VecDeque<u8>,
    closed: bool,
    waker: Option<Waker>,
}

/// 読むスレッドから画面へ渡す出力。
#[derive(Default)]
pub struct Output {
    queue: Mutex<Queue>,
    room: Condvar,
}

impl Output {
    fn lock(&self) -> std::sync::MutexGuard<'_, Queue> {
        self.queue.lock().unwrap_or_else(PoisonError::into_inner)
    }

    fn push(&self, bytes: &[u8]) {
        let mut queue = self
            .room
            .wait_while(self.lock(), |q| q.bytes.len() >= MAX_BUFFERED)
            .unwrap_or_else(PoisonError::into_inner);
        queue.bytes.extend(bytes);
        if let Some(waker) = queue.waker.take() {
            waker.wake();
        }
    }

    fn close(&self) {
        let mut queue = self.lock();
        queue.closed = true;
        if let Some(waker) = queue.waker.take() {
            waker.wake();
        }
    }

    /// たまった出力を待って、全部取り出す。シェルが終わったら `None`。
    pub async fn next(&self) -> Option<Vec<u8>> {
        poll_fn(|cx| {
            let mut queue = self.lock();
            if !queue.bytes.is_empty() {
                let bytes = Vec::from(std::mem::take(&mut queue.bytes));
                self.room.notify_all();
                Poll::Ready(Some(bytes))
            } else if queue.closed {
                Poll::Ready(None)
            } else {
                queue.waker = Some(cx.waker().clone());
                Poll::Pending
            }
        })
        .await
    }
}

pub struct Pty {
    master: File,
    child: Child,
}

impl Pty {
    /// `command`（無ければログインシェル）を動かす。
    pub fn spawn(command: Option<&str>, rows: u16, cols: u16) -> io::Result<(Pty, Arc<Output>)> {
        let (master, slave) = open(rows, cols)?;
        let shell = std::env::var("SHELL").unwrap_or_else(|_| "/bin/sh".into());
        let mut cmd = Command::new(shell);
        match command {
            Some(line) => cmd.args(["-c", line]),
            None => cmd.arg("-l"),
        };
        cmd.env("TERM", "xterm-256color")
            .env("COLORTERM", "truecolor")
            .stdin(Stdio::from(slave.try_clone()?))
            .stdout(Stdio::from(slave.try_clone()?))
            .stderr(Stdio::from(slave));
        // SAFETY: fork の後に呼んでよい関数だけを呼ぶ
        unsafe {
            cmd.pre_exec(|| {
                if libc::setsid() < 0 || libc::ioctl(0, libc::TIOCSCTTY as _, 0) < 0 {
                    return Err(io::Error::last_os_error());
                }
                Ok(())
            });
        }
        let child = cmd.spawn()?;
        // slave を閉じる（残すと、シェルが終わっても読み終わらない）
        drop(cmd);

        let output = Arc::new(Output::default());
        let mut reader = master.try_clone()?;
        let sink = output.clone();
        thread::spawn(move || {
            let mut buf = vec![0; 64 * 1024];
            while let Ok(n @ 1..) = reader.read(&mut buf) {
                sink.push(&buf[..n]);
            }
            sink.close();
        });
        Ok((Pty { master, child }, output))
    }

    pub fn write(&mut self, bytes: &[u8]) {
        if let Err(e) = self.master.write_all(bytes) {
            eprintln!("cannot write to the pty: {e}");
        }
    }

    pub fn resize(&self, rows: u16, cols: u16) {
        let size = winsize(rows, cols);
        // SAFETY: 生きている PTY に、大きさを渡すだけ
        unsafe { libc::ioctl(self.master.as_raw_fd(), libc::TIOCSWINSZ, &size) };
    }
}

impl Drop for Pty {
    fn drop(&mut self) {
        let _ = self.child.kill();
        let _ = self.child.wait();
    }
}

fn winsize(rows: u16, cols: u16) -> libc::winsize {
    libc::winsize {
        ws_row: rows,
        ws_col: cols,
        ws_xpixel: 0,
        ws_ypixel: 0,
    }
}

fn open(rows: u16, cols: u16) -> io::Result<(File, OwnedFd)> {
    let mut size = winsize(rows, cols);
    let (mut master, mut slave) = (-1, -1);
    // SAFETY: 受け取る場所はどれも生きている。成功したら 2 つの fd は、ここだけが持つ
    unsafe {
        if libc::openpty(
            &mut master,
            &mut slave,
            ptr::null_mut(),
            ptr::null_mut(),
            &mut size,
        ) < 0
        {
            return Err(io::Error::last_os_error());
        }
        // 子に master を渡さない（slave は Command が 0〜2 に移す）
        libc::fcntl(master, libc::F_SETFD, libc::FD_CLOEXEC);
        libc::fcntl(slave, libc::F_SETFD, libc::FD_CLOEXEC);
        Ok((File::from_raw_fd(master), OwnedFd::from_raw_fd(slave)))
    }
}
