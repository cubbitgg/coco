package tui

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/creack/pty"
	"github.com/cubbit/coco/internal/docker"
	"github.com/hinshun/vt10x"
)

// Attribute bit positions in vt10x Glyph.Mode (unexported in vt10x, mirrored here).
const (
	vtAttrReverse   int16 = 1 << 0
	vtAttrUnderline int16 = 1 << 1
	vtAttrBold      int16 = 1 << 2
	vtAttrItalic    int16 = 1 << 4
)

// SessionModel manages a running Docker container via a pty subprocess.
// Terminal state is handled by a vt10x emulator so Claude's interactive
// output (spinners, permission prompts, cursor movement) renders correctly.
type SessionModel struct {
	id      int
	name    string
	status  string
	ptmx    *os.File
	cmd     *exec.Cmd
	term    vt10x.Terminal
	width   int
	height  int
	program *tea.Program
}

// keyToBytes maps bubbletea key names to raw terminal byte sequences.
var keyToBytes = map[string][]byte{
	"up":        {0x1b, '[', 'A'},
	"down":      {0x1b, '[', 'B'},
	"right":     {0x1b, '[', 'C'},
	"left":      {0x1b, '[', 'D'},
	"home":      {0x1b, '[', 'H'},
	"end":       {0x1b, '[', 'F'},
	"pgup":      {0x1b, '[', '5', '~'},
	"pgdown":    {0x1b, '[', '6', '~'},
	"delete":    {0x1b, '[', '3', '~'},
	"enter":     {'\r'},
	"backspace": {0x7f},
	"tab":       {'\t'},
	"esc":       {0x1b},
	"space":     {' '},
	"ctrl+a":    {0x01},
	"ctrl+b":    {0x02},
	"ctrl+c":    {0x03},
	"ctrl+d":    {0x04},
	"ctrl+e":    {0x05},
	"ctrl+f":    {0x06},
	"ctrl+g":    {0x07},
	"ctrl+h":    {0x08},
	"ctrl+k":    {0x0b},
	"ctrl+l":    {0x0c},
	"ctrl+n":    {0x0e},
	"ctrl+o":    {0x0f},
	"ctrl+p":    {0x10},
	"ctrl+q":    {0x11},
	"ctrl+r":    {0x12},
	"ctrl+s":    {0x13},
	"ctrl+t":    {0x14},
	"ctrl+u":    {0x15},
	"ctrl+v":    {0x16},
	"ctrl+w":    {0x17},
	"ctrl+x":    {0x18},
	"ctrl+y":    {0x19},
	"ctrl+z":    {0x1a},
	"f1":        {0x1b, 'O', 'P'},
	"f2":        {0x1b, 'O', 'Q'},
	"f3":        {0x1b, 'O', 'R'},
	"f4":        {0x1b, 'O', 'S'},
	"f5":        {0x1b, '[', '1', '5', '~'},
	"f6":        {0x1b, '[', '1', '7', '~'},
	"f7":        {0x1b, '[', '1', '8', '~'},
	"f8":        {0x1b, '[', '1', '9', '~'},
	"f9":        {0x1b, '[', '2', '0', '~'},
	"f10":       {0x1b, '[', '2', '1', '~'},
	"f11":       {0x1b, '[', '2', '3', '~'},
	"f12":       {0x1b, '[', '2', '4', '~'},
}

func containerName(folders []string) string {
	sorted := make([]string, len(folders))
	copy(sorted, folders)
	sort.Strings(sorted)
	h := sha256.Sum256([]byte(strings.Join(sorted, "\x00")))
	return fmt.Sprintf("agent-sandbox-%x", h[:4])
}

func newSession(id int, cfg docker.Config, program *tea.Program) (*SessionModel, error) {
	name := containerName(cfg.Folders)
	cfg.Name = name
	args := docker.BuildArgs(cfg)
	cmd := exec.Command("docker", args...)

	ptmx, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("starting container: %w", err)
	}

	s := &SessionModel{
		id:      id,
		name:    name,
		status:  "running",
		ptmx:    ptmx,
		cmd:     cmd,
		term:    vt10x.New(vt10x.WithSize(80, 24)), // will be corrected by first Resize
		program: program,
	}

	go func() {
		buf := make([]byte, 4096)
		for {
			n, readErr := ptmx.Read(buf)
			if n > 0 {
				data := make([]byte, n)
				copy(data, buf[:n])
				program.Send(ContainerOutputMsg{ID: id, Data: data})
			}
			if readErr != nil {
				break
			}
		}
		exitCode := 0
		if err := cmd.Wait(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			}
		}
		program.Send(ContainerExitedMsg{ID: id, ExitCode: exitCode})
	}()

	return s, nil
}

func newLocalSession(id int, name, workDir, command string, program *tea.Program) (*SessionModel, error) {
	cmd := exec.Command(command)
	cmd.Dir = workDir

	ptmx, err := pty.Start(cmd)
	if err != nil {
		return nil, fmt.Errorf("starting %s: %w", command, err)
	}

	s := &SessionModel{
		id:      id,
		name:    name,
		status:  "running",
		ptmx:    ptmx,
		cmd:     cmd,
		term:    vt10x.New(vt10x.WithSize(80, 24)),
		program: program,
	}

	go func() {
		buf := make([]byte, 4096)
		for {
			n, readErr := ptmx.Read(buf)
			if n > 0 {
				data := make([]byte, n)
				copy(data, buf[:n])
				program.Send(ContainerOutputMsg{ID: id, Data: data})
			}
			if readErr != nil {
				break
			}
		}
		exitCode := 0
		if err := cmd.Wait(); err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			}
		}
		program.Send(ContainerExitedMsg{ID: id, ExitCode: exitCode})
	}()

	return s, nil
}

// HandleOutput feeds raw pty bytes into the VT emulator.
func (s *SessionModel) HandleOutput(data []byte) {
	s.term.Write(data) //nolint:errcheck
}

// WriteInput forwards raw bytes to the container's pty.
func (s *SessionModel) WriteInput(b []byte) {
	if s.ptmx != nil {
		s.ptmx.Write(b) //nolint:errcheck
	}
}

// Resize updates both the pty and the VT emulator dimensions.
// The VT gets height-2 rows to leave room for the status and help bars.
func (s *SessionModel) Resize(rows, cols uint16) {
	vtRows := int(rows) - 2
	if vtRows < 1 {
		vtRows = 1
	}
	s.term.Resize(int(cols), vtRows) // vt10x: cols first, rows second
	if s.ptmx != nil {
		pty.Setsize(s.ptmx, &pty.Winsize{Rows: uint16(vtRows), Cols: cols}) //nolint:errcheck
	}
}

// Close shuts down the pty master fd.
func (s *SessionModel) Close() {
	if s.ptmx != nil {
		s.ptmx.Close()
	}
}

// View renders the VT screen with a status bar (top) and help bar (bottom).
func (s *SessionModel) View(inputMode bool) string {
	statusText := fmt.Sprintf(" %s [%s]", s.name, s.status)
	if inputMode {
		statusText += "  ● INPUT MODE"
	}

	var statusBar string
	if inputMode {
		statusBar = inputModeBarStyle.Width(s.width).Render(statusText)
	} else {
		statusBar = sessionStatusBarStyle.Width(s.width).Render(statusText)
	}

	var helpBar string
	if inputMode {
		helpBar = helpBarStyle.Width(s.width).Render("  Ctrl+P exit input mode  Tab/Shift+Tab switch panel")
	} else {
		helpBar = helpBarStyle.Width(s.width).Render("  i/Enter input mode  Tab switch panel  ? help  q quit")
	}

	visibleH := s.height - 2
	if visibleH < 1 {
		return lipgloss.JoinVertical(lipgloss.Left, statusBar, helpBar)
	}

	return lipgloss.JoinVertical(lipgloss.Left, statusBar, s.renderVT(visibleH), helpBar)
}

// renderVT converts the VT emulator screen buffer to an ANSI string.
func (s *SessionModel) renderVT(visibleH int) string {
	s.term.Lock()
	defer s.term.Unlock()

	cols, rows := s.term.Size()
	if visibleH < rows {
		rows = visibleH
	}

	lines := make([]string, 0, rows)
	for y := 0; y < rows; y++ {
		var sb strings.Builder
		prevFG := vt10x.DefaultFG
		prevBG := vt10x.DefaultBG
		var prevMode int16

		for x := 0; x < cols; x++ {
			g := s.term.Cell(x, y)
			if g.FG != prevFG {
				sb.WriteString(vtColorAnsi(g.FG, false))
				prevFG = g.FG
			}
			if g.BG != prevBG {
				sb.WriteString(vtColorAnsi(g.BG, true))
				prevBG = g.BG
			}
			if g.Mode != prevMode {
				sb.WriteString(vtModeAnsi(g.Mode, prevMode))
				prevMode = g.Mode
			}
			if g.Char == 0 {
				sb.WriteRune(' ')
			} else {
				sb.WriteRune(g.Char)
			}
		}
		sb.WriteString("\033[0m") // reset at end of each line
		lines = append(lines, sb.String())
	}
	return strings.Join(lines, "\n")
}

// vtColorAnsi returns the ANSI escape code to set a vt10x color.
func vtColorAnsi(c vt10x.Color, bg bool) string {
	switch c {
	case vt10x.DefaultFG, vt10x.DefaultCursor:
		if !bg {
			return "\033[39m"
		}
		return "\033[49m"
	case vt10x.DefaultBG:
		if bg {
			return "\033[49m"
		}
		return "\033[39m"
	}
	n := uint32(c)
	switch {
	case n < 8:
		if bg {
			return fmt.Sprintf("\033[%dm", 40+n)
		}
		return fmt.Sprintf("\033[%dm", 30+n)
	case n < 16:
		if bg {
			return fmt.Sprintf("\033[%dm", 100+n-8)
		}
		return fmt.Sprintf("\033[%dm", 90+n-8)
	default:
		if bg {
			return fmt.Sprintf("\033[48;5;%dm", n)
		}
		return fmt.Sprintf("\033[38;5;%dm", n)
	}
}

// vtModeAnsi emits delta ANSI codes to transition from prevMode to mode.
func vtModeAnsi(mode, prev int16) string {
	var sb strings.Builder
	toggle := func(attr int16, on, off string) {
		if mode&attr != 0 && prev&attr == 0 {
			sb.WriteString(on)
		} else if mode&attr == 0 && prev&attr != 0 {
			sb.WriteString(off)
		}
	}
	toggle(vtAttrBold, "\033[1m", "\033[22m")
	toggle(vtAttrUnderline, "\033[4m", "\033[24m")
	toggle(vtAttrReverse, "\033[7m", "\033[27m")
	toggle(vtAttrItalic, "\033[3m", "\033[23m")
	return sb.String()
}

// keyMsgToBytes converts a bubbletea key event to raw terminal bytes.
func keyMsgToBytes(msg tea.KeyMsg) []byte {
	if b, ok := keyToBytes[msg.String()]; ok {
		return b
	}
	if len(msg.Runes) > 0 {
		var out []byte
		for _, r := range msg.Runes {
			out = append(out, []byte(string(r))...)
		}
		return out
	}
	return nil
}
