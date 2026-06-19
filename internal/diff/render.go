package diff

import (
	"fmt"
	"strings"

	"astview/internal/ast"
	"astview/internal/color"
)

type DiffRenderer struct {
	ColorEnabled bool
	ShowLineNum  bool
	ColorScheme  color.ColorScheme
	MaxValueLen  int
}

func NewDiffRenderer() *DiffRenderer {
	return &DiffRenderer{
		ColorEnabled: false,
		ShowLineNum:  false,
		ColorScheme:  color.DefaultScheme,
		MaxValueLen:  40,
	}
}

func (r *DiffRenderer) RenderSideBySide(result *DiffResult) string {
	leftLines := r.renderTree(result.LeftRoot, result.LeftMarks, DiffRemoved)
	rightLines := r.renderTree(result.RightRoot, result.RightMarks, DiffAdded)

	maxLeft := 0
	for _, line := range leftLines {
		plainLen := len(stripANSI(line))
		if plainLen > maxLeft {
			maxLeft = plainLen
		}
	}

	maxLines := len(leftLines)
	if len(rightLines) > maxLines {
		maxLines = len(rightLines)
	}

	var sb strings.Builder
	headerLeft := " --- LEFT (OLD) --- "
	headerRight := " --- RIGHT (NEW) --- "
	sb.WriteString(padRight(headerLeft, maxLeft, ' '))
	sb.WriteString("  |  ")
	sb.WriteString(headerRight)
	sb.WriteString("\n")
	sb.WriteString(strings.Repeat("-", maxLeft))
	sb.WriteString("--+--")
	sb.WriteString(strings.Repeat("-", 60))
	sb.WriteString("\n")

	for i := 0; i < maxLines; i++ {
		leftLine := ""
		if i < len(leftLines) {
			leftLine = leftLines[i]
		}
		rightLine := ""
		if i < len(rightLines) {
			rightLine = rightLines[i]
		}

		plainLeftLen := len(stripANSI(leftLine))
		padding := maxLeft - plainLeftLen
		if padding < 0 {
			padding = 0
		}

		sb.WriteString(leftLine)
		sb.WriteString(strings.Repeat(" ", padding))
		sb.WriteString("  |  ")
		sb.WriteString(rightLine)
		sb.WriteString("\n")
	}

	s := result.Summary()
	sb.WriteString("\n")
	sb.WriteString(r.formatSummary(s))

	return sb.String()
}

func (r *DiffRenderer) renderTree(root *ast.Node, marks map[*ast.Node]int, defaultMark int) []string {
	if root == nil {
		return []string{}
	}

	var lines []string
	r.renderNode(root, "", true, marks, defaultMark, &lines)
	return lines
}

func (r *DiffRenderer) renderNode(node *ast.Node, prefix string, isLast bool, marks map[*ast.Node]int, defaultMark int, lines *[]string) {
	diffType, ok := marks[node]
	if !ok {
		diffType = DiffNone
	}

	label := r.formatLabel(node)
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
		fullLabel = r.applyColor(node, fullLabel, diffType)
	}

	diffMark := r.diffMarkChar(diffType)
	line := diffMark + prefix
	if isLast {
		line += "└── "
	} else {
		line += "├── "
	}
	line += fullLabel

	*lines = append(*lines, line)

	if len(node.Children) == 0 {
		return
	}

	childPrefix := prefix
	if isLast {
		childPrefix += "    "
	} else {
		childPrefix += "│   "
	}

	for i, child := range node.Children {
		isLastChild := i == len(node.Children)-1
		r.renderNode(child, childPrefix, isLastChild, marks, defaultMark, lines)
	}
}

func (r *DiffRenderer) formatLabel(node *ast.Node) string {
	label := string(node.Type)
	if node.Value != "" {
		value := truncateString(node.Value, r.MaxValueLen)
		value = escapeNewlines(value)
		label += ": " + value
	}
	return label
}

func (r *DiffRenderer) diffMarkChar(diffType int) string {
	switch diffType {
	case DiffAdded:
		return "+"
	case DiffRemoved:
		return "-"
	case DiffModified:
		return "~"
	default:
		return " "
	}
}

func (r *DiffRenderer) applyColor(node *ast.Node, text string, diffType int) string {
	switch diffType {
	case DiffAdded:
		return color.Wrap(text, color.Green)
	case DiffRemoved:
		return color.Wrap(text, color.Red)
	case DiffModified:
		return color.Wrap(text, color.Yellow+color.Bold)
	default:
		nodeColor := color.GetColor(node.Type, r.ColorScheme)
		return color.Wrap(text, nodeColor)
	}
}

func (r *DiffRenderer) formatSummary(s *DiffSummary) string {
	var sb strings.Builder

	added := fmt.Sprintf("+ Added: %d nodes", s.AddedCount)
	removed := fmt.Sprintf("- Removed: %d nodes", s.RemovedCount)
	modified := fmt.Sprintf("~ Modified: %d nodes", s.ModifiedCount)
	total := fmt.Sprintf("  Total: %d -> %d nodes", s.TotalLeft, s.TotalRight)

	if r.ColorEnabled {
		added = color.Wrap(added, color.Green)
		removed = color.Wrap(removed, color.Red)
		modified = color.Wrap(modified, color.Yellow)
	}

	sb.WriteString(added)
	sb.WriteString("\n")
	sb.WriteString(removed)
	sb.WriteString("\n")
	sb.WriteString(modified)
	sb.WriteString("\n")
	sb.WriteString(total)
	sb.WriteString("\n")

	return sb.String()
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

func stripANSI(s string) string {
	var result strings.Builder
	inEscape := false
	for _, r := range s {
		if r == '\033' {
			inEscape = true
			continue
		}
		if inEscape {
			if r == 'm' {
				inEscape = false
			}
			continue
		}
		result.WriteRune(r)
	}
	return result.String()
}

func padRight(s string, length int, padChar rune) string {
	plainLen := len(stripANSI(s))
	if plainLen >= length {
		return s
	}
	return s + strings.Repeat(string(padChar), length-plainLen)
}

func RenderDiff(left, right *ast.Node, colorEnabled bool) string {
	result := Compare(left, right)
	renderer := NewDiffRenderer()
	renderer.ColorEnabled = colorEnabled
	return renderer.RenderSideBySide(result)
}
