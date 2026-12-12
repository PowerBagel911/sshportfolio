package main

import (
        "strings"
        "testing"
)

func TestArtIsEmbedded(t *testing.T) {
        if !strings.Contains(bannerArt, "/_  __/") {
                t.Fatal("banner not embedded")
        }
        if len(faceArt) == 0 {
                t.Fatal("face not embedded")
        }
}