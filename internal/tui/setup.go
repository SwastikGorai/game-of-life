package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type SetupModel struct {
	step        int
	list        list.Model
	scheme      ColorScheme
	randomStart bool
	colors      ColorScheme
}

func NewSetupModel() SetupModel {
	items := schemeItems()
	d := list.NewDefaultDelegate()
	l := list.New(items, d, 0, 0)
	l.Title = "Pick a color scheme"
	l.SetFilteringEnabled(false)
	return SetupModel{
		list:   l,
		colors: neonScheme,
	}
}

func (m SetupModel) Init() tea.Cmd {
	return nil
}

func (m SetupModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		m.list.SetHeight(msg.Height - 2)
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "enter":
			item, ok := m.list.SelectedItem().(setupItem)
			if !ok {
				return m, nil
			}
			switch m.step {
			case 0:
				scheme, ok := schemeByName(item.title)
				if ok {
					m.scheme = scheme
				}
				m.step = 1
				m.list.Title = "Starting position"
				m.list.SetItems(startItems())
				return m, nil
			case 1:
				m.randomStart = item.title == "Random"
				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m SetupModel) View() string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n%s%s%s\n\n", m.colors.Header, m.list.Title, m.colors.Reset)
	if m.step == 0 {
		b.WriteString("Use arrows/jk to choose a scheme.\n")
	} else {
		b.WriteString("Choose how to start.\n")
	}
	b.WriteString("\n")
	b.WriteString(m.list.View())
	b.WriteString("\n")
	b.WriteString(m.colors.Dim + "(press q to quit)" + m.colors.Reset + "\n")
	return b.String()
}

func (m SetupModel) Options() Options {
	return Options{
		Scheme:      m.scheme,
		RandomStart: m.randomStart,
		SeedDensity: 0.45,
	}
}

type setupItem struct {
	title string
	desc  string
}

func (i setupItem) Title() string       { return i.title }
func (i setupItem) Description() string { return i.desc }
func (i setupItem) FilterValue() string { return i.title }

func schemeItems() []list.Item {
	items := make([]list.Item, 0, len(Schemes()))
	for _, scheme := range Schemes() {
		title := scheme.Name + " " + paletteSwatch(scheme)
		items = append(items, setupItem{title: title, desc: scheme.Desc})
	}
	return items
}

func startItems() []list.Item {
	return []list.Item{
		setupItem{title: "Random", desc: "Seed the board before starting"},
		setupItem{title: "Manual", desc: "Toggle cells before pressing 'p'"},
	}
}

func schemeByName(name string) (ColorScheme, bool) {
	for _, scheme := range Schemes() {
		if strings.HasPrefix(name, scheme.Name) {
			return scheme, true
		}
	}
	return ColorScheme{}, false
}

func paletteSwatch(scheme ColorScheme) string {
	var b strings.Builder
	b.WriteString("[")
	b.WriteString(scheme.Alive + "#" + scheme.Reset)
	b.WriteString(scheme.AliveFresh + "#" + scheme.Reset)
	b.WriteString(scheme.Dead + scheme.Dim + "." + scheme.Reset)
	b.WriteString(scheme.Cursor + "•" + scheme.Reset)
	b.WriteString("]")
	return b.String()
}
