# Phone AirMouse · 手机无线触控板 / 空中飞鼠 / 无线键盘

**无需安装任何手机 App，单文件双击运行，扫码即可将 iPhone / Android 手机变成 Windows 7–11、macOS、Linux 电脑的无线触控板、陀螺仪空中飞鼠与中英文键盘。**

[English](./README.md) | 简体中文

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go](https://img.shields.io/badge/Go-1.20+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Windows%207%E2%80%9311%20%7C%20macOS%20%7C%20Linux-22c55e.svg)](#支持平台)

---

## 核心特性

- **手机零安装**：直接在 iPhone Safari / 安卓浏览器打开即用，支持「添加到主屏幕」全屏运行。
- **电脑单文件绿色版（~5 MB）**：网页、离线二维码库、自签名 HTTPS 证书全部打包进一个可执行文件；Windows / macOS 目标电脑无需安装 Go、Node.js、Python 或 OpenSSL。
- **陀螺仪空中飞鼠（Air Mouse）**：握持手机像激光笔一样转动手腕即可控制光标，默认“按住移动、松手即停”防手抖设计，也支持常开锁定。
- **笔记本级无线触控板**：单指平滑移动（带速度曲线）、轻点左键、双指轻点右键、双指上下滚轮、按住左键拖拽窗口。
- **原生中英文无线键盘**：直接调用手机自带输入法发送中文、英文与符号，附带常用快捷键（`Esc`、`Tab`、方向键、`F11`、复制/粘贴、刷新）。
- **全面兼容老系统与新设备**：支持 **Windows 7 / 8 / 10 / 11（64位 & 32位）**、**MacBook Air / Pro（Apple Silicon & Intel）** 以及 **Linux（Ubuntu / Debian / 树莓派 / ARM64 开发板）**。
- **智能防坑与安全配对**：自动过滤 Docker / VPN / 虚拟机网卡并选中物理局域网 IP；每次启动生成随机 8 位安全配对码（Token）附在二维码中，防止局域网他人误连。

---

## 支持平台

| 可执行文件 | 适用系统 | 底层原生驱动 |
| :--- | :--- | :--- |
| `phone-airmouse-win-amd64.exe` | **Windows 7 / 8 / 10 / 11（64 位）** | `user32.dll` `SendInput`（原生 Unicode 中文输入） |
| `phone-airmouse-win-386.exe` | **Windows 7 / 8 / 10（32 位）** | `user32.dll` `SendInput` |
| `phone-airmouse-mac-arm64` | **macOS（M1 / M2 / M3 / M4）** | `CoreGraphics`（自动将复制/粘贴/刷新映射为 `Cmd`） |
| `phone-airmouse-mac-amd64` | **macOS（Intel）** | `CoreGraphics` |
| `phone-airmouse-linux-arm64` | **Linux ARM64（树莓派 / ARM 开发板）** | X11 `libXtst` |
| `phone-airmouse-linux-amd64` | **Linux x64（Ubuntu / Debian）** | X11 `libXtst` |

---

## 快速使用

1. **在电脑上运行**：双击对应系统的可执行文件，程序会自动在浏览器打开二维码页（`http://127.0.0.1:3001/qr`）。
2. **手机扫码连接**：确保手机与电脑处于同一 Wi-Fi / 局域网，用手机相机扫描屏幕上的二维码即可。
3. **各平台首次使用说明**：
   - **Windows**：若弹出 Windows 防火墙提示请点击允许；如需控制以管理员权限运行的窗口，请右键「以管理员身份运行」。
   - **macOS**：首次运行会自动弹出「辅助功能」权限引导，请在 `系统设置 → 隐私与安全性 → 辅助功能` 中勾选允许。
   - **iPhone 空中飞鼠**：iOS 规定仅 HTTPS 下允许访问陀螺仪。首次打开 `https://<IP>:3443` 提示“非私人连接”时，点「显示详细信息 → 访问此网站」即可开启飞鼠；若仅用触控板与键盘，可在二维码页切换到 **HTTP 模式** 免证书确认。

---

## 启动参数

```bash
./phone-airmouse -port 3001 -https-port 3443 -no-open -no-token
```

- `-port`：HTTP 端口（默认 `3001`）
- `-https-port`：HTTPS 端口（默认 `3443`，用于 iOS 陀螺仪空中飞鼠）
- `-no-open`：启动时不自动打开本机浏览器
- `-no-token`：关闭一次性配对码校验

---

## 从源码编译

项目**零第三方 Go 依赖**，仅依赖 Go 标准库：

```bash
# 如需兼容 Windows 7，请使用 Go 1.20.x 编译
chmod +x build.sh
./build.sh
```

编译产物会输出到 `dist/` 目录。

---

## 开源协议

本项目基于 [MIT License](./LICENSE) 开源。
