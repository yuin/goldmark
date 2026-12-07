package goldmark_test

import (
	"testing"

	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/testutil"
)

func TestLineBreaksAroundInlineNodes(t *testing.T) {
	tests := []struct {
		name, source, css, simple string
	}{
		{"link code", "commit\n[`abc`](https://example.com)の",
			"<p>commit\n<a href=\"https://example.com\"><code>abc</code></a>の</p>\n", ""},
		{"autolink", "See\n<https://example.com>の",
			"<p>See\n<a href=\"https://example.com\">https://example.com</a>の</p>\n", ""},
		{"image", "See\n![図](a.png)\nagain",
			"<p>See<img src=\"a.png\" alt=\"図\">again</p>\n",
			"<p>See\n<img src=\"a.png\" alt=\"図\">\nagain</p>\n"},
		{"japanese before image", "日本\n![語](a.png)",
			"<p>日本<img src=\"a.png\" alt=\"語\"></p>\n",
			"<p>日本<img src=\"a.png\" alt=\"語\"></p>\n"},
		{"empty image", "See\n![](a.png)の",
			"<p>See<img src=\"a.png\" alt=\"\">の</p>\n",
			"<p>See\n<img src=\"a.png\" alt=\"\">の</p>\n"},
		{"image next to japanese", "あ\n![](a.png)\nい",
			"<p>あ<img src=\"a.png\" alt=\"\">い</p>\n", ""},
		{"link boundary", "[*a*\n](https://example.com)の",
			"<p><a href=\"https://example.com\"><em>a</em></a>の</p>\n",
			"<p><a href=\"https://example.com\"><em>a</em>\n</a>の</p>\n"},
		{"nested content", "[*あ*\n](https://example.com)の",
			"<p><a href=\"https://example.com\"><em>あ</em></a>の</p>\n", ""},
		{"code last", "[`abc`](https://example.com)\n日本",
			"<p><a href=\"https://example.com\"><code>abc</code></a>日本</p>\n",
			"<p><a href=\"https://example.com\"><code>abc</code></a>\n日本</p>\n"},
		{"image alt", "![a\n](a.png)日本",
			"<p><img src=\"a.png\" alt=\"a\">日本</p>\n",
			"<p><img src=\"a.png\" alt=\"a\n\">日本</p>\n"},
	}
	strategies := []struct {
		name     string
		strategy html.LineBreakStrategy
	}{
		{"css", html.CSSText3LineBreakStrategy},
		{"simple", html.SimpleEastAsianLineBreakStrategy},
	}
	for _, strategy := range strategies {
		markdown := testutil.NewMarkdownToStringFunc(parser.New(), html.New(html.WithLineBreakStrategy(strategy.strategy)))
		for _, tc := range tests {
			t.Run(strategy.name+"/"+tc.name, func(t *testing.T) {
				want := tc.css
				if strategy.name == "simple" && tc.simple != "" {
					want = tc.simple
				}
				got, err := markdown(tc.source)
				if err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Errorf("got %q, want %q", got, want)
				}
			})
		}
	}
}

func TestEscapedSpace(t *testing.T) {
	markdown := testutil.NewMarkdownToStringFunc(
		parser.New(),
		html.New(
			html.WithXHTML(),
			html.WithUnsafe(),
		),
	)
	no := 1
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Without spaces around an emphasis started with east asian punctuations, it is not interpreted as an emphasis(as defined in CommonMark spec)",
			Markdown:    "太郎は**「こんにちわ」**と言った\nんです",
			Expected:    "<p>太郎は**「こんにちわ」**と言った\nんです</p>",
		},
		t,
	)

	no = 2
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "With spaces around an emphasis started with east asian punctuations, it is interpreted as an emphasis(but remains unnecessary spaces)",
			Markdown:    "太郎は **「こんにちわ」** と言った\nんです",
			Expected:    "<p>太郎は <strong>「こんにちわ」</strong> と言った\nんです</p>",
		},
		t,
	)

	// EscapedSpace
	markdown = testutil.NewMarkdownToStringFunc(
		parser.New(
			parser.WithEscapedSpace(),
		),
		html.New(
			html.WithXHTML(),
			html.WithUnsafe(),
			html.WithLineBreakStrategy(html.SimpleEastAsianLineBreakStrategy),
		),
	)

	no = 3
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "With spaces around an emphasis started with east asian punctuations,it is interpreted as an emphasis",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\nんです",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言ったんです</p>",
		},
		t,
	)

	// ' ' triggers Linkify extension inline parser.
	// Escaped spaces should not trigger the inline parser.

	markdown = testutil.NewMarkdownToStringFunc(
		parser.New(
			parser.WithExtensions(
				extension.NewLinkifyParser(),
			),
			parser.WithEscapedSpace(),
		),
		html.New(
			html.WithXHTML(),
			html.WithUnsafe(),
			html.WithLineBreakStrategy(html.SimpleEastAsianLineBreakStrategy),
		),
	)

	no = 4
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Escaped space and linkfy extension",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\nんです",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言ったんです</p>",
		},
		t,
	)
}

func TestEastAsianLineBreaks(t *testing.T) {
	markdown := testutil.NewMarkdownToStringFunc(
		parser.New(),
		html.New(
			html.WithXHTML(),
			html.WithUnsafe(),
		),
	)
	no := 1
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{

			No:          no,
			Description: "Soft line breaks are rendered as a newline, so some asian users will see it as an unnecessary space",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\nんです",
			Expected:    "<p>太郎は\\ <strong>「こんにちわ」</strong>\\ と言った\nんです</p>",
		},
		t,
	)

	// Enables EastAsianLineBreaks
	markdown = testutil.NewMarkdownToStringFunc(
		parser.New(
			parser.WithEscapedSpace(),
		),
		html.New(
			html.WithXHTML(),
			html.WithUnsafe(),
			html.WithLineBreakStrategy(html.SimpleEastAsianLineBreakStrategy),
		),
	)

	no = 2
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between east asian wide characters are ignored",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\nんです",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言ったんです</p>",
		},
		t,
	)

	no = 3
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between east asian wide characters(w/ strong) are ignored",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\n**ん**です",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言った<strong>ん</strong>です</p>",
		},
		t,
	)

	no = 4
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between east asian wide characters(w/ link) are ignored",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\n[ん](./test)です",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言った<a href=\"./test\">ん</a>です</p>",
		},
		t,
	)

	no = 5
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between east asian wide characters(w/ leading spaces) are ignored",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\n んです",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言ったんです</p>",
		},
		t,
	)

	no = 6
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between east asian wide characters(w/ codespan) are ignored",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\n`ん`です",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言った<code>ん</code>です</p>",
		},
		t,
	)

	no = 7
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between east asian wide characters(w/ codespans) are ignored",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言a`た`\n`ん`です",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言a<code>た</code><code>ん</code>です</p>",
		},
		t,
	)

	no = 8
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between ascii characters(w/ codespan) are not ignored",
			Markdown:    "Access is enforced in\n`internal/app/server.go`.",
			Expected:    "<p>Access is enforced in\n<code>internal/app/server.go</code>.</p>",
		},
		t,
	)

	no = 9
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between east asian wide characters(w/ numeric references) are ignored",
			Markdown:    "&#x65e5;\n&#x672c;",
			Expected:    "<p>日本</p>",
		},
		t,
	)

	no = 10
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between western characters are rendered as a newline",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言ったa\nbんです",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言ったa\nbんです</p>",
		},
		t,
	)

	no = 11
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between a western character and an east asian wide character are rendered as a newline",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言ったa\nんです",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言ったa\nんです</p>",
		},
		t,
	)

	no = 12
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between an east asian wide character and a western character are rendered as a newline",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\nbんです",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言った\nbんです</p>",
		},
		t,
	)

	// WithHardWraps take precedence over WithEastAsianLineBreaks
	markdown = testutil.NewMarkdownToStringFunc(
		parser.New(
			parser.WithEscapedSpace(),
		),
		html.New(
			html.WithXHTML(),
			html.WithUnsafe(),
			html.WithHardWraps(),
			html.WithLineBreakStrategy(html.SimpleEastAsianLineBreakStrategy),
		),
	)

	no = 13
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "WithHardWraps take precedence over WithEastAsianLineBreaks",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\nんです",
			Expected:    "<p>太郎は<strong>「こんにちわ」</strong>と言った<br />\nんです</p>",
		},
		t,
	)

	markdown = testutil.NewMarkdownToStringFunc(
		parser.New(
			parser.WithExtensions(extension.NewLinkifyParser()),
		),
		html.New(
			html.WithXHTML(),
			html.WithUnsafe(),
			html.WithLineBreakStrategy(html.SimpleEastAsianLineBreakStrategy),
		),
	)
	no = 14
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "WithEastAsianLineBreaks and linkfy extension",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\r\nんです",
			Expected:    "<p>太郎は\\ <strong>「こんにちわ」</strong>\\ と言ったんです</p>",
		},
		t,
	)
	no = 15
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between east asian wide characters or punctuations are ignored",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と、\r\n言った\r\nんです",
			Expected:    "<p>太郎は\\ <strong>「こんにちわ」</strong>\\ と、言ったんです</p>",
		},
		t,
	)
	no = 16
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between an east asian wide character and a western character are ignored",
			Markdown:    "私はプログラマーです。\n東京の会社に勤めています。\nGoでWebアプリケーションを開発しています。",
			Expected:    "<p>私はプログラマーです。東京の会社に勤めています。\nGoでWebアプリケーションを開発しています。</p>",
		},
		t,
	)

	// Tests with EastAsianLineBreaksCSS3Draft
	markdown = testutil.NewMarkdownToStringFunc(
		parser.New(),
		html.New(
			html.WithXHTML(),
			html.WithUnsafe(),
			html.WithLineBreakStrategy(html.CSSText3LineBreakStrategy),
		),
	)
	no = 17
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between a western character and an east asian wide character are ignored",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言ったa\nんです",
			Expected:    "<p>太郎は\\ <strong>「こんにちわ」</strong>\\ と言ったaんです</p>",
		},
		t,
	)

	no = 18
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between an east asian wide character and a western character are ignored",
			Markdown:    "太郎は\\ **「こんにちわ」**\\ と言った\nbんです",
			Expected:    "<p>太郎は\\ <strong>「こんにちわ」</strong>\\ と言ったbんです</p>",
		},
		t,
	)

	no = 19
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks between an east asian wide character and a western character are ignored",
			Markdown:    "私はプログラマーです。\n東京の会社に勤めています。\nGoでWebアプリケーションを開発しています。",
			Expected:    "<p>私はプログラマーです。東京の会社に勤めています。GoでWebアプリケーションを開発しています。</p>",
		},
		t,
	)

	no = 20
	testutil.DoTestCase(
		markdown,
		testutil.MarkdownTestCase{
			No:          no,
			Description: "Soft line breaks around western punctuation are converted to spaces",
			Markdown:    "This is one sentence.\nThis is another one,\nwith a comma.",
			Expected:    "<p>This is one sentence.\nThis is another one,\nwith a comma.</p>",
		},
		t,
	)

}
