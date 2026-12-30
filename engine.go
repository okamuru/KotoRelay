package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

const qualitySize = 2489909760
const qualityHash = "81200d03e843d2ec1ece6eeafe7d13cb6e5211e1fcd336ade55790b683a08330"
const qualityURL = "https://huggingface.co/mradermacher/translategemma-4b-it-GGUF/resolve/d37868f759d2f817a43d28dd80cf9f982ffa62fd/translategemma-4b-it.Q4_K_M.gguf"

var base, data string
var local = &http.Client{Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Timeout: 45 * time.Second}

type engine struct {
	gpu        *gpuLink
	usingGPU   bool
	storm      bool
	blocked    bool
	retryAfter time.Time
	sync.Mutex
	cmd            *exec.Cmd
	done           chan struct{}
	url, key, mode string
}

func (e *engine) stop() {
	if e.usingGPU {
		e.gpu.emit("gpu-release", true)
		e.usingGPU = false
	}
	if e.cmd != nil {
		_ = e.cmd.Process.Kill()
		<-e.done
		e.cmd = nil
	}
	e.mode = ""
}
func (e *engine) request(ctx context.Context, path string, body any, out any) error {
	if e.usingGPU {
		mode := e.mode
		err := e.gpu.request(ctx, mode, path, body, out)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil {
			return nil
		}
		// One attempt per model per session. Repeat the same prompt on local CPU.
		e.gpu.failed[mode] = true
		e.stop()
		if err = e.start(ctx, mode); err != nil {
			return err
		}
	}
	method := "GET"
	var reader io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
		method = "POST"
	}
	req, err := http.NewRequestWithContext(ctx, method, e.url+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+e.key)
	req.Header.Set("Content-Type", "application/json")
	client := local
	// A cold CPU prompt can take longer than GPU inference. A new copy, a
	// mode change or Reset still cancels the old request immediately.
	if (e.mode == "contextcpu" || (e.gpu != nil && contextual(e.mode))) && path == "/v1/chat/completions" {
		client = &http.Client{Transport: local.Transport, CheckRedirect: local.CheckRedirect, Timeout: 2 * time.Minute}
	}
	r, err := client.Do(req)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("engine HTTP %d", r.StatusCode)
	}
	if out != nil {
		return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(out)
	}
	return nil
}

var errEngineDenied = errors.New("Windows denied engine launch")
var errEngineStopped = errors.New("engine startup failed")

// Never retry a policy denial in this app session, even on a mode switch.
// Back off on ambiguous startup failures, including a missing DLL.
func (e *engine) start(ctx context.Context, mode string) error {
	if e.gpu != nil && !cpuMode(mode) && !e.gpu.failed[mode] {
		if !e.usingGPU || e.mode != mode {
			e.stop()
			e.mode = mode
			e.usingGPU = true
		}
		return nil
	}
	if e.blocked {
		return errEngineDenied
	}
	if time.Now().Before(e.retryAfter) {
		return errEngineStopped
	}
	err := e.launch(ctx, mode)
	if err != nil && runtime.GOOS == "windows" && !errors.Is(err, context.Canceled) {
		if errors.Is(err, errEngineDenied) || launchDenied(err) {
			e.blocked = true
			return errEngineDenied
		}
		e.retryAfter = time.Now().Add(30 * time.Second)
		return fmt.Errorf("%w: %w", errEngineStopped, err)
	}
	return err
}

func (e *engine) launch(ctx context.Context, mode string) error {
	if e.mode == mode && e.cmd != nil {
		select {
		case <-e.done:
		default:
			return nil
		}
	}
	e.stop()
	onCPU := cpuMode(mode) || e.gpu != nil
	model := filepath.Join(base, "fast.gguf")
	bin := "llama-server"
	dir := "engine"
	if runtime.GOOS == "windows" {
		bin += ".exe"
		if onCPU {
			dir = "cpu"
		}
	}
	if contextual(mode) {
		model = filepath.Join(data, "context.gguf")
	}
	if mode == "quality" {
		model = filepath.Join(data, "quality.gguf")
	}
	if _, err := os.Stat(model); err != nil {
		return errors.New("model missing")
	}
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	port := fmt.Sprint(l.Addr().(*net.TCPAddr).Port)
	l.Close()
	e.url = "http://127.0.0.1:" + port
	e.key = rand.Text()
	size := "2048"
	if contextual(mode) {
		size = "4096"
	}
	args := []string{"-m", model, "--host", "127.0.0.1", "--port", port, "--no-webui", "--log-disable", "--threads-http", "2", "-np", "1", "-c", size, "-t", "2", "-tb", "2", "--poll", "0", "--poll-batch", "0", "--fit", "off"}
	if runtime.GOOS == "windows" && runtime.GOARCH == "arm64" {
		args = append(args, "--no-warmup", "--batch-size", "256", "--ubatch-size", "64")
	}
	if onCPU {
		args = append(args, "--device", "none", "-ngl", "0", "--no-op-offload")

	} else {
		args = append(args, "-ngl", "99")
	}
	cmd := exec.Command(filepath.Join(base, dir, bin), args...)
	cmd.Dir = filepath.Join(base, dir)
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "LLAMA_") && !strings.HasPrefix(v, "GGML_") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	cmd.Env = append(cmd.Env, "LLAMA_API_KEY="+e.key, "OMP_NUM_THREADS=2", "OPENBLAS_NUM_THREADS=1")
	if runtime.GOOS == "darwin" && onCPU {
		cmd.Env = append(cmd.Env, "GGML_METAL_DEVICES=0")
	}
	if onCPU {
		prepare(cmd, "game")
	} else {
		prepare(cmd, mode)
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	e.done = make(chan struct{})
	e.cmd = cmd
	if onCPU {
		afterStart(cmd, "game")
	} else {
		afterStart(cmd, mode)
	}
	go func(ch chan struct{}) { cmd.Wait(); close(ch) }(e.done)
	start, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	t := time.NewTicker(120 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-e.done:
			code := uint32(e.cmd.ProcessState.ExitCode())
			e.stop()
			// STATUS_INVALID_IMAGE_HASH and STATUS_ACCESS_DISABLED_BY_POLICY_DEFAULT.
			if runtime.GOOS == "windows" && (code == 0xc0000428 || code == 0xc0000361) {
				return errEngineDenied
			}
			return fmt.Errorf("engine exited with code 0x%x", code)
		case <-start.Done():
			e.stop()
			return start.Err()
		case <-t.C:
			if e.request(start, "/health", nil, nil) == nil {
				if e.request(start, "/v1/models", nil, &struct{}{}) != nil {
					continue
				}
				e.mode = mode
				return nil
			}
		}
	}
}
func (e *engine) infer(ctx context.Context, s string, toJP bool) (string, error) {
	if e.storm {
		var exact bool
		s, exact = stormLite(s, toJP)
		if exact {
			return s, nil
		}
	}
	src, sc, dst, dc := "Japanese", "ja", "English", "en"
	if toJP {
		src, sc, dst, dc = dst, dc, src, sc
	}
	// Do not let copied text introduce control tokens.
	s = strings.NewReplacer("<|", "＜|", "<start_of_turn>", "＜start_of_turn＞", "<end_of_turn>", "＜end_of_turn＞").Replace(s)
	p := map[string]any{"temperature": 0, "max_tokens": 512, "repeat_penalty": 1.04}
	var result string
	if e.mode == "quality" {
		p["prompt"] = fmt.Sprintf("<start_of_turn>user\nYou are a professional %s (%s) to %s (%s) translator. Your goal is to accurately convey the meaning and nuances of the original %s text while adhering to %s grammar, vocabulary, and cultural sensitivities.\nProduce only the %s translation, without any additional explanations or commentary. Please translate the following %s text into %s:\n\n\n%s<end_of_turn>\n<start_of_turn>model\n", src, sc, dst, dc, src, dst, dst, src, dst, s)
		p["stop"] = []string{"<end_of_turn>"}
		p["n_predict"] = 512
		var res struct {
			Content string
			Stopped bool   `json:"stopped_limit"`
			Stop    string `json:"stop_type"`
		}
		if err := e.request(ctx, "/completion", p, &res); err != nil {
			return "", err
		}
		if res.Stopped || res.Stop == "limit" {
			return "", errTokenLimit
		}
		result = res.Content
	} else {
		p["messages"] = []map[string]string{{"role": "system", "content": "Translate to " + dst + "."}, {"role": "user", "content": s}}
		var res struct {
			Choices []struct {
				Message struct{ Content string }
				Finish  string `json:"finish_reason"`
			}
		}
		if err := e.request(ctx, "/v1/chat/completions", p, &res); err != nil {
			return "", err
		}
		if len(res.Choices) == 0 || res.Choices[0].Finish == "length" {
			return "", errTokenLimit
		}
		result = res.Choices[0].Message.Content
	}
	result = strings.TrimSpace(result)
	if e.storm && toJP && strings.Contains(s, "ハリソン空軍基地") {
		result = strings.NewReplacer("ハリスン空軍基地", "ハリソン空軍基地", "ハーリソン空軍基地", "ハリソン空軍基地").Replace(result)
	}
	if result == "" {
		return "", errors.New("empty")
	}
	return result, nil
}

type modelFile struct {
	name, url, hash string
	size            int64
}

func modelFor(mode string) modelFile {
	if contextual(mode) {
		return modelFile{"context.gguf", "https://huggingface.co/unsloth/Qwen3-4B-Instruct-2507-GGUF/resolve/a06e946bb6b655725eafa393f4a9745d460374c9/Qwen3-4B-Instruct-2507-Q4_K_M.gguf", "3605803b982cb64aead44f6c1b2ae36e3acdb41d8e46c8a94c6533bc4c67e597", 2497281120}
	}
	return modelFile{"quality.gguf", qualityURL, qualityHash, qualitySize}
}
func modelReady(mode string) bool {
	if mode != "quality" && !contextual(mode) {
		return true
	}
	m := modelFor(mode)
	f, err := os.Stat(filepath.Join(data, m.name))
	return err == nil && f.Size() == m.size
}
func installed() bool {
	f, err := os.Stat(filepath.Join(data, "quality.gguf"))
	return err == nil && f.Size() == qualitySize
}
func download(ctx context.Context, mode string, progress func(int)) error {
	m := modelFor(mode)
	if modelReady(mode) {
		return nil
	}
	if err := os.MkdirAll(data, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(data, "model-*.part")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	req, _ := http.NewRequestWithContext(ctx, "GET", m.url, nil)
	res, err := (&http.Client{Timeout: time.Hour}).Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	h := sha256.New()
	w := io.MultiWriter(tmp, h)
	var total int64
	for total < m.size {
		n, err := io.CopyN(w, res.Body, min(m.size-total, 16<<20))
		if err != nil {
			return err
		}
		total += n
		progress(int(total * 100 / m.size))
	}
	if hex.EncodeToString(h.Sum(nil)) != m.hash {
		return errors.New("SHA-256")
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(data, m.name))
}
