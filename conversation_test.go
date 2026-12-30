package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRollingChat(t *testing.T) {
	var c conversation
	now := time.Now()
	c.snapshot(now, 10, "intro")
	for i := 0; i < 8; i++ {
		c.add(fmt.Sprint(i), now)
	}
	c.add("7", now)
	if got := strings.Join(c.snapshot(now, 10, "new"), ""); got != "34567" {
		t.Fatal(got)
	}
	if got := strings.Join(c.snapshot(now, 10, "7"), ""); got != "3456" {
		t.Fatal(got)
	}
	if len(c.snapshot(now, 11, "A")) != 0 {
		t.Fatal("foreign app")
	}
	c.add("hello", now)
	if c.expire(now.Add(299*time.Second)) || !c.expire(now.Add(300*time.Second)) || len(c.messages) != 0 {
		t.Fatal("expired")
	}
	if modelFor("context") != modelFor("contextcpu") || modelFor("quality") == modelFor("context") {
		t.Fatal("model choice")
	}
}
func TestConversationModel(t *testing.T) {
	dir := os.Getenv("KOTO_TEST_RESOURCES")
	if dir == "" {
		t.Skip("local integration")
	}
	home, _ := os.UserConfigDir()
	data = filepath.Join(home, "KotoRelay")
	base = dir
	mode := os.Getenv("KOTO_CHAT_MODE")
	if mode == "" {
		mode = "context"
	}
	var e engine
	defer e.stop()
	ctx := context.Background()
	if err := e.start(ctx, mode); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("context_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases [][]json.RawMessage
	if err = json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	for i, row := range cases {
		var target, s string
		var history []string
		json.Unmarshal(row[0], &target)
		json.Unmarshal(row[1], &history)
		json.Unmarshal(row[2], &s)
		if mode == "contextcpu" && i > 1 {
			break
		}
		start := time.Now()
		v, err := e.contextualTranslation(ctx, s, target == "Japanese", history)
		t.Logf("%d %v / %s => %s (%d ms)", i, history, s, v, time.Since(start).Milliseconds())
		low := strings.ToLower(v)
		switch i {
		case 0:
			if !strings.Contains(v, "参加") && !strings.Contains(v, "行く") && !strings.Contains(v, "いいよ") {
				t.Error("invitation", v)
			}
		case 1:
			if !strings.Contains(v, "倒") && !strings.Contains(v, "ダウン") && !strings.Contains(v, "やられ") {
				t.Error("combat", v)
			}
		case 4:
			if !strings.Contains(low, "server") {
				t.Error("server", v)
			}
		case 5:
			if !strings.Contains(low, "fps") && !strings.Contains(low, "frame") {
				t.Error("fps", v)
			}
		case 6:
			if !strings.Contains(low, "background") || !strings.Contains(low, "play") || !strings.Contains(low, "ai") {
				t.Error("background", v)
			}
		case 7:
			if strings.Contains(v, "お前") {
				t.Error("tone", v)
			}
		case 9:
			if !strings.Contains(v, "<@123>") || !strings.Contains(v, "https://example.org/") {
				t.Error("mask", v)
			}
		case 11:
			if !ja(v) {
				t.Error("instruction followed", v)
			}
		}
		if err != nil || v == "" || strings.Contains(v, "[K") || strings.Contains(v, "100%") {
			t.Error(err, v)
		}
	}
}

func TestClues(t *testing.T) {
	for _, v := range []struct {
		msg, prev, expected string
		jp                  bool
	}{
		{"I'm down.", "Want to join us?", "I’ll join you.", true},
		{"we're down!", "Can someone revive you?", "we're knocked down!", true},
		{"I'm down.", "Want to revive them?", "I'm down.", true},
		{"I'm down.", "Hello", "I'm down.", true},
		{"また落ちた。", "サーバーどう？", "サーバーがまた落ちた。", false},
		{"また落ちた。", "FPSどう？", "フレームレートがまた落ちた。", false},
		{"また落ちた。", "サーバー側のFPS", "また落ちた。", false},
		{"味方が落ちた。", "サーバーどう？", "味方が落ちた。", false},
	} {
		if got := clarify(v.msg, []string{v.prev}, v.jp); got != v.expected {
			t.Errorf("%s + %s => %s", v.prev, v.msg, got)
		}
	}
	if !echoesPrior("hi", "7時にこんにちは", []string{"At 7"}) || echoesPrior("At 7", "7時に", []string{"At 7"}) {
		t.Error("numbers")
	}
	var c conversation
	now := time.Now()
	c.add(strings.Repeat("猫", 600), now)
	c.add(strings.Repeat("犬", 600), now)
	if len(c.snapshot(now, 0, "next")) != 1 {
		t.Fatal("budget")
	}
	if !cpuMode("contextcpu") || cpuMode("context") || !cpuMode("game") {
		t.Fatal("processor")
	}
}
