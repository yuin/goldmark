package extension

import (
	gast "github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

type withXHTML struct {
	value bool
}

func (o *withXHTML) applyTableHTMLRendererOption(c *tableHTMLRendererConfig) {
	c.XHTML = o.value
}

func (o *withXHTML) applyTaskListItemHTMLRendererOption(c *taskListItemHTMLRendererConfig) {
	c.XHTML = o.value
}

func (o *withXHTML) applyFootnoteHTMLRendererOption(c *footnoteHTMLRendererConfig) {
	c.XHTML = true
}

// WithXHTML is a functional option that indicates that table, task list, and
// footnote elements should be rendered as XHTML.
func WithXHTML() interface {
	TableHTMLRendererOption
	TaskListItemHTMLRendererOption
	FootnoteHTMLRendererOption
} {
	return &withXHTML{value: true}
}

type withAttribute struct{}

func (o *withAttribute) applyDefinitionListParserOption(c *definitionListParserConfig) {
	c.Attribute = true
}

// WithAttribute is a functional option that enables custom attributes.
// For definition lists, a trailing attribute block of a term is parsed as
// attributes of the term even if [parser.WithAttribute] is not enabled.
func WithAttribute() interface {
	DefinitionListParserOption
} {
	return &withAttribute{}
}

type withIsInTightBlockFunc struct {
	IsInTightBlockFunc html.IsInTightBlockFunc
}

func (o *withIsInTightBlockFunc) applyTaskListItemHTMLRendererOption(c *taskListItemHTMLRendererConfig) {
	c.IsInTightBlockFunc = o.IsInTightBlockFunc
}

// WithIsInTightBlockFunc is a functional option that sets the function to determine
// whether the list item is in a tight block.
func WithIsInTightBlockFunc(f html.IsInTightBlockFunc) interface {
	TaskListItemHTMLRendererOption
} {
	return &withIsInTightBlockFunc{IsInTightBlockFunc: f}
}

func parseLastLineAttributes(node gast.BlockNode, reader text.Reader) {
	lastIndex := len(node.Source()) - 1
	if lastIndex < 0 {
		return
	}
	lastLine := node.Source()[lastIndex]
	lr := text.NewReader(reader.Source(), reader.Decoder())
	lr.SetPosition(0, lastLine)

	var start text.Segment
	var sl int
	for {
		c := lr.Peek()
		if c == text.EOF || c == '\n' {
			break
		}
		if c == '\\' {
			lr.Advance(1)
			if util.IsPunct(lr.Peek()) {
				lr.Advance(1)
			}
			continue
		}
		if c == '{' {
			sl, start = lr.Position()
			attrs, ok := parser.ParseAttributes(lr)
			if ok {
				if nl, _ := lr.PeekLine(); nl == nil || util.IsBlank(nl) {
					for _, attr := range attrs {
						node.SetAttribute(attr.Name, attr.Value)
					}
					lastLine.Stop = start.Start
					lastLine = lastLine.TrimRightSpace(reader.Source())
					node.Source()[lastIndex] = lastLine
					return
				}
			}
			lr.SetPosition(sl, start)
		}
		lr.Advance(1)
	}
}
