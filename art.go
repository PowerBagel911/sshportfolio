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
// offset shifts which colour each column gets; raise it over time and the
// colours slide across the art (the shimmer).
func gradient(art string, offset int, stops ...color.Color) string {
	if (art == "") {
		return ""
	}

	var lines []string = strings.Split(strings.TrimRight(art, "\n"), "\n")

	var width int = 0
	for _, line := range lines {
		if len([]rune(line)) > width {
			width = len([]rune(line))
		}
	}

	// Make the colour list loop smoothly: pink → purple → blue → purple → pink.
	// It is twice as wide as the art, so at offset 0 the art shows the first
	// half (pink → blue, same as before), and wrapping around has no hard edge.
	var loop []color.Color = append([]color.Color{}, stops...)
	for i := len(stops) - 2; i >= 0; i-- {
		loop = append(loop, stops[i])
	}
	var colors []color.Color = lipgloss.Blend1D(width*2, loop...)

	var out []string
	for _, line := range lines {
		var b strings.Builder
		for x, ch := range []rune(line) {
			var style lipgloss.Style = lipgloss.NewStyle().Foreground(colors[(x+offset) % len(colors)]).Bold(true)
			b.WriteString(style.Render(string(ch)))
		}
		out = append(out, b.String())
	}
	return strings.Join(out, "\n")
}
