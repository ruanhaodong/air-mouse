package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type UploadedFile struct {
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	SavedPath  string `json:"savedPath"`
	UploadedAt string `json:"uploadedAt"`
}

type transferManager struct {
	mu       sync.Mutex
	inboxDir string
	recent   []UploadedFile
}

func resolveInboxDir(custom string) string {
	if strings.TrimSpace(custom) != "" {
		_ = os.MkdirAll(custom, 0755)
		return custom
	}
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		desktop := filepath.Join(home, "Desktop")
		if st, err := os.Stat(desktop); err == nil && st.IsDir() {
			dir := filepath.Join(desktop, "AirMouse-Inbox")
			if err := os.MkdirAll(dir, 0755); err == nil {
				return dir
			}
		}
		dir := filepath.Join(home, "AirMouse-Inbox")
		if err := os.MkdirAll(dir, 0755); err == nil {
			return dir
		}
	}
	dir := filepath.Join(".", "AirMouse-Inbox")
	_ = os.MkdirAll(dir, 0755)
	return dir
}

func newTransferManager(customDir string) *transferManager {
	return &transferManager{
		inboxDir: resolveInboxDir(customDir),
	}
}

func sanitizeFilename(raw string) string {
	base := filepath.Base(strings.ReplaceAll(raw, "\\", "/"))
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == ".." {
		base = fmt.Sprintf("photo_%s.jpg", time.Now().Format("20060102_150405"))
	}
	// Strip characters illegal on Windows/macOS/Linux
	replacer := strings.NewReplacer(
		"<", "_", ">", "_", ":", "_", "\"", "_",
		"/", "_", "\\", "_", "|", "_", "?", "_", "*", "_",
	)
	base = replacer.Replace(base)
	return base
}

func (tm *transferManager) uniquePath(name string) (string, string) {
	clean := sanitizeFilename(name)
	full := filepath.Join(tm.inboxDir, clean)
	if _, err := os.Stat(full); os.IsNotExist(err) {
		return clean, full
	}
	ext := filepath.Ext(clean)
	stem := strings.TrimSuffix(clean, ext)
	ts := time.Now().Format("150405")
	alt := fmt.Sprintf("%s_%s%s", stem, ts, ext)
	return alt, filepath.Join(tm.inboxDir, alt)
}

func (tm *transferManager) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Cap upload at 128 MB
	r.Body = http.MaxBytesReader(w, r.Body, 128<<20)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		http.Error(w, "failed to parse upload: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	autoOpen := r.URL.Query().Get("open") == "1" || r.FormValue("open") == "1"
	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		http.Error(w, "no file provided", http.StatusBadRequest)
		return
	}

	var saved []UploadedFile
	for _, fh := range files {
		src, err := fh.Open()
		if err != nil {
			http.Error(w, "open uploaded file failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		finalName, fullPath := tm.uniquePath(fh.Filename)
		dst, err := os.Create(fullPath)
		if err != nil {
			_ = src.Close()
			http.Error(w, "create target file failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
		n, copyErr := io.Copy(dst, src)
		_ = src.Close()
		_ = dst.Close()
		if copyErr != nil {
			http.Error(w, "write target file failed: "+copyErr.Error(), http.StatusInternalServerError)
			return
		}

		item := UploadedFile{
			Name:       finalName,
			Size:       n,
			SavedPath:  fullPath,
			UploadedAt: time.Now().Format("15:04:05"),
		}
		saved = append(saved, item)
		log.Printf("[phone-airmouse] received file: %s (%d bytes) -> %s", finalName, n, fullPath)
		if autoOpen {
			openBrowser(fullPath)
		}
	}

	tm.mu.Lock()
	tm.recent = append(saved, tm.recent...)
	if len(tm.recent) > 20 {
		tm.recent = tm.recent[:20]
	}
	tm.mu.Unlock()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":       true,
		"inboxDir": tm.inboxDir,
		"files":    saved,
	})
}

func (tm *transferManager) handleListFiles(w http.ResponseWriter, r *http.Request) {
	tm.mu.Lock()
	list := make([]UploadedFile, len(tm.recent))
	copy(list, tm.recent)
	tm.mu.Unlock()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":       true,
		"inboxDir": tm.inboxDir,
		"files":    list,
	})
}

func (tm *transferManager) handleOpenFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	clean := filepath.Base(body.Name)
	if clean == "" || clean == "." || clean == ".." {
		http.Error(w, "invalid filename", http.StatusBadRequest)
		return
	}
	fullPath := filepath.Join(tm.inboxDir, clean)
	if _, err := os.Stat(fullPath); err != nil {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}
	openBrowser(fullPath)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

func handleClipboard(driver InputDriver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		switch r.Method {
		case http.MethodGet:
			txt, err := getClipboardText()
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "text": txt})
		case http.MethodPost:
			var body struct {
				Text  string `json:"text"`
				Paste bool   `json:"paste"`
			}
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&body); err != nil {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			if err := setClipboardText(body.Text); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
				return
			}
			if body.Paste {
				time.Sleep(40 * time.Millisecond)
				driver.Handle(InputEvent{Type: "key", Key: "v", Ctrl: true})
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	}
}
