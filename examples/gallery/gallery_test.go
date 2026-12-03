package main

import (
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestGalleryRenders(t *testing.T) {
	a := &app{volume: 46, brightness: 0.6, tab: 1}
	tt := ui.NewTester(a.view, 860, 680)
	tt.Advance(16 * time.Millisecond)
	img := tt.Image()
	if img == nil || img.Bounds().Dx() != 860 {
		t.Fatal("the gallery drew nothing")
	}
	if !tt.HasText("Liquid Glass") {
		t.Fatal("the gallery title is missing")
	}
	if path := os.Getenv("LIQUIDGLASS_PREVIEW"); path != "" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}
}
