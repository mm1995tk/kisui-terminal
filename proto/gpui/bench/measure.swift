// 画面に出るまでを外から測る。kisui と試作に、同じやり方で使う（中の作りには頼らない）。
//
//   swiftc -O bench/measure.swift -o /tmp/measure
//   measure key <pid> [回数]       字のキーを送ってから、その字が画面に出るまで（ms）
//   measure scroll <pid> [秒]      指で動かすのと同じ細かさのスクロールを送る間の、画面の更新の間隔（ms）
//   measure burst <pid>            Enter を送ってから、画面が 1 秒動かなくなるまで（打っておいた cat を流す）
//
// 画面の更新は、ScreenCaptureKit が付ける「表示した時刻」（displayTime）で数える。中身が変わったコマだけを使う。
// 「画面収録」と「アクセシビリティ」の許可が要る。測る間は、その Window を前に出し、ほかの操作をしない。

import AppKit
import ScreenCaptureKit

let ticks: Double = {
    var info = mach_timebase_info_data_t()
    mach_timebase_info(&info)
    return Double(info.numer) / Double(info.denom) / 1e6  // mach の時刻 → ms
}()
func now() -> Double { Double(mach_absolute_time()) * ticks }

final class Frames: NSObject, SCStreamOutput {
    private let lock = NSLock()
    private var times: [Double] = []

    func stream(_ stream: SCStream, didOutputSampleBuffer buffer: CMSampleBuffer, of type: SCStreamOutputType) {
        guard type == .screen,
            let all = CMSampleBufferGetSampleAttachmentsArray(buffer, createIfNecessary: false)
                as? [[SCStreamFrameInfo: Any]],
            let info = all.first,
            let status = info[.status] as? Int, status == SCFrameStatus.complete.rawValue,
            let shown = info[.displayTime] as? UInt64
        else { return }
        lock.lock()
        times.append(Double(shown) * ticks)
        lock.unlock()
    }

    func since(_ start: Double) -> [Double] {
        lock.lock()
        defer { lock.unlock() }
        return times.filter { $0 >= start }
    }
}

func key(_ code: CGKeyCode) {
    for down in [true, false] {
        CGEvent(keyboardEventSource: nil, virtualKey: code, keyDown: down)?.post(tap: .cghidEventTap)
    }
}

func report(_ name: String, _ values: [Double]) {
    let v = values.sorted()
    guard !v.isEmpty else { return print("\(name): no samples") }
    func at(_ q: Double) -> String { String(format: "%.1f", v[min(v.count - 1, Int(Double(v.count) * q))]) }
    let mean = String(format: "%.1f", v.reduce(0, +) / Double(v.count))
    print("\(name): n=\(v.count) mean=\(mean) p50=\(at(0.5)) p95=\(at(0.95)) max=\(at(1))")
}

func wait(_ seconds: Double) async { try? await Task.sleep(nanoseconds: UInt64(seconds * 1e9)) }

let args = CommandLine.arguments
guard args.count >= 3, let pid = pid_t(args[2]) else {
    print("usage: measure key|scroll|burst <pid> [count|seconds]")
    exit(2)
}

// SCContentFilter は、WindowServer につながっていないと落ちる
_ = NSApplication.shared
let content = try await SCShareableContent.excludingDesktopWindows(false, onScreenWindowsOnly: true)
let windows = content.windows.filter { $0.owningApplication?.processID == pid && $0.windowLayer == 0 }
guard let window = windows.max(by: { $0.frame.width * $0.frame.height < $1.frame.width * $1.frame.height }) else {
    print("no window for \(pid)")
    exit(1)
}
let config = SCStreamConfiguration()
config.width = Int(window.frame.width)
config.height = Int(window.frame.height)
config.minimumFrameInterval = CMTime(value: 1, timescale: 120)
config.queueDepth = 8
config.showsCursor = false
let frames = Frames()
let stream = SCStream(filter: SCContentFilter(desktopIndependentWindow: window), configuration: config, delegate: nil)
try stream.addStreamOutput(frames, type: .screen, sampleHandlerQueue: DispatchQueue(label: "frames"))
try await stream.startCapture()
NSRunningApplication(processIdentifier: pid)?.activate()
await wait(1.5)

switch args[1] {
case "key":
    let count = args.count > 3 ? Int(args[3])! : 60
    var delays: [Double] = []
    var missed = 0
    for i in 0..<count {
        let sent = now()
        key(0)  // a
        await wait(0.25 + Double.random(in: 0..<0.05))
        if let shown = frames.since(sent).first { delays.append(shown - sent) } else { missed += 1 }
        if i % 40 == 39 {
            key(36)
            await wait(0.3)
        }
    }
    report("key to screen (ms)", delays)
    print("missed: \(missed)")
case "scroll":
    let seconds = args.count > 3 ? Double(args[3])! : 6
    let center = CGPoint(x: window.frame.minX + window.frame.width * 0.45, y: window.frame.midY)
    CGWarpMouseCursorPosition(center)
    await wait(0.3)
    let start = now()
    var step = 0
    while now() - start < seconds * 1000 {
        // 1 秒ごとに向きを変える
        let up = Int((now() - start) / 1000) % 2 == 0
        let event = CGEvent(
            scrollWheelEvent2Source: nil, units: .pixel, wheelCount: 1, wheel1: up ? 24 : -24, wheel2: 0, wheel3: 0)
        event?.setIntegerValueField(.scrollWheelEventIsContinuous, value: 1)
        event?.location = center
        event?.post(tap: .cghidEventTap)
        step += 1
        await wait(1.0 / 125)
    }
    let shown = frames.since(start)
    let gaps = zip(shown.dropFirst(), shown).map { $0 - $1 }
    report("between frames (ms)", gaps)
    let fps = String(format: "%.1f", Double(shown.count) / seconds)
    print("events: \(step)  frames: \(shown.count)  fps: \(fps)  gaps over 25ms: \(gaps.filter { $0 > 25 }.count)")
case "burst":
    let start = now()
    key(36)
    var last = start
    repeat {
        await wait(0.1)
        last = frames.since(start).last ?? last
    } while now() - last < 1000 && now() - start < 120_000
    print(String(format: "burst (ms): %.0f  frames: %d", last - start, frames.since(start).count))
default:
    print("unknown: \(args[1])")
}
try await stream.stopCapture()
