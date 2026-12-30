package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = "裏でAIが走ってるせいでプレイできたもんじゃないよ"

func TestJapaneseChat(t *testing.T) {
	for s, w := range map[string]string{
		sample: "AIがバックグラウンドで実行されているので、ゲームがまともに遊べない。",
		"裏で録画ソフト動いてるせいで遊べたもんじゃない": "録画ソフトがバックグラウンドで実行されているので、ゲームがまともに遊べない。",
		"裏でChromeが走ってるとFPSが落ちる":   "Chromeがバックグラウンドで実行されているとFPSが落ちる",
		"ラグが酷くて遊べたもんじゃないよ":        "ゲームのラグが酷くて、まともにプレイできない。",
	} {
		if got := normalizeChat(s); got != w || normalizeChat(got) != w {
			t.Errorf("%s => %s", s, got)
		}
	}
	for _, s := range []string{"後ろで子供が遊んでる", "後ろでAIが動いてるのが見える", "後ろで敵AIが動いてるせいで遊べたもんじゃないわ", "ゲームの後ろで誰かが動いてる", "公園が暑くて遊べたもんじゃない", "後ろでAI動いてる。ゲームの話をしよう", "後ろでAI動いてるせいで飼い猫が驚いた", "遊べたもんじゃない？"} {
		if normalizeChat(s) != s {
			t.Error(s)
		}
	}
}

func TestChatModels(t *testing.T) {
	dir := os.Getenv("KOTO_TEST_RESOURCES")
	if dir == "" {
		t.Skip("local model check")
	}
	base = dir
	home, _ := os.UserConfigDir()
	data = filepath.Join(home, "KotoRelay")
	var e engine
	defer e.stop()
	for _, mode := range []string{"normal", "game", "quality"} {
		if mode == "quality" && !installed() {
			continue
		}
		ctx := context.Background()
		if err := e.start(ctx, mode); err != nil {
			t.Fatal(mode, err)
		}
		for _, s := range []string{sample, "裏で録画ソフト動いてるせいで遊べたもんじゃない", "ラグが酷くて遊べたもんじゃないよ"} {
			v, err := e.translate(ctx, s, false)
			t.Log(mode, s, "=>", v)
			if err != nil {
				t.Error(err)
			}
			low := strings.ToLower(v)
			if s == sample && (!strings.Contains(low, "background") || !strings.Contains(low, "ai") || !strings.Contains(low, "play") || strings.Contains(low, "my head") || strings.Contains(low, "my background")) {
				t.Error("meaning lost", mode, v)
			}
		}
	}
}
