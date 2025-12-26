package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/SwastikGorai/game-of-life/internal/tui"
)

func main() {
	setupProgram := tea.NewProgram(tui.NewSetupModel(), tea.WithAltScreen())
	result, err := setupProgram.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to run setup: %v\n", err)
		os.Exit(1)
	}

	setupModel, ok := result.(tui.SetupModel)
	if !ok {
		fmt.Fprintln(os.Stderr, "setup cancelled")
		os.Exit(1)
	}

	opts := setupModel.Options()
	program := tea.NewProgram(tui.NewModel(opts), tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to run TUI: %v\n", err)
		os.Exit(1)
	}
}
