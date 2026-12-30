package main

import (
	"regexp"
	"strings"
)

// Light translation models can interpret Japanese software terms spatially.
// Only disambiguate a background process with both a software subject and a
// performance symptom, and only within a single sentence.
var (
	sentence      = regexp.MustCompile("[^。！？!?\\n]+[。！？!?]?")
	performance   = regexp.MustCompile("(?i)FPS|フレームレート|ゲーム|カクつ|カクカク|ラグ|重く|重い|処理落ち|遊べ|プレイ|GPU|CPU|メモリ")
	processPhrase = regexp.MustCompile(`(?i)(^|[ 　、,])(?:後ろ|うしろ|裏|バックグラウンド)で[ 　]*(AI|LLM|OBS|AIモデル|言語モデル|翻訳モデル|Discord|Chrome|Steam|ブラウザ|ブラウザー|[ぁ-んァ-ヶ一-龠a-z0-9]{0,12}(?:ソフト|アプリ|ツール|プロセス))[ 　]*が?[ 　]*(?:動いて|走って|起動して|実行されて)(?:いる|る)(せいで|から|ので|と|せいか)`)
	badPlay       = regexp.MustCompile(`(?:遊べた|プレイできた|プレーできた)(?:もん|もの)(?:じゃない|ではない|じゃねえ|じゃねぇ)(?:わ|よ|な|ね|ぞ|です)?([。！!])?$`)
	lagComplaint  = regexp.MustCompile(`^ラグが(ひどくて|酷くて|ひどすぎて|酷すぎて|やばくて|ヤバくて)[、, ]*$`)
)

func normalizeChat(s string) string {
	return sentence.ReplaceAllStringFunc(s, func(part string) string {
		if !performance.MatchString(part) {
			return part
		}
		part = processPhrase.ReplaceAllString(part, "${1}${2}がバックグラウンドで実行されている${3}")
		idx := badPlay.FindStringSubmatchIndex(part)
		if idx == nil {
			return part
		}
		pre := part[:idx[0]]
		end := "。"
		if idx[2] >= 0 {
			end = part[idx[2]:]
		}
		if lagComplaint.MatchString(pre) {
			return "ゲームの" + strings.TrimRight(pre, "、, ") + "、まともにプレイできない" + end
		}
		if !strings.Contains(pre, "バックグラウンド") && !strings.Contains(pre, "ゲーム") &&
			!strings.Contains(pre, "ラグ") && !strings.Contains(pre, "カク") && !strings.Contains(pre, "処理落ち") &&
			!strings.Contains(strings.ToUpper(pre), "FPS") {
			return part
		}
		pre = strings.TrimRight(pre, " 　")
		// Keep the causal relation while avoiding an ambiguous colloquial ending.
		if strings.HasSuffix(pre, "バックグラウンドで実行されているせいで") {
			pre = strings.TrimSuffix(pre, "せいで") + "ので"
		}
		if strings.HasSuffix(pre, "で") || strings.HasSuffix(pre, "て") || strings.HasSuffix(pre, "から") {
			pre += "、"
		}
		if strings.Contains(pre, "ゲーム") || strings.HasSuffix(pre, "を") || strings.HasSuffix(pre, "が") || strings.HasSuffix(pre, "は") {
			return pre + "まともにプレイできない" + end
		}
		return pre + "ゲームがまともに遊べない" + end
	})
}
