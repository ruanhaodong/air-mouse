//go:build darwin

package main

/*
#cgo LDFLAGS: -framework CoreGraphics -framework ApplicationServices -framework CoreFoundation
#include <CoreGraphics/CoreGraphics.h>
#include <ApplicationServices/ApplicationServices.h>

static int macCheckAccessibility(int prompt) {
    if (!prompt) {
        return AXIsProcessTrusted() ? 1 : 0;
    }
    const void *keys[] = { kAXTrustedCheckOptionPrompt };
    const void *vals[] = { kCFBooleanTrue };
    CFDictionaryRef opts = CFDictionaryCreate(
        kCFAllocatorDefault, keys, vals, 1,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks
    );
    Boolean trusted = AXIsProcessTrustedWithOptions(opts);
    CFRelease(opts);
    return trusted ? 1 : 0;
}

static CGPoint macGetMousePos() {
    CGEventRef ev = CGEventCreate(NULL);
    CGPoint pt = CGEventGetLocation(ev);
    CFRelease(ev);
    return pt;
}

static void macMoveMouse(double dx, double dy, int leftHeld, int rightHeld) {
    CGPoint pt = macGetMousePos();
    double nx = pt.x + dx;
    double ny = pt.y + dy;
    if (nx < 0) nx = 0;
    if (ny < 0) ny = 0;

    CGEventType et = kCGEventMouseMoved;
    CGMouseButton btn = kCGMouseButtonLeft;
    if (leftHeld) {
        et = kCGEventLeftMouseDragged;
        btn = kCGMouseButtonLeft;
    } else if (rightHeld) {
        et = kCGEventRightMouseDragged;
        btn = kCGMouseButtonRight;
    }
    CGEventRef ev = CGEventCreateMouseEvent(NULL, et, CGPointMake(nx, ny), btn);
    CGEventPost(kCGHIDEventTap, ev);
    CFRelease(ev);
}

static void macMouseButton(int btnNum, int down) {
    CGPoint pt = macGetMousePos();
    CGEventType et;
    CGMouseButton btn;
    if (btnNum == 3) {
        et = down ? kCGEventRightMouseDown : kCGEventRightMouseUp;
        btn = kCGMouseButtonRight;
    } else if (btnNum == 2) {
        et = down ? kCGEventOtherMouseDown : kCGEventOtherMouseUp;
        btn = kCGMouseButtonCenter;
    } else {
        et = down ? kCGEventLeftMouseDown : kCGEventLeftMouseUp;
        btn = kCGMouseButtonLeft;
    }
    CGEventRef ev = CGEventCreateMouseEvent(NULL, et, pt, btn);
    CGEventPost(kCGHIDEventTap, ev);
    CFRelease(ev);
}

static void macScroll(int dy) {
    CGEventRef ev = CGEventCreateScrollWheelEvent(NULL, kCGScrollEventUnitLine, 1, dy);
    CGEventPost(kCGHIDEventTap, ev);
    CFRelease(ev);
}

static void macKeyTap(uint16_t keycode, int cmd, int ctrl, int alt, int shift) {
    CGEventFlags flags = 0;
    if (cmd) flags |= kCGEventFlagMaskCommand;
    if (ctrl) flags |= kCGEventFlagMaskControl;
    if (alt) flags |= kCGEventFlagMaskAlternate;
    if (shift) flags |= kCGEventFlagMaskShift;

    CGEventRef down = CGEventCreateKeyboardEvent(NULL, (CGKeyCode)keycode, true);
    CGEventRef up = CGEventCreateKeyboardEvent(NULL, (CGKeyCode)keycode, false);
    if (flags) {
        CGEventSetFlags(down, flags);
        CGEventSetFlags(up, flags);
    }
    CGEventPost(kCGHIDEventTap, down);
    CGEventPost(kCGHIDEventTap, up);
    CFRelease(down);
    CFRelease(up);
}

static void macTypeUTF16(const uint16_t *chars, int len) {
    if (len <= 0) return;
    CGEventRef down = CGEventCreateKeyboardEvent(NULL, 0, true);
    CGEventRef up = CGEventCreateKeyboardEvent(NULL, 0, false);
    CGEventKeyboardSetUnicodeString(down, (UniCharCount)len, (const UniChar *)chars);
    CGEventKeyboardSetUnicodeString(up, (UniCharCount)len, (const UniChar *)chars);
    CGEventPost(kCGHIDEventTap, down);
    CGEventPost(kCGHIDEventTap, up);
    CFRelease(down);
    CFRelease(up);
}
*/
import "C"
import (
	"log"
	"strings"
	"sync"
	"unicode/utf16"
)

type darwinDriver struct {
	mu        sync.Mutex
	leftHeld  bool
	rightHeld bool
}

func newInputDriver() (InputDriver, error) {
	if C.macCheckAccessibility(0) == 0 {
		log.Println("[macOS] 未检测到辅助功能权限，正在弹出系统授权引导...")
		log.Println("[macOS] 请在「系统设置 → 隐私与安全性 → 辅助功能」中允许本程序控制电脑")
		C.macCheckAccessibility(1)
	}
	return &darwinDriver{}, nil
}

func (d *darwinDriver) Info() string {
	return "macOS CoreGraphics (Native)"
}

func (d *darwinDriver) Close() {}

var macKeyMap = map[string]uint16{
	"a": 0x00, "s": 0x01, "d": 0x02, "f": 0x03, "h": 0x04, "g": 0x05, "z": 0x06,
	"x": 0x07, "c": 0x08, "v": 0x09, "b": 0x0B, "q": 0x0C, "w": 0x0D, "e": 0x0E,
	"r": 0x0F, "y": 0x10, "t": 0x11, "1": 0x12, "2": 0x13, "3": 0x14, "4": 0x15,
	"6": 0x16, "5": 0x17, "=": 0x18, "9": 0x19, "7": 0x1A, "-": 0x1B, "8": 0x1C,
	"0": 0x1D, "]": 0x1E, "o": 0x1F, "u": 0x20, "[": 0x21, "i": 0x22, "p": 0x23,
	"return": 0x24, "enter": 0x24, "l": 0x25, "j": 0x26, "'": 0x27, "k": 0x28,
	";": 0x29, "\\": 0x2A, ",": 0x2B, "/": 0x2C, "n": 0x2D, "m": 0x2E, ".": 0x2F,
	"tab": 0x30, "space": 0x31, "`": 0x32, "backspace": 0x33, "escape": 0x35, "esc": 0x35,
	"f1": 0x7A, "f2": 0x78, "f3": 0x63, "f4": 0x76, "f5": 0x60, "f6": 0x61,
	"f7": 0x62, "f8": 0x64, "f9": 0x65, "f10": 0x6D, "f11": 0x67, "f12": 0x6F,
	"delete": 0x75, "home": 0x73, "end": 0x77, "pageup": 0x74, "pagedown": 0x79,
	"left": 0x7B, "arrowleft": 0x7B, "right": 0x7C, "arrowright": 0x7C,
	"down": 0x7D, "arrowdown": 0x7D, "up": 0x7E, "arrowup": 0x7E,
}

func (d *darwinDriver) Handle(ev InputEvent) {
	d.mu.Lock()
	defer d.mu.Unlock()

	switch ev.Type {
	case "move":
		if ev.DX != 0 || ev.DY != 0 {
			lh, rh := 0, 0
			if d.leftHeld {
				lh = 1
			}
			if d.rightHeld {
				rh = 1
			}
			C.macMoveMouse(C.double(ev.DX), C.double(ev.DY), C.int(lh), C.int(rh))
		}
	case "click":
		C.macMouseButton(C.int(ev.Btn), 1)
		C.macMouseButton(C.int(ev.Btn), 0)
	case "btn":
		down := ev.Down != 0
		if ev.Btn == 1 || ev.Btn == 0 {
			d.leftHeld = down
		} else if ev.Btn == 3 {
			d.rightHeld = down
		}
		if down {
			C.macMouseButton(C.int(ev.Btn), 1)
		} else {
			C.macMouseButton(C.int(ev.Btn), 0)
		}
	case "scroll":
		if ev.DY != 0 {
			C.macScroll(C.int(ev.DY))
		}
	case "key":
		lk := strings.ToLower(ev.Key)
		kc, ok := macKeyMap[lk]
		if !ok {
			return
		}
		// Map phone Ctrl+C/V/R/A/Z/X to macOS Cmd automatically
		cmd, ctrl, alt, shift := 0, 0, 0, 0
		if ev.Ctrl {
			cmd = 1
		}
		if ev.Alt {
			alt = 1
		}
		if ev.Shift {
			shift = 1
		}
		C.macKeyTap(C.uint16_t(kc), C.int(cmd), C.int(ctrl), C.int(alt), C.int(shift))
	case "text":
		u16 := utf16.Encode([]rune(ev.Text))
		// Send in small chunks of 16 UTF-16 code units for macOS reliability
		for i := 0; i < len(u16); i += 16 {
			end := i + 16
			if end > len(u16) {
				end = len(u16)
			}
			chunk := u16[i:end]
			C.macTypeUTF16((*C.uint16_t)(&chunk[0]), C.int(len(chunk)))
		}
	}
}
