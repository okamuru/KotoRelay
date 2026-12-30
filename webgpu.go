package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"
)

const armWebGPU = runtime.GOOS == "windows" && runtime.GOARCH == "arm64"
const chunkBytes = 8 << 20

// WebView2 buffers resource responses. Limit every local request to one chunk.
// Serve only the selected weights via the embedded asset handler, never a file tree.
func gpuWeights(mode string) (string, int64) {
	switch mode {
	case "normal":
		return filepath.Join(base, "fast.gguf"), 260374304
	case "context", "quality":
		m := modelFor(mode)
		return filepath.Join(data, m.name), m.size
	}
	return "", 0
}

type gpuLink struct {
	mu       sync.Mutex // A reply must not need the engine lock held during generation.
	id, mode string
	replies  chan string
	emit     func(string, any)
	failed   map[string]bool
}

func (g *gpuLink) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("mode")
	path, total := gpuWeights(mode)
	off, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	g.mu.Lock()
	allowed := g.id != "" && r.URL.Query().Get("ticket") == g.id && g.mode == mode
	g.mu.Unlock()
	if !allowed || r.Method != "GET" || r.URL.Path != "/gpu-weights" || total == 0 || err != nil || off < 0 || off >= total || off%chunkBytes != 0 {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil || !stat.Mode().IsRegular() || stat.Size() != total {
		http.NotFound(w, r)
		return
	}
	n := min(int64(chunkBytes), total-off)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(n, 10))
	w.Header().Set("Cache-Control", "no-store")
	io.Copy(w, io.NewSectionReader(f, off, n))
}

func (a *App) GPUReply(id, value string) {
	g := a.e.gpu
	if g == nil {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if id == "" || id != g.id {
		return
	}
	if len(value) > 1<<20 {
		value = ""
	}
	select {
	case g.replies <- value:
	default:
	}
}

func (g *gpuLink) request(ctx context.Context, mode, path string, body, out any) error {
	id := rand.Text()
	reply := make(chan string, 1)
	g.mu.Lock()
	g.id, g.replies, g.mode = id, reply, mode
	g.mu.Unlock()
	defer func() { g.mu.Lock(); g.id = ""; g.replies = nil; g.mu.Unlock() }()
	_, size := gpuWeights(mode)
	g.emit("gpu-run", map[string]any{"id": id, "mode": mode, "size": size, "chunk": chunkBytes, "path": path, "body": body})
	timer := time.NewTimer(3 * time.Minute)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		g.emit("gpu-cancel", id)
		return ctx.Err()
	case <-timer.C:
		g.emit("gpu-cancel", id)
		return errors.New("GPU timeout")
	case raw := <-reply:
		if raw == "" || raw == "null" {
			return errors.New("GPU unavailable")
		}
		return json.Unmarshal([]byte(raw), out)
	}
}
