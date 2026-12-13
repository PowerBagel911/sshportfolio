package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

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
	frame    int // counts ticks since start; drives the intro animation
	revealAt int // frame when the current scan-line reveal started

	demo    game      // self-playing table on the home screen
	match   game      // full-screen game against the computer
	playing bool      // true while the visitor is in a match
	loaded  bool      // false until the intro has finished drawing the page
	lastKey time.Time // when the visitor last pressed a key; used to quit idle sessions
}

// homeHelp is the hint line under the menu on the home screen.
const homeHelp string = "← → / h l to move, enter to open, p to play, q to quit"

// faceBoxStyle draws the grey rounded box around the face art.
var faceBoxStyle lipgloss.Style = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("240")).
	Padding(1)

// introFrames is how many ticks the intro lasts. The home page is about
// 31 rows tall and the scan line moves 1 row per tick, so 40 leaves room.
const introFrames int = 40

// idleTimeout: no keypress for this long and the session ends, so abandoned
// windows don't keep a 30ms animation timer running on the server forever.
const idleTimeout time.Duration = 10 * time.Minute

// tickMsg is our own message type: "30ms have passed".
type tickMsg struct{}

// tick asks Bubble Tea to send us a tickMsg after 30ms.
func tick() tea.Cmd {
	return tea.Tick(30*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg{}
	})
}

// newModel builds the starting state. wish calls this once per visit.
func newModel() model {
	// Size the demo table to fill the space under the help line, so its
	// bottom lines up with the face box. Measured, not typed in, so it
	// still fits if the face art changes.
	var faceH int = lipgloss.Height(faceBoxStyle.Render(faceArt))
	// TrimRight: banner.txt ends with a newline, which Height would count as an extra row.
	var textRows int = lipgloss.Height(strings.TrimRight(bannerArt, "\n")) + 6 // banner, blank, tagline, blank, menu, blank, help
	var tableH int = faceH - textRows - 1 - 1 - 2                              // minus blank line, score line, top+bottom border
	var tableW int = lipgloss.Width(homeHelp) - 2                              // as wide as the help line, minus the side borders

	// Every visit gets a different seed, so every visitor sees a different rally.
	var seed uint64 = uint64(time.Now().UnixNano())

	return model{
		sections: []string{"About", "Experience", "Projects", "Contact"},
		selected: 0,
		demo:     newGame(tableW, tableH, seed, false),
		lastKey:  time.Now(),
	}
}

// Init runs once at startup: start the clock for the intro.
func (m model) Init() tea.Cmd {
	return tick()
}

// Update is the only place state changes: old model + message -> new model.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:

		m.frame++
		// Nobody has touched a key for a long time: end the visit.
		if time.Since(m.lastKey) > idleTimeout {
			return m, tea.Quit
		}
		if m.frame >= introFrames {
			m.loaded = true // the intro sweep is done: the page is fully drawn
		}
		// Advance whichever ping pong table is on screen.
		if m.playing {
			m.match = m.match.step()
		} else if (m.loaded) && (!m.open) {
			m.demo = m.demo.step() // the demo pauses while a section is open
		}
		// Keep ticking forever: the intro uses the first frames, then the
		// shimmer and the tables keep using every tick.
		return m, tick()
	case tea.WindowSizeMsg:
		// Sent once at startup and again on every resize.
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		m.lastKey = time.Now() // the visitor is still here
		// Any key (except quit) during the intro skips to the end.
		if (m.frame < introFrames) && (msg.String() != "q") && (msg.String() != "ctrl+c") {
			m.frame = introFrames
			m.loaded = true // skipping the intro counts as loaded
			return m, nil
		}
		// In a match, the keys control your paddle instead of the menu.
		if m.playing {
			switch msg.String() {
			case "up", "k":
				m.match = m.match.movePlayer(-1)
			case "down", "j":
				m.match = m.match.movePlayer(1)
			case "p":
				if m.match.over {
					m = m.startMatch() // play again
				}
			case "esc", "backspace":
				m.playing = false
				m.revealAt = m.frame
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}
		switch msg.String() {
		case "p":
			if !m.open {
				m = m.startMatch()
			}
		case "right", "l":
			if (!m.open) && (m.selected < len(m.sections)-1) {
				m.selected++
			}
		case "left", "h":
			if (!m.open) && (m.selected > 0) {
				m.selected--
			}
		case "enter":
			if !m.open {
				m.open = true
				m.revealAt = m.frame // start a new scan-line reveal
			}
		case "esc", "backspace":
			if m.open {
				m.open = false // back to the menu; selected is unchanged
				m.revealAt = m.frame
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

// "View" only reads the model and describes the screen.
func (m model) View() tea.View {
	if m.playing {
		return m.centered(m.reveal(m.matchView()))
	}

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
		case "Contact":
			// Each link: a fixed-width label, then underlined pink text that
			// is clickable in terminals that support hyperlinks (OSC 8).
			var labelStyle lipgloss.Style = lipgloss.NewStyle().Width(10)
			for i, link := range content.Tri.Links {
				if i > 0 {
					b.WriteString("\n")
				}
				b.WriteString(labelStyle.Render(link.Label))
				b.WriteString(renderLink(link))
			}
		case "Projects":
			// For now: point visitors to GitHub. Find the link by its label
			// so the order of Links in tri.go doesn't matter.
			b.WriteString("Everything I build lives on GitHub:\n\n")
			for _, link := range content.Tri.Links {
				if link.Label == "GitHub" {
					b.WriteString(renderLink(link))
				}
			}
		default:
			b.WriteString("coming soon")
		}

		// 3. FOOTER: same for every section.
		b.WriteString("\n\nesc to go back")

		// 4. One return for all sections.
		return m.centered(m.reveal(b.String()))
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

	// LEFT: the face art inside a grey rounded box.
	var left string = faceBoxStyle.Render(faceArt)

	// RIGHT: banner, tagline, menu and help, stacked top to bottom.
	var banner string = gradient(bannerArt, m.frame/2, // shift 1 column every 2 ticks (~60ms)
		lipgloss.Color("205"), lipgloss.Color("#8A5CF6"), lipgloss.Color("#38BDF8"))

	var right string = lipgloss.JoinVertical(lipgloss.Left,
		banner,
		"",
		content.Tri.Tagline,
		"",
		menuLine,
		"",
		homeHelp,
		"",
		m.demo.view(), // the self-playing ping pong table
	)

	// Put the two blocks side by side, lined up at the top.
	var page string = lipgloss.JoinHorizontal(lipgloss.Top, left, "   ", right)

	return m.centered(m.reveal(page))
}

// startMatch begins a new full-screen game sized to the terminal.
func (m model) startMatch() model {
	// Leave a little margin, and room for the score, help and result lines.
	var w int = max(30, m.width-6)
	var h int = max(10, m.height-7)
	m.match = newGame(w, h, uint64(time.Now().UnixNano()), true)
	// Hold the first serve until the scan line has drawn the whole table
	// (1 row per tick; the match screen is the table plus 5 rows of text/border).
	m.match.wait = serveWait + h + 5
	m.playing = true
	m.revealAt = m.frame // sweep the scan line in, like a section
	return m
}

// matchView is the full-screen game: table, then a status line.
func (m model) matchView() string {
	var status string = "↑ ↓ / k j to move · esc to go home"
	if m.match.over {
		var result string = "computer wins"
		if m.match.scoreL > m.match.scoreR {
			result = "you win!"
		}
		var pink lipgloss.Style = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
		status = pink.Render(result) + " · p to play again · esc to go home"
	}
	return lipgloss.JoinVertical(lipgloss.Center, m.match.view(), "", status)
}

// reveal draws the page top to bottom (the intro, and every screen change): rows above the
// scan line are shown, the scan line is a grey bar, rows below are blank.
func (m model) reveal(page string) string {
	var lines []string = strings.Split(page, "\n")
	var row int = m.frame - m.revealAt // ticks since this reveal started = 1 row per tick
	if row >= len(lines) {
		return page // intro done: show everything
	}

	var w int = lipgloss.Width(page)
	var scanStyle lipgloss.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("245")) // grey

	var out []string
	for i, line := range lines {
		if i < row {
			out = append(out, line) // already revealed
		} else if i == row {
			out = append(out, scanStyle.Render(strings.Repeat("━", w))) // the scan line
		} else {
			out = append(out, strings.Repeat(" ", w)) // not yet: blank, keeps the size
		}
	}
	return strings.Join(out, "\n")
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
	// "go run ." serves over SSH. "go run . -local" runs straight in this
	// terminal, which is quicker while working on the UI.
	var local *bool = flag.Bool("local", false, "run in this terminal instead of serving over SSH")
	// Each setting comes from (strongest first): a flag, an env variable, a default.
	// The defaults are for testing on your Mac. On the server, set e.g.
	// HOST=0.0.0.0 SSHPORTFOLIO_PORT=2222 (or pass -host / -port).
	var host *string = flag.String("host", envOr("HOST", "localhost"), "address to listen on (0.0.0.0 = everyone)")
	var port *string = flag.String("port", envOr("SSHPORTFOLIO_PORT", "23234"), "port to listen on")
	var hostKey *string = flag.String("hostkey", envOr("SSHPORTFOLIO_HOSTKEY", ".ssh/id_ed25519"), "path to the server's private host key")
	// Session caps (see limits.go). Tune MAX_SESSIONS to the server's CPU.
	var maxAll *string = flag.String("max-sessions", envOr("MAX_SESSIONS", "25"), "most sessions open at once, from everyone")
	var maxEach *string = flag.String("max-per-ip", envOr("MAX_PER_IP", "3"), "most sessions open at once, from one address")
	flag.Parse()

	var err error
	if *local {
		var p *tea.Program = tea.NewProgram(newModel())
		_, err = p.Run()
	} else {
		var all, each int
		all, err = positiveInt("max-sessions", *maxAll)
		if err == nil {
			each, err = positiveInt("max-per-ip", *maxEach)
		}
		if err == nil {
			// Raw connections get twice the session room, so a visitor whose
			// connection is still closing never blocks their own next visit.
			err = serve(*host, *port, *hostKey, newLimiter(all, each), newLimiter(2*all, 2*each))
		}
	}
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
}

// renderLink draws a link as underlined pink text that is clickable in
// terminals that support hyperlinks (OSC 8). Used by Contact and Projects.
func renderLink(link content.Link) string {
	var style lipgloss.Style = lipgloss.NewStyle().
		Foreground(lipgloss.Color("205")).
		Underline(true).
		Hyperlink(link.URL)
	return style.Render(link.Text)
}

// positiveInt reads a setting that must be a whole number of at least 1,
// so a typo in the server config stops the program instead of letting no one in.
func positiveInt(name string, value string) (int, error) {
	var n int
	var err error
	n, err = strconv.Atoi(value)
	if (err != nil) || (n < 1) {
		return 0, fmt.Errorf("%s must be a whole number of at least 1, got %q", name, value)
	}
	return n, nil
}

// envOr returns the environment variable called name, or fallback if it's unset or empty.
func envOr(name string, fallback string) string {
	var value string = os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}
