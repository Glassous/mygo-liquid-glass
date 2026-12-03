//go:build screenshots

package main

import (
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestWriteScreenshots renders the demo headlessly for the landing page.
// Run it with: go test -tags screenshots -run TestWriteScreenshots .
func TestWriteScreenshots(t *testing.T) {
	cases := []struct {
		name  string
		w, h  int
		lang  int
		dark  bool
		scene int
	}{
		{"showcase-dark", 1400, 900, langEnglish, true, 0},
		{"showcase-light", 1400, 900, langEnglish, false, 3},
		{"showcase-zh", 1400, 900, langSimplifiedChinese, true, 2},
		{"showcase-mobile", 420, 900, langSimplifiedChinese, true, 3},
	}
	previewDir := filepath.Join("..", "..", ".screenshots", "showcase")
	assetDir := filepath.Join("..", "..", "site", "src", "assets", "showcase")
	for _, dir := range []string{previewDir, assetDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			a := newApp()
			a.lang = tc.lang
			a.dark = tc.dark
			a.scene = tc.scene
			tt := ui.NewTester(a.view, tc.w, tc.h)
			tt.SetLocale(a.langTag())
			tt.Frame()
			img := tt.Image()

			preview, err := os.Create(filepath.Join(previewDir, tc.name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(preview, img); err != nil {
				preview.Close()
				t.Fatal(err)
			}
			if err := preview.Close(); err != nil {
				t.Fatal(err)
			}

			asset, err := os.Create(filepath.Join(assetDir, tc.name+".jpg"))
			if err != nil {
				t.Fatal(err)
			}
			if err := jpeg.Encode(asset, img, &jpeg.Options{Quality: 90}); err != nil {
				asset.Close()
				t.Fatal(err)
			}
			if err := asset.Close(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
