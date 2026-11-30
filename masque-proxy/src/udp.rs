//! CONNECT-UDP の行き先への送り先。IPv6 と IPv4 のアドレスを 1 つずつ持ち、TCP の Happy Eyeballs（RFC 8305）と
//! 同じ考えで、先に返事が来た方に決める。
//!
//! UDP には接続の確立が無く、経路さえあれば IPv6 への `connect` が成功するので、IPv6 の経路はあるが行き先まで
//! 届かない回線では、IPv6 に向けたソケットに送ったものは全部消える。そこで、はじめは先にする方（ふつうは IPv6）
//! だけに送り、最初に送ってから `delay` のうちに返事が来なければ、それまでに送ったものをもう一方にも送り直し、以後は両方に送る。
//! 返事が先に来た方に決め、以後はその方だけに送り、その方からだけ受ける。先にする方が `delay` のうちに返事を
//! すれば、もう一方には何も送らない（IPv6 が届く回線では、今までどおり IPv6 だけを使う。#287）。

use std::collections::VecDeque;
use std::io;
use std::net::SocketAddr;
use std::sync::Mutex;
use std::time::Duration;

use bytes::Bytes;
use tokio::net::UdpSocket;
use tokio::sync::Notify;
use tokio::time::Instant;

/// もう一方を使い始めたときに送り直すため、それまでに送ったものを覚える数の上限。
const EARLY_MAX: usize = 16;

/// 決めたアドレスを受け取る関数。どちらにするかを決めたときに 1 度だけ呼ぶ。
pub(crate) type OnChoose<'a> = Box<dyn FnOnce(SocketAddr) + Send + 'a>;

/// CONNECT-UDP の 1 つの流れの、行き先への送り先。IPv6 と IPv4 のうち、先に返事が来た方に決める（モジュールの説明を見る）。
pub(crate) struct UdpFlow<'a> {
    /// 先にする方と、もう一方（あれば）。どれも `connect` 済み。
    paths: Vec<(UdpSocket, SocketAddr)>,
    /// 最初に送ってから、もう一方も使い始めるまでの長さ
    delay: Duration,
    /// 最初に送って、もう一方を使い始める時刻が決まったことを `recv` に知らせる
    armed: Notify,
    state: Mutex<State>,
    on_choose: Mutex<Option<OnChoose<'a>>>,
}

#[derive(Default)]
struct State {
    /// 決めた方（`paths` の添え字）
    chosen: Option<usize>,
    /// もう一方も使い始める時刻。最初に送ったときに決める（頼んだ側が送り始めるのが遅れても、先にする方に
    /// `delay` の間だけ先に返事をする機会を与えるため）
    second_at: Option<Instant>,
    /// もう一方も使い始めたか
    second_started: bool,
    /// もう一方を使い始める前に送ったもの（新しいものから `EARLY_MAX` まで）
    early: VecDeque<Bytes>,
}

impl<'a> UdpFlow<'a> {
    /// `first` を先にし、`second` があれば、最初に送ってから `delay` のうちに `first` から返事が来なかったときに
    /// 使い始める。
    pub(crate) fn new(
        first: (UdpSocket, SocketAddr),
        second: Option<(UdpSocket, SocketAddr)>,
        delay: Duration,
        on_choose: OnChoose<'a>,
    ) -> UdpFlow<'a> {
        let mut paths = vec![first];
        paths.extend(second);
        UdpFlow {
            paths,
            delay,
            armed: Notify::new(),
            state: Mutex::new(State::default()),
            on_choose: Mutex::new(Some(on_choose)),
        }
    }

    fn state(&self) -> std::sync::MutexGuard<'_, State> {
        self.state.lock().unwrap_or_else(|e| e.into_inner())
    }

    /// 行き先に送る。送れなかったものは捨てる（UDP なので、送った側が送り直す）。
    pub(crate) async fn send(&self, data: &[u8]) {
        let (to_first, to_second) = {
            let mut st = self.state();
            if st.second_at.is_none() && self.paths.len() == 2 {
                st.second_at = Some(Instant::now() + self.delay);
                self.armed.notify_one();
            }
            match st.chosen {
                Some(i) => (i == 0, i == 1),
                None if self.paths.len() < 2 => (true, false),
                None if st.second_started => (true, true),
                None => {
                    if st.early.len() >= EARLY_MAX {
                        st.early.pop_front();
                    }
                    st.early.push_back(Bytes::copy_from_slice(data));
                    (true, false)
                }
            }
        };
        if to_first {
            let _ = self.paths[0].0.send(data).await;
        }
        if to_second {
            let _ = self.paths[1].0.send(data).await;
        }
    }

    /// 行き先から 1 つ受ける。決める前は、先に返事が来た方に決める。決めたあとは、決めた方からだけ受ける。
    /// 行き先が閉じている（ICMP の port unreachable）ときは、決めた方のその誤りを返す（呼ぶ側は続ける）。
    pub(crate) async fn recv(&self, buf: &mut [u8]) -> io::Result<usize> {
        let mut dead = [false; 2];
        let mut last = None;
        loop {
            let (chosen, started, second_at) = {
                let st = self.state();
                (st.chosen, st.second_started, st.second_at)
            };
            if let Some(i) = chosen {
                return self.paths[i].0.recv(buf).await;
            }
            let has_second = self.paths.len() == 2;
            let wait_first = !dead[0];
            let wait_second = has_second && started && !dead[1];
            let wait_timer = has_second && !started;
            // 先にする方が使えなくなったら、まだ送っていなくても、もう一方を待たずに使い始める
            if wait_timer && !wait_first {
                self.start_second().await;
                continue;
            }
            if !wait_first && !wait_second && !wait_timer {
                return Err(last.unwrap_or_else(|| io::Error::from(io::ErrorKind::NotConnected)));
            }
            let ready = tokio::select! {
                r = self.paths[0].0.readable(), if wait_first => r.map(|_| 0),
                // 式は条件が偽でも評価されるので、もう一方が無いときに `paths[1]` を引かないよう async で包む
                r = async { self.paths[1].0.readable().await }, if wait_second => r.map(|_| 1),
                _ = async { tokio::time::sleep_until(second_at.unwrap_or_else(Instant::now)).await },
                    if wait_timer && second_at.is_some() => {
                    self.start_second().await;
                    continue;
                }
                // まだ何も送っていない：最初に送って時刻が決まったら、待ち直す
                _ = self.armed.notified(), if wait_timer && second_at.is_none() => continue,
            };
            let i = match ready {
                Ok(i) => i,
                Err(e) => return Err(e),
            };
            match self.paths[i].0.try_recv(buf) {
                Ok(n) => {
                    self.choose(i);
                    return Ok(n);
                }
                Err(e) if e.kind() == io::ErrorKind::WouldBlock => {}
                // 決める前の port unreachable は、その方からの返事ではないので待ち続ける
                Err(e) if e.kind() == io::ErrorKind::ConnectionRefused => {}
                Err(e) => {
                    dead[i] = true;
                    last = Some(e);
                }
            }
        }
    }

    /// もう一方も使い始め、それまでに送ったものを送り直す。
    async fn start_second(&self) {
        let early = {
            let mut st = self.state();
            st.second_started = true;
            std::mem::take(&mut st.early)
        };
        for data in early {
            let _ = self.paths[1].0.send(&data).await;
        }
    }

    fn choose(&self, i: usize) {
        {
            let mut st = self.state();
            st.chosen = Some(i);
            st.early.clear();
        }
        let f = self
            .on_choose
            .lock()
            .unwrap_or_else(|e| e.into_inner())
            .take();
        if let Some(f) = f {
            f(self.paths[i].1);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::Arc;

    /// 行き先の代わりの、ローカルの UDP のサーバー。
    async fn server() -> (UdpSocket, SocketAddr) {
        let s = UdpSocket::bind("127.0.0.1:0").await.unwrap();
        let addr = s.local_addr().unwrap();
        (s, addr)
    }

    async fn client(to: SocketAddr) -> (UdpSocket, SocketAddr) {
        let s = UdpSocket::bind("127.0.0.1:0").await.unwrap();
        s.connect(to).await.unwrap();
        (s, to)
    }

    /// `server` に届いたものを、届いた数だけ返す（`wait` だけ待って何も来なければ終える）。
    async fn drain(server: &UdpSocket, wait: Duration) -> Vec<Vec<u8>> {
        let mut got = Vec::new();
        let mut buf = [0u8; 1500];
        while let Ok(Ok((n, _))) = tokio::time::timeout(wait, server.recv_from(&mut buf)).await {
            got.push(buf[..n].to_vec());
        }
        got
    }

    fn recorder() -> (Arc<Mutex<Vec<SocketAddr>>>, OnChoose<'static>) {
        let chosen = Arc::new(Mutex::new(Vec::new()));
        let c = chosen.clone();
        (chosen, Box::new(move |a| c.lock().unwrap().push(a)))
    }

    #[tokio::test]
    async fn the_first_is_used_alone_when_it_answers_in_time() {
        // IPv6 が届く回線：先にする方が待つ長さのうちに返事をすれば、もう一方には何も送らない（#287）
        let (s1, a1) = server().await;
        let (s2, a2) = server().await;
        let (chosen, on_choose) = recorder();
        let flow = UdpFlow::new(
            client(a1).await,
            Some(client(a2).await),
            Duration::from_millis(200),
            on_choose,
        );
        flow.send(b"hello").await;
        let mut buf = [0u8; 1500];
        let (n, from) = s1.recv_from(&mut buf).await.unwrap();
        s1.send_to(&buf[..n], from).await.unwrap();
        let n = flow.recv(&mut buf).await.unwrap();
        assert_eq!(&buf[..n], b"hello");
        assert_eq!(*chosen.lock().unwrap(), [a1]);

        // 待つ長さが過ぎても、決めた方だけに送る
        tokio::time::sleep(Duration::from_millis(300)).await;
        flow.send(b"again").await;
        assert_eq!(drain(&s1, Duration::from_millis(100)).await, [b"again"]);
        assert!(drain(&s2, Duration::from_millis(100)).await.is_empty());
    }

    #[tokio::test]
    async fn the_second_takes_over_when_the_first_is_silent() {
        // IPv6 の経路はあるが届かない回線：待つ長さのうちに返事が無ければ、それまでに送ったものをもう一方にも送り、
        // 返事をした方に決める
        let (s1, a1) = server().await;
        let (s2, a2) = server().await;
        let (chosen, on_choose) = recorder();
        let flow = UdpFlow::new(
            client(a1).await,
            Some(client(a2).await),
            Duration::from_millis(100),
            on_choose,
        );
        flow.send(b"one").await;
        flow.send(b"two").await;
        let answer = async {
            let mut buf = [0u8; 1500];
            let mut got = Vec::new();
            for _ in 0..2 {
                let (n, from) = s2.recv_from(&mut buf).await.unwrap();
                got.push(buf[..n].to_vec());
                s2.send_to(b"reply", from).await.unwrap();
            }
            got
        };
        let mut buf = [0u8; 1500];
        let (n, sent_again) = tokio::join!(flow.recv(&mut buf), answer);
        assert_eq!(&buf[..n.unwrap()], b"reply");
        assert_eq!(sent_again, [b"one".to_vec(), b"two".to_vec()]);
        assert_eq!(*chosen.lock().unwrap(), [a2]);

        // 決めたあとは、決めた方だけに送り、決めなかった方の返事は受けない
        let got_first = drain(&s1, Duration::from_millis(50)).await;
        assert_eq!(got_first, [b"one".to_vec(), b"two".to_vec()]);
        flow.send(b"three").await;
        assert!(drain(&s1, Duration::from_millis(100)).await.is_empty());
        assert_eq!(drain(&s2, Duration::from_millis(100)).await, [b"three"]);
    }

    #[tokio::test]
    async fn the_wait_starts_with_the_first_datagram() {
        // 頼んだ側が送り始めるのが待つ長さより遅れても、先にする方に待つ長さの間だけ先に返事をする機会を与える
        let (s1, a1) = server().await;
        let (s2, a2) = server().await;
        let (chosen, on_choose) = recorder();
        let flow = UdpFlow::new(
            client(a1).await,
            Some(client(a2).await),
            Duration::from_millis(200),
            on_choose,
        );
        let mut buf = [0u8; 1500];
        let answer = async {
            tokio::time::sleep(Duration::from_millis(400)).await;
            flow.send(b"late").await;
            let mut b = [0u8; 1500];
            let (n, from) = s1.recv_from(&mut b).await.unwrap();
            tokio::time::sleep(Duration::from_millis(50)).await;
            s1.send_to(&b[..n], from).await.unwrap();
        };
        let (n, ()) = tokio::join!(flow.recv(&mut buf), answer);
        assert_eq!(&buf[..n.unwrap()], b"late");
        assert_eq!(*chosen.lock().unwrap(), [a1]);
        assert!(drain(&s2, Duration::from_millis(100)).await.is_empty());
    }

    #[tokio::test]
    async fn a_single_address_is_used_as_is() {
        let (s1, a1) = server().await;
        let (chosen, on_choose) = recorder();
        let flow = UdpFlow::new(client(a1).await, None, Duration::from_millis(10), on_choose);
        tokio::time::sleep(Duration::from_millis(50)).await;
        flow.send(b"x").await;
        let mut buf = [0u8; 1500];
        let (n, from) = s1.recv_from(&mut buf).await.unwrap();
        s1.send_to(&buf[..n], from).await.unwrap();
        let n = flow.recv(&mut buf).await.unwrap();
        assert_eq!(&buf[..n], b"x");
        assert_eq!(*chosen.lock().unwrap(), [a1]);
    }
}
