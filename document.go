package main

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const chatLimit = 600
const documentLimit = 50000

// Keep line endings, indentation and protected literals outside the model.
// An input may include thousands of short lines, so never rescan its entire tail.
var literalBlock = regexp.MustCompile("(?s)\x60\x60\x60.*?\x60\x60\x60|" + protected.String() + "|[\\r\\n]+")

type segment struct {
	text      string
	translate bool
	space     bool
}

// Prefer sentence endings, then clause boundaries and word breaks.
func cutAt(r []rune, limit int) int {
	if len(r) <= limit {
		return len(r)
	}
	clause, space := 0, 0
	for i := limit; i > 0; i-- {
		c := r[i-1]
		if strings.ContainsRune("。！？", c) || (strings.ContainsRune(".!?", c) && unicode.IsSpace(r[i])) {
			return i
		}
		if clause == 0 && strings.ContainsRune("、，；,;:", c) {
			clause = i
		}
		if space == 0 && unicode.IsSpace(r[i]) {
			space = i
		}
	}
	if clause > limit/2 {
		return clause
	}
	if space > 0 {
		return space
	}
	return limit
}
func planText(s string, jp bool) []segment {
	parts := make([]segment, 0, len(s)/300+1)
	raw := func(x string) {
		if x != "" {
			parts = append(parts, segment{text: x})
		}
	}
	plain := func(x string) {
		limit := 260
		if jp {
			limit = 460
		}
		r := []rune(x)
		join := false
		for len(r) > 0 {
			n := cutAt(r, limit)
			chunk := string(r[:n])
			trim := strings.TrimSpace(chunk)
			if strings.IndexFunc(trim, unicode.IsLetter) < 0 {
				raw(chunk)
				join = false
			} else {
				left := len(chunk) - len(strings.TrimLeftFunc(chunk, unicode.IsSpace))
				raw(chunk[:left])
				parts = append(parts, segment{text: trim, translate: true, space: join && left == 0})
				raw(chunk[left+len(trim):])
				join = !jp && left+len(trim) == len(chunk)
			}
			r = r[n:]
		}
	}
	start := 0
	for _, pos := range literalBlock.FindAllStringIndex(s, -1) {
		plain(s[start:pos[0]])
		raw(s[pos[0]:pos[1]])
		start = pos[1]
	}
	plain(s[start:])
	return parts
}

type documentProgress struct {
	ID          uint64
	Done, Total int
	Text        string
}
type translatePart func(context.Context, string, bool) (string, error)

var errTokenLimit = errors.New("output limit")

// Retry a slow or truncated chunk in smaller parts. Never retry user cancellation.
func translateSized(ctx context.Context, s string, jp bool, tr translatePart, depth int) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	v, err := tr(ctx, s, jp)
	if err == nil || ctx.Err() != nil || depth >= 2 || (!errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, errTokenLimit)) {
		return v, err
	}
	r := []rune(s)
	if len(r) < 80 {
		return "", err
	}
	n := cutAt(r, len(r)/2)
	if n < len(r)/4 {
		n = len(r) / 2
	}
	left, right := strings.TrimSpace(string(r[:n])), strings.TrimSpace(string(r[n:]))
	if left == "" || right == "" {
		return "", err
	}
	a, err := translateSized(ctx, left, jp, tr, depth+1)
	if err != nil {
		return "", err
	}
	b, err := translateSized(ctx, right, jp, tr, depth+1)
	if err != nil {
		return "", err
	}
	sep := ""
	if !jp || unicode.IsSpace(r[n]) || unicode.IsSpace(r[n-1]) {
		sep = " "
	}
	return a + sep + b, nil
}

// Each prompt is independent from Discord history. Repeated lines are cached
// only until this document finishes. Return the completed prefix on failure.
func translateDocument(ctx context.Context, s string, jp bool, translate translatePart, report func(int, int, string)) (string, error) {
	parts := planText(s, jp)
	total, done := 0, 0
	for _, p := range parts {
		if p.translate {
			total++
		}
	}
	cache := make(map[string]string)
	var out strings.Builder
	last := time.Now()
	report(0, total, "")
	for _, p := range parts {
		if err := ctx.Err(); err != nil {
			return out.String(), err
		}
		if !p.translate {
			out.WriteString(p.text)
			continue
		}
		v, ok := cache[p.text]
		if !ok {
			var err error
			v, err = translateSized(ctx, p.text, jp, translate, 0)
			if err != nil {
				return out.String(), err
			}
			if strings.TrimSpace(v) == "" {
				return out.String(), errors.New("empty segment")
			}
			cache[p.text] = v
		}
		if err := ctx.Err(); err != nil {
			return out.String(), err
		}
		if p.space {
			out.WriteByte(' ')
		}
		out.WriteString(v)
		done++
		if done == 1 || time.Since(last) > 200*time.Millisecond {
			report(done, total, out.String())
			last = time.Now()
		}
	}
	return out.String(), nil
}
func (e *engine) documentPart(ctx context.Context, s string, jp bool) (string, error) {
	if contextual(e.mode) {
		return e.contextualTranslation(ctx, s, jp, nil)
	}
	return e.translate(ctx, s, jp)
}
func (a *App) document(ctx context.Context, id uint64, s string, jp bool) (string, error) {
	return translateDocument(ctx, s, jp, a.e.documentPart, func(done, total int, text string) {
		if ctx.Err() == nil {
			a.emit("progress", documentProgress{ID: id, Done: done, Total: total, Text: text})
		}
	})
}
func cleanInput(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if utf8.RuneCountInString(s) <= chatLimit || strings.TrimSpace(s) == "" {
		return strings.TrimSpace(s)
	}
	return s
}
func previewText(s string) string {
	if utf8.RuneCountInString(s) <= chatLimit {
		return s
	}
	return string([]rune(s)[:chatLimit]) + "…"
}
