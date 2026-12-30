package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestHistorySwitch(t *testing.T) {
	for _, mode := range []string{"context", "contextcpu"} {
		t.Run(mode, func(t *testing.T) {
			p := defaultPrefs()
			if err := json.Unmarshal([]byte(`{"Mode":"context","Watch":"double","Lang":"en","Guard":true,"Expand":true}`), &p); err != nil || !p.UseHistory || !p.Expand {
				t.Fatal("existing settings", err, p)
			}
			p.Mode = mode
			a := &App{settings: p}
			if !a.remember("サーバーが不安定") || len(a.previous(10, "また落ちた")) != 1 {
				t.Fatal("missing previous message")
			}
			p.UseHistory = false
			if !a.applyPrefs(p) || a.mode() != mode || len(a.history.messages) != 0 || a.history.owner != 0 || !a.history.last.IsZero() {
				t.Fatal("disable did not clear history or changed model")
			}
			if a.remember("秘密") || a.previous(11, "test") != nil || a.history.owner != 0 {
				t.Fatal("history while off")
			}
			b, _ := json.Marshal(a.settings)
			loaded := defaultPrefs()
			if json.Unmarshal(b, &loaded) != nil || loaded != p {
				t.Fatal("preference not retained")
			}
			p.UseHistory = true
			if !a.applyPrefs(p) || len(a.previous(11, "test")) != 0 || !a.remember("new") {
				t.Fatal("re-enabled with old messages")
			}
			a.guarded = true
			if a.remember("game") || a.previous(11, "test") != nil {
				t.Fatal("game override")
			}
		})
	}
	for _, mode := range []string{"quality", "normal", "game"} {
		a := &App{settings: Prefs{Mode: mode, UseHistory: true}}
		if a.remember("none") || a.previous(0, "test") != nil {
			t.Fatal(mode)
		}
	}
}

func TestHistoryModel(t *testing.T) {
	dir := os.Getenv("KOTO_TEST_RESOURCES")
	if dir == "" {
		t.Skip("requires local Qwen3")
	}
	home, _ := os.UserConfigDir()
	base = dir
	data = filepath.Join(home, "KotoRelay")
	p := defaultPrefs()
	p.Mode = "context"
	a := &App{settings: p}
	defer a.e.stop()
	ctx := context.Background()
	if err := a.e.start(ctx, p.Mode); err != nil {
		t.Fatal(err)
	}
	process := a.e.cmd
	a.remember("The server is down.")
	for _, enabled := range []bool{true, false, true} {
		p.UseHistory = enabled
		a.applyPrefs(p)
		current := "また落ちた。"
		prior := a.previous(0, current)
		result, err := a.e.contextualTranslation(ctx, current, false, prior)
		t.Logf("history=%t prior=%v text=%s => %s", enabled, prior, current, result)
		if err != nil || result == "" || a.e.cmd != process {
			t.Fatal(err)
		}
		if a.remember(current) != enabled {
			t.Fatal("history commit mismatch")
		}
	}
}
