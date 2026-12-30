package main

import (
	_ "embed"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// English game labels, our Japanese renderings and input aliases. The app
// never reads the game installation, save files or Discord message logs.
//
//go:embed stormworks.tsv
var stormData string

func (a *App) StormDictionary() string { return stormData }

type term struct{ group, en, ja string }
type swWord struct {
	label []rune
	t     term
}
type swIndex map[rune][]swWord
type swHit struct {
	start, end int
	t          term
}

var swWords = buildIndex()

func buildIndex() [2]swIndex {
	stormData = strings.ReplaceAll(stormData, "\r\n", "\n")
	idx := [2]swIndex{{}, {}}
	for _, line := range strings.Split(strings.TrimSpace(stormData), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			panic("invalid glossary row")
		}
		t := term{fields[0], strings.Split(fields[1], "|")[0], strings.Split(fields[2], "|")[0]}
		for j, field := range fields[1:] {
			for _, word := range strings.Split(field, "|") {
				r := []rune(strings.ToLower(word))
				idx[j][r[0]] = append(idx[j][r[0]], swWord{r, t})
			}
		}
	}
	return idx
}
func wordChar(r rune) bool { return r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') }
func sameWord(rs []rune, i int, w []rune) bool {
	n := i + len(w)
	if n > len(rs) || i > 0 && wordChar(rs[i-1]) && wordChar(rs[i]) || n < len(rs) && wordChar(rs[n-1]) && wordChar(rs[n]) {
		return false
	}
	for j, c := range w {
		if unicode.ToLower(rs[i+j]) != c {
			return false
		}
	}
	return true
}

var swClue = regexp.MustCompile(`(?i)スト[わワ]|すとわ|ストームワークス|マイコン|コンポジット|コンポジ信号|モジュラー?エンジン|モジュエン|物理センサ|ロボピボ|ベロピボ|ピボット|ビークル|ワークベンチ|マージツール|ゲオメタ|マグオール|謎力|ストームワーカー|ワクショ|ロジックノード|\bstormworks\b|\bgeometa\b|\bmicro-?controllers?\b|\b(?:robotic|velocity) pivot\b|\bmodular engines?\b|\bphysics sensor\b|\bcomposite (?:read|write|signal|node)\b|\bworkbench\b|\bmag all\b|\b(?:FCS|CIWS|SARH|ARH|RPS|RAC)\b|射撃管制|対空砲|弾道計算|レーダー|近接信管|ワールド座標|水密|TPSが落ち|ロジック接続`)
var travel = regexp.MustCompile(`(?i)集合|向か|基地|飛行場|空港|空軍|桟橋|港|発進|滑走路|格納庫|離陸|着陸|待ち合わせ|\b(?:meet at|meet up at|fly to|hangar|runway|airbase|dock|spawn at|land at|take off from)\b`)

func swPlan(s string, jp bool, prior []string) ([]swHit, bool) {
	idx := swWords[1]
	if jp {
		idx = swWords[0]
	}
	rs := []rune(s)
	var hits []swHit
	strong := swClue.MatchString(s)
	for i := 0; i < len(rs); {
		var best swWord
		for _, w := range idx[unicode.ToLower(rs[i])] {
			if len(w.label) > len(best.label) && sameWord(rs, i, w.label) {
				best = w
			}
		}
		if len(best.label) == 0 {
			i++
			continue
		}
		end := i + len(best.label)
		if jp {
			switch best.t.en {
			case "And", "Or", "Not", "Xor", "Add", "Subtract", "Divide", "Multiply", "Light", "Block", "Bed", "Window", "Clock", "Seat", "Door", "Camera", "Monitor", "Function", "Counter", "turns":
				if len(rs) != len(best.label) {
					i = end
					continue
				}
			}
		}
		hits = append(hits, swHit{i, end, best.t})
		if best.t.group == "map" {
			word := string(rs[i:end])
			switch strings.ToLower(word) {
			case "harrison", "sawyer", "o'neill", "oneill", "ハリソン", "オニール", "ソーヤー", "ソイヤー":
				strong = strong || travel.MatchString(s)
			case "wind farm", "north harbor", "fishing village", "ghost town", "漁村", "風力発電所", "北港", "ゴーストタウン":
			default:
				strong = true
			}
		}
		if best.t.group == "part" && (len(best.label) >= 8 && !jp || jp && strings.Count(best.t.en, " ") >= 2) {
			strong = true
		}
		i = end
	}
	if len(hits) == 0 {
		return nil, false
	}
	if !strong {
		for _, v := range prior {
			if swClue.MatchString(protected.ReplaceAllString(v, "")) {
				strong = true
				break
			}
		}
	}
	if !strong {
		return nil, false
	}
	return hits, len(hits) == 1 && hits[0].start == 0 && hits[0].end == len(rs)
}

func (h swHit) target(jp bool) string {
	if jp {
		return h.t.ja
	}
	return h.t.en
}

// Send only the terms in this line. Protect place names using the same
// verified placeholders that preserve Discord mentions and code.
func stormInput(s string, jp bool, prior []string, saved *[]string) (string, string, bool) {
	hits, exact := swPlan(s, jp, prior)
	if exact {
		return hits[0].target(jp), "", true
	}
	if len(hits) == 0 {
		return s, "", false
	}
	rs := []rune(s)
	var main, hints strings.Builder
	seen := map[string]bool{}
	pos := 0
	for _, hit := range hits {
		raw := string(rs[hit.start:hit.end])
		value := hit.target(jp)
		if hit.t.group == "map" || hit.t.en == "Stormworks" {
			main.WriteString(string(rs[pos:hit.start]))
			if saved != nil && len(*saved) < 16 {
				fmt.Fprintf(&main, "[K%d]", len(*saved))
				*saved = append(*saved, value)
			} else {
				main.WriteString(value)
			}
			pos = hit.end
		} else if !seen[raw] && len(seen) < 8 {
			fmt.Fprintf(&hints, " %s = %s.", raw, value)
			seen[raw] = true
		}
	}
	main.WriteString(string(rs[pos:]))
	return main.String(), "\nUse these Stormworks translations where applicable." + hints.String(), false
}

// Translation-only models can render glossary prompts literally. Normalize
// specific names in the source instead of passing additional instructions.
func stormLite(s string, jp bool) (string, bool) {
	hits, exact := swPlan(s, jp, nil)
	if exact {
		return hits[0].target(jp), true
	}
	if len(hits) == 0 {
		return s, false
	}
	rs := []rune(s)
	var out strings.Builder
	pos := 0
	for _, h := range hits {
		if h.t.group == "slang" || (h.t.group == "term" && h.t.en != "Stormworks" && h.t.en != "microcontroller" && h.t.en != "modular engine" && h.t.en != "composite signal" && h.t.en != "fire control system") {
			continue
		}
		out.WriteString(string(rs[pos:h.start]))
		out.WriteString(h.target(jp))
		pos = h.end
	}
	out.WriteString(string(rs[pos:]))
	return out.String(), false
}

var leadingMention = regexp.MustCompile(`^(?:(?:<@!?[0-9]+>|@[a-zA-Z0-9_.-]+)[ \t]+)+`)
