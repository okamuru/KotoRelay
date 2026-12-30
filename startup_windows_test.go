package main

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestWindowsStandby(t *testing.T) {
	for _, mode := range []string{"game", "normal", "quality", "context", "contextcpu"} {
		t.Run(mode, func(t *testing.T) {
			a := App{ctx: context.Background(), settings: defaultPrefs()}
			a.settings.Mode = mode
			idle := false
			a.emit = func(event string, value any) {
				if event == "idle" && value == mode {
					idle = true
				}
			}
			a.beginLocked("", "", 0, false)
			defer a.shutdown(a.ctx)
			if !idle || a.boot != nil || a.e.cmd != nil || a.ready != mode {
				t.Fatal("empty request started a model or left the UI loading")
			}
		})
	}
}

func TestWindowsDenied(t *testing.T) {
	for _, code := range []error{windows.ERROR_INVALID_IMAGE_HASH, windows.ERROR_SYSTEM_INTEGRITY_POLICY_VIOLATION, windows.ERROR_ACCESS_DISABLED_BY_POLICY, windows.ERROR_ACCESS_DENIED} {
		if !launchDenied(&os.PathError{Op: "fork/exec", Path: "llama-server.exe", Err: code}) {
			t.Fatal(code)
		}
	}
	if launchDenied(windows.ERROR_FILE_NOT_FOUND) {
		t.Fatal("missing file classified as policy block")
	}
	e := engine{blocked: true}
	for _, mode := range []string{"game", "context", "game"} {
		if !errors.Is(e.start(context.Background(), mode), errEngineDenied) || e.cmd != nil {
			t.Fatal("retried blocked executable")
		}
	}
	e = engine{retryAfter: time.Now().Add(time.Minute)}
	if !errors.Is(e.start(context.Background(), "game"), errEngineStopped) {
		t.Fatal("missing startup backoff")
	}
}
