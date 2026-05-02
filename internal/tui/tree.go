package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type treeNode struct {
	name     string
	fullPath string
	eligible bool
	topLevel bool // eligible AND parent is not eligible
	selected bool
	expanded bool
	isFile   bool
	depth    int
	children []*treeNode
}

// TreeModel is a recursive directory tree with expand/collapse and multi-select.
type TreeModel struct {
	workDir   string
	root      *treeNode
	flat      []*treeNode
	cursor    int
	scrollOff int
	width     int
	height    int
}

func newTreeModel(workDir string) (TreeModel, error) {
	root := &treeNode{name: workDir, fullPath: workDir, depth: -1, expanded: true}
	buildTree(root, 0, false)
	m := TreeModel{workDir: workDir, root: root}
	m.rebuildFlat()
	return m, nil
}

func buildTree(node *treeNode, depth int, inheritedEligibility bool) {
	entries, err := os.ReadDir(node.fullPath)
	if err != nil {
		return
	}
	_, statErr := os.Stat(filepath.Join(node.fullPath, ".coco-claude"))
	nodeHasMarker := statErr == nil
	isRoot := node.depth == -1

	// Eligibility cascades to all descendants for non-root folders with a marker.
	// Root is special: its marker makes direct children eligible but the cascade stops there.
	passDown := !isRoot && (inheritedEligibility || nodeHasMarker)

	for _, e := range entries {
		isHidden := strings.HasPrefix(e.Name(), ".")

		if !e.IsDir() {
			// Files are shown only at root level; eligible only when root has .coco-claude.
			if isRoot {
				if len(node.children) >= 100 {
					break
				}
				node.children = append(node.children, &treeNode{
					name:     e.Name(),
					fullPath: filepath.Join(node.fullPath, e.Name()),
					eligible: nodeHasMarker,
					topLevel: nodeHasMarker, // root.eligible is always false
					isFile:   true,
					depth:    depth,
				})
			}
			continue
		}

		// Show hidden dirs only at root level when root itself has the marker.
		if isHidden && !(isRoot && nodeHasMarker) {
			continue
		}
		if len(node.children) >= 100 {
			break
		}
		fullPath := filepath.Join(node.fullPath, e.Name())
		_, childStatErr := os.Stat(filepath.Join(fullPath, ".coco-claude"))
		childHasMarker := childStatErr == nil

		// Root's .coco-claude does NOT make its subdirectories eligible —
		// only their own marker (or inherited eligibility from a non-root ancestor) does.
		childEligible := inheritedEligibility || childHasMarker
		child := &treeNode{
			name:     e.Name(),
			fullPath: fullPath,
			eligible: childEligible,
			topLevel: childEligible && !node.eligible,
			depth:    depth,
		}
		if depth < 3 {
			buildTree(child, depth+1, passDown || childHasMarker)
		}
		node.children = append(node.children, child)
	}
}

// deduplicateByAncestry removes paths that are descendants of another path in the
// slice. This ensures a selected child is excluded when its parent is also selected.
func deduplicateByAncestry(paths []string) []string {
	sep := string(filepath.Separator)
	result := make([]string, 0, len(paths))
	for _, p := range paths {
		covered := false
		for _, other := range paths {
			if other != p && strings.HasPrefix(p, other+sep) {
				covered = true
				break
			}
		}
		if !covered {
			result = append(result, p)
		}
	}
	return result
}

// collectTopLevelEligible returns all top-level eligible paths under node.
// It stops recursing at topLevel nodes (their descendants are covered by the mount).
func collectTopLevelEligible(node *treeNode) []string {
	var result []string
	for _, child := range node.children {
		if child.topLevel {
			result = append(result, child.fullPath)
		} else if !child.eligible {
			result = append(result, collectTopLevelEligible(child)...)
		}
		// eligible && !topLevel: covered by an ancestor already collected
	}
	return result
}

func (m *TreeModel) rebuildFlat() {
	m.flat = nil
	var walk func(node *treeNode)
	walk = func(node *treeNode) {
		if node.depth >= 0 {
			m.flat = append(m.flat, node)
		}
		if node.expanded {
			for _, child := range node.children {
				walk(child)
			}
		}
	}
	walk(m.root)
}

func (m *TreeModel) adjustScroll() {
	listH := m.listHeight()
	if m.cursor < m.scrollOff {
		m.scrollOff = m.cursor
	}
	if m.cursor >= m.scrollOff+listH {
		m.scrollOff = m.cursor - listH + 1
	}
	if m.scrollOff < 0 {
		m.scrollOff = 0
	}
}

func (m TreeModel) listHeight() int {
	h := m.height - 4
	if h < 1 {
		h = 1
	}
	return h
}

func (m TreeModel) Init() tea.Cmd { return nil }

func (m TreeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				m.adjustScroll()
			}
		case "down", "j":
			if m.cursor < len(m.flat)-1 {
				m.cursor++
				m.adjustScroll()
			}
		case "right", "l":
			if m.cursor < len(m.flat) {
				node := m.flat[m.cursor]
				if !node.isFile && len(node.children) > 0 && !node.expanded {
					node.expanded = true
					m.rebuildFlat()
				}
			}
		case "left", "h":
			if m.cursor < len(m.flat) {
				node := m.flat[m.cursor]
				if !node.isFile && node.expanded && len(node.children) > 0 {
					node.expanded = false
					m.rebuildFlat()
					m.adjustScroll()
				} else if !node.isFile && node.depth > 0 {
					parentPath := filepath.Dir(node.fullPath)
					for i, n := range m.flat {
						if n.fullPath == parentPath {
							m.cursor = i
							n.expanded = false
							m.rebuildFlat()
							m.adjustScroll()
							break
						}
					}
				}
			}
		case " ":
			if m.cursor < len(m.flat) {
				node := m.flat[m.cursor]
				if node.eligible {
					node.selected = !node.selected
				}
			}
		case "a":
			folders := collectTopLevelEligible(m.root)
			if len(folders) > 0 {
				return m, func() tea.Msg { return LaunchContainersMsg{Folders: folders} }
			}
		case "o":
			return m, func() tea.Msg { return LaunchOpenCodeMsg{} }
		case "esc":
			for _, n := range m.flat {
				n.selected = false
			}
		case "enter":
			var selected []string
			for _, n := range m.flat {
				if n.selected {
					selected = append(selected, n.fullPath)
				}
			}
			if len(selected) > 0 {
				return m, func() tea.Msg {
					return LaunchContainersMsg{Folders: deduplicateByAncestry(selected)}
				}
			}
		}
	}
	return m, nil
}

func (m TreeModel) View() string {
	header := headerStyle.Render("  " + m.workDir)

	if len(m.flat) == 0 {
		return lipgloss.JoinVertical(lipgloss.Left,
			header, "",
			ineligibleStyle.Render("  No subdirectories found."), "",
			footerStyle.Render("  q quit"),
		)
	}

	listH := m.listHeight()
	end := m.scrollOff + listH
	if end > len(m.flat) {
		end = len(m.flat)
	}

	var lines []string
	for i := m.scrollOff; i < end; i++ {
		lines = append(lines, m.renderNode(i))
	}

	selectedCount := 0
	for _, n := range m.flat {
		if n.selected {
			selectedCount++
		}
	}

	footer := footerStyle.Render(fmt.Sprintf(
		"  ↑/↓ move  →/← expand  space select  a automount  o opencode  enter launch  esc clear  (%d selected)",
		selectedCount,
	))

	return lipgloss.JoinVertical(lipgloss.Left, header, "", strings.Join(lines, "\n"), "", footer)
}

func (m TreeModel) renderNode(i int) string {
	node := m.flat[i]
	isCursor := i == m.cursor
	indent := strings.Repeat("  ", node.depth)

	var expandIcon string
	if node.isFile {
		expandIcon = "  "
	} else if len(node.children) > 0 {
		if node.expanded {
			expandIcon = "▼ "
		} else {
			expandIcon = "▶ "
		}
	} else {
		expandIcon = "  "
	}

	var indicator string
	if !node.eligible {
		indicator = crossStyle.Render("[✗]")
	} else if node.selected {
		indicator = checkStyle.Render("[✓]")
	} else if !node.topLevel {
		indicator = coveredIndicatorStyle.Render("[·]")
	} else {
		indicator = eligibleStyle.Render("[ ]")
	}

	var name string
	if node.isFile {
		name = footerStyle.Render(node.name)
	} else if !node.eligible {
		name = ineligibleStyle.Render(node.name)
	} else if !node.topLevel {
		name = coveredEligibleStyle.Render(node.name)
	} else {
		name = eligibleStyle.Render(node.name)
	}

	var cursor string
	if isCursor {
		cursor = cursorFgStyle.Render(">")
	} else {
		cursor = " "
	}

	line := fmt.Sprintf("  %s%s%s %s %s", cursor, indent, expandIcon, indicator, name)

	if isCursor && m.width > sidebarWidth {
		padding := m.width - sidebarWidth - lipgloss.Width(line)
		if padding > 0 {
			line += strings.Repeat(" ", padding)
		}
		line = cursorBgStyle.Render(line)
	}

	return line
}
