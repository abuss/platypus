import AppKit
import CoreGraphics

let columns = 140.0
let rows = 36.0
let windowTitle = " "
let ghostty = "/Applications/Ghostty.app"
let bundleID = "com.mitchellh.ghostty"
let typingDelay: useconds_t = 75_000
// The screen capture repeats a black frame until something on screen changes, so its black start is cut.
let blackDetect = "blackdetect=d=0.1:pix_th=0.05:pic_th=0.98"
let glideSteps = 24
let glideStepDelay: useconds_t = 16_000
let clickPause: useconds_t = 350_000
let gifWidth = 1400
let captureMargin = 32.0
let backdropKey = (color: NSColor.black, key: "0x000000", similarity: "0.04")
let gifFPS = 24
let conversionLimit = 120.0

let keyCodes: [String: CGKeyCode] = [
    "enter": 36, "tab": 48, "space": 49, "backspace": 51, "escape": 53,
    "left": 123, "right": 124, "down": 125, "up": 126,
    "a": 0, "b": 11, "c": 8, "d": 2, "e": 14, "f": 3, "g": 5, "h": 4, "i": 34, "j": 38, "k": 40, "l": 37, "m": 46,
    "n": 45, "o": 31, "p": 35, "q": 12, "r": 15, "s": 1, "t": 17, "u": 32, "v": 9, "w": 13, "x": 7, "y": 16, "z": 6,
]

var demoPID: pid_t?

func fail(_ message: String) -> Never {
    if let demoPID { NSRunningApplication(processIdentifier: demoPID)?.terminate() }
    FileHandle.standardError.write("drive: \(message)\n".data(using: .utf8)!)
    exit(1)
}

func run(_ arguments: [String], stdin: Pipe? = nil, stderr: Pipe? = nil) -> Process {
    let process = Process()
    process.executableURL = URL(fileURLWithPath: "/usr/bin/env")
    process.arguments = arguments
    process.standardInput = stdin
    process.standardError = stderr ?? FileHandle.nullDevice
    do { try process.run() } catch { fail("cannot run \(arguments[0])") }
    return process
}

func ghosttyPIDs() -> Set<pid_t> {
    Set(NSRunningApplication.runningApplications(withBundleIdentifier: bundleID).map(\.processIdentifier))
}

func demoWindow(_ pid: pid_t) -> CGRect? {
    let windows = CGWindowListCopyWindowInfo([.optionOnScreenOnly], kCGNullWindowID) as? [[String: Any]] ?? []
    for window in windows where window[kCGWindowOwnerPID as String] as? pid_t == pid && window[kCGWindowLayer as String] as? Int == 0 {
        if let bounds = window[kCGWindowBounds as String] { return CGRect(dictionaryRepresentation: bounds as! CFDictionary) }
    }
    return nil
}

func launch(repo: String) -> (pid: pid_t, frame: CGRect) {
    let before = ghosttyPIDs()
    _ = run(["open", "-na", ghostty, "--args",
             "--window-width=\(Int(columns))", "--window-height=\(Int(rows))",
             "--window-position-x=40", "--window-position-y=60", "--title=\(windowTitle)",
             "--background-opacity=1", "--background-blur=false", "--macos-window-shadow=false",
             "--window-save-state=never", "--confirm-close-surface=false", "--quit-after-last-window-closed=true",
             "--command=/bin/bash \(repo)/docs/demos/session.sh"])
    for _ in 0..<100 {
        usleep(100_000)
        if let pid = ghosttyPIDs().subtracting(before).first, let frame = demoWindow(pid) { return (pid, frame) }
    }
    fail("the demo window did not open; grant Screen Recording to your terminal if it is missing")
}

// A plain window behind the demo keeps the desktop and other apps out of the margin around it.
func showBackdrop(around window: CGRect, for pid: pid_t) -> NSWindow {
    NSApplication.shared.setActivationPolicy(.accessory)
    let screenHeight = NSScreen.screens.first!.frame.height
    let area = window.insetBy(dx: -2 * captureMargin, dy: -2 * captureMargin)
    let backdrop = NSWindow(contentRect: NSRect(x: area.minX, y: screenHeight - area.maxY, width: area.width, height: area.height),
                            styleMask: .borderless, backing: .buffered, defer: false)
    backdrop.backgroundColor = backdropKey.color
    backdrop.ignoresMouseEvents = true
    backdrop.orderFrontRegardless()
    RunLoop.current.run(until: Date().addingTimeInterval(0.3))
    NSRunningApplication(processIdentifier: pid)?.activate()
    usleep(500_000)
    return backdrop
}

struct Demo {
    let pid: pid_t
    let frame: CGRect
    lazy var grid = frame
    var pointer = CGEvent(source: nil)!.location
    var recorder: (process: Process, input: Pipe, movie: String)?

    var capture: CGRect { frame.insetBy(dx: -captureMargin, dy: -captureMargin) }

    mutating func point(_ column: Double, _ row: Double) -> CGPoint {
        CGPoint(x: grid.minX + (column - 0.5) * grid.width / columns, y: grid.minY + (row - 0.5) * grid.height / rows)
    }

    // Ghostty can draw its grid a few points off the window frame, so find it from the cells Ghostty reports.
    // Every demo window opens at the same place, so its grid lands within a point of the last one even though the
    // window frame measures a few points apart; one calibration serves every demo on this screen layout.
    mutating func calibrate() {
        let cache = "/tmp/platypus-demo-grid", key = NSStringFromRect(NSScreen.screens.first?.frame ?? .zero)
        let saved = (try? String(contentsOfFile: cache, encoding: .utf8))?.components(separatedBy: "\n") ?? []
        if saved.count == 2, saved[0] == key {
            grid = NSRectFromString(saved[1])
            return
        }
        var calibrated = false
        for _ in 0..<3 where !calibrated { calibrated = tryCalibrate() }
        if !calibrated { fail("calibration got no mouse reports") }
        try? (key + "\n" + NSStringFromRect(grid)).write(toFile: cache, atomically: true, encoding: .utf8)
    }

    mutating func tryCalibrate() -> Bool {
        let reports = "/tmp/platypus-demo-calibration"
        try? FileManager.default.removeItem(atPath: reports)
        type("stty -icanon -echo; printf '\\e[?1000h\\e[?1006h'; cat -uv > \(reports)")
        key("enter")
        for _ in 0..<100 where !FileManager.default.fileExists(atPath: reports) { usleep(100_000) }
        usleep(500_000)
        let cell = CGSize(width: frame.width / columns, height: frame.height / rows)
        let sweeps: [(start: CGPoint, step: CGVector, count: Int)] = [
            (CGPoint(x: frame.minX + 9 * cell.width, y: frame.midY), CGVector(dx: 1, dy: 0), Int(cell.width) + 2),
            (CGPoint(x: frame.minX + 129 * cell.width, y: frame.midY), CGVector(dx: 1, dy: 0), Int(cell.width) + 2),
            (CGPoint(x: frame.midX, y: frame.minY + 6 * cell.height), CGVector(dx: 0, dy: 1), Int(cell.height) + 2),
            (CGPoint(x: frame.midX, y: frame.minY + 30 * cell.height), CGVector(dx: 0, dy: 1), Int(cell.height) + 2),
        ]
        var taps: [CGPoint] = []
        for sweep in sweeps {
            for i in 0..<sweep.count {
                let distance = Double(i)
                taps.append(CGPoint(x: sweep.start.x + distance * sweep.step.dx, y: sweep.start.y + distance * sweep.step.dy))
            }
        }
        taps.forEach { tap($0) }
        usleep(300_000)
        key("ctrl+c")
        type("stty sane; printf '\\e[?1000l\\e[?1006l'; clear")
        key("enter")
        usleep(300_000)
        let text = (try? String(contentsOfFile: reports, encoding: .utf8)) ?? ""
        let cells: [(column: Int, row: Int)] = text.components(separatedBy: "^[[<0;").dropFirst().compactMap { report in
            let numbers = report.prefix { $0 != "M" && $0 != "m" }.split(separator: ";").compactMap { Int($0) }
            return report.dropFirst(report.prefix { $0 != "M" && $0 != "m" }.count).first == "M" && numbers.count == 2
                ? (numbers[0], numbers[1]) : nil
        }
        guard cells.count == taps.count else { return false }
        var offset = 0
        let edges = sweeps.map { sweep -> (position: Double, cell: Int) in
            let points = taps[offset..<offset + sweep.count], reported = cells[offset..<offset + sweep.count]
            offset += sweep.count
            let positions = points.map { sweep.step.dx > 0 ? $0.x : $0.y }
            let numbers = reported.map { sweep.step.dx > 0 ? $0.column : $0.row }
            guard let next = numbers.firstIndex(where: { $0 != numbers[0] }) else { fail("calibration sweep never crossed a cell edge") }
            return (positions[next], numbers[next])
        }
        let width = (edges[1].position - edges[0].position) / Double(edges[1].cell - edges[0].cell)
        let height = (edges[3].position - edges[2].position) / Double(edges[3].cell - edges[2].cell)
        grid = CGRect(x: edges[0].position - Double(edges[0].cell - 1) * width, y: edges[2].position - Double(edges[2].cell - 1) * height,
                      width: width * columns, height: height * rows)
        return true
    }

    mutating func tap(_ at: CGPoint) {
        mouse(.mouseMoved, at)
        usleep(80_000)
        mouse(.leftMouseDown, at)
        usleep(80_000)
        mouse(.leftMouseUp, at)
        pointer = at
        usleep(30_000)
    }

    func ensureFrontmost() {
        if NSWorkspace.shared.frontmostApplication?.processIdentifier != pid { fail("the demo window lost focus; stopped") }
    }

    func mouse(_ type: CGEventType, _ at: CGPoint, _ button: CGMouseButton = .left, _ flags: CGEventFlags = []) {
        let event = CGEvent(mouseEventSource: nil, mouseType: type, mouseCursorPosition: at, mouseButton: button)!
        event.flags = flags
        event.post(tap: .cghidEventTap)
    }

    mutating func glide(_ column: Double, _ row: Double) {
        ensureFrontmost()
        let start = pointer, target = point(column, row)
        for step in 1...glideSteps {
            let t = Double(step) / Double(glideSteps), eased = t * t * (3 - 2 * t)
            mouse(.mouseMoved, CGPoint(x: start.x + (target.x - start.x) * eased, y: start.y + (target.y - start.y) * eased))
            usleep(glideStepDelay)
        }
        pointer = target
    }

    mutating func click(_ column: Double, _ row: Double, right: Bool = false, flags: CGEventFlags = []) {
        glide(column, row)
        usleep(clickPause)
        let (down, up, button): (CGEventType, CGEventType, CGMouseButton) =
            right ? (.rightMouseDown, .rightMouseUp, .right) : (.leftMouseDown, .leftMouseUp, .left)
        mouse(down, pointer, button, flags)
        usleep(60_000)
        mouse(up, pointer, button, flags)
        if !flags.isEmpty { releaseModifiers() }
    }

    // A click with a modifier leaves it held for the next demo's typing unless it is let go.
    func releaseModifiers() {
        let release = CGEvent(source: nil)!
        release.type = .flagsChanged
        release.flags = []
        release.post(tap: .cghidEventTap)
    }

    mutating func scroll(_ column: Double, _ row: Double, lines: Int32) {
        glide(column, row)
        for _ in 0..<abs(lines) {
            CGEvent(scrollWheelEvent2Source: nil, units: .line, wheelCount: 1, wheel1: lines < 0 ? 1 : -1, wheel2: 0, wheel3: 0)!
                .post(tap: .cghidEventTap)
            usleep(60_000)
        }
    }

    func key(_ name: String) {
        var flags: CGEventFlags = []
        var key = name
        if key.hasPrefix("ctrl+") { flags.insert(.maskControl); key.removeFirst(5) }
        guard let code = keyCodes[key] else { fail("unknown key \(name)") }
        for isDown in [true, false] {
            let event = CGEvent(keyboardEventSource: nil, virtualKey: code, keyDown: isDown)!
            event.flags = flags
            event.postToPid(pid)
        }
        usleep(typingDelay)
    }

    var typeDelay = typingDelay

    func type(_ text: String) {
        for character in text {
            let units = Array(String(character).utf16)
            for isDown in [true, false] {
                let event = CGEvent(keyboardEventSource: nil, virtualKey: 0, keyDown: isDown)!
                event.keyboardSetUnicodeString(stringLength: units.count, unicodeString: units)
                event.postToPid(pid)
            }
            usleep(typeDelay)
        }
    }

    var crop: String {
        mutating get {
        let scale = NSScreen.screens.first!.backingScaleFactor
        return "crop=\(Int(capture.width * scale)):\(Int(capture.height * scale)):\(Int(capture.minX * scale)):\(Int(capture.minY * scale))"
        }
    }

    mutating func shot(_ path: String) {
        let grid = ",drawgrid=w=90:h=200:t=1:c=red@0.5"
        run(["ffmpeg", "-y", "-f", "avfoundation", "-capture_cursor", "1", "-framerate", "30", "-i", "Capture screen 0:none",
             "-frames:v", "1", "-vf", crop + grid, path]).waitUntilExit()
    }

    mutating func record() {
        let movie = NSTemporaryDirectory() + "platypus-demo.mov"
        let input = Pipe()
        let process = run(["ffmpeg", "-y", "-f", "avfoundation", "-capture_cursor", "1", "-capture_mouse_clicks", "1",
                           "-framerate", "30", "-i", "Capture screen 0:none", "-vf", crop,
                           "-c:v", "libx264", "-preset", "ultrafast", "-crf", "16", movie], stdin: input)
        recorder = (process, input, movie)
        usleep(1_500_000)
    }

    func blackLeadIn(_ movie: String) -> String {
        let report = Pipe()
        let detect = run(["ffmpeg", "-i", movie, "-vf", blackDetect, "-an", "-f", "null", "-"], stderr: report)
        let text = String(decoding: report.fileHandleForReading.readDataToEndOfFile(), as: UTF8.self)
        detect.waitUntilExit()
        guard let found = text.range(of: #"black_start:0 black_end:[0-9.]+"#, options: .regularExpression) else { return "0" }
        return String(text[found].split(separator: ":").last!)
    }

    mutating func stop(output: String) {
        guard let recorder else { fail("stop without record") }
        recorder.input.fileHandleForWriting.write("q".data(using: .utf8)!)
        recorder.process.waitUntilExit()
        let height = Int((Double(gifWidth) * capture.height / capture.width / 2).rounded()) * 2
        let filters = "fps=\(gifFPS),scale=\(gifWidth):\(height):flags=lanczos,format=rgba,colorkey=\(backdropKey.key):\(backdropKey.similarity):0,split[a][b];"
            + "[a]palettegen=reserve_transparent=1:stats_mode=diff[p];[b][p]paletteuse=dither=none:diff_mode=rectangle:alpha_threshold=128"
        let convert = run(["ffmpeg", "-y", "-ss", blackLeadIn(recorder.movie), "-i", recorder.movie, "-vf", filters, output])
        let deadline = Date().addingTimeInterval(conversionLimit)
        while convert.isRunning && Date() < deadline { usleep(200_000) }
        if convert.isRunning {
            convert.terminate()
            fail("making \(output) took over \(Int(conversionLimit))s; stopped it")
        }
        self.recorder = nil
    }
}

func numbers(_ words: [Substring]) -> [Double] {
    words.dropFirst().map { word in
        guard let number = Double(word) else { fail("bad number in \(words.joined(separator: " "))") }
        return number
    }
}

guard CommandLine.arguments.count == 2 else { fail("usage: drive.swift <demo file>") }
guard AXIsProcessTrusted() else { fail("grant Accessibility to your terminal so it can move the mouse") }
let repo = FileManager.default.currentDirectoryPath
guard let script = try? String(contentsOfFile: CommandLine.arguments[1], encoding: .utf8) else { fail("cannot read \(CommandLine.arguments[1])") }
let (pid, frame) = launch(repo: repo)
demoPID = pid
let backdrop = showBackdrop(around: frame, for: pid)
var demo = Demo(pid: pid, frame: frame)
var output = ""
usleep(1_500_000)
demo.calibrate()

for line in script.split(separator: "\n") where !line.trimmingCharacters(in: .whitespaces).isEmpty {
    let words = line.split(separator: " ")
    let rest = line.dropFirst(words[0].count + 1)
    let n = { numbers(words) }
    switch words[0] {
    case "output": output = String(rest)
    case "record": demo.record()
    case "stop": demo.stop(output: output)
    case "shot": demo.shot(String(rest))
    case "sleep": usleep(useconds_t(n()[0] * 1_000_000))
    case "type": demo.type(String(rest))
    case "typedelay": demo.typeDelay = useconds_t(n()[0] * 1_000_000)
    case "key": for _ in 0..<(words.count > 2 ? Int(words[2])! : 1) { demo.key(String(words[1])) }
    case "move": demo.glide(n()[0], n()[1])
    case "click": demo.click(n()[0], n()[1])
    case "rightclick": demo.click(n()[0], n()[1], right: true)
    case "ctrlclick": demo.click(n()[0], n()[1], flags: .maskControl)
    case "scroll": demo.scroll(n()[0], n()[1], lines: Int32(n()[2]))
    case "scrollup": demo.scroll(n()[0], n()[1], lines: -Int32(n()[2]))
    default: fail("unknown step: \(line)")
    }
}

NSRunningApplication(processIdentifier: pid)?.terminate()
backdrop.close()
