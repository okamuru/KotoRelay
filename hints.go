package main

import (
	"regexp"
)

// Use the nearest unambiguous domain clue. Never replace a named subject.
var (
	drop     = regexp.MustCompile(`^(また|さっき|今|急に|またまた|もう|なんか|やっぱり|ちょっと|一気に|、| )*(落ちた|落ちてる|落ちてきた|落ちちゃった|落ちまくる|落ちてた)(ね|な|の|よ|よね|わ|じゃん|かも|ぞ|らしい|っぽい|みたい|んだ|んだけど|んか|のか|か|けど|…|!|！|。|？|\?|w| )*$`)
	frame    = regexp.MustCompile(`(?i)\bfps\b|フレームレート|[0-9]fps|FPSが|FPSは`)
	server   = regexp.MustCompile(`(?i)\bservers?\b|サーバ|鯖`)
	downWord = regexp.MustCompile(`(?i)down`)
	plural   = regexp.MustCompile(`(?i)^we`)
	down     = regexp.MustCompile(`(?i)^(i['’]?m|i am|we['’]?re|we are) down[.! ]*$`)
	combat   = regexp.MustCompile(`(?i)reviv|sniper|knocked|i got hit|res me|蘇生|撃たれ|ダウンし`)
	invite   = regexp.MustCompile(`(?i)wanna|want to|up for|join|shall we|let's|let’s|一緒|参加|やる[?？]|遊ぶ[?？]`)
)

func clarify(current string, prior []string, jp bool) string {
	if !jp && drop.MatchString(current) {
		for i := len(prior) - 1; i >= 0; i-- {
			f, r := frame.MatchString(prior[i]), server.MatchString(prior[i])
			if f && r {
				break
			}
			if f {
				return "フレームレートが" + current
			}
			if r {
				return "サーバーが" + current
			}
		}
	}
	if jp && down.MatchString(current) {
		for i := len(prior) - 1; i >= 0; i-- {
			c, q := combat.MatchString(prior[i]), invite.MatchString(prior[i])
			if c && q {
				break
			}
			if c {
				return downWord.ReplaceAllString(current, "knocked down")
			}
			if q {
				who := "I"
				if plural.MatchString(current) {
					who = "We"
				}
				return who + "’ll join you" + current[downWord.FindStringIndex(current)[1]:]
			}
		}
	}
	return current
}
