package diff

import (
	"astview/internal/ast"
)

const (
	DiffNone     = 0
	DiffAdded    = 1
	DiffRemoved  = 2
	DiffModified = 3
)

type DiffResult struct {
	LeftMarks  map[*ast.Node]int
	RightMarks map[*ast.Node]int
	LeftRoot   *ast.Node
	RightRoot  *ast.Node
	Changed    bool
}

type DiffSummary struct {
	AddedCount   int
	RemovedCount int
	ModifiedCount int
	TotalLeft    int
	TotalRight   int
}

func Compare(left, right *ast.Node) *DiffResult {
	result := &DiffResult{
		LeftMarks:  make(map[*ast.Node]int),
		RightMarks: make(map[*ast.Node]int),
		LeftRoot:   left,
		RightRoot:  right,
	}

	result.Changed = diffNodes(left, right, result.LeftMarks, result.RightMarks)

	return result
}

func diffNodes(left, right *ast.Node, leftMarks, rightMarks map[*ast.Node]int) bool {
	if left == nil && right == nil {
		return false
	}
	if left == nil {
		markAll(right, rightMarks, DiffAdded)
		return true
	}
	if right == nil {
		markAll(left, leftMarks, DiffRemoved)
		return true
	}

	if left.Type != right.Type || left.Value != right.Value {
		markAll(left, leftMarks, DiffRemoved)
		markAll(right, rightMarks, DiffAdded)
		return true
	}

	changed := false

	if len(left.Children) != len(right.Children) {
		changed = true
	}

	leftMatches := make(map[int]int)
	rightMatches := make(map[int]int)

	leftUsed := make(map[int]bool)
	rightUsed := make(map[int]bool)

	for i, leftChild := range left.Children {
		for j, rightChild := range right.Children {
			if rightUsed[j] {
				continue
			}
			if nodesMatch(leftChild, rightChild) {
				leftMatches[i] = j
				rightMatches[j] = i
				leftUsed[i] = true
				rightUsed[j] = true
				break
			}
		}
	}

	for i, leftChild := range left.Children {
		if j, ok := leftMatches[i]; ok {
			childChanged := diffNodes(leftChild, right.Children[j], leftMarks, rightMarks)
			if childChanged {
				changed = true
			}
		} else {
			markAll(leftChild, leftMarks, DiffRemoved)
			changed = true
		}
	}

	for j, rightChild := range right.Children {
		if _, ok := rightMatches[j]; !ok {
			markAll(rightChild, rightMarks, DiffAdded)
			changed = true
		}
	}

	if changed && (leftMarks[left] == DiffNone || leftMarks[left] == 0) {
		leftMarks[left] = DiffModified
		rightMarks[right] = DiffModified
	}

	return changed
}

func nodesMatch(a, b *ast.Node) bool {
	if a.Type != b.Type {
		return false
	}
	if a.Value != b.Value {
		return false
	}
	return true
}

func markAll(node *ast.Node, marks map[*ast.Node]int, diffType int) {
	if node == nil {
		return
	}
	marks[node] = diffType
	for _, child := range node.Children {
		markAll(child, marks, diffType)
	}
}

func (r *DiffResult) Summary() *DiffSummary {
	summary := &DiffSummary{
		TotalLeft:  countNodes(r.LeftRoot),
		TotalRight: countNodes(r.RightRoot),
	}

	for _, mark := range r.LeftMarks {
		if mark == DiffRemoved {
			summary.RemovedCount++
		} else if mark == DiffModified {
			summary.ModifiedCount++
		}
	}

	for _, mark := range r.RightMarks {
		if mark == DiffAdded {
			summary.AddedCount++
		}
	}

	return summary
}

func countNodes(node *ast.Node) int {
	if node == nil {
		return 0
	}
	count := 1
	for _, child := range node.Children {
		count += countNodes(child)
	}
	return count
}

func (r *DiffResult) HasChanges() bool {
	s := r.Summary()
	return s.AddedCount > 0 || s.RemovedCount > 0 || s.ModifiedCount > 0
}
