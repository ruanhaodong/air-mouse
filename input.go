package main

// InputEvent represents a remote mouse/keyboard command from the phone client.
type InputEvent struct {
	Type  string  `json:"t"`               // move, click, btn, scroll, key, text
	DX    float64 `json:"dx,omitempty"`    // relative mouse delta X
	DY    float64 `json:"dy,omitempty"`    // relative mouse delta Y
	Btn   int     `json:"b,omitempty"`     // 1=left, 2=middle, 3=right
	Down  int     `json:"d,omitempty"`     // 1=down, 0=up
	Key   string  `json:"k,omitempty"`     // key name
	Ctrl  bool    `json:"ctrl,omitempty"`  // Ctrl (mapped to Cmd on macOS for C/V/R/A/Z)
	Alt   bool    `json:"alt,omitempty"`
	Shift bool    `json:"shift,omitempty"`
	Text  string  `json:"s,omitempty"`     // arbitrary UTF-8 text (including Chinese)
}

// InputDriver is implemented per OS (Windows, macOS, Linux).
type InputDriver interface {
	Handle(ev InputEvent)
	Close()
	Info() string
}
