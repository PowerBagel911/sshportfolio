package main

import (
	_ "embed"
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

//go:embed assets/guitarCrop-ascii-art.txt
var faceArt string

//go:embed assets/banner.txt
var bannerArt string

// gradient paints each column of art with a colour fading through stops.
func gradient(art string, stops ...color.Color) string {
	if art == "" {
		return ""
	}

	var lines []string = strings.Split(strings.TrimRight(art, "\n"), "\n")

	var width int = 0
	for _, line := range lines {
		if len([]rune(line)) > width {
			width = len([]rune(line))
		}
	}

	var colors []color.Color = lipgloss.Blend1D(width, stops...)

	var out []string
	for _, line := range lines {
		var b strings.Builder
		for x, ch := range []rune(line) {
			var style lipgloss.Style = lipgloss.NewStyle().Foreground(colors[x]).Bold(true)
			b.WriteString(style.Render(string(ch)))
		}
		out = append(out, b.String())
	}
	return strings.Join(out, "\n")
}
