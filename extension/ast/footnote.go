package ast

import (
	"strconv"

	gast "github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/text"
)

// A FootnoteReference struct represents a reference to a footnote definition
// in Markdown (PHP Markdown Extra) text.
type FootnoteReference struct {
	gast.BaseInline

	// Label is the label of the footnote reference (e.g. "1" for [^1]).
	Label text.SingleLineValue

	// Index is the display index of the referenced FootnoteDefinition.
	// This is set by the footnote inline parser after the reference is
	// registered via Footnotes.AddReference.
	Index int

	// RefIndex is the position of this reference among all references
	// to the same FootnoteDefinition (0-based).
	RefIndex int
}

// FirstRune implements [ast.InlineNode].FirstRune.
func (n *FootnoteReference) FirstRune(_ []byte) (rune, bool) {
	if n.Index < 0 {
		return 0, false
	}
	return rune(strconv.Itoa(n.Index)[0]), true
}

// LastRune implements [ast.InlineNode].LastRune.
func (n *FootnoteReference) LastRune(_ []byte) (rune, bool) {
	if n.Index < 0 {
		return 0, false
	}
	return rune('0' + n.Index%10), true
}

// Dump implements Node.Dump.
func (n *FootnoteReference) Dump(_ []byte) *gast.NodeDump {
	return gast.NewNodeDump(n, map[string]any{
		"Label":    n.Label,
		"Index":    n.Index,
		"RefIndex": n.RefIndex,
	})
}

// KindFootnoteReference is a NodeKind of the FootnoteReference node.
var KindFootnoteReference = gast.NewNodeKind("FootnoteReference")

// Kind implements Node.Kind.
func (n *FootnoteReference) Kind() gast.NodeKind {
	return KindFootnoteReference
}

// NewFootnoteReference returns a new FootnoteReference node.
func NewFootnoteReference(label text.SingleLineValue) *FootnoteReference {
	n := &FootnoteReference{
		Label:    label,
		Index:    -1,
		RefIndex: -1,
	}
	n.Init(n)
	return n
}

// A FootnoteDefinition struct represents a footnote definition
// in Markdown (PHP Markdown Extra) text.
type FootnoteDefinition struct {
	gast.BaseBlock

	// Label is the label of the footnote definition (e.g. "1" for [^1]: ...).
	Label text.SingleLineValue
}

// Dump implements Node.Dump.
func (n *FootnoteDefinition) Dump(_ []byte) *gast.NodeDump {
	return gast.NewNodeDump(n, map[string]any{
		"Label": n.Label,
	})
}

// KindFootnoteDefinition is a NodeKind of the FootnoteDefinition node.
var KindFootnoteDefinition = gast.NewNodeKind("FootnoteDefinition")

// Kind implements Node.Kind.
func (n *FootnoteDefinition) Kind() gast.NodeKind {
	return KindFootnoteDefinition
}

// NewFootnoteDefinition returns a new FootnoteDefinition node.
func NewFootnoteDefinition(label text.SingleLineValue) *FootnoteDefinition {
	n := &FootnoteDefinition{
		Label: label,
	}
	n.Init(n)
	return n
}
