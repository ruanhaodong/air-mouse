# Phone AirMouse

**Turn any smartphone (iPhone / Android) into a zero-install wireless touchpad, gyroscope air mouse, and full Unicode keyboard for Windows 7–11, macOS, and Linux.**

English | [简体中文](./README_ZH.md)

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go](https://img.shields.io/badge/Go-1.20+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Windows%207%E2%80%9311%20%7C%20macOS%20%7C%20Linux-22c55e.svg)](#supported-platforms)
[![Zero Dependencies](https://img.shields.io/badge/Dependencies-Zero-orange.svg)](#architecture)

---

## Why Phone AirMouse?

Ever needed a mouse or keyboard for a headless PC, HTPC, presentation laptop, industrial PC, or Raspberry Pi—without carrying extra hardware or installing sketchy mobile apps?

**Phone AirMouse** runs as a **single ~5 MB standalone binary** on your computer. Double-click it, scan the QR code with your phone camera, and instantly control your computer over LAN with sub-5ms latency:

- **No Mobile App Required** — Works directly in iPhone Safari & Android Chrome (supports *Add to Home Screen* PWA mode).
- **No Runtime Required on Target PC** — Single self-contained executable; no Go, Node.js, Python, or OpenSSL needed on Windows/macOS.
- **Gyroscope Air Mouse (Spatial Pointer)** — Wave your phone in the air like a laser presenter; hold-to-move design eliminates hand tremor.
- **Multi-Touch Trackpad** — Single-finger glide with acceleration, tap-to-click, two-finger right-click, two-finger scroll, and hold-to-drag.
- **Native Unicode / CJK Keyboard** — Type English, Chinese, Japanese, or emojis using your phone's native IME, plus quick shortcut keys (`Esc`, `Tab`, `Arrows`, `F11`, `Copy/Paste`, `Refresh`).
- **Windows 7+ Compatible** — Built with Go 1.20 to run smoothly even on legacy Windows 7 / 8 machines as well as Windows 10 / 11, Apple Silicon / Intel Macs, and Linux (x64 / ARM64).
- **Offline QR Code & One-Time Pairing Token** — Automatically filters out VPN/Docker/VM virtual adapters, generates an in-memory self-signed TLS certificate for iOS gyroscope permission, and protects every session with a random pairing token.

---

## Supported Platforms

| Binary | Operating System | Native Input Backend |
| :--- | :--- | :--- |
| `phone-airmouse-win-amd64.exe` | **Windows 7 / 8 / 10 / 11 (64-bit)** | Win32 `user32.dll` `SendInput` (native Unicode) |
| `phone-airmouse-win-386.exe` | **Windows 7 / 8 / 10 (32-bit)** | Win32 `user32.dll` `SendInput` |
| `phone-airmouse-mac-arm64` | **macOS Apple Silicon (M1–M4)** | Native `CoreGraphics` (auto-maps `Cmd` shortcuts) |
| `phone-airmouse-mac-amd64` | **macOS Intel** | Native `CoreGraphics` |
| `phone-airmouse-linux-arm64` | **Linux ARM64 (Raspberry Pi / SBC)** | X11 `libXtst` |
| `phone-airmouse-linux-amd64` | **Linux x64 (Ubuntu / Debian)** | X11 `libXtst` |

---

## Quick Start

1. **Run on your computer**: Double-click the binary for your OS (or run it from a terminal).
   - It starts HTTP (`3001`) + HTTPS (`3443`) servers and automatically opens the QR pairing page (`http://127.0.0.1:3001/qr`) in your browser.
2. **Scan with your phone**: Make sure your phone and computer are on the same Wi-Fi/LAN, then scan the QR code with your phone camera.
3. **Start controlling**:
   - **Touchpad**: 1-finger move / tap (left click), 2-finger tap (right click), 2-finger vertical slide (scroll).
   - **Air Mouse**: Tap **Air Mouse** in the top-right corner, grant gyroscope permission, then hold the pad area and tilt/pan your wrist to move the cursor.

### First-Time OS Notes

- **Windows**: Allow access if Windows Defender Firewall prompts. To control elevated (Administrator) windows, right-click and choose *Run as administrator*.
- **macOS**: On first launch, macOS will prompt for Accessibility permission (`System Settings → Privacy & Security → Accessibility`). Enable the binary and restart if needed.
- **iPhone Safari (HTTPS Air Mouse)**: iOS requires HTTPS for gyroscope (`DeviceMotionEvent`). On the first visit to the self-signed LAN URL (`https://<LAN-IP>:3443`), tap **Show Details → Visit this website**. If you only need the touchpad & keyboard, switch the QR page to **HTTP mode** to skip the certificate prompt.

---

## CLI Flags

```bash
./phone-airmouse -port 3001 -https-port 3443 -no-open -no-token
```

| Flag | Default | Description |
| :--- | :--- | :--- |
| `-port` | `3001` | HTTP server & local QR page port |
| `-https-port` | `3443` | HTTPS server port (required for iOS gyroscope) |
| `-no-open` | `false` | Do not auto-open the QR page in local browser |
| `-no-token` | `false` | Disable one-time URL pairing token check |

---

## Build from Source

Zero third-party Go dependencies—only the Go standard library is used.

```bash
# Requires Go 1.20+ (use Go 1.20.x if you need Windows 7 compatibility)
chmod +x build.sh
./build.sh
```

Compiled binaries are placed in `dist/`.

---

## Architecture

- `main.go` — Embedded web server (`embed.FS`), physical LAN interface detection, one-time pairing token, browser auto-launch.
- `ws.go` — Minimal zero-dependency RFC 6455 WebSocket server over HTTP & HTTPS.
- `tls.go` — In-memory ECDSA P-256 self-signed TLS certificate generator (zero OpenSSL / zero disk writes).
- `input_windows.go` — Pure Go Win32 `SendInput` driver (zero CGO, cross-compiles cleanly from macOS/Linux).
- `input_darwin.go` — macOS `CoreGraphics` + `ApplicationServices` native driver with Accessibility check.
- `input_linux.go` — Zero-CGO Linux X11 `libXtst` driver.
- `web/` — Responsive mobile touchpad + gyroscope Air Mouse UI (`index.html`) and offline SVG QR pairing page (`qr.html`, `qrcode.js`).

---

## License

Released under the [MIT License](./LICENSE).
