package tui

import (
	"fmt"
	"strings"
)

// SidebarItem is a row in the left sidebar.
type SidebarItem struct {
	Label  string
	Status string
}

// SidebarModel manages the left sidebar panel.
type SidebarModel struct {
	items     []SidebarItem
	activeIdx int
	height    int
}

func newSidebarModel() SidebarModel {
	return SidebarModel{
		items: []SidebarItem{{Label: "Folder Selector"}},
	}
}

func (m *SidebarModel) AddContainer(name string) {
	m.items = append(m.items, SidebarItem{Label: name, Status: "running"})
}

func (m *SidebarModel) UpdateStatus(id int, status string) {
	idx := id + 1 // 0=folder-selector, 1..N=containers
	if idx < len(m.items) {
		m.items[idx].Status = status
	}
}

func (m SidebarModel) View() string {
	contentW := sidebarWidth - 1 // -1 for right border character

	var lines []string
	for i, item := range m.items {
		label := item.Label
		if item.Status != "" {
			label = fmt.Sprintf("%s [%s]", label, item.Status)
		}

		prefix := "  "
		if i == m.activeIdx {
			prefix = "> "
		}
		text := prefix + label

		// Truncate to content width
		runes := []rune(text)
		if len(runes) > contentW {
			text = string(runes[:contentW-1]) + "…"
		}

		if i == m.activeIdx {
			lines = append(lines, activeItemStyle.Width(contentW).Render(text))
		} else {
			lines = append(lines, inactiveItemStyle.Width(contentW).Render(text))
		}
	}

	// Pad remaining rows to fill height
	emptyLine := strings.Repeat(" ", contentW)
	for len(lines) < m.height {
		lines = append(lines, emptyLine)
	}

	return sidebarStyle.Height(m.height).Render(strings.Join(lines, "\n"))
}
