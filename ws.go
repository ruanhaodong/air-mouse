package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// serveWebSocket upgrades an HTTP/HTTPS connection to RFC6455 WebSocket with zero external deps.
func serveWebSocket(w http.ResponseWriter, r *http.Request, onEvent func(InputEvent)) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		http.Error(w, "websocket upgrade required", http.StatusUpgradeRequired)
		return
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" {
		http.Error(w, "missing Sec-WebSocket-Key", http.StatusBadRequest)
		return
	}

	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "hijacking not supported", http.StatusInternalServerError)
		return
	}
	conn, rw, err := hj.Hijack()
	if err != nil {
		return
	}
	defer conn.Close()

	h := sha1.Sum([]byte(key + wsGUID))
	accept := base64.StdEncoding.EncodeToString(h[:])

	resp := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + accept + "\r\n\r\n"
	if _, err := rw.WriteString(resp); err != nil {
		return
	}
	if err := rw.Flush(); err != nil {
		return
	}

	// Send hello frame
	_ = writeWSFrame(rw, 0x1, []byte(`{"t":"hello","ok":true}`))

	for {
		opcode, payload, err := readWSFrame(rw.Reader)
		if err != nil {
			return
		}
		switch opcode {
		case 0x8: // close
			_ = writeWSFrame(rw, 0x8, nil)
			return
		case 0x9: // ping -> pong
			_ = writeWSFrame(rw, 0xA, payload)
		case 0x1: // text
			var ev InputEvent
			if err := json.Unmarshal(payload, &ev); err == nil && ev.Type != "" {
				onEvent(ev)
			}
		}
	}
}

func readWSFrame(r *bufio.Reader) (byte, []byte, error) {
	hdr := make([]byte, 2)
	if _, err := io.ReadFull(r, hdr); err != nil {
		return 0, nil, err
	}
	opcode := hdr[0] & 0x0f
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7f)

	if length == 126 {
		ext := make([]byte, 2)
		if _, err := io.ReadFull(r, ext); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext))
	} else if length == 127 {
		ext := make([]byte, 8)
		if _, err := io.ReadFull(r, ext); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext)
	}

	// Cap single message size at 256 KB
	if length > 256*1024 {
		return 0, nil, io.ErrShortBuffer
	}

	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(r, mask[:]); err != nil {
			return 0, nil, err
		}
	}

	payload := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(r, payload); err != nil {
			return 0, nil, err
		}
		if masked {
			for i := range payload {
				payload[i] ^= mask[i&3]
			}
		}
	}
	return opcode, payload, nil
}

func writeWSFrame(rw *bufio.ReadWriter, opcode byte, payload []byte) error {
	var hdr []byte
	n := len(payload)
	if n < 126 {
		hdr = []byte{0x80 | opcode, byte(n)}
	} else if n < 65536 {
		hdr = make([]byte, 4)
		hdr[0] = 0x80 | opcode
		hdr[1] = 126
		binary.BigEndian.PutUint16(hdr[2:4], uint16(n))
	} else {
		hdr = make([]byte, 10)
		hdr[0] = 0x80 | opcode
		hdr[1] = 127
		binary.BigEndian.PutUint64(hdr[2:10], uint64(n))
	}
	if _, err := rw.Write(hdr); err != nil {
		return err
	}
	if n > 0 {
		if _, err := rw.Write(payload); err != nil {
			return err
		}
	}
	return rw.Flush()
}
