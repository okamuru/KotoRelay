package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestDocumentBoundaries(t *testing.T) {
	for _, input := range []string{strings.Repeat("あいうえお。", 8333) + "🌐🌐", strings.Repeat("word and text! ", 3333) + "X", strings.Repeat("🦊", 50000), strings.Repeat("あ", 50000), "\n \t<@123>\n\nhttps://example.org/hello \x60test\x60\n\x60\x60\x60go\nabc\n\x60\x60\x60\n", "空白  \n  abc\txyz\n"} {
		var b strings.Builder
		for _, part := range planText(input, !ja(input)) {
			if part.translate && (!utf8.ValidString(part.text) || utf8.RuneCountInString(part.text) > 460 || strings.ContainsAny(part.text, "\n\r")) {
				t.Fatalf("bad segment %q", part.text)
			}
			b.WriteString(part.text)
		}
		if b.String() != input {
			t.Fatal("lost input")
		}
	}
	if utf8.RuneCountInString(cleanInput(strings.Repeat("😀\r\n", 25000))) != 50000 {
		t.Fatal("CRLF")
	}
	if utf8.RuneCountInString(cleanInput(strings.Repeat("a", 50001))) != 50001 {
		t.Fatal("truncated oversized input")
	}
	a := &App{settings: defaultPrefs()}
	a.settings.Mode = "context"
	if a.remember(strings.Repeat("x", 601)) || len(a.history.messages) > 0 {
		t.Fatal("document entered chat history")
	}
}
func TestDocument50k(t *testing.T) {
	var source strings.Builder
	for i := 0; i < 5000; i++ {
		fmt.Fprintf(&source, "Test%05d\n", i)
	}
	calls := 0
	if source.Len() != documentLimit {
		t.Fatal(source.Len())
	}
	translate := func(_ context.Context, s string, jp bool) (string, error) {
		calls++
		return strings.ReplaceAll(s, "Test", "翻訳"), nil
	}
	result, err := translateDocument(context.Background(), source.String(), true, translate, func(d, n int, s string) {
		if n != 5000 || d > n {
			t.Fatal("progress")
		}
	})
	if err != nil || result != strings.ReplaceAll(source.String(), "Test", "翻訳") || calls != 5000 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
	t.Log("50,000 input characters, 5,000 unique lines, original line order and breaks verified with stub translator")
}
func TestDocumentCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	tr := func(_ context.Context, s string, jp bool) (string, error) {
		calls++
		if calls == 2 {
			cancel()
		}
		return "訳", nil
	}
	v, err := translateDocument(ctx, "Start\nStart\nNext\nEnd", true, tr, func(int, int, string) {})
	if !errors.Is(err, context.Canceled) || v != "訳\n訳\n" || calls != 2 {
		t.Fatal(v, err, calls)
	}
}
func TestDocumentModel(t *testing.T) {
	dir := os.Getenv("KOTO_TEST_RESOURCES")
	if dir == "" {
		t.Skip("local Qwen3")
	}
	home, _ := os.UserConfigDir()
	data = filepath.Join(home, "KotoRelay")
	base = dir
	var e engine
	defer e.stop()
	ctx := context.Background()
	if err := e.start(ctx, "context"); err != nil {
		t.Fatal(err)
	}
	for _, spec := range []struct {
		line string
		jp   bool
	}{{"Can you hear me?\n", true}, {"今から一緒に遊ぶ？\n", false}} {
		line := spec.line
		n := documentLimit / utf8.RuneCountInString(line)
		s := strings.Repeat(line, n) + strings.Repeat("🌐", documentLimit-n*utf8.RuneCountInString(line))
		start := time.Now()
		calls := 0
		tr := func(ctx context.Context, s string, jp bool) (string, error) {
			calls++
			return e.documentPart(ctx, s, jp)
		}
		v, err := translateDocument(ctx, s, spec.jp, tr, func(int, int, string) {})
		first, _, _ := strings.Cut(v, "\n")
		if err != nil || calls != 1 || ja(first) != spec.jp || strings.Count(v, "\n") != n || strings.Count(v, first) != n || utf8.RuneCountInString(s) != 50000 {
			t.Fatal(err, calls, n, first)
		}
		t.Logf("%d chars, %d repeated lines, %d inference (reused within job), %q => %q, %s", utf8.RuneCountInString(s), n, calls, line, first, time.Since(start))
	}
}

func TestDocumentProse(t *testing.T) {
	dir := os.Getenv("KOTO_TEST_RESOURCES")
	if dir == "" {
		t.Skip("local Qwen3")
	}
	home, _ := os.UserConfigDir()
	data = filepath.Join(home, "KotoRelay")
	base = dir
	var e engine
	defer e.stop()
	ctx := context.Background()
	if err := e.start(ctx, "context"); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{
		`I spent most of the afternoon trying to work out why my game kept freezing. At first I thought it was the new map because everything was fine in the lobby. Then I noticed it happened on the old map too, but only when I had the translation app running in the background. I switched it to the small CPU model, restarted the match, and the problem went away.

If you want to try it tonight, download the update before we get online. You can leave the chat setting turned off while you translate the patch notes. We can compare the results once everyone is in the voice channel. I'll bring the truck if someone else can drive the rescue boat. Let's meet at the north dock at 8 and test the new engine before we invite everyone else.`,
		`今日は夕方からずっと、ゲームが突然重くなる原因を探していた。最初は昨日追加したマップのせいだと思ったんだよね。ロビーでは普通に動くし、友達のパソコンでは同じ場所でも問題がないらしい。ところが、いつも遊んでいる古いマップに戻しても、数分おきに画面が一瞬止まる。昨日と違うことといえば、英語のチャットを読めるように翻訳アプリを裏で起動したことくらいだった。試しにゲーム中だけ軽いモデルに切り替えてみたら、ようやくまともに遊べるようになったよ。

今夜みんなで試すなら、先にアップデートを済ませておいてほしい。更新内容はかなり長いから、全部読む時間がなければ船のエンジンに関するところだけ確認してくれれば大丈夫。前のバージョンでは冷却水の配管が一本つながっていなかったんだけど、今はちゃんと直してある。タンクの容量はそのままにして、燃料の残量が少なくなったときに警告灯が点くようにした。出発前に一度だけ動作を確認しておきたいな。

集合場所は北側の桟橋にしよう。海が荒れている場合は港の中で試して、天気がよくなってから外へ出るつもりだよ。トラックは自分が持っていくから、誰か救助艇の運転をお願いできるかな。無線の周波数は前回と同じでいいと思う。もし声が聞こえなかったら、ゲームを再起動する前に入力デバイスの設定を確認してみて。全員が揃ったら、まずは近くの島まで往復して、帰ってから燃料がどのくらい減ったか比べよう。テストが終わるまでは元のデータも残しておいてね。`,
	} {
		start := time.Now()
		calls := 0
		tr := func(ctx context.Context, s string, jp bool) (string, error) {
			calls++
			return e.documentPart(ctx, s, jp)
		}
		v, err := translateDocument(ctx, s, !ja(s), tr, func(int, int, string) {})
		t.Logf("%d chars, %d calls, %s => %s", utf8.RuneCountInString(s), calls, time.Since(start), v)
		if err != nil || calls < 2 || len(v) == 0 || ja(s) == ja(v) || utf8.RuneCountInString(s) <= 600 || strings.Count(v, "\n\n") < strings.Count(s, "\n\n") {
			t.Fatal(err)
		}
	}
}

func TestRetrySmaller(t *testing.T) {
	for _, cause := range []error{context.DeadlineExceeded, errTokenLimit} {
		input := strings.Repeat("あ", 200)
		calls := 0
		tr := func(ctx context.Context, s string, jp bool) (string, error) {
			calls++
			if utf8.RuneCountInString(s) > 100 {
				return "", cause
			}
			return s, nil
		}
		out, err := translateSized(context.Background(), input, true, tr, 0)
		if err != nil || out != input || calls != 3 {
			t.Fatal("retry failure", calls, err)
		}
	}
}
