package main

import (
	"crypto/rand"
	"crypto/tls"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sort"
	"strings"
	"syscall"
	"time"
)

//go:embed web/index.html web/qr.html web/qrcode.js
var webFS embed.FS

type LanEntry struct {
	Iface    string `json:"iface"`
	IP       string `json:"ip"`
	HttpURL  string `json:"httpUrl"`
	HttpsURL string `json:"httpsUrl"`
}

func generateToken() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "airmouse"
	}
	return hex.EncodeToString(b)
}

func isVirtualIface(name string) bool {
	lower := strings.ToLower(name)
	skipPrefixes := []string{
		"lo", "utun", "awdl", "llw", "bridge", "docker", "veth", "br-",
		"virbr", "vmnet", "vbox", "vethernet", "tailscale", "zt", "wg",
		"tun", "tap", "anpi", "ap1", "gif", "stf", "vmenet",
	}
	for _, p := range skipPrefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	if strings.Contains(lower, "virtual") || strings.Contains(lower, "vmware") ||
		strings.Contains(lower, "hyper-v") || strings.Contains(lower, "loopback") ||
		strings.Contains(lower, "wsl") {
		return true
	}
	return false
}

func isPrivateIPv4(ip net.IP) bool {
	ip4 := ip.To4()
	if ip4 == nil {
		return false
	}
	if ip4[0] == 10 {
		return true
	}
	if ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31 {
		return true
	}
	if ip4[0] == 192 && ip4[1] == 168 {
		return true
	}
	return false
}

func getLanEntries(httpPort, httpsPort int, token string) ([]LanEntry, []net.IP) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, nil
	}
	q := ""
	if token != "" {
		q = "?t=" + token
	}
	var entries []LanEntry
	var ips []net.IP

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if isVirtualIface(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			ip4 := ip.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			if !isPrivateIPv4(ip4) {
				continue
			}
			ips = append(ips, ip4)
			entries = append(entries, LanEntry{
				Iface:    iface.Name,
				IP:       ip4.String(),
				HttpURL:  fmt.Sprintf("http://%s:%d/%s", ip4.String(), httpPort, q),
				HttpsURL: fmt.Sprintf("https://%s:%d/%s", ip4.String(), httpsPort, q),
			})
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		score := func(name string) int {
			l := strings.ToLower(name)
			switch {
			case l == "en0" || strings.HasPrefix(l, "wlan") || strings.Contains(l, "wi-fi") || strings.Contains(l, "wireless"):
				return 0
			case strings.HasPrefix(l, "eth") || strings.HasPrefix(l, "en") || strings.Contains(l, "ethernet") || strings.Contains(l, "本地连接") || strings.Contains(l, "以太网"):
				return 1
			default:
				return 2
			}
		}
		return score(entries[i].Iface) < score(entries[j].Iface)
	})
	return entries, ips
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func main() {
	httpPort := flag.Int("port", 3001, "HTTP listen port")
	httpsPort := flag.Int("https-port", 3443, "HTTPS listen port (for iOS Air Mouse gyroscope)")
	inboxDir := flag.String("inbox", "", "Directory to save uploaded photos/files (default: Desktop/AirMouse-Inbox)")
	noOpen := flag.Bool("no-open", false, "Do not auto-open QR page in local browser")
	noToken := flag.Bool("no-token", false, "Disable pairing token check")
	flag.Parse()

	token := ""
	if !*noToken {
		token = generateToken()
	}

	tm := newTransferManager(*inboxDir)

	driver, err := newInputDriver()
	if err != nil {
		log.Fatalf("[phone-airmouse] failed to initialize input driver: %v", err)
	}
	defer driver.Close()

	entries, ips := getLanEntries(*httpPort, *httpsPort, token)
	cert, tlsErr := generateSelfSignedCert(ips)
	httpsEnabled := tlsErr == nil
	if tlsErr != nil {
		log.Printf("[phone-airmouse] warning: TLS cert generation failed (%v), HTTP only", tlsErr)
	}

	hostname, _ := os.Hostname()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok":           true,
			"os":           runtime.GOOS,
			"arch":         runtime.GOARCH,
			"driver":       driver.Info(),
			"httpsEnabled": httpsEnabled,
			"httpPort":     *httpPort,
			"httpsPort":    *httpsPort,
		})
	})

	mux.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		curEntries, _ := getLanEntries(*httpPort, *httpsPort, token)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"hostname":     hostname,
			"os":           runtime.GOOS,
			"driver":       driver.Info(),
			"httpPort":     *httpPort,
			"httpsPort":    *httpsPort,
			"httpsEnabled": httpsEnabled,
			"token":        token,
			"urls":         curEntries,
		})
	})

	mux.HandleFunc("/qrcode.js", func(w http.ResponseWriter, r *http.Request) {
		data, err := webFS.ReadFile("web/qrcode.js")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(data)
	})

	mux.HandleFunc("/qr", func(w http.ResponseWriter, r *http.Request) {
		data, _ := webFS.ReadFile("web/qr.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(data)
	})

	checkToken := func(r *http.Request) bool {
		if token == "" {
			return true
		}
		return r.URL.Query().Get("t") == token || r.Header.Get("X-AirMouse-Token") == token
	}

	mux.HandleFunc("/api/clipboard", func(w http.ResponseWriter, r *http.Request) {
		if !checkToken(r) {
			http.Error(w, "invalid pairing token", http.StatusForbidden)
			return
		}
		handleClipboard(driver)(w, r)
	})

	mux.HandleFunc("/api/upload", func(w http.ResponseWriter, r *http.Request) {
		if !checkToken(r) {
			http.Error(w, "invalid pairing token", http.StatusForbidden)
			return
		}
		tm.handleUpload(w, r)
	})

	mux.HandleFunc("/api/files", func(w http.ResponseWriter, r *http.Request) {
		if !checkToken(r) {
			http.Error(w, "invalid pairing token", http.StatusForbidden)
			return
		}
		tm.handleListFiles(w, r)
	})

	mux.HandleFunc("/api/open-file", func(w http.ResponseWriter, r *http.Request) {
		if !checkToken(r) {
			http.Error(w, "invalid pairing token", http.StatusForbidden)
			return
		}
		tm.handleOpenFile(w, r)
	})

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		if !checkToken(r) {
			http.Error(w, "invalid pairing token", http.StatusForbidden)
			return
		}
		serveWebSocket(w, r, driver.Handle)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if token != "" && r.URL.Query().Get("t") != token {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`<!doctype html><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><body style="background:#0b0f14;color:#f1f5f9;font-family:sans-serif;display:flex;height:100vh;align-items:center;justify-content:center;text-align:center;padding:20px"><div><h2>配对码无效</h2><p style="color:#94a3b8;margin-top:8px">请重新扫描电脑屏幕上的最新二维码</p></div></body>`))
			return
		}
		data, _ := webFS.ReadFile("web/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(data)
	})

	httpAddr := fmt.Sprintf("0.0.0.0:%d", *httpPort)
	httpSrv := &http.Server{Addr: httpAddr, Handler: mux}
	go func() {
		log.Printf("[phone-airmouse] HTTP  listening on http://%s", httpAddr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	if httpsEnabled {
		httpsAddr := fmt.Sprintf("0.0.0.0:%d", *httpsPort)
		httpsSrv := &http.Server{
			Addr:    httpsAddr,
			Handler: mux,
			TLSConfig: &tls.Config{
				Certificates: []tls.Certificate{cert},
				MinVersion:   tls.VersionTLS12,
			},
		}
		go func() {
			log.Printf("[phone-airmouse] HTTPS listening on https://%s (Air Mouse)", httpsAddr)
			if err := httpsSrv.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
				log.Printf("HTTPS server error: %v", err)
			}
		}()
	}

	log.Printf("==================================================")
	log.Printf(" Phone AirMouse 已启动 (%s/%s | 驱动: %s)", runtime.GOOS, runtime.GOARCH, driver.Info())
	if len(entries) > 0 {
		log.Printf(" 手机直连 (HTTPS 飞鼠): %s", entries[0].HttpsURL)
		log.Printf(" 手机直连 (HTTP  极速): %s", entries[0].HttpURL)
	}
	qrURL := fmt.Sprintf("http://127.0.0.1:%d/qr", *httpPort)
	log.Printf(" 本机二维码页面: %s", qrURL)
	log.Printf(" 接收文件保存目录: %s", tm.inboxDir)
	log.Printf("==================================================")

	if !*noOpen {
		go func() {
			time.Sleep(400 * time.Millisecond)
			openBrowser(qrURL)
		}()
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
	log.Println("[phone-airmouse] 正在退出...")
}
