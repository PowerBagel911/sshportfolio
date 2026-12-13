package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// During the intro the page keeps its size, so the layout never jumps.
func TestRevealKeepsSize(t *testing.T) {
	var page string = "aaa\nbbb\nccc"
	var m model = newModel()
	m.frame = 1

	var got string = m.reveal(page)
	var lines []string = strings.Split(got, "\n")
	if len(lines) != 3 {
		t.Fatalf("want 3 lines, got %d", len(lines))
	}
	if lines[0] != "aaa" {
		t.Errorf("row 0 should be revealed, got %q", lines[0])
	}
	if !strings.Contains(lines[1], "━") {
		t.Errorf("row 1 should be the scan line, got %q", lines[1])
	}
	if lines[2] != "   " {
		t.Errorf("row 2 should be blank, got %q", lines[2])
	}
}

// After the intro, reveal shows the page unchanged.
func TestRevealDone(t *testing.T) {
	var page string = "aaa\nbbb\nccc"
	var m model = newModel()
	m.frame = introFrames

	if m.reveal(page) != page {
		t.Error("after the intro the page should be unchanged")
	}
}

// A reveal started later (e.g. opening a section) counts from revealAt,
// not from the start of the program.
func TestRevealRestarts(t *testing.T) {
	var page string = "aaa\nbbb\nccc"
	var m model = newModel()
	m.frame = 100
	m.revealAt = 100 // a section was just opened

	var lines []string = strings.Split(m.reveal(page), "\n")
	if !strings.Contains(lines[0], "━") {
		t.Errorf("row 0 should be the scan line right after opening, got %q", lines[0])
	}
}

// The demo table must not move until the intro has finished drawing.
func TestDemoWaitsForIntro(t *testing.T) {
	var m model = newModel()
	var before string = m.demo.view()

	for i := 0; i < introFrames-1; i++ {
		var next tea.Model
		next, _ = m.Update(tickMsg{})
		m = next.(model)
	}
	if (m.loaded) || (m.demo.view() != before) {
		t.Error("demo moved (or loaded was set) before the intro finished")
	}

	var next tea.Model
	next, _ = m.Update(tickMsg{})
	m = next.(model)
	if (!m.loaded) {
		t.Error("loaded should be true once the intro is done")
	}
}
