package text_test

import (
	"regexp"
	"testing"

	"github.com/yuin/goldmark/v2/text"
)

func TestFindSubMatchReader(t *testing.T) {
	s := "微笑"
	r := text.NewReader([]byte(":"+s+":"), text.NewDecoder())
	reg := regexp.MustCompile(`:(\p{L}+):`)
	match := r.FindSubMatch(reg)
	if len(match) != 2 || string(match[1]) != s {
		t.Fatal("no match cjk")
	}
}

func TestPeekLine(t *testing.T) {
	source := []byte("ab\ncd\n")
	forceNewline := func(seg text.Segment) text.Segment {
		seg.ForceNewline = true
		return seg
	}
	tests := []struct {
		name string
		seg  text.Segment
		want string
	}{
		{"plain", text.NewSegment(0, 3), "ab\n"},
		{"padding", text.NewSegmentPadding(0, 3, 2), "  ab\n"},
		{"force newline", forceNewline(text.NewSegment(0, 2)), "ab\n"},
		{"force newline with newline", forceNewline(text.NewSegment(0, 3)), "ab\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			r := text.NewReader(source, text.NewDecoder())
			r.SetPosition(0, test.seg)
			got, seg := r.PeekLine()
			if seg != test.seg {
				t.Errorf("unexpected segment: got %v, want %v", seg, test.seg)
			}
			if string(got) != test.want {
				t.Errorf("unexpected line: got %q, want %q", got, test.want)
			}
		})
	}
}
