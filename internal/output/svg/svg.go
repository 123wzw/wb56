package svg

import (
	"fmt"
	"math"
	"strings"

	"astview/internal/ast"
)

type nodeLayout struct {
	node     *ast.Node
	x        float64
	y        float64
	width    float64
	height   float64
	children []*nodeLayout
}

type Renderer struct {
	NodeWidth    float64
	NodeHeight   float64
	LevelGap     float64
	NodeGap      float64
	FontSize     int
	NodeFill     string
	NodeStroke   string
	TextColor    string
	LineColor    string
	BgColor      string
	BorderRadius float64
	ShowLineNum  bool
}

func NewRenderer() *Renderer {
	return &Renderer{
		NodeWidth:    200,
		NodeHeight:   40,
		LevelGap:     80,
		NodeGap:      20,
		FontSize:     12,
		NodeFill:     "#e8f4fd",
		NodeStroke:   "#3498db",
		TextColor:    "#2c3e50",
		LineColor:    "#95a5a6",
		BgColor:      "#ffffff",
		BorderRadius: 6,
		ShowLineNum:  false,
	}
}

func (r *Renderer) Render(node *ast.Node) string {
	layout := r.calculateLayout(node)
	width, height := r.getCanvasSize(layout)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`+"\n",
		width, height, width, height))
	sb.WriteString(fmt.Sprintf(`  <rect width="100%%" height="100%%" fill="%s"/>`+"\n", r.BgColor))

	r.drawEdges(layout, &sb)
	r.drawNodes(layout, &sb)

	sb.WriteString("</svg>\n")
	return sb.String()
}

func (r *Renderer) calculateLayout(node *ast.Node) *nodeLayout {
	root := &nodeLayout{
		node:     node,
		width:    r.NodeWidth,
		height:   r.NodeHeight,
		children: make([]*nodeLayout, 0, len(node.Children)),
	}

	for _, child := range node.Children {
		root.children = append(root.children, r.calculateLayout(child))
	}

	r.positionNodes(root, 0, 0)

	return root
}

func (r *Renderer) positionNodes(nl *nodeLayout, x float64, y float64) float64 {
	nl.y = y

	if len(nl.children) == 0 {
		nl.x = x
		return x + nl.width
	}

	childY := y + nl.height + r.LevelGap

	childWidths := make([]float64, len(nl.children))
	totalWidth := 0.0
	for i, child := range nl.children {
		childWidths[i] = r.subtreeWidth(child)
		if i > 0 {
			totalWidth += r.NodeGap
		}
		totalWidth += childWidths[i]
	}

	rootWidth := math.Max(totalWidth, nl.width)
	nl.x = x + (rootWidth-nl.width)/2

	childX := x + (rootWidth-totalWidth)/2
	for i, child := range nl.children {
		r.positionNodes(child, childX, childY)
		childX += childWidths[i] + r.NodeGap
	}

	return x + rootWidth
}

func (r *Renderer) subtreeWidth(nl *nodeLayout) float64 {
	if len(nl.children) == 0 {
		return nl.width
	}
	totalWidth := 0.0
	for i, child := range nl.children {
		if i > 0 {
			totalWidth += r.NodeGap
		}
		totalWidth += r.subtreeWidth(child)
	}
	return math.Max(totalWidth, nl.width)
}

func (r *Renderer) getCanvasSize(nl *nodeLayout) (float64, float64) {
	minX := math.MaxFloat64
	maxX := -math.MaxFloat64
	maxY := -math.MaxFloat64

	r.traverseLayout(nl, func(n *nodeLayout) {
		if n.x < minX {
			minX = n.x
		}
		if n.x+n.width > maxX {
			maxX = n.x + n.width
		}
		if n.y+n.height > maxY {
			maxY = n.y + n.height
		}
	})

	offsetX := -minX + 40
	offsetY := 40

	r.traverseLayout(nl, func(n *nodeLayout) {
		n.x += offsetX
		n.y += offsetY
	})

	return maxX - minX + 80, maxY + 80
}

func (r *Renderer) traverseLayout(nl *nodeLayout, fn func(*nodeLayout)) {
	fn(nl)
	for _, child := range nl.children {
		r.traverseLayout(child, fn)
	}
}

func (r *Renderer) drawEdges(nl *nodeLayout, sb *strings.Builder) {
	if len(nl.children) == 0 {
		return
	}

	parentX := nl.x + nl.width/2
	parentY := nl.y + nl.height

	for _, child := range nl.children {
		childX := child.x + child.width/2
		childY := child.y

		midY := (parentY + childY) / 2

		sb.WriteString(fmt.Sprintf(`  <path d="M %.2f %.2f C %.2f %.2f, %.2f %.2f, %.2f %.2f" `+
			`fill="none" stroke="%s" stroke-width="2"/>`+"\n",
			parentX, parentY,
			parentX, midY,
			childX, midY,
			childX, childY,
			r.LineColor))

		r.drawEdges(child, sb)
	}
}

func (r *Renderer) drawNodes(nl *nodeLayout, sb *strings.Builder) {
	sb.WriteString(fmt.Sprintf(`  <g transform="translate(%.2f, %.2f)">`+"\n", nl.x, nl.y))

	sb.WriteString(fmt.Sprintf(`    <rect width="%.2f" height="%.2f" rx="%.2f" ry="%.2f" `+
		`fill="%s" stroke="%s" stroke-width="2"/>`+"\n",
		nl.width, nl.height, r.BorderRadius, r.BorderRadius,
		r.NodeFill, r.NodeStroke))

	label := r.formatLabel(nl.node)
	lines := wrapText(label, int(nl.width)-20, r.FontSize)

	textY := (nl.height - float64(len(lines)*r.FontSize*1.2)) / 2 + float64(r.FontSize)
	for _, line := range lines {
		sb.WriteString(fmt.Sprintf(`    <text x="%.2f" y="%.2f" text-anchor="middle" `+
			`font-family="Arial, sans-serif" font-size="%d" fill="%s">%s</text>`+"\n",
			nl.width/2, textY, r.FontSize, r.TextColor, escapeHTML(line)))
		textY += float64(r.FontSize) * 1.2
	}

	if r.ShowLineNum && nl.node.Line > 0 {
		lineNum := fmt.Sprintf("L%d", nl.node.Line)
		sb.WriteString(fmt.Sprintf(`    <text x="%.2f" y="%.2f" text-anchor="end" `+
			`font-family="Arial, sans-serif" font-size="%d" fill="%s" opacity="0.6">%s</text>`+"\n",
			nl.width-6, nl.height-6, r.FontSize-2, r.TextColor, lineNum))
	}

	sb.WriteString("  </g>\n")

	for _, child := range nl.children {
		r.drawNodes(child, sb)
	}
}

func (r *Renderer) formatLabel(node *ast.Node) string {
	label := string(node.Type)
	if node.Value != "" {
		value := truncateString(node.Value, 30)
		value = escapeNewlines(value)
		label += ": " + value
	}
	return label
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

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

func wrapText(text string, maxWidth int, fontSize int) []string {
	charsPerLine := maxWidth / (fontSize / 2)
	if charsPerLine < 10 {
		charsPerLine = 10
	}

	var lines []string
	runes := []rune(text)

	for len(runes) > 0 {
		if len(runes) <= charsPerLine {
			lines = append(lines, string(runes))
			break
		}

		breakPoint := charsPerLine
		for i := charsPerLine; i > 0; i-- {
			if runes[i] == ' ' || runes[i] == '-' || runes[i] == '_' {
				breakPoint = i + 1
				break
			}
		}

		lines = append(lines, string(runes[:breakPoint]))
		runes = runes[breakPoint:]
	}

	return lines
}

func RenderSVG(node *ast.Node) string {
	r := NewRenderer()
	return r.Render(node)
}

func RenderSVGDark(node *ast.Node) string {
	r := NewRenderer()
	r.NodeFill = "#2c3e50"
	r.NodeStroke = "#3498db"
	r.TextColor = "#ecf0f1"
	r.LineColor = "#7f8c8d"
	r.BgColor = "#1a1a2e"
	return r.Render(node)
}

func RenderSVGCompact(node *ast.Node) string {
	r := NewRenderer()
	r.NodeWidth = 150
	r.NodeHeight = 35
	r.LevelGap = 50
	r.NodeGap = 10
	r.FontSize = 10
	return r.Render(node)
}
