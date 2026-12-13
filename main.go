package main

import (
	"fmt"
	"os"
	"strings"

	"sshportfolio/content"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// model is the per-visitor UI state.

type model struct {
	sections []string // names shown in the menu
	selected int      // index of the highlighted section
	open     bool
	width    int // terminal size, filled in by tea.WindowSizeMsg
	height   int
}

// newModel builds the starting state. wish calls this once per visit.
func newModel() model {
	return model{
		sections: []string{"About", "Experience", "Projects", "Contact"},
		selected: 0,
	}
}

// Init runs once at startup.
func (m model) Init() tea.Cmd {
	return nil
}

// Update is the only place state changes: old model + message -> new model.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Sent once at startup and again on every resize.
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "right", "l":
			if !m.open && m.selected < len(m.sections)-1 {
				m.selected++
			}
		case "left", "h":
			if !m.open && m.selected > 0 {
				m.selected--
			}
		case "enter":
			m.open = true
		case "esc", "backspace":
			m.open = false // back to the menu; selected is unchanged
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

// "View" only reads the model and describes the screen.
func (m model) View() tea.View {

	var b strings.Builder

	// -----------------------------------------------------------
	// lipgloss styling library pink XD so good.
	var selectedStyle lipgloss.Style = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")) // pink
	// -----------------------------------------------------------

	if m.open {
		// 1. TITLE: same for every section.
		b.WriteString(selectedStyle.Render(m.sections[m.selected]))
		b.WriteString("\n\n")

		// 2. BODY: different per section. Only writes into b, no return here.
		switch m.sections[m.selected] {
		case "About":
			var wrap lipgloss.Style = lipgloss.NewStyle().Width(70)
			b.WriteString(wrap.Render(content.Tri.Bio))
		case "Experience":
			// Loop over every job, then over every highlight inside that job.
			for i, job := range content.Tri.Jobs {
				if i > 0 {
					b.WriteString("\n\n") // empty line between jobs (not before the first)
				}
				b.WriteString(job.Company)
				b.WriteString(" - ")
				b.WriteString(job.Role)
				b.WriteString(" (")
				b.WriteString(job.Dates)
				b.WriteString(")")
				for _, highlight := range job.Highlights {
					b.WriteString("\n  • ")
					b.WriteString(highlight)
				}
			}
		default:
			b.WriteString("coming soon")
		}

		// 3. FOOTER: same for every section.
		b.WriteString("\n\nesc to go back")

		// 4. One return for all sections.
		return m.centered(b.String())
	}

	for i, name := range m.sections {
		if i == m.selected {
			b.WriteString(selectedStyle.Render("> " + name))
			b.WriteString("   ")
		} else {
			b.WriteString("  ")
			b.WriteString(name)
			b.WriteString("   ")
		}
	}
	var menuLine string = b.String()

	// LEFT: the face art inside a pink rounded box.
	var boxStyle lipgloss.Style = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(1)
	var left string = boxStyle.Render(faceArt)

	// RIGHT: banner, tagline, menu and help, stacked top to bottom.
	var banner string = gradient(bannerArt,
		lipgloss.Color("205"), lipgloss.Color("#8A5CF6"), lipgloss.Color("#38BDF8"))

	var right string = lipgloss.JoinVertical(lipgloss.Left,
		banner,
		"",
		content.Tri.Tagline,
		"",
		menuLine,
		"",
		"← → / h l to move, enter to open, q to quit",
	)

	// Put the two blocks side by side, lined up at the top.
	var page string = lipgloss.JoinHorizontal(lipgloss.Top, left, "   ", right)

	return m.centered(page)
}

// centered puts content in the middle of the terminal, in full-screen mode.
func (m model) centered(page string) tea.View {
	// Place pads page with spaces so it sits in the centre of a
	// width x height box. Before the first WindowSizeMsg both are 0,
	// and Place just returns page unchanged.
	var screen string = lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, page)

	var v tea.View = tea.NewView(screen)
	v.AltScreen = true // take over the whole window, like vim; prompt comes back on quit
	return v
}

func main() {
	var p *tea.Program = tea.NewProgram(newModel())

	// Some error handling
	var err error

	// run the program
	_, err = p.Run()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}
