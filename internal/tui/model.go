package tui

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/SwastikGorai/game-of-life/internal/game"
)

const (
	defaultBoardWidth  = 40
	defaultBoardHeight = 20
	minTick            = 25 * time.Millisecond
	maxTick            = 1000 * time.Millisecond
	cellWidth          = 2
	headerLines        = 3
	boxBorderX         = 1
	boxPaddingX        = 1
	boxBorderY         = 1
)

type tickMsg time.Time

type Model struct {
	board          game.Board
	lastBoard      game.Board
	hasLast        bool
	cursorX        int
	cursorY        int
	running        bool
	speed          time.Duration
	windowW        int
	windowH        int
	rng            *rand.Rand
	colors         ColorScheme
	viewport       viewport.Model
	ready          bool
	spinner        spinner.Model
	boxStyle       lipgloss.Style
	centerOnResize bool
	mouseDown      bool
}

type Options struct {
	Scheme      ColorScheme
	RandomStart bool
	SeedDensity float64
	Speed       time.Duration
	BoardWidth  int
	BoardHeight int
}

func NewModel(opts Options) Model {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	width := defaultBoardWidth
	height := defaultBoardHeight
	if opts.BoardWidth > 0 {
		width = opts.BoardWidth
	}
	if opts.BoardHeight > 0 {
		height = opts.BoardHeight
	}
	board := game.NewBoard(width, height)
	density := 0.45
	if opts.SeedDensity > 0 {
		density = opts.SeedDensity
	}
	if opts.RandomStart {
		board.SeedRandom(rng, density)
	}
	speed := 60 * time.Millisecond
	if opts.Speed > 0 {
		speed = opts.Speed
	}
	scheme := neonScheme
	if opts.Scheme.Name != "" {
		scheme = opts.Scheme
	}
	spin := spinner.New()
	spin.Spinner = spinner.Line
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(0, 1)
	return Model{
		board:          board,
		speed:          speed,
		rng:            rng,
		running:        false,
		colors:         scheme,
		spinner:        spin,
		boxStyle:       boxStyle,
		centerOnResize: opts.RandomStart,
	}
}

func (m Model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tickMsg:
		if m.running {
			m.applyStep()
			cmds = append(cmds, tickCmd(m.speed))
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)
	case tea.WindowSizeMsg:
		m.windowW = msg.Width
		m.windowH = msg.Height
		m.updateViewport(msg.Width, msg.Height)
	case tea.MouseMsg:
		if m.ready {
			m.handleMouse(msg)
			var cmd tea.Cmd
			m.viewport, cmd = m.viewport.Update(msg)
			cmds = append(cmds, cmd)
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "p":
			m.running = !m.running
			if m.running {
				cmds = append(cmds, tickCmd(m.speed))
			}
		case "s":
			m.applyStep()
		case " ":
			m.toggleCell(m.cursorX, m.cursorY)
		case "r":
			m.board.SeedRandom(m.rng, 0.33)
			m.running = false
			m.hasLast = false
		case "c":
			m.board.Clear()
			m.running = false
			m.hasLast = false
		case "+":
			cmds = append(cmds, m.adjustSpeed(-25*time.Millisecond)...)
		case "-":
			cmds = append(cmds, m.adjustSpeed(25*time.Millisecond)...)
		case "up", "k":
			if m.cursorY > 0 {
				m.cursorY--
			}
		case "down", "j":
			if m.cursorY < m.board.Height-1 {
				m.cursorY++
			}
		case "left", "h":
			if m.cursorX > 0 {
				m.cursorX--
			}
		case "right", "l":
			if m.cursorX < m.board.Width-1 {
				m.cursorX++
			}
		}
	}
	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	var b strings.Builder
	status := "paused"
	if m.running {
		status = "running"
	}
	statusColor := m.colors.StatusIdle
	if m.running {
		statusColor = m.colors.StatusRun
	}
	stateIndicator := "||"
	if m.running {
		stateIndicator = m.spinner.View()
	}
	fmt.Fprintf(&b, "%s%sConway's Game of Life%s %s(%s)%s %s | speed: %s | board: %dx%d | scheme: %s\n",
		m.colors.Bold, m.colors.Header, m.colors.Reset, statusColor, status, m.colors.Reset, stateIndicator, m.speed, m.board.Width, m.board.Height, m.colors.Name)
	fmt.Fprintf(&b, "%sControls:%s arrows/hjkl move, space toggle, p play/pause, s step, r random, c clear, +/- speed, q quit\n\n",
		m.colors.Underline, m.colors.Reset)

	gridWidth := m.board.Width * cellWidth
	if m.windowW > 0 && m.windowH > 0 {
		if m.windowW < gridWidth || m.windowH < m.board.Height+headerLines {
			fmt.Fprintf(&b, "%sWarning:%s terminal is small; grid may wrap. Resize for best view.\n\n", m.colors.Warning, m.colors.Reset)
		}
	}

	if !m.ready {
		b.WriteString("Loading...\n")
		return b.String()
	}
	m.viewport.SetContent(m.renderGrid())
	b.WriteString(m.boxStyle.Render(m.viewport.View()))
	return b.String()
}

func (m Model) renderGrid() string {
	var b strings.Builder
	for y := 0; y < m.board.Height; y++ {
		for x := 0; x < m.board.Width; x++ {
			if x == m.cursorX && y == m.cursorY {
				b.WriteString(m.colors.Cursor + m.colors.Blink + "[]" + m.colors.Reset)
				continue
			}
			if m.board.At(x, y) == game.Alive {
				if m.hasLast && m.lastBoard.At(x, y) == game.Dead {
					b.WriteString(m.colors.AliveFresh + "##" + m.colors.Reset)
				} else {
					b.WriteString(m.colors.Alive + "##" + m.colors.Reset)
				}
			} else {
				b.WriteString(m.colors.Dead + m.colors.Dim + ".." + m.colors.Reset)
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func (m *Model) handleMouse(msg tea.MouseMsg) {
	x, y, ok := m.mouseToCell(msg)
	if !ok {
		if msg.Action == tea.MouseActionRelease {
			m.mouseDown = false
		}
		return
	}

	switch msg.Action {
	case tea.MouseActionPress:
		m.mouseDown = msg.Button == tea.MouseButtonLeft
		if msg.Button == tea.MouseButtonLeft {
			m.setCell(x, y, game.Alive)
		}
		if msg.Button == tea.MouseButtonRight {
			m.setCell(x, y, game.Dead)
		}
	case tea.MouseActionRelease:
		m.mouseDown = false
	case tea.MouseActionMotion:
		if m.mouseDown {
			m.setCell(x, y, game.Alive)
		}
	}
}

func (m Model) mouseToCell(msg tea.MouseMsg) (int, int, bool) {
	contentStartY := headerLines + boxBorderY
	contentStartX := boxBorderX + boxPaddingX
	relX := msg.X - contentStartX
	relY := msg.Y - contentStartY
	if relX < 0 || relY < 0 {
		return 0, 0, false
	}
	if relX >= m.board.Width*2 || relY >= m.board.Height {
		return 0, 0, false
	}
	return relX / 2, relY, true
}

func tickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func viewportHeight(windowH int) int {
	height := windowH - 5
	if height < 1 {
		return 1
	}
	return height
}

func viewportWidth(windowW int) int {
	width := windowW - 4
	if width < 1 {
		return 1
	}
	return width
}

func clampDuration(value, min, max time.Duration) time.Duration {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}

func resizeBoard(current game.Board, width, height int) game.Board {
	next := game.NewBoard(width, height)
	minW := current.Width
	if width < minW {
		minW = width
	}
	minH := current.Height
	if height < minH {
		minH = height
	}
	for y := 0; y < minH; y++ {
		for x := 0; x < minW; x++ {
			next.Set(x, y, current.At(x, y))
		}
	}
	return next
}

func resizeBoardCentered(current game.Board, width, height int) game.Board {
	next := game.NewBoard(width, height)
	if current.Width == 0 || current.Height == 0 {
		return next
	}
	offsetX := (width - current.Width) / 2
	offsetY := (height - current.Height) / 2
	for y := 0; y < current.Height; y++ {
		for x := 0; x < current.Width; x++ {
			tx := x + offsetX
			ty := y + offsetY
			if next.InBounds(tx, ty) {
				next.Set(tx, ty, current.At(x, y))
			}
		}
	}
	return next
}

func (m *Model) updateViewport(width, height int) {
	if !m.ready {
		m.viewport = viewport.New(viewportWidth(width), viewportHeight(height))
		m.ready = true
	} else {
		m.viewport.Width = viewportWidth(width)
		m.viewport.Height = viewportHeight(height)
	}

	newWidth := m.viewport.Width / cellWidth
	newHeight := m.viewport.Height
	if newWidth < 1 {
		newWidth = 1
	}
	if newHeight < 1 {
		newHeight = 1
	}
	if newWidth != m.board.Width || newHeight != m.board.Height {
		if m.centerOnResize {
			m.board = resizeBoardCentered(m.board, newWidth, newHeight)
			m.centerOnResize = false
		} else {
			m.board = resizeBoard(m.board, newWidth, newHeight)
		}
		m.lastBoard = game.Board{}
		m.hasLast = false
		m.cursorX = clampInt(m.cursorX, 0, m.board.Width-1)
		m.cursorY = clampInt(m.cursorY, 0, m.board.Height-1)
	}
}

func (m *Model) applyStep() {
	m.lastBoard = m.board
	m.hasLast = true
	m.board = m.board.Step()
}

func (m *Model) toggleCell(x, y int) {
	if m.board.At(x, y) == game.Alive {
		m.setCell(x, y, game.Dead)
		return
	}
	m.setCell(x, y, game.Alive)
}

func (m *Model) setCell(x, y int, state game.CellState) {
	m.board.Set(x, y, state)
	m.hasLast = false
}

func (m *Model) adjustSpeed(delta time.Duration) []tea.Cmd {
	m.speed = clampDuration(m.speed+delta, minTick, maxTick)
	if m.running {
		return []tea.Cmd{tickCmd(m.speed)}
	}
	return nil
}

func clampInt(value, min, max int) int {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
