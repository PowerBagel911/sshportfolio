package main

import (
	"strings"
	"testing"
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
