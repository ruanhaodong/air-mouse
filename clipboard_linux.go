//go:build linux

package main

import (
	"bytes"
	"os"
	"os/exec"
)

func linuxDisplayEnv() []string {
	env := os.Environ()
	if os.Getenv("DISPLAY") == "" {
		env = append(env, "DISPLAY=:0")
	}
	return env
}

func getClipboardText() (string, error) {
	if _, err := exec.LookPath("xclip"); err == nil {
		cmd := exec.Command("xclip", "-selection", "clipboard", "-o")
		cmd.Env = linuxDisplayEnv()
		out, err := cmd.Output()
		if err == nil {
			return string(out), nil
		}
	}
	if _, err := exec.LookPath("xsel"); err == nil {
		cmd := exec.Command("xsel", "--clipboard", "--output")
		cmd.Env = linuxDisplayEnv()
		out, err := cmd.Output()
		if err == nil {
			return string(out), nil
		}
	}
	cmd := exec.Command("python3", "-c", `
import gi, sys
gi.require_version("Gtk", "3.0")
from gi.repository import Gtk, Gdk
clip = Gtk.Clipboard.get(Gdk.SELECTION_CLIPBOARD)
txt = clip.wait_for_text() or ""
sys.stdout.write(txt)
`)
	cmd.Env = linuxDisplayEnv()
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func setClipboardText(text string) error {
	if _, err := exec.LookPath("xclip"); err == nil {
		cmd := exec.Command("xclip", "-selection", "clipboard", "-i")
		cmd.Env = linuxDisplayEnv()
		cmd.Stdin = bytes.NewBufferString(text)
		if err := cmd.Run(); err == nil {
			return nil
		}
	}
	if _, err := exec.LookPath("xsel"); err == nil {
		cmd := exec.Command("xsel", "--clipboard", "--input")
		cmd.Env = linuxDisplayEnv()
		cmd.Stdin = bytes.NewBufferString(text)
		if err := cmd.Run(); err == nil {
			return nil
		}
	}
	cmd := exec.Command("python3", "-c", `
import gi, sys
gi.require_version("Gtk", "3.0")
from gi.repository import Gtk, Gdk
text = sys.stdin.read()
clip = Gtk.Clipboard.get(Gdk.SELECTION_CLIPBOARD)
clip.set_text(text, -1)
clip.store()
while Gtk.events_pending():
    Gtk.main_iteration_do(False)
`)
	cmd.Env = linuxDisplayEnv()
	cmd.Stdin = bytes.NewBufferString(text)
	return cmd.Run()
}
