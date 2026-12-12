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
	if gradient("", lipgloss.Color("205")) != "" {
		t.Fatal("want empty string back")
	}
}

func TestGradientKeepsShape(t *testing.T) {
	var in string = "abcd\nab\nabcdef"
	var out string = gradient(in, lipgloss.Color("205"), lipgloss.Color("#38BDF8"))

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
