package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLanguage(t *testing.T) {
	for s, w := range map[string]bool{"hello": false, "@test 今日もやる？": true, "あと5分": true, "see https://test.jp/資料": false, "<@12> ping": false, "GG": false, "ＤＬＣ入れた？": true} {
		if ja(s) != w {
			t.Error(s)
		}
	}
}
func TestChat(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sample" {
			t.Error("token")
		}
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if r.URL.Path == "/completion" {
			if !strings.Contains(body["prompt"].(string), "English (en) to Japanese (ja)") {
				t.Error("prompt")
			}
			fmt.Fprint(w, `{"content":"こんにちは"}`)
			return
		}
		hits++
		fmt.Fprint(w, `{"choices":[{"message":{"content":"hello"},"finish_reason":"stop"}]}`)
	}))
	defer srv.Close()
	e := engine{url: srv.URL, key: "sample", mode: "game"}
	v, err := e.translate(context.Background(), "こんにちは <@12345> https://example.com \x60code\x60", false)
	if err != nil || v != "hello <@12345> https://example.com \x60code\x60" || hits != 1 {
		t.Error(v, err, hits)
	}
	v, err = e.translate(context.Background(), "BRB", true)
	if err != nil || v != "すぐ戻るね" || hits != 1 {
		t.Error("chat shorthand")
	}
	e.mode = "quality"
	v, err = e.translate(context.Background(), "hi", true)
	if err != nil || v != "こんにちは" {
		t.Error("quality")
	}
}

func TestCopyPair(t *testing.T) {
	now := time.Now()
	for _, v := range []struct {
		ms         int
		app        uint64
		held, want bool
	}{{165, 1, true, true}, {1100, 1, true, false}, {240, 2, true, false}, {35, 1, true, false}, {155, 1, false, false}} {
		var c copies
		if c.accept(now, 1, v.held) {
			t.Fatal("single copy")
		}
		if got := c.accept(now.Add(time.Duration(v.ms)*time.Millisecond), v.app, false); got != v.want {
			t.Error(v, got)
		}
		if c.accept(now.Add(300*time.Millisecond), v.app, false) && v.want {
			t.Fatal("duplicate")
		}
	}
}
