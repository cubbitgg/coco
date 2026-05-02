package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/cubbit/coco/internal/docker"
)

// AppModel is the top-level bubbletea model.
// Pointer receivers are required so m.program can be set before p.Run().
type AppModel struct {
	width, height    int
	sidebar          SidebarModel
	tree             TreeModel
	sessions         []*SessionModel
	activeSidebarIdx int
	inputMode        bool
	showHelp         bool
	dockerImage      string
	containerCommand string
	autoMount        bool
	openCode         bool
	dryRun           bool
	dryRunOutput     string
	dryRunHeader     string
	program          *tea.Program
}

func (m *AppModel) Init() tea.Cmd {
	if m.openCode {
		return func() tea.Msg { return LaunchOpenCodeMsg{} }
	}
	if m.autoMount {
		folders := collectTopLevelEligible(m.tree.root)
		if len(folders) > 0 {
			return func() tea.Msg { return LaunchContainersMsg{Folders: folders} }
		}
	}
	return m.tree.Init()
}

func (m *AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.sidebar.height = msg.Height
		mainW := m.mainWidth()
		m.tree.width = mainW
		m.tree.height = msg.Height
		for _, s := range m.sessions {
			s.width = mainW
			s.height = msg.Height
			s.Resize(uint16(msg.Height), uint16(mainW))
		}
		return m, nil

	case tea.KeyMsg:
		// In input mode all keys except Ctrl+P go to the active session pty.
		if m.inputMode {
			if msg.String() == "ctrl+p" {
				m.inputMode = false
				return m, nil
			}
			if m.activeSidebarIdx > 0 {
				s := m.sessions[m.activeSidebarIdx-1]
				if b := keyMsgToBytes(msg); len(b) > 0 {
					s.WriteInput(b)
				}
			}
			return m, nil
		}

		switch msg.String() {
		case "?":
			m.showHelp = !m.showHelp
			return m, nil
		case "tab":
			m.activeSidebarIdx = (m.activeSidebarIdx + 1) % len(m.sidebar.items)
			m.sidebar.activeIdx = m.activeSidebarIdx
			m.inputMode = false
			m.showHelp = false
			return m, nil
		case "shift+tab":
			m.activeSidebarIdx--
			if m.activeSidebarIdx < 0 {
				m.activeSidebarIdx = len(m.sidebar.items) - 1
			}
			m.sidebar.activeIdx = m.activeSidebarIdx
			m.inputMode = false
			m.showHelp = false
			return m, nil
		case "q", "ctrl+c":
			m.cleanup()
			return m, tea.Quit
		case "esc":
			if m.showHelp {
				m.showHelp = false
				return m, nil
			}
		case "i", "enter":
			if m.activeSidebarIdx > 0 {
				m.inputMode = true
				m.showHelp = false
				return m, nil
			}
			// "enter" on folder-selector falls through to tree.Update below
		}

		// Folder-selector: delegate all remaining keys to tree.
		if m.activeSidebarIdx == 0 {
			newTree, cmd := m.tree.Update(msg)
			m.tree = newTree.(TreeModel)
			return m, cmd
		}

	case LaunchOpenCodeMsg:
		if m.dryRun {
			m.dryRunHeader = "Dry-run mode — opencode command:"
			m.dryRunOutput = fmt.Sprintf("opencode\n\nWorking directory: %s", m.tree.workDir)
			return m, nil
		}
		id := len(m.sessions)
		sess, err := newLocalSession(id, "opencode", m.tree.workDir, "opencode", m.program)
		if err != nil {
			m.dryRunHeader = "Error"
			m.dryRunOutput = fmt.Sprintf("Error starting opencode: %v", err)
			return m, nil
		}
		sess.width = m.mainWidth()
		sess.height = m.height
		sess.Resize(uint16(m.height), uint16(m.mainWidth()))
		m.sessions = append(m.sessions, sess)
		m.sidebar.AddContainer(sess.name)
		m.activeSidebarIdx = len(m.sidebar.items) - 1
		m.sidebar.activeIdx = m.activeSidebarIdx
		m.inputMode = true
		return m, nil

	case LaunchContainersMsg:
		cfg := docker.Config{
			Image:   m.dockerImage,
			Command: m.containerCommand,
			WorkDir: m.tree.workDir,
			Folders: msg.Folders,
		}
		if m.dryRun {
			m.dryRunHeader = "Dry-run mode — docker command:"
			m.dryRunOutput = docker.DryRunCommand(cfg)
			return m, nil
		}
		id := len(m.sessions)
		sess, err := newSession(id, cfg, m.program)
		if err != nil {
			m.dryRunOutput = fmt.Sprintf("Error starting container: %v", err)
			return m, nil
		}
		sess.width = m.mainWidth()
		sess.height = m.height
		sess.Resize(uint16(m.height), uint16(m.mainWidth()))
		m.sessions = append(m.sessions, sess)
		m.sidebar.AddContainer(sess.name)
		m.activeSidebarIdx = len(m.sidebar.items) - 1
		m.sidebar.activeIdx = m.activeSidebarIdx
		m.inputMode = true
		return m, nil

	case ContainerOutputMsg:
		if msg.ID < len(m.sessions) {
			m.sessions[msg.ID].HandleOutput(msg.Data)
		}
		return m, nil

	case ContainerExitedMsg:
		if msg.ID < len(m.sessions) {
			s := m.sessions[msg.ID]
			s.status = fmt.Sprintf("exited(%d)", msg.ExitCode)
			m.sidebar.UpdateStatus(msg.ID, s.status)
			if m.activeSidebarIdx == msg.ID+1 {
				m.inputMode = false
			}
		}
		return m, nil
	}

	return m, nil
}

func (m *AppModel) View() string {
	sidebar := m.sidebar.View()
	main := m.renderMain()
	return lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main)
}

func (m *AppModel) renderMain() string {
	if m.showHelp {
		return renderHelp(m.mainWidth(), m.height)
	}
	if m.dryRunOutput != "" {
		return renderDryRun(m.dryRunHeader, m.dryRunOutput, m.mainWidth(), m.height)
	}
	if m.activeSidebarIdx == 0 {
		return m.tree.View()
	}
	sessIdx := m.activeSidebarIdx - 1
	if sessIdx < len(m.sessions) {
		return m.sessions[sessIdx].View(m.inputMode)
	}
	return ""
}

func (m *AppModel) mainWidth() int {
	w := m.width - sidebarWidth
	if w < 0 {
		return 0
	}
	return w
}

func (m *AppModel) cleanup() {
	for _, s := range m.sessions {
		s.Close()
	}
}

func renderDryRun(header, cmd string, width, _ int) string {
	header = dryRunHeaderStyle.Render(header)
	body := dryRunBodyStyle.Render(cmd)
	content := lipgloss.JoinVertical(lipgloss.Left, header, "", body)

	boxW := width - 6
	if boxW < 10 {
		boxW = 10
	}
	return dryRunBoxStyle.Width(boxW).Render(content)
}

func renderHelp(width, _ int) string {
	sections := []struct{ title, keys string }{
		{"Navigation", strings.Join([]string{
			"  Tab / Shift+Tab      Switch between sidebar panels",
			"  q / Ctrl+C          Quit (when not in input mode)",
			"  ?  /  Esc           Toggle this help panel",
		}, "\n")},
		{"Folder Selector", strings.Join([]string{
			"  ↑ / ↓  or  k / j   Move cursor up / down",
			"  → / ←  or  l / h   Expand / collapse folder",
			"  Space               Toggle selection (top-level eligible only)",
			"  a                   Launch all top-level eligible folders",
			"  o                   Launch opencode in working directory",
			"  Enter               Launch containers for selected folders",
			"  Esc                 Clear all selections",
		}, "\n")},
		{"Container Panel", strings.Join([]string{
			"  i / Enter           Enter input mode (type into container)",
			"  Ctrl+P              Exit input mode (return to TUI navigation)",
		}, "\n")},
	}

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	keyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	divider := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render(strings.Repeat("─", 48))

	var parts []string
	parts = append(parts, titleStyle.Render("  Key Bindings"), divider)
	for _, s := range sections {
		parts = append(parts, "", titleStyle.Render("  "+s.title), keyStyle.Render(s.keys))
	}
	parts = append(parts, "", lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("  Press ? or Esc to close."))

	content := strings.Join(parts, "\n")
	boxW := width - 6
	if boxW < 20 {
		boxW = 20
	}
	return helpBoxStyle.Width(boxW).Render(content)
}

// RunApp launches the persistent TUI and manages the full session lifecycle.
func RunApp(workDir, dockerImage, containerCommand string, dryRun, autoMount, openCode bool) error {
	tree, err := newTreeModel(workDir)
	if err != nil {
		return fmt.Errorf("loading directory tree: %w", err)
	}

	m := &AppModel{
		dockerImage:      dockerImage,
		containerCommand: containerCommand,
		autoMount:        autoMount,
		openCode:         openCode,
		dryRun:           dryRun,
		dryRunHeader:     "Dry-run mode — docker command:",
		sidebar:          newSidebarModel(),
		tree:             tree,
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	m.program = p

	_, err = p.Run()
	return err
}
