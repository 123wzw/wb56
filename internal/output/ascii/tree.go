package ascii

import (
	"fmt"
	"strings"

	"astview/internal/ast"
	"astview/internal/color"
)

const (
	DiffNone   = 0
	DiffAdded  = 1
	DiffRemoved = 2
	DiffModified = 3
)

type TreeStyle struct {
	Vertical      string
	Horizontal    string
	Connector     string
	LastConnector string
}

var (
	StyleNormal = TreeStyle{
		Vertical:      "│   ",
		Horizontal:    "── ",
		Connector:     "├── ",
		LastConnector: "└── ",
	}

	StyleSimple = TreeStyle{
		Vertical:      "|   ",
		Horizontal:    "-- ",
		Connector:     "|-- ",
		LastConnector: "`-- ",
	}

	StyleUnicode = TreeStyle{
		Vertical:      "┃   ",
		Horizontal:    "━━ ",
		Connector:     "┣━━ ",
		LastConnector: "┗━━ ",
	}

	StyleASCII = TreeStyle{
		Vertical:      "|   ",
		Horizontal:    "-   ",
		Connector:     "+---",
		LastConnector: "\\---",
	}
)

type Renderer struct {
	Style        TreeStyle
	ShowLineNum  bool
	MaxValueLen  int
	ColorEnabled bool
	ColorScheme  color.ColorScheme
	DiffMarks    map[*ast.Node]int
}

func NewRenderer() *Renderer {
	return &Renderer{
		Style:        StyleNormal,
		ShowLineNum:  false,
		MaxValueLen:  60,
		ColorEnabled: false,
		ColorScheme:  color.DefaultScheme,
	}
}

func (r *Renderer) Render(node *ast.Node) string {
	var result strings.Builder
	r.renderRoot(node, &result)
	return result.String()
}

func (r *Renderer) renderRoot(node *ast.Node, result *strings.Builder) {
	label := r.formatLabel(node)
	diffMark := r.getDiffMark(node)
	prefix := r.getDiffPrefix(node)
	lineInfo := ""
	if r.ShowLineNum {
		lineInfo = fmt.Sprintf(" (L%d", node.Line)
		if node.Column > 0 {
			lineInfo += fmt.Sprintf(":C%d", node.Column)
		}
		lineInfo += ")"
	}

	fullLabel := label + lineInfo
	if r.ColorEnabled {
		fullLabel = r.applyColor(node, fullLabel, diffMark)
	}

	result.WriteString(prefix)
	result.WriteString(diffMark)
	result.WriteString(fullLabel)
	result.WriteString("\n")

	if len(node.Children) == 0 {
		return
	}

	childPrefix := ""
	for i, child := range node.Children {
		isLastChild := i == len(node.Children)-1
		r.renderNode(child, childPrefix, isLastChild, result)
	}
}

func (r *Renderer) renderNode(node *ast.Node, prefix string, isLast bool, result *strings.Builder) {
	label := r.formatLabel(node)
	diffMark := r.getDiffMark(node)
	diffPrefix := r.getDiffPrefix(node)
	lineInfo := ""
	if r.ShowLineNum {
		lineInfo = fmt.Sprintf(" (L%d", node.Line)
		if node.Column > 0 {
			lineInfo += fmt.Sprintf(":C%d", node.Column)
		}
		lineInfo += ")"
	}

	fullLabel := label + lineInfo
	if r.ColorEnabled {
		fullLabel = r.applyColor(node, fullLabel, r.diffMarks[node])
	}

	connector := r.Style.Connector
	if isLast {
		connector = r.Style.LastConnector
	}

	result.WriteString(diffPrefix)
	result.WriteString(prefix)
	result.WriteString(connector)
	result.WriteString(diffMark)
	result.WriteString(fullLabel)
	result.WriteString("\n")

	if len(node.Children) == 0 {
		return
	}

	childPrefix := prefix
	if isLast {
		childPrefix += "    "
	} else {
		childPrefix += r.Style.Vertical
	}

	for i, child := range node.Children {
		isLastChild := i == len(node.Children)-1
		r.renderNode(child, childPrefix, isLastChild, result)
	}
}

func (r *Renderer) formatLabel(node *ast.Node) string {
	label := string(node.Type)
	if node.Value != "" {
		value := truncateString(node.Value, r.MaxValueLen)
		value = escapeNewlines(value)
		label += ": " + value
	}
	return label
}

func (r *Renderer) getDiffMark(node *ast.Node) string {
	if r.DiffMarks == nil {
		return ""
	}
	diffType, ok := r.DiffMarks[node]
	if !ok {
		return ""
	}
	switch diffType {
	case DiffAdded:
		return "+ "
	case DiffRemoved:
		return "- "
	case DiffModified:
		return "~ "
	default:
		return "  "
	}
}

func (r *Renderer) getDiffPrefix(node *ast.Node) string {
	if r.DiffMarks == nil {
		return ""
	}
	_, ok := r.DiffMarks[node]
	if !ok {
		return "  "
	}
	return ""
}

func (r *Renderer) applyColor(node *ast.Node, text string, diffType int) string {
	if diffType == DiffAdded {
		return color.Wrap(text, color.Green+color.Bold)
	}
	if diffType == DiffRemoved {
		return color.Wrap(text, color.Red+color.Bold)
	}
	if diffType == DiffModified {
		return color.Wrap(text, color.Yellow+color.Bold)
	}
	nodeColor := color.GetColor(node.Type, r.ColorScheme)
	return color.Wrap(text, nodeColor)
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

func escapeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\n", "\\n", -1)
	s = strings.ReplaceAll(s, "\t", "\\t", -1)
	s = strings.ReplaceAll(s, "\r", "\\r", -1)
	return s
}

func RenderSimple(node *ast.Node) string {
	r := NewRenderer()
	return r.Render(node)
}

func RenderWithLines(node *ast.Node) string {
	r := NewRenderer()
	r.ShowLineNum = true
	return r.Render(node)
}

func RenderCompact(node *ast.Node) string {
	r := NewRenderer()
	r.Style = StyleSimple
	return r.Render(node)
}

func CountNodes(node *ast.Node) int {
	if node == nil {
		return 0
	}
	count := 1
	for _, child := range node.Children {
		count += CountNodes(child)
	}
	return count
}

func MaxDepth(node *ast.Node) int {
	if node == nil || len(node.Children) == 0 {
		return 0
	}
	maxChildDepth := 0
	for _, child := range node.Children {
		depth := MaxDepth(child)
		if depth > maxChildDepth {
			maxChildDepth = depth
		}
	}
	return maxChildDepth + 1
}

func GetStats(node *ast.Node) string {
	var stats strings.Builder
	stats.WriteString("AST Statistics:\n")
	stats.WriteString(fmt.Sprintf("  Total nodes: %d\n", CountNodes(node)))
	stats.WriteString(fmt.Sprintf("  Max depth: %d\n", MaxDepth(node)))

	typeCount := make(map[ast.NodeType]int)
	countTypes(node, typeCount)
	stats.WriteString("  Node types:\n")
	for typ, count := range typeCount {
		stats.WriteString(fmt.Sprintf("    %s: %d\n", typ, count))
	}

	return stats.String()
}

func countTypes(node *ast.Node, typeCount map[ast.NodeType]int) {
	if node == nil {
		return
	}
	typeCount[node.Type]++
	for _, child := range node.Children {
		countTypes(child, typeCount)
	}
}
