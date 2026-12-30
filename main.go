package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	ui "github.com/wailsapp/wails/v2/pkg/runtime"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

//go:embed web
var assets embed.FS

type Prefs struct {
	Mode, Watch, Lang                     string
	Guard, Expand, UseHistory, Stormworks bool
}

func defaultPrefs() Prefs {
	// Decode existing preferences over these defaults. Versions before 0.2.1 always used history.
	return Prefs{Mode: "game", Watch: "double", Lang: "en", Guard: true, UseHistory: true, Stormworks: true}
}

type copies struct {
	first time.Time
	app   uint64
}

// Track ownership changes, never intercept keystrokes. Only read text after a pair.
func (c *copies) accept(now time.Time, app uint64, mod bool) bool {
	if !c.first.IsZero() && app != 0 && app == c.app {
		delta := now.Sub(c.first)
		if delta < 80*time.Millisecond {
			return false
		}
		if delta <= 950*time.Millisecond {
			*c = copies{}
			return true
		}
	}
	*c = copies{}
	if mod && app != 0 {
		c.first = now
		c.app = app
	}
	return false
}

type App struct {
	emit                          func(string, any)
	history                       conversation
	pair                          copies
	preview                       uint64
	ready                         string
	keyerror                      bool
	boot                          context.Context
	stopBoot                      context.CancelFunc
	requested                     string
	mu                            sync.Mutex
	ctx                           context.Context
	settings                      Prefs
	e                             engine
	cancel                        context.CancelFunc
	id, last, source              uint64
	current, answer               string
	replace                       bool
	guarded, downloading, closing bool
}
type Result struct {
	ID                                   uint64
	Document                             bool
	Source, Text, Direction, Mode, Error string
	Millis                               int64
	Busy, Copied                         bool
}

func (a *App) info() map[string]any {
	return map[string]any{"webgpu": armWebGPU, "engine": a.ready, "keyerror": a.keyerror, "prefs": a.settings, "quality": installed(), "context": modelReady("context"), "messages": len(a.history.messages), "os": runtime.GOOS, "guarded": a.guarded}
}
func (a *App) State() map[string]any { a.mu.Lock(); defer a.mu.Unlock(); return a.info() }
func (a *App) Save(p Prefs) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if (p.Mode != "game" && p.Mode != "normal" && p.Mode != "quality" && !contextual(p.Mode)) || (p.Watch != "double" && p.Watch != "discord" && p.Watch != "manual" && p.Watch != "all") || (p.Lang != "en" && p.Lang != "ja") {
		return errors.New("settings")
	}
	if !modelReady(p.Mode) {
		return errors.New("missing")
	}
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(data, "prefs.json"), b, 0600); err != nil {
		return err
	}
	if a.applyPrefs(p) {
		a.emit("history", 0)
		a.pair = copies{}
		popup("")
		a.preview = 0
		a.last = seq()
		a.beginLocked("", "", 0, false)
	}
	return nil
}

// Called with a.mu held. Save cancels any in-flight result before releasing it.
func (a *App) applyPrefs(p Prefs) bool {
	old := a.settings
	if p.Mode != old.Mode || !p.Guard {
		a.guarded = false
	}
	a.settings = p
	changed := p.Mode != old.Mode || p.Watch != old.Watch || p.Guard != old.Guard || p.UseHistory != old.UseHistory || p.Stormworks != old.Stormworks
	if changed {
		a.history = conversation{}
	}
	return changed
}
func (a *App) Download(mode string) {
	if mode != "quality" && !contextual(mode) {
		return
	}
	a.mu.Lock()
	if a.downloading {
		a.mu.Unlock()
		return
	}
	a.downloading = true
	a.mu.Unlock()
	go func() {
		err := download(a.ctx, mode, func(p int) { a.emit("download", p) })
		a.mu.Lock()
		a.downloading = false
		a.mu.Unlock()
		if err != nil {
			a.emit("download", -1)
		} else {
			a.emit("download", 101)
		}
	}()
}
func (a *App) Copy(s string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if s == "" {
		return false
	}
	n := putClip(s, 0)
	if n != 0 {
		if s == a.answer && a.remember(a.current) {
			a.emit("history", len(a.history.messages))
		}
		a.last = n
		a.pair = copies{}
	}
	return n != 0
}
func (a *App) Translate(s, dir string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.beginLocked(cleanInput(s), dir, 0, false)
}
func (a *App) Paste() { a.mu.Lock(); defer a.mu.Unlock(); a.fromClipboard(false, true) }
func (a *App) Clear() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ready == "loading" && utf8.RuneCountInString(a.current) > chatLimit {
		a.preview = 0
		popup("")
		a.beginLocked("", "", 0, false)
		return
	}
	a.id++
	if a.cancel != nil {
		a.cancel()
	}
	a.source = 0
	a.answer = ""
	a.current = ""
	popup("")
}

var protected = regexp.MustCompile("(?i)https?://[^\\s]+|<(@[!&]?|#)[0-9]+>|<a?:[a-z0-9_]+:[0-9]+>|`[^`]+`|@[a-z0-9_.-]+")

func ja(s string) bool {
	for _, r := range protected.ReplaceAllString(s, "") {
		if unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana) {
			return true
		}
	}
	return false
}

var quickChat = map[string]string{"brb": "すぐ戻るね", "gg": "いい試合だった！", "ggs": "おつかれ！", "ggwp": "いい試合だった！ ナイスプレイ！", "afk": "ちょっと離席するね", "ty": "ありがとう", "np": "気にしないで", "lol": "笑", "idk": "わからない", "omw": "今向かってる", "glhf": "楽しもう、頑張って！", "gtg": "もう行かなきゃ", "mb": "ごめん、私のミス"}

func (e *engine) translate(ctx context.Context, s string, jp bool) (string, error) {
	if jp {
		if v, ok := quickChat[strings.ToLower(s)]; ok {
			return v, nil
		}
	}
	var b strings.Builder
	pos := 0
	parts := protected.FindAllStringIndex(s, -1)
	if len(parts) > 12 {
		return "", errors.New("limit")
	}
	for _, p := range append(parts, []int{len(s), len(s)}) {
		frag := s[pos:p[0]]
		trim := strings.TrimSpace(frag)
		if strings.IndexFunc(trim, unicode.IsLetter) >= 0 {
			input := trim
			if !jp {
				input = normalizeChat(trim)
			}
			v, err := e.infer(ctx, input, jp)
			if err != nil {
				return "", err
			}
			frag = strings.Replace(frag, trim, v, 1)
		}
		b.WriteString(frag)
		b.WriteString(s[p[0]:p[1]])
		pos = p[1]
	}
	return b.String(), nil
}
func (a *App) mode() string {
	if a.guarded {
		return "game"
	}
	return a.settings.Mode
}
func (a *App) tr(en, jp string) string {
	if a.settings.Lang == "ja" {
		return jp
	}
	return en
}

func (a *App) beginLocked(s, dir string, clip uint64, replace bool) {
	a.startTranslation(s, dir, clip, replace, true)
}
func (a *App) startTranslation(s, dir string, clip uint64, replace, commit bool) {
	if a.closing {
		return
	}
	length := utf8.RuneCountInString(s)
	doc := length > chatLimit
	if doc && !commit {
		return
	}
	a.id++
	id := a.id
	if a.cancel != nil {
		a.cancel()
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel = cancel
	a.source = clip
	a.current = s
	a.answer = ""
	a.replace = replace
	mode := a.mode()
	jp := dir == "ja" || (dir != "en" && !ja(s))
	r := Result{ID: id, Document: doc, Source: s, Mode: mode, Direction: "en", Busy: true}
	if jp {
		r.Direction = "ja"
	}
	if length > documentLimit {
		r.Error = "long"
		r.Busy = false
		a.source = 0
		a.emit("result", r)
		if clip > 0 {
			popup(a.tr("Select up to 50,000 characters.", "50,000文字以内で選択してください。"))
		}
		return
	}
	if s != "" {
		a.emit("result", r)
	}
	// Empty requests come from launch, preference changes, reset and game detection.
	// Windows must not launch a model or initialize Vulkan for any of them.
	if runtime.GOOS == "windows" && s == "" {
		if a.stopBoot != nil {
			a.stopBoot()
			a.boot, a.stopBoot = nil, nil
		}
		a.ready = mode
		a.emit("engine", mode)
		a.emit("idle", mode)
		if a.requested != "" && mode != a.requested {
			go func() {
				a.e.Lock()
				defer a.e.Unlock()
				if ctx.Err() == nil && a.e.mode != mode {
					a.e.stop()
				}
			}()
		}
		return
	}
	if a.requested != mode || a.boot == nil {
		if a.stopBoot != nil {
			a.stopBoot()
		}
		a.boot, a.stopBoot = context.WithCancel(a.ctx)
		a.requested = mode
	}
	boot := a.boot
	storm := a.settings.Stormworks
	var prior []string
	if !doc && contextual(mode) && s != "" {
		var owner uint64
		if clip != 0 && a.remembers() {
			owner = fgID()
		}
		prior = a.previous(owner, s)
		a.emit("history", len(a.history.messages))
	}
	a.ready = "loading"
	a.emit("engine", "loading")
	go func() {
		a.e.Lock()
		if ctx.Err() != nil {
			a.e.Unlock()
			return
		}
		a.e.storm = storm
		err := a.e.start(boot, mode)
		started := time.Now()
		if err == nil && ctx.Err() == nil && s != "" {
			if doc {
				r.Text, err = a.document(ctx, id, s, jp)
			} else if contextual(mode) {
				r.Text, err = a.e.contextualTranslation(ctx, s, jp, prior)
			} else {
				r.Text, err = a.e.translate(ctx, s, jp)
			}
		}
		actual := mode
		if a.e.gpu != nil && a.e.gpu.failed[mode] {
			actual = "fallback"
		}
		a.e.Unlock()
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.id != id || a.closing {
			return
		}
		r.Millis = time.Since(started).Milliseconds()
		r.Busy = false
		if err != nil {
			r.Error = "failed"
			if errors.Is(err, errEngineDenied) {
				r.Error = "blocked"
			} else if errors.Is(err, errEngineStopped) {
				r.Error = "startup"
			}
			a.ready = "failed"
			a.source = 0
			a.emit("engine", "failed")
		} else {
			a.ready = actual
			a.emit("engine", actual)
		}
		if s == "" {
			a.emit("idle", mode)
			return
		}
		if !doc && err == nil && commit && (clip == 0 || clip == seq()) && a.remember(s) {
			a.emit("history", len(a.history.messages))
		}
		if err == nil {
			a.answer = r.Text
		} else {
			a.source = 0
			if doc && r.Text != "" {
				r.Error = "partial"
			}
		}
		if clip != 0 && clip == seq() {
			if errors.Is(err, errEngineDenied) || errors.Is(err, errEngineStopped) {
				popup(a.tr("llama-server.exe could not start. Check Windows Security > Protection history.", "llama-server.exe を起動できません。Windows セキュリティの保護の履歴を確認してください。"))
			} else if err != nil {
				popup(a.tr("Translation failed. Open Koto Relay.", "翻訳できませんでした。アプリを確認してください。"))
			} else if a.replace {
				r.Copied = a.replaceLocked()
			} else {
				if a.settings.Watch == "double" {
					if a.settings.Expand {
						ui.WindowUnminimise(a.ctx)
						ui.Show(a.ctx)
					} else {
						actions := 1
						if a.settings.Lang == "ja" {
							actions = 2
						}
						a.preview = a.id
						show(previewText(r.Text), actions)
					}
				} else {
					popup(previewText(r.Text))
				}
			}
		}
		a.emit("result", r)
	}()
}
func (a *App) replaceLocked() bool {
	n := putClip(a.answer, a.source)
	if n != 0 {
		a.last = n
		a.source = 0
		popup(a.tr("Copied  ·  ", "コピー済み  ·  ") + previewText(a.answer))
		return true
	}
	popup(a.tr("Clipboard changed. Try again.", "コピー内容が変わりました。もう一度お試しください。"))
	return false
}
func (a *App) fromClipboard(replace, manual bool) {
	n := seq()
	if replace {
		a.last = n
		a.pair = copies{}
	}
	if replace && n != 0 && n == a.source && a.current != "" {
		if a.answer != "" {
			if a.replaceLocked() {
				a.emit("copied", true)
			}
			return
		}
		a.replace = true
		popup(a.tr("Translating…", "翻訳中…"))
		return
	}
	s := cleanInput(readClip())
	if seq() != n {
		return
	}
	if s == "" || (!manual && protected.ReplaceAllString(s, "") == "" && !replace) {
		if manual {
			a.emit("empty", true)
		}
		if replace {
			popup(a.tr("Copy some text first.", "先にテキストをコピーしてください。"))
		}
		return
	}
	if !manual && !replace && utf8.RuneCountInString(s) > chatLimit && a.settings.Watch != "double" {
		return
	}
	if !manual && utf8.RuneCountInString(s) > chatLimit && utf8.RuneCountInString(s) <= documentLimit {
		popup(a.tr("Long translation · See progress in Koto Relay", "長文を翻訳中 · アプリで進捗を確認できます"))
	} else if replace {
		popup(a.tr("Translating…", "翻訳中…"))
	}
	if manual {
		n = 0
	}
	a.beginLocked(s, "auto", n, replace)
}
func (a *App) noticeClick() {
	if a.preview != a.id || a.answer == "" || a.source == 0 {
		return
	}
	a.preview = 0
	if a.replaceLocked() {
		a.emit("copied", true)
	}
}
func (a *App) checkCopy(now time.Time) {
	if a.settings.Watch == "manual" {
		return
	}
	n := seq()
	if n == 0 || n == a.last {
		return
	}
	a.last = n
	// Background one-copy previews must not cancel a document job.
	if a.settings.Watch != "double" && a.ready == "loading" && utf8.RuneCountInString(a.current) > chatLimit {
		return
	}
	if a.settings.Watch == "double" {
		if !a.pair.accept(now, fgID(), uiTesting || held()) {
			return
		}
	} else if a.settings.Watch != "all" && !discord() {
		return
	}
	a.fromClipboard(false, false)
}
func (a *App) loop() {
	initNative()
	a.mu.Lock()
	a.last = seq()
	a.beginLocked("", "", 0, false)
	a.mu.Unlock()
	if uiTesting {
		go a.smoke()
		return
	}
	t := time.NewTicker(time.Millisecond * 45)
	defer t.Stop()
	var guardUntil time.Time
	var ticks int
	for {
		select {
		case <-a.ctx.Done():
			return
		case now := <-t.C:
			a.mu.Lock()
			if a.closing {
				a.mu.Unlock()
				return
			}
			ticks++
			if ticks%24 == 0 && a.history.expire(now) {
				a.emit("history", 0)
			}
			if a.settings.Guard && a.settings.Mode != "game" && ticks%24 == 0 {
				if fullscreen() {
					guardUntil = now.Add(90 * time.Second)
				}
				if on := now.Before(guardUntil); on != a.guarded {
					a.guarded = on
					a.history = conversation{}
					a.emit("history", 0)
					a.beginLocked("", "", 0, false)
					a.emit("guard", on)
				}
			}
			k := poll()
			if k < 0 {
				a.keyerror = true
				a.emit("keyerror", true)
			}
			if k == 2 {
				a.noticeClick()
			} else if k == 1 {
				a.pair = copies{}
				a.fromClipboard(true, false)
			} else if a.settings.Watch == "double" || ticks%4 == 0 {
				a.checkCopy(now)
			}
			a.mu.Unlock()
		}
	}
}
func (a *App) shutdown(ctx context.Context) {
	a.mu.Lock()
	a.closing = true
	if a.stopBoot != nil {
		a.stopBoot()
	}
	if a.cancel != nil {
		a.cancel()
	}
	a.mu.Unlock()
	a.e.Lock()
	a.e.stop()
	a.e.Unlock()
}

var uiTesting = runtime.GOOS == "darwin" && len(os.Args) == 2 && os.Args[1] == "--ui-test"

func (a *App) smoke() {
	defer ui.Quit(a.ctx)
	f, _ := os.Create(filepath.Join(data, "ui-test.txt"))
	defer f.Close()
	time.Sleep(1200 * time.Millisecond)
	result := make(chan bool, 1)
	ui.EventsOnce(a.ctx, "test-ui", func(v ...any) { result <- len(v) > 0 && v[0] == true })
	a.mu.Lock()
	putClip("I can join in 10 minutes.", 0)
	a.checkCopy(time.Now())
	fmt.Fprintln(f, "single copy ignored", a.current == "")
	a.mu.Unlock()
	time.Sleep(200 * time.Millisecond)
	a.mu.Lock()
	putClip("I can join in 10 minutes.", 0)
	a.checkCopy(time.Now())
	a.mu.Unlock()
	for i := 0; i < 400; i++ {
		time.Sleep(100 * time.Millisecond)
		a.mu.Lock()
		ready := a.preview > 0
		if ready {
			a.noticeClick()
		}
		a.mu.Unlock()
		if ready {
			fmt.Fprintln(f, "double copy preview ready", true)
			break
		}
	}
	for i := 0; i < 600; i++ {
		time.Sleep(200 * time.Millisecond)
		v := readClip()
		if ja(v) {
			fmt.Fprintln(f, "clipboard translated", v)
			ui.WindowExecJS(a.ctx, "window.runtime.EventsEmit('test-ui',document.getElementById('output').textContent.includes('参加') && document.getElementById('source').value.includes('10 minutes'))")
			select {
			case ok := <-result:
				fmt.Fprintln(f, "webview rendered", ok)
			case <-time.After(time.Second * 8):
				fmt.Fprintln(f, "webview timeout")
			}
			n := putClip("A", 0)
			putClip("B", 0)
			fmt.Fprintln(f, "stale write prevented", putClip("C", n) == 0 && readClip() == "B")
			return
		}
	}
	fmt.Fprintln(f, "clipboard test timed out")
}
func main() {
	path, _ := os.Executable()
	base = filepath.Dir(path)
	if runtime.GOOS == "darwin" && filepath.Base(base) == "MacOS" {
		base = filepath.Join(filepath.Dir(base), "Resources")
	}
	home, _ := os.UserConfigDir()
	if runtime.GOOS == "windows" && os.Getenv("LOCALAPPDATA") != "" {
		home = os.Getenv("LOCALAPPDATA")
	}
	data = filepath.Join(home, "KotoRelay")
	os.MkdirAll(data, 0700)
	if len(os.Args) > 1 && os.Args[1] == "--self-test" {
		selfTest()
		return
	}
	a := &App{settings: defaultPrefs()}
	if b, err := os.ReadFile(filepath.Join(data, "prefs.json")); err == nil {
		json.Unmarshal(b, &a.settings)
	}
	if !modelReady(a.settings.Mode) {
		a.settings.Mode = "game"
	}
	if runtime.GOOS == "windows" {
		a.ready = a.settings.Mode
	}
	if uiTesting {
		a.settings = defaultPrefs()
		a.settings.Guard = false
	}
	server := &assetserver.Options{Assets: assets}
	if armWebGPU {
		a.e.gpu = &gpuLink{failed: make(map[string]bool), emit: func(event string, value any) { a.emit(event, value) }}
		server.Handler = a.e.gpu
	}
	err := wails.Run(&options.App{StartHidden: uiTesting, Title: "Koto Relay", Width: 908, Height: 605, MinWidth: 610, MinHeight: 560,
		Windows: &windows.Options{WebviewGpuIsDisabled: !armWebGPU}, BackgroundColour: options.NewRGB(15, 20, 29), AssetServer: server,
		OnStartup: func(ctx context.Context) {
			a.ctx = ctx
			a.emit = func(event string, value any) { ui.EventsEmit(ctx, event, value) }
		}, OnDomReady: func(ctx context.Context) { go a.loop() }, OnShutdown: a.shutdown,
		Bind: []any{a}, SingleInstanceLock: &options.SingleInstanceLock{UniqueId: "8b28bd24-7c34-4122-a7e5-207eb31e9497", OnSecondInstanceLaunch: func(d options.SecondInstanceData) { ui.WindowUnminimise(a.ctx); ui.Show(a.ctx) }},
	})
	if err != nil {
		fmt.Println(err)
	}
}
func selfTest() {
	modes := []string{"game", "normal", "quality"}
	if len(os.Args) > 2 {
		modes = os.Args[2:]
	}
	f, err := os.Create(filepath.Join(data, "self-test.txt"))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	var e engine
	defer e.stop()
	ctx := context.Background()
	for _, m := range modes {
		if m == "quality" && !installed() {
			continue
		}
		t := time.Now()
		err := e.start(ctx, m)
		fmt.Fprintln(f, m, "start", time.Since(t), err)
		if err != nil {
			continue
		}
		for _, s := range []string{"今日も一緒にゲームやらん？", "I can join in 10 minutes.", "あと5分で戻るね。", "Can you hear me?", "Thanks, <@12345>!", "gg, that was close!"} {
			t = time.Now()
			v, err := e.translate(ctx, s, !ja(s))
			fmt.Fprintln(f, s, "=>", v, time.Since(t), err)
		}
	}
}
