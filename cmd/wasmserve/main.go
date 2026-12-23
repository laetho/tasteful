// Command wasmserve serves the WebAssembly build of the demo over HTTP and
// opens it in the default browser.
//
// WebAssembly modules must be fetched over HTTP: browsers refuse to instantiate
// them from a file:// URL, and streaming compilation needs the server to send
// application/wasm. The server also disables caching so a rebuild shows up on
// reload.
//
// Usage (from the module root, after `task demo:wasm:build`):
//
//	go run ./cmd/wasmserve
//	go run ./cmd/wasmserve -addr :9000 -dir cmd/demo/web
//	go run ./cmd/wasmserve -open=false
//	go run ./cmd/wasmserve -browser "google-chrome --enable-unsafe-webgpu"
package main

import (
	"flag"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:9999", "listen address")
	dir := flag.String("dir", filepath.Join("cmd", "demo", "web"), "directory holding index.html and demo.wasm")
	open := flag.Bool("open", true, "open the demo in the default browser")
	browser := flag.String("browser", "", "browser command to launch instead of the default handler, e.g. 'google-chrome --enable-unsafe-webgpu'")
	flag.Parse()

	wasm := filepath.Join(*dir, "demo.wasm")
	if _, err := os.Stat(wasm); err != nil {
		log.Fatalf("wasmserve: %s not found; run `task demo:wasm:build` first", wasm)
	}

	if err := mime.AddExtensionType(".wasm", "application/wasm"); err != nil {
		log.Fatalf("wasmserve: register wasm MIME type: %v", err)
	}

	files := http.FileServer(http.Dir(*dir))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	})

	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second}

	// Bind before announcing or opening a browser, so the URL is live by the
	// time a window asks for it and `-addr :0` reports the real port.
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("wasmserve: %v", err)
	}

	url := browserURL(ln.Addr())
	log.Printf("wasmserve: %s (serving %s)", url, *dir)

	if *open {
		go func() {
			if err := openURL(*browser, url); err != nil {
				log.Printf("wasmserve: open %s yourself; launching a browser failed: %v", url, err)
			}
		}()
	}

	if err := srv.Serve(ln); err != nil {
		log.Fatal(err)
	}
}

// browserURL turns a listener address into a URL a browser can follow, swapping
// a wildcard host for the loopback address.
func browserURL(addr net.Addr) string {
	host, port, err := net.SplitHostPort(addr.String())
	if err != nil {
		return "http://" + addr.String() + "/"
	}
	switch host {
	case "", "0.0.0.0", "::":
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/"
}

// openURL launches browser with the URL appended. A browser command carries
// its own flags because WebGPU needs enabling on some Linux builds. When
// browser is empty, or names a program this machine does not have, the
// platform's default handler opens the URL instead.
func openURL(browser, url string) error {
	if fields := strings.Fields(browser); len(fields) > 0 {
		if err := exec.Command(fields[0], append(fields[1:], url)...).Start(); err == nil {
			return nil
		}
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}
