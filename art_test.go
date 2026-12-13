package main

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestArtIsEmbedded(t *testing.T) {
	if !strings.Contains(bannerArt, "/_  __/") {
		t.Fatal("banner not embedded")
	}
	if len(faceArt) == 0 {
		t.Fatal("face not embedded")
	}
}

func TestGradientEmpty(t *testing.T) {
	if gradient("", 0, lipgloss.Color("205")) != "" {
		t.Fatal("want empty string back")
	}
}

func TestGradientKeepsShape(t *testing.T) {
	var in string = "abcd\nab\nabcdef"
	var out string = gradient(in, 0, lipgloss.Color("205"), lipgloss.Color("#38BDF8"))

	var inLines []string = strings.Split(in, "\n")
	var outLines []string = strings.Split(out, "\n")

	if len(outLines) != len(inLines) {
		t.Fatalf("lines: want %d, got %d", len(inLines), len(outLines))
	}
	for i := range inLines {
		if lipgloss.Width(outLines[i]) != lipgloss.Width(inLines[i]) {
			t.Fatalf("line %d: width changed", i)
		}
	}
}

// A big offset must not crash, and the loop repeats every 2*width columns,
// so offset 0 and offset 2*width look identical (no jump when it wraps).
func TestGradientOffsetLoops(t *testing.T) {
	var in string = "abcdef" // width 6, so the colour loop is 12 long
	var pink, blue = lipgloss.Color("205"), lipgloss.Color("#38BDF8")

	if gradient(in, 12, pink, blue) != gradient(in, 0, pink, blue) {
		t.Error("offset 12 should look the same as offset 0")
	}
	if gradient(in, 3, pink, blue) == gradient(in, 0, pink, blue) {
		t.Error("offset 3 should shift the colours")
	}
	_ = gradient(in, 1000, pink, blue) // must not panic
}
