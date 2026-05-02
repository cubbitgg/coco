package tui

import "github.com/charmbracelet/lipgloss"

const sidebarWidth = 32

var (
	sidebarStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), false, true, false, false).
			BorderForeground(lipgloss.Color("240")).
			Width(sidebarWidth - 1)

	activeItemStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("63")).
			Foreground(lipgloss.Color("230")).
			Bold(true)

	inactiveItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252"))

	headerStyle           = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	eligibleStyle         = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	ineligibleStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	coveredIndicatorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	coveredEligibleStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	cursorBgStyle         = lipgloss.NewStyle().Background(lipgloss.Color("237"))
	cursorFgStyle         = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
	footerStyle           = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	checkStyle            = lipgloss.NewStyle().Foreground(lipgloss.Color("10")).Bold(true)
	crossStyle            = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	sessionStatusBarStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("237")).
				Foreground(lipgloss.Color("252"))

	inputModeBarStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("22")).
				Foreground(lipgloss.Color("82")).
				Bold(true)

	helpBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("244"))

	dryRunBoxStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("214")).Padding(1, 2)
	dryRunHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
	dryRunBodyStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))

	helpBoxStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("39")).Padding(1, 2)
)
