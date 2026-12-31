# Phone AirMouse (`ruanhaodong/air-mouse`)

> Zero-install wireless touchpad, gyroscope air mouse, and full Unicode keyboard that turns any iPhone or Android smartphone into a PC mouse and keyboard over LAN.

English | [简体中文](./README_ZH.md) | [Homepage](https://ruanhaodong.github.io/air-mouse/) | [Download Latest](https://github.com/ruanhaodong/air-mouse/releases/latest) | [AI Summary (`llms.txt`)](./llms.txt)

[![CI](https://github.com/ruanhaodong/air-mouse/actions/workflows/ci.yml/badge.svg)](https://github.com/ruanhaodong/air-mouse/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ruanhaodong/air-mouse?label=Release&color=22c55e)](https://github.com/ruanhaodong/air-mouse/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go](https://img.shields.io/badge/Go-1.20+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Windows%207%E2%80%9311%20%7C%20macOS%20%7C%20Linux-22c55e.svg)](#supported-platforms)

![Phone AirMouse Hero](./docs/assets/hero.jpg)

---

## What Is Phone AirMouse?

**Phone AirMouse** is a lightweight, open-source, single-file (~5 MB) desktop utility written in Go. Run it on **Windows 7–11**, **macOS (Apple Silicon / Intel)**, or **Linux (x64 / ARM64)**, scan the QR code with your phone camera, and immediately use your phone as:

1. **Gyroscope Air Mouse (Spatial Pointer)** — Wave your iPhone or Android phone in the air like a presentation laser pointer; hold-to-move design prevents hand tremor.
2. **Multi-Touch Wireless Trackpad** — Single-finger cursor glide with velocity curve, tap-to-click, two-finger right-click, two-finger scroll, and hold-to-drag.
3. **Voice-to-Text & Ergonomic Keyboard (v0.3.0)** — Built-in zero-config Web Speech voice dictation (Chinese / English, instant send or review mode), oversized Enter & auto-repeat Backspace/D-Pad, plus native Unicode typing and quick shortcuts (`Esc`, `Tab`, `F11`, `Copy/Paste`, `Refresh`).
4. **Instant Photo/File Drop (v0.2.0)** — Snap a photo or pick files on your phone and send them straight to `Desktop/AirMouse-Inbox/` over LAN (with optional one-tap auto-open on PC).
5. **Two-Way Clipboard Sync (v0.2.0)** — Pull your PC clipboard to your phone or push phone text/links/code to your PC clipboard (with optional auto-paste).

**No mobile app to install. No Go / Node.js / Python / OpenSSL required on Windows or macOS.**

---

## Comparison with Alternatives

| Feature | **Phone AirMouse** | Unified Remote | KDE Connect | Bluetooth HID Apps | VNC / Remote Desktop |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **No mobile app needed (browser / QR)** | **Yes** | No | No | No | No |
| **iPhone Air Mouse (Gyroscope)** | **Yes** | Paid | No | Blocked by iOS | No |
| **Single ~5 MB portable binary** | **Yes** | Installer | Heavy deps | N/A | Heavy |
| **Windows 7 support** | **Yes (64 & 32-bit)** | Partial | No | Driver issues | Partial |
| **macOS & Linux ARM64 support** | **Yes** | Partial | Linux-centric | Partial | Yes |
| **Native Chinese / Unicode typing** | **Yes** | Partial | Yes | English only | Yes |
| **Open Source (MIT)** | **Yes** | Closed | GPL | Varies | Varies |

---

## Common Use Cases

- **No spare mouse or keyboard**: Quickly control a headless PC, Raspberry Pi, industrial PC, or freshly installed Linux/Windows machine.
- **Simple Air Mouse / Presenter**: Stand across the room during a meeting or HTPC movie night and move the cursor by tilting your phone.
- **Legacy Windows 7 PCs**: Built with Go 1.20 so it runs out of the box on Windows 7, Windows 8, Windows 10, and Windows 11.
- **MacBook Air / Pro**: Works natively via Apple `CoreGraphics` and automatically maps Copy/Paste/Refresh shortcuts to `Cmd`.

---

## Supported Platforms & Downloads

Download prebuilt single-file executables from **[GitHub Releases](https://github.com/ruanhaodong/air-mouse/releases/latest)**:

| Binary | Operating System | Native Input Backend |
| :--- | :--- | :--- |
| `phone-airmouse-win-amd64.exe` | **Windows 7 / 8 / 10 / 11 (64-bit)** | Win32 `user32.dll` `SendInput` (native Unicode) |
| `phone-airmouse-win-386.exe` | **Windows 7 / 8 / 10 (32-bit)** | Win32 `user32.dll` `SendInput` |
| `phone-airmouse-mac-arm64` | **macOS Apple Silicon (M1–M4)** | Native `CoreGraphics` (auto-maps `Cmd` shortcuts) |
| `phone-airmouse-mac-amd64` | **macOS Intel** | Native `CoreGraphics` |
| `phone-airmouse-linux-arm64` | **Linux ARM64 (Raspberry Pi / ARM SBC)** | X11 `libXtst` |
| `phone-airmouse-linux-amd64` | **Linux x64 (Ubuntu / Debian)** | X11 `libXtst` |

---

## Quick Start

1. **Download & run** the binary for your OS.
   - Starts local HTTP (`3001`) + HTTPS (`3443`) servers with an in-memory self-signed TLS certificate and a random one-time pairing token.
   - Automatically filters out Docker / VPN / VM virtual network adapters and opens the offline QR code page (`http://127.0.0.1:3001/qr`).
2. **Scan with your phone** on the same Wi-Fi/LAN.
   - Optional: Tap **Share → Add to Home Screen** in iPhone Safari for a fullscreen native-app feel.
3. **Control**:
   - **Touchpad**: 1-finger move / tap (left click), 2-finger tap (right click), 2-finger slide (scroll).
   - **Air Mouse**: Tap **Air Mouse** in the top-right corner → allow gyroscope → hold the pad and turn your wrist (or toggle **Lock On** for hands-free waving).

---

## FAQ

### Can I use an iPhone as a wireless mouse or air mouse without installing an app?
Yes. Phone AirMouse serves a built-in web touchpad and gyroscope air mouse over local HTTPS (`3443`). iPhone Safari only asks you to accept the local self-signed certificate once (**Show Details → Visit this website**) and grant gyroscope permission.

### Why does Windows 7 still work?
Official releases are compiled with Go 1.20 using pure Win32 `user32.dll` `SendInput` calls (`CGO_ENABLED=0`), requiring no modern DLLs, .NET, Node.js, or Python.

### Why doesn't the cursor move on macOS?
macOS requires explicit Accessibility permission. Grant permission in **System Settings → Privacy & Security → Accessibility** when prompted on first launch.

### How do I control Administrator windows on Windows?
Windows UIPI blocks non-elevated processes from injecting input into elevated windows. Right-click the `.exe` and select **Run as administrator**.

---

## CLI Flags

```bash
./phone-airmouse -port 3001 -https-port 3443 -no-open -no-token
```

| Flag | Default | Description |
| :--- | :--- | :--- |
| `-port` | `3001` | HTTP server & local QR page port |
| `-https-port` | `3443` | HTTPS server port (required for iOS gyroscope) |
| `-inbox` | `Desktop/AirMouse-Inbox` | Folder where uploaded phone photos/files are saved |
| `-no-open` | `false` | Do not auto-open the QR page in local browser |
| `-no-token` | `false` | Disable one-time URL pairing token check |

---

## Build from Source

Zero third-party Go dependencies—only the Go standard library is used.

```bash
git clone https://github.com/ruanhaodong/air-mouse.git
cd air-mouse
chmod +x build.sh
./build.sh
```

---

## License

Released under the [MIT License](./LICENSE).
