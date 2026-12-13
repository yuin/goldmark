package extension

import (
	"strings"
	"testing"

	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/testutil"
)

func TestDefinitionList(t *testing.T) {
	markdown := testutil.NewMarkdownToStringFunc(
		parser.New(
			parser.WithExtensions(NewDefinitionListParser()),
		),
		html.New(
			html.WithUnsafe(),
			html.WithExtensions(NewDefinitionListHTMLRenderer()),
		),
	)
	testutil.DoTestCaseFile(markdown, "testdata/definition_list.txt", t, testutil.ParseCliCaseArg()...)
}

func TestDefinitionListWithGFMRendererOrder(t *testing.T) {
	for _, exts := range [][]html.Extension{
		{NewGFMHTMLRenderer(), NewDefinitionListHTMLRenderer()},
		{NewDefinitionListHTMLRenderer(), NewGFMHTMLRenderer()},
	} {
		markdown := testutil.NewMarkdownToStringFunc(
			parser.New(
				parser.WithExtensions(NewDefinitionListParser(), NewGFMParser()),
			),
			html.New(html.WithExtensions(exts...)),
		)
		got, err := markdown("Go\n:   A language.\n")
		if err != nil {
			t.Fatal(err)
		}
		expected := "<dl>\n<dt>Go</dt>\n<dd>A language.</dd>\n</dl>\n"
		if got != expected {
			t.Errorf("expected %q, got %q", expected, got)
		}
	}
}

func TestDefinitionListTermAttribute(t *testing.T) {
	newMarkdown := func(opts []parser.Option, dopts ...DefinitionListParserOption) testutil.MarkdownToStringFunc {
		opts = append(opts, parser.WithExtensions(NewDefinitionListParser(dopts...)))
		return testutil.NewMarkdownToStringFunc(
			parser.New(opts...),
			html.New(html.WithExtensions(NewDefinitionListHTMLRenderer())),
		)
	}
	// A leading newline of source and expected is trimmed.
	cases := []struct {
		name     string
		opts     []parser.Option
		dopts    []DefinitionListParserOption
		source   string
		expected string
	}{
		{
			"disabled by default",
			nil, nil,
			`
Term {#term-foo .glossary}
: Desc
`,
			`
<dl>
<dt>Term {#term-foo .glossary}</dt>
<dd>Desc</dd>
</dl>
`,
		},
		{
			"enabled by parser.WithAttribute",
			[]parser.Option{parser.WithAttribute()}, nil,
			`
Term {#term-foo .glossary}
: Desc
`,
			`
<dl>
<dt id="term-foo" class="glossary">Term</dt>
<dd>Desc</dd>
</dl>
`,
		},
		{
			"enabled by extension.WithAttribute",
			nil, []DefinitionListParserOption{WithAttribute()},
			`
Term {#term-foo .glossary}
: Desc
`,
			`
<dl>
<dt id="term-foo" class="glossary">Term</dt>
<dd>Desc</dd>
</dl>
`,
		},
		{
			"multiple terms for a description and following items",
			[]parser.Option{parser.WithAttribute()}, nil,
			`
Term 1 {#t1}
Term 2 {.c2}
:   Definition a

Term 3 {#t3 .c3}
:   Definition b
`,
			`
<dl>
<dt id="t1">Term 1</dt>
<dt class="c2">Term 2</dt>
<dd>Definition a</dd>
<dt id="t3" class="c3">Term 3</dt>
<dd>Definition b</dd>
</dl>
`,
		},
		{
			"each term is parsed separately",
			[]parser.Option{parser.WithAttribute()}, nil,
			`
A {#a}
B
C {.c}
: Desc
`,
			`
<dl>
<dt id="a">A</dt>
<dt>B</dt>
<dt class="c">C</dt>
<dd>Desc</dd>
</dl>
`,
		},
		{
			"invalid, escaped and non-trailing blocks stay literal",
			[]parser.Option{parser.WithAttribute()}, nil,
			`
A {#a
B \{#b}
C {#c} d
: Desc
`,
			`
<dl>
<dt>A {#a</dt>
<dt>B {#b}</dt>
<dt>C {#c} d</dt>
<dd>Desc</dd>
</dl>
`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := newMarkdown(c.opts, c.dopts...)(strings.TrimPrefix(c.source, "\n"))
			if err != nil {
				t.Fatal(err)
			}
			expected := strings.TrimPrefix(c.expected, "\n")
			if got != expected {
				t.Errorf("expected %q, got %q", expected, got)
			}
		})
	}
}
