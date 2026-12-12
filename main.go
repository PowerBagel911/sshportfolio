package main

import (
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// menu is the per-visitor UI state.

type menu struct {
	sections []string // names shown in the menu
	selected int      // index of the highlighted section
}

// newMenu builds the starting state. wish calls this once per visit.
func newMenu() menu {
	return menu{
		sections: []string{"About", "Experience", "Projects", "Contact"},
		selected: 0,
	}
}

// Init runs once at startup. nil = no command to run.
func (m menu) Init() tea.Cmd {
	return nil
}

// Update is the only place state changes: old model + message -> new model.
func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "right", "l":
			if m.selected < len(m.sections)-1 {
				m.selected++
			}
		case "left", "h":
			if m.selected > 0 {
				m.selected--
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

// "View" only reads the model and describes the screen.
func (m menu) View() tea.View {
	var b strings.Builder

	for i, name := range m.sections {
		if i == m.selected {
			b.WriteString("> ")
			b.WriteString(name)
			b.WriteString("   ")
		} else {
			b.WriteString("  ")
			b.WriteString(name)
			b.WriteString("   ")
		}
	}
	b.WriteString("\n\n← → to move, q to quit\n")

	return tea.NewView(b.String())
}

func main() {
	var p *tea.Program = tea.NewProgram(newMenu())

	var err error
	_, err = p.Run()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
