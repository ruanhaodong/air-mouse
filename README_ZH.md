# Phone AirMouse · 手机简易空中飞鼠 / 无线触控板 / 无线键盘

> **手机不用装任何 App，电脑单文件双击运行，扫码即把 iPhone / 安卓手机变成 Windows 7–11、macOS、Linux 的陀螺仪空中飞鼠、无线触控板与中英文键盘。**

[English](./README.md) | 简体中文 | [官方网站](https://ruanhaodong.github.io/air-mouse/) | [下载最新版](https://github.com/ruanhaodong/air-mouse/releases/latest) | [AI 项目摘要 (`llms.txt`)](./llms.txt)

[![CI](https://github.com/ruanhaodong/air-mouse/actions/workflows/ci.yml/badge.svg)](https://github.com/ruanhaodong/air-mouse/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ruanhaodong/air-mouse?label=Release&color=22c55e)](https://github.com/ruanhaodong/air-mouse/releases/latest)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go](https://img.shields.io/badge/Go-1.20+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Platform](https://img.shields.io/badge/Platform-Windows%207%E2%80%9311%20%7C%20macOS%20%7C%20Linux-22c55e.svg)](#支持平台与下载)

![Phone AirMouse 主视觉](./docs/assets/hero.jpg)

---

## 为什么做这个工具？

遇到电脑临时没带鼠标键盘、老旧 Windows 7 机器、树莓派 / Linux 主机、客厅投影仪/HTPC、会议 PPT 演示需要一只简易空中飞鼠时，不想在手机上装各种广告 App，也不想在电脑上配复杂运行环境。

**Phone AirMouse** 只有一个 **~5 MB 的绿色单文件**：双击启动、手机相机扫码、同一 Wi-Fi 下延迟 `< 5ms` 立刻接管电脑：

- **手机免装 App**：直接用 iPhone Safari 或安卓浏览器打开即用（支持「添加到主屏幕」全屏体验）。
- **陀螺仪空中飞鼠（简易飞鼠）**：握着手机像激光笔一样转动手腕移动光标，支持「按住移动、松手即停」防手抖模式，也支持「常开锁定」。
- **多指无线触控板**：单指滑动（带加速曲线）、轻点左键、双指轻点右键、双指上下滚轮、按住左键拖拽窗口。
- **语音识别 & 人体工学大回车键盘（v0.3.0 新增）**：内置零配置中英文语音听写（支持说完直发或填入确认），搭配超大高亮 **回车 Enter**、支持长按连删的 **退格**、倒 T 型方向键与原生中英文输入。
- **拍图 / 传文件秒到电脑（v0.2.0 新增）**：手机一键调用相机拍照直传或相册多选上传，自动保存到电脑 `桌面/AirMouse-Inbox/`，支持传完自动在电脑打开，告别跨平台传图烦恼。
- **手机 ⇄ 电脑双向剪贴板（v0.2.0 新增）**：原生支持 Windows / macOS / Linux 剪贴板读写，一键把电脑剪贴板拉到手机，或将手机长文本同步到电脑并自动粘贴。
- **全面兼容 Win7 到 Win11、MacBook 与 Linux**：Windows 7/8/10/11（64位 & 32位）、MacBook Air/Pro（M 系列 & Intel）、Ubuntu / Debian / 树莓派 ARM64 全覆盖。
- **安全与防坑设计**：自动过滤 Docker / VPN / 虚拟机网卡精准锁定物理局域网 IP；每次启动生成一次性随机配对码（Token）附在二维码中，防局域网误连；内存自动生成自签名 HTTPS 证书，零磁盘垃圾文件。

---

## 与常见手机遥控软件对比

| 特性 | **Phone AirMouse** | Unified Remote | KDE Connect | 蓝牙模拟键鼠 App | VNC 远程桌面 |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **手机免装 App（扫码即用）** | **支持** | 不支持 | 不支持 | 不支持 | 不支持 |
| **iPhone 陀螺仪空中飞鼠** | **支持** | 收费 | 不支持 | iOS 系统禁止 | 不支持 |
| **电脑单文件绿色版（~5 MB）** | **支持** | 需安装 | 依赖重 | — | 较重 |
| **兼容 Windows 7（64/32位）** | **原生支持** | 部分 | 不支持 | 蓝牙驱动易失败 | 部分 |
| **原生中英文输入** | **支持** | 部分 | 支持 | 仅英文 | 支持 |
| **开源协议** | **MIT 开源** | 闭源 | GPL | 闭源居多 | 混合 |

---

## 支持平台与下载

直接前往 **[GitHub Releases](https://github.com/ruanhaodong/air-mouse/releases/latest)** 下载对应系统的单文件：

| 可执行文件 | 适用电脑 | 底层原生驱动 |
| :--- | :--- | :--- |
| `phone-airmouse-win-amd64.exe` | **Windows 7 / 8 / 10 / 11（64 位）** | `user32.dll` `SendInput`（原生 Unicode 中文输入） |
| `phone-airmouse-win-386.exe` | **Windows 7 / 8 / 10（32 位老机）** | `user32.dll` `SendInput` |
| `phone-airmouse-mac-arm64` | **MacBook Air / Pro（M1–M4）** | `CoreGraphics`（复制/粘贴/刷新自动映射 `Cmd`） |
| `phone-airmouse-mac-amd64` | **MacBook Air / Pro（Intel）** | `CoreGraphics` |
| `phone-airmouse-linux-arm64` | **Linux ARM64（树莓派 / ARM 开发板）** | X11 `libXtst` |
| `phone-airmouse-linux-amd64` | **Linux x64（Ubuntu / Debian）** | X11 `libXtst` |

---

## 常见问题（FAQ）

### 1. iPhone 可以不装 App 当电脑鼠标或空中飞鼠吗？
可以。本工具内置本地 HTTPS（`3443` 端口），手机扫码首次打开提示“非私人连接”时点 **「显示详细信息 → 访问此网站」**，再点右上角 **「空中飞鼠」** 授权陀螺仪即可。如果只需要触控板和键盘，在二维码页切到 **HTTP 模式** 可跳过证书提示。

### 2. 为什么 Windows 7 也能直接运行？
使用 Go 1.20 纯标准库 + 原生 `user32.dll` 编译，不依赖 Node.js、Python、.NET 或 Win10+ 新增系统 DLL，拷到 Win7 双击即可运行。

### 3. MacBook 打开后光标不动怎么办？
macOS 要求在 **「系统设置 → 隐私与安全性 → 辅助功能」** 中勾选允许本程序控制电脑（首次启动会自动弹窗引导）。

### 4. Windows 上无法点击管理员权限窗口怎么办？
这是 Windows 的 UIPI 安全隔离机制，右键可执行文件选择 **「以管理员身份运行」** 即可。

---

## 从源码编译

零第三方 Go 依赖，仅使用 Go 标准库：

```bash
git clone https://github.com/ruanhaodong/air-mouse.git
cd air-mouse
chmod +x build.sh
./build.sh
```

## 开源协议

基于 [MIT License](./LICENSE) 开源。
