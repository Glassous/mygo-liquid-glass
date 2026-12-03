package liquidglass

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/golden"
)

// TestGoldenGlass locks a deterministic backdrop, a blurred and refracted
// rounded rectangle, its highlight, shadow and inner shadow, free of text.
func TestGoldenGlass(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(r, ui.RGB(14, 20, 38), 0)
				p.Fill(ui.Rect{X: -40, Y: 40, W: 260, H: 260}, ui.RGB(255, 120, 40), 130)
				p.Fill(ui.Rect{X: 220, Y: -30, W: 280, H: 240}, ui.RGB(40, 160, 255), 120)
				for i := 0; i < 8; i++ {
					p.Fill(ui.Rect{X: 250, Y: float32(160 + i*14), W: 170, H: 7}, ui.RGB(240, 240, 240), 3)
				}
			})
			ui.Box(c).Absolute().Left(80).Top(60).Size(260, 150).Radius(36).Material(Glass{
				Shape:       Rounded(36),
				Effects:     Effects{Blur: 2, Lens: Lens{Height: 18, Amount: 28, ChromaticAberration: true}, Color: VibrancyColorMatrix()},
				Highlight:   ptr(DefaultHighlight()),
				Shadow:      ptr(Shadow{Radius: 18, OffsetY: 6, Color: ui.RGBA(0, 0, 0, 40), Alpha: 1}),
				InnerShadow: ptr(InnerShadow{Radius: 12, OffsetY: 12, Color: ui.RGBA(0, 0, 0, 26), Alpha: 0.6}),
			})
		})
	}, 420, 280)
	tt.Frame()
	golden.Match(t, tt, "testdata/glass.png", golden.Tolerance{Channel: 4, PerMille: 30})
}
