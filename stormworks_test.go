package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStormGlossary(t *testing.T) {
	counts := map[string]int{}
	for _, row := range strings.Split(strings.TrimSpace(stormData), "\n") {
		f := strings.Split(row, "\t")
		if len(f) != 3 || f[1] == "" || f[2] == "" {
			t.Fatal(row)
		}
		counts[f[0]]++
	}
	t.Log(counts)
	if counts["part"] != 707 || counts["map"] != 185 {
		t.Fatal(counts)
	}
	for _, ex := range []struct {
		src, want string
		jp        bool
	}{
		{"カモド港", "Terminal Camodo", false}, {"ハリソン基地", "Harrison Airbase", false}, {"スパケ", "Terminal Spycakes", false}, {"オニール基地", "ONeill Airbase", false}, {"ストわ", "Stormworks", false}, {"マイコン", "microcontroller", false}, {"physics sensor", "物理センサー", true}, {"Terminal Spycakes", "スパイケーキターミナル", true},
	} {
		got, _, exact := stormInput(ex.src, ex.jp, nil, nil)
		if !exact || got != ex.want {
			t.Errorf("%q => %q", ex.src, got)
		}
	}
	for _, s := range []string{"I saw Harrison yesterday.", "MC is my favorite game", "Let's play later.", "I ate an apple and a pear.", "I like Sawyer's book.", "Can you hear me?"} {
		text, h, _ := stormInput(s, true, nil, nil)
		if text != s || h != "" {
			t.Errorf("non-game trigger %s => %s %s", s, text, h)
		}
	}
}
func TestStormModel(t *testing.T) {
	dir := os.Getenv("KOTO_TEST_RESOURCES")
	if dir == "" {
		t.Skip("local Qwen3")
	}
	home, _ := os.UserConfigDir()
	data = filepath.Join(home, "KotoRelay")
	base = dir
	var e engine
	e.storm = true
	defer e.stop()
	ctx := context.Background()
	mode := os.Getenv("SW_MODE")
	if mode == "" {
		mode = "context"
	}
	if err := e.start(ctx, mode); err != nil {
		t.Fatal(err)
	}
	for _, ex := range []struct{ s, first, second string }{
		{"ハリソン基地の格納庫で集合しよう", "Harrison Airbase", "hangar"},
		{"カモド港からスパケまで船で行こう", "Terminal Camodo", "Terminal Spycakes"},
		{"ストわのマイコン直したよ", "Stormworks", "microcontroller"},
		{"物理センサーの出力をマイコンにつないで", "physics sensor", "microcontroller"},
		{"Let's meet at Terminal Spycakes.", "スパイケーキ", ""},
		{"Fly from Harrison Airbase to O'Neill Airbase.", "ハリソン", "オニール"},
		{"<@123> ハリソン基地で集合！", "Harrison Airbase", "<@123>"},
	} {
		v, err := e.documentPart(ctx, ex.s, !ja(ex.s))
		t.Logf("%s => %s", ex.s, v)
		if strings.Contains(v, "[K") {
			t.Error("marker leak", v)
		}
		if err != nil || !strings.Contains(strings.ToLower(v), strings.ToLower(ex.first)) || !strings.Contains(strings.ToLower(v), strings.ToLower(ex.second)) {
			t.Error(ex.s, err)
		}
	}
}
