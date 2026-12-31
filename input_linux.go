//go:build linux

package main

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"os/exec"
	"sync"
)

// Embedded zero-dependency Python3 + libXtst bridge so Linux binaries cross-compile with CGO_ENABLED=0.
const linuxXTestBridgePy = `
import ctypes, json, os, sys, time
os.environ.setdefault("DISPLAY", ":0")
libX11 = ctypes.CDLL("libX11.so.6")
libXtst = ctypes.CDLL("libXtst.so.6")
libX11.XOpenDisplay.argtypes = [ctypes.c_char_p]
libX11.XOpenDisplay.restype = ctypes.c_void_p
libX11.XFlush.argtypes = [ctypes.c_void_p]
libX11.XStringToKeysym.argtypes = [ctypes.c_char_p]
libX11.XStringToKeysym.restype = ctypes.c_ulong
libX11.XKeysymToKeycode.argtypes = [ctypes.c_void_p, ctypes.c_ulong]
libX11.XKeysymToKeycode.restype = ctypes.c_uint
libXtst.XTestFakeRelativeMotionEvent.argtypes = [ctypes.c_void_p, ctypes.c_int, ctypes.c_int, ctypes.c_ulong]
libXtst.XTestFakeButtonEvent.argtypes = [ctypes.c_void_p, ctypes.c_uint, ctypes.c_int, ctypes.c_ulong]
libXtst.XTestFakeKeyEvent.argtypes = [ctypes.c_void_p, ctypes.c_uint, ctypes.c_int, ctypes.c_ulong]

dpy = None
for _ in range(15):
    dpy = libX11.XOpenDisplay(None)
    if dpy:
        break
    time.sleep(1)
if not dpy:
    sys.stderr.write("Failed to open X11 display\n")
    sys.exit(1)

gtk_clip = None
try:
    import gi
    gi.require_version("Gtk", "3.0")
    from gi.repository import Gtk, Gdk
    gtk_clip = Gtk.Clipboard.get(Gdk.SELECTION_CLIPBOARD)
except Exception:
    gtk_clip = None

SHIFT_CHARS = {'!':'exclam','@':'at','#':'numbersign','$':'dollar','%':'percent','^':'asciicircum','&':'ampersand','*':'asterisk','(':'parenleft',')':'parenright','_':'underscore','+':'plus','{':'braceleft','}':'braceright','|':'bar',':':'colon','"':'quotedbl','<':'less','>':'greater','?':'question','~':'asciitilde'}
PLAIN_CHARS = {' ':'space','\n':'Return','\t':'Tab','-':'minus','=':'equal','[':'bracketleft',']':'bracketright','\\':'backslash',';':'semicolon',"'":'apostrophe',',':'comma','.':'period','/':'slash',chr(96):'grave'}
SPECIAL = {'Escape':'Escape','Esc':'Escape','Backspace':'BackSpace','BackSpace':'BackSpace','Enter':'Return','Return':'Return','Tab':'Tab','Space':'space','ArrowUp':'Up','Up':'Up','ArrowDown':'Down','Down':'Down','ArrowLeft':'Left','Left':'Left','ArrowRight':'Right','Right':'Right','Delete':'Delete','Home':'Home','End':'End','PageUp':'Page_Up','PageDown':'Page_Down','F1':'F1','F2':'F2','F3':'F3','F4':'F4','F5':'F5','F6':'F6','F7':'F7','F8':'F8','F9':'F9','F10':'F10','F11':'F11','F12':'F12'}
SHIFT_CODE = libX11.XKeysymToKeycode(dpy, libX11.XStringToKeysym(b"Shift_L"))
CTRL_CODE = libX11.XKeysymToKeycode(dpy, libX11.XStringToKeysym(b"Control_L"))
ALT_CODE = libX11.XKeysymToKeycode(dpy, libX11.XStringToKeysym(b"Alt_L"))

def key_tap(name, shift=False, ctrl=False, alt=False):
    ks = libX11.XStringToKeysym(name.encode("ascii"))
    if not ks: return
    kc = libX11.XKeysymToKeycode(dpy, ks)
    if not kc: return
    if ctrl and CTRL_CODE: libXtst.XTestFakeKeyEvent(dpy, CTRL_CODE, 1, 0)
    if alt and ALT_CODE: libXtst.XTestFakeKeyEvent(dpy, ALT_CODE, 1, 0)
    if shift and SHIFT_CODE: libXtst.XTestFakeKeyEvent(dpy, SHIFT_CODE, 1, 0)
    libXtst.XTestFakeKeyEvent(dpy, kc, 1, 0)
    libXtst.XTestFakeKeyEvent(dpy, kc, 0, 0)
    if shift and SHIFT_CODE: libXtst.XTestFakeKeyEvent(dpy, SHIFT_CODE, 0, 0)
    if alt and ALT_CODE: libXtst.XTestFakeKeyEvent(dpy, ALT_CODE, 0, 0)
    if ctrl and CTRL_CODE: libXtst.XTestFakeKeyEvent(dpy, CTRL_CODE, 0, 0)
    libX11.XFlush(dpy)

def type_text(s):
    if not s: return
    if not all(ord(c) < 128 for c in s) and gtk_clip is not None:
        from gi.repository import Gtk
        gtk_clip.set_text(s, -1)
        gtk_clip.store()
        while Gtk.events_pending():
            Gtk.main_iteration_do(False)
        time.sleep(0.03)
        key_tap("v", ctrl=True)
        return
    for ch in s:
        if 'a' <= ch <= 'z' or '0' <= ch <= '9': key_tap(ch)
        elif 'A' <= ch <= 'Z': key_tap(ch.lower(), shift=True)
        elif ch in SHIFT_CHARS: key_tap(SHIFT_CHARS[ch], shift=True)
        elif ch in PLAIN_CHARS: key_tap(PLAIN_CHARS[ch])

for raw in sys.stdin:
    raw = raw.strip()
    if not raw: continue
    try:
        m = json.loads(raw)
        t = m.get("t")
        if t == "move":
            dx, dy = int(round(m.get("dx", 0))), int(round(m.get("dy", 0)))
            if dx or dy:
                libXtst.XTestFakeRelativeMotionEvent(dpy, dx, dy, 0)
                libX11.XFlush(dpy)
        elif t == "click":
            b = int(m.get("b", 1))
            libXtst.XTestFakeButtonEvent(dpy, b, 1, 0)
            libXtst.XTestFakeButtonEvent(dpy, b, 0, 0)
            libX11.XFlush(dpy)
        elif t == "btn":
            libXtst.XTestFakeButtonEvent(dpy, int(m.get("b", 1)), 1 if m.get("d") else 0, 0)
            libX11.XFlush(dpy)
        elif t == "scroll":
            dy = int(m.get("dy", 0))
            b = 4 if dy > 0 else 5
            for _ in range(min(abs(dy), 12)):
                libXtst.XTestFakeButtonEvent(dpy, b, 1, 0)
                libXtst.XTestFakeButtonEvent(dpy, b, 0, 0)
            libX11.XFlush(dpy)
        elif t == "key":
            k = str(m.get("k", ""))
            ks = SPECIAL.get(k, k if len(k) == 1 else "")
            if ks: key_tap(ks, shift=bool(m.get("shift")), ctrl=bool(m.get("ctrl")), alt=bool(m.get("alt")))
        elif t == "text":
            type_text(str(m.get("s", "")))
    except Exception:
        pass
`

type linuxDriver struct {
	mu    sync.Mutex
	cmd   *exec.Cmd
	stdin io.WriteCloser
}

func newInputDriver() (InputDriver, error) {
	cmd := exec.Command("python3", "-u", "-c", linuxXTestBridgePy)
	cmd.Env = os.Environ()
	if os.Getenv("DISPLAY") == "" {
		cmd.Env = append(cmd.Env, "DISPLAY=:0")
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &linuxDriver{cmd: cmd, stdin: stdin}, nil
}

func (d *linuxDriver) Info() string {
	return "Linux X11 libXtst (Embedded Bridge)"
}

func (d *linuxDriver) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stdin != nil {
		_ = d.stdin.Close()
	}
	if d.cmd != nil && d.cmd.Process != nil {
		_ = d.cmd.Process.Kill()
	}
}

func (d *linuxDriver) Handle(ev InputEvent) {
	b, err := json.Marshal(ev)
	if err != nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.stdin != nil {
		if _, err := d.stdin.Write(append(b, '\n')); err != nil {
			log.Printf("[linux-driver] write error: %v", err)
		}
	}
}
