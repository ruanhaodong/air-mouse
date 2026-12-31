//go:build windows

package main

import (
	"math"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	modUser32     = syscall.NewLazyDLL("user32.dll")
	procSendInput = modUser32.NewProc("SendInput")
)

const (
	inputMouse    = 0
	inputKeyboard = 1

	mouseEventfMove      = 0x0001
	mouseEventfLeftDown  = 0x0002
	mouseEventfLeftUp    = 0x0004
	mouseEventfRightDown = 0x0008
	mouseEventfRightUp   = 0x0010
	mouseEventfMidDown   = 0x0020
	mouseEventfMidUp     = 0x0040
	mouseEventfWheel     = 0x0800

	keyEventfKeyUp   = 0x0002
	keyEventfUnicode = 0x0004

	wheelDelta = 120
)

type mouseInput struct {
	dx          int32
	dy          int32
	mouseData   uint32
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

type keybdInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

// Match Windows INPUT union size on both amd64 (40 bytes) and 386 (28 bytes).
type winMouseInput struct {
	typ uint32
	mi  mouseInput
}

type winKeybdInput struct {
	typ uint32
	ki  keybdInput
	pad [8]byte // ensures union size >= sizeof(mouseInput)
}

type windowsDriver struct{}

func newInputDriver() (InputDriver, error) {
	if err := modUser32.Load(); err != nil {
		return nil, err
	}
	return &windowsDriver{}, nil
}

func (d *windowsDriver) Info() string {
	return "Windows SendInput (Win7~Win11 Native)"
}

func (d *windowsDriver) Close() {}

func sendMouse(mi mouseInput) {
	in := winMouseInput{typ: inputMouse, mi: mi}
	_, _, _ = procSendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in))
}

func sendKey(ki keybdInput) {
	// Ensure exact sizeof(INPUT) matches winMouseInput
	var in winMouseInput
	in.typ = inputKeyboard
	*(*keybdInput)(unsafe.Pointer(&in.mi)) = ki
	_, _, _ = procSendInput.Call(1, uintptr(unsafe.Pointer(&in)), unsafe.Sizeof(in))
}

var winVKMap = map[string]uint16{
	"escape": 0x1B, "esc": 0x1B,
	"backspace": 0x08, "tab": 0x09,
	"enter": 0x0D, "return": 0x0D,
	"space": 0x20, "delete": 0x2E,
	"home": 0x24, "end": 0x23,
	"pageup": 0x21, "pagedown": 0x22,
	"up": 0x26, "arrowup": 0x26,
	"down": 0x28, "arrowdown": 0x28,
	"left": 0x25, "arrowleft": 0x25,
	"right": 0x27, "arrowright": 0x27,
	"f1": 0x70, "f2": 0x71, "f3": 0x72, "f4": 0x73,
	"f5": 0x74, "f6": 0x75, "f7": 0x76, "f8": 0x77,
	"f9": 0x78, "f10": 0x79, "f11": 0x7A, "f12": 0x7B,
}

func lookupWinVK(k string) uint16 {
	lk := strings.ToLower(k)
	if vk, ok := winVKMap[lk]; ok {
		return vk
	}
	if len(lk) == 1 {
		c := lk[0]
		if c >= 'a' && c <= 'z' {
			return uint16('A' + (c - 'a'))
		}
		if c >= '0' && c <= '9' {
			return uint16(c)
		}
	}
	return 0
}

func (d *windowsDriver) Handle(ev InputEvent) {
	switch ev.Type {
	case "move":
		dx := int32(math.Round(ev.DX))
		dy := int32(math.Round(ev.DY))
		if dx != 0 || dy != 0 {
			sendMouse(mouseInput{dx: dx, dy: dy, dwFlags: mouseEventfMove})
		}
	case "click":
		d.mouseBtn(ev.Btn, true)
		d.mouseBtn(ev.Btn, false)
	case "btn":
		d.mouseBtn(ev.Btn, ev.Down != 0)
	case "scroll":
		dy := int32(math.Round(ev.DY))
		if dy != 0 {
			sendMouse(mouseInput{
				mouseData: uint32(dy * wheelDelta),
				dwFlags:   mouseEventfWheel,
			})
		}
	case "key":
		vk := lookupWinVK(ev.Key)
		if vk == 0 {
			return
		}
		if ev.Ctrl {
			sendKey(keybdInput{wVk: 0x11}) // VK_CONTROL
		}
		if ev.Alt {
			sendKey(keybdInput{wVk: 0x12}) // VK_MENU
		}
		if ev.Shift {
			sendKey(keybdInput{wVk: 0x10}) // VK_SHIFT
		}
		sendKey(keybdInput{wVk: vk})
		sendKey(keybdInput{wVk: vk, dwFlags: keyEventfKeyUp})
		if ev.Shift {
			sendKey(keybdInput{wVk: 0x10, dwFlags: keyEventfKeyUp})
		}
		if ev.Alt {
			sendKey(keybdInput{wVk: 0x12, dwFlags: keyEventfKeyUp})
		}
		if ev.Ctrl {
			sendKey(keybdInput{wVk: 0x11, dwFlags: keyEventfKeyUp})
		}
	case "text":
		// Native Unicode input works for Chinese, English, symbols on Win7~Win11 without touching clipboard
		for _, u := range utf16.Encode([]rune(ev.Text)) {
			sendKey(keybdInput{wScan: u, dwFlags: keyEventfUnicode})
			sendKey(keybdInput{wScan: u, dwFlags: keyEventfUnicode | keyEventfKeyUp})
		}
	}
}

func (d *windowsDriver) mouseBtn(btn int, down bool) {
	var flag uint32
	switch btn {
	case 3:
		if down {
			flag = mouseEventfRightDown
		} else {
			flag = mouseEventfRightUp
		}
	case 2:
		if down {
			flag = mouseEventfMidDown
		} else {
			flag = mouseEventfMidUp
		}
	default:
		if down {
			flag = mouseEventfLeftDown
		} else {
			flag = mouseEventfLeftUp
		}
	}
	sendMouse(mouseInput{dwFlags: flag})
}
