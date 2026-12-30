package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestGPUReplyAndCancel(t *testing.T) {
	a := App{}
	g := &gpuLink{failed: map[string]bool{}}
	a.e.gpu = g
	var released, cancelled bool
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	g.emit = func(event string, v any) {
		switch event {
		case "gpu-run":
			job := v.(map[string]any)
			if job["mode"] != "context" || job["size"] != int64(2497281120) {
				t.Fatal(job)
			}
			a.GPUReply("stale", "")
			a.GPUReply(job["id"].(string), `{"ok":true}`)
		case "gpu-release":
			released = true
		case "gpu-cancel":
			cancelled = true
		}
	}
	if err := a.e.start(ctx, "context"); err != nil || !a.e.usingGPU || a.e.cmd != nil {
		t.Fatal(err)
	}
	var out struct{ OK bool }
	if err := a.e.request(ctx, "/v1/chat/completions", map[string]string{}, &out); err != nil || !out.OK {
		t.Fatal(err)
	}
	before := g.emit
	g.emit = func(event string, v any) {
		if event == "gpu-run" {
			cancel()
			return
		}
		before(event, v)
	}
	if err := a.e.request(ctx, "/v1/chat/completions", nil, &out); !errors.Is(err, context.Canceled) || !cancelled || g.failed["context"] {
		t.Fatal(err)
	}
	a.e.stop()
	if !released || a.e.usingGPU {
		t.Fatal("model leaked")
	}
}

func TestGPUFallbackRespectsDenial(t *testing.T) {
	a := App{}
	a.e.blocked = true
	g := &gpuLink{failed: map[string]bool{}}
	a.e.gpu = g
	g.emit = func(event string, v any) {
		if event == "gpu-run" {
			a.GPUReply(v.(map[string]any)["id"].(string), "")
		}
	}
	ctx := context.Background()
	if err := a.e.start(ctx, "normal"); err != nil {
		t.Fatal(err)
	}
	err := a.e.request(ctx, "/v1/chat/completions", nil, nil)
	if !errors.Is(err, errEngineDenied) || a.e.cmd != nil || a.e.usingGPU || !g.failed["normal"] {
		t.Fatal(err)
	}
	if !errors.Is(a.e.start(ctx, "normal"), errEngineDenied) {
		t.Fatal("repeated failed model")
	}
}

func TestGPUWeights(t *testing.T) {
	old := base
	base = t.TempDir()
	defer func() { base = old }()
	name, size := gpuWeights("normal")
	f, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.Truncate(size); err != nil {
		t.Fatal(err)
	}
	f.Close()
	g := gpuLink{id: "one", mode: "normal"}
	for _, tc := range []struct {
		query  string
		status int
	}{
		{"ticket=one&mode=normal&offset=260046848", 200},
		{"ticket=bad&mode=normal&offset=0", 404},
		{"ticket=one&mode=context&offset=0", 404},
		{"ticket=one&mode=normal&offset=1", 404},
		{"ticket=one&mode=normal&offset=-8388608", 404},
		{"ticket=one&mode=normal&offset=268435456", 404},
		{"ticket=one&mode=../prefs.json&offset=0", 404},
	} {
		r := httptest.NewRequest("GET", "/gpu-weights?"+tc.query, nil)
		w := httptest.NewRecorder()
		g.ServeHTTP(w, r)
		if w.Code != tc.status || (w.Code == 200 && w.Body.Len() != int(size)-31*chunkBytes) {
			t.Fatal(tc, w.Code, w.Body.Len())
		}
	}
}
