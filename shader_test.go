package liquidglass

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestShadersCompile(t *testing.T) {
	for name, p := range map[string]*program{
		"live":  &liveProgram,
		"solid": &solidProgram,
	} {
		sh, _ := p.get()
		if sh == nil {
			t.Fatalf("%s: shader did not compile", name)
		}
	}
}

func TestSDRoundRect(t *testing.T) {
	radii := [4]float32{16, 16, 16, 16}
	if d := sdRoundRect(50, 50, 100, 100, radii); d >= 0 {
		t.Fatalf("center distance = %v, want negative", d)
	}
	if d := sdRoundRect(-1, 50, 100, 100, radii); d != 1 {
		t.Fatalf("left of the box = %v, want 1", d)
	}
	if d := sdRoundRect(50, -1, 100, 100, radii); d != 1 {
		t.Fatalf("above the box = %v, want 1", d)
	}
	if d := sdRoundRect(0, 0, 100, 100, radii); d <= 0 || d >= 16 {
		t.Fatalf("corner distance = %v, want between 0 and 16", d)
	}
	arc := float32(16 - 16/math.Sqrt2)
	if d := sdRoundRect(arc, arc, 100, 100, radii); math.Abs(float64(d)) > 0.001 {
		t.Fatalf("arc distance = %v, want 0", d)
	}
}

func TestColorMatrixIdentity(t *testing.T) {
	m := IdentityColorMatrix()
	if m.isZero() {
		t.Fatal("identity reported as zero")
	}
	if m.Then(IdentityColorMatrix()) != m {
		t.Fatal("identity composed changed the matrix")
	}
}

func TestColorMatrixSaturation(t *testing.T) {
	m := SaturationColorMatrix(0)
	// Luminance of pure red is 0.213 in every channel.
	if got := m[0]*1 + m[1]*0 + m[2]*0; math.Abs(float64(got-0.213)) > 1e-5 {
		t.Fatalf("grayscale red = %v, want 0.213", got)
	}
}

func TestColorMatrixOpacity(t *testing.T) {
	m := OpacityColorMatrix(0.5)
	if m[18] != 0.5 {
		t.Fatalf("alpha scale = %v, want 0.5", m[18])
	}
}

func TestColorMatrixCompose(t *testing.T) {
	// Grayscale first, then half alpha: the alpha row scales, and the
	// luminance coefficients of the first matrix survive.
	m := SaturationColorMatrix(0).Then(OpacityColorMatrix(0.5))
	if m[18] != 0.5 {
		t.Fatalf("alpha scale = %v, want 0.5", m[18])
	}
	if math.Abs(float64(m[0]-0.213)) > 1e-5 || math.Abs(float64(m[1]-0.715)) > 1e-5 {
		t.Fatalf("composed red row = %v, %v, want 0.213, 0.715", m[0], m[1])
	}
	c := ColorControls(0.1, 1, 1)
	if math.Abs(float64(c[4]-0.1)) > 1e-5 {
		t.Fatalf("brightness offset = %v, want 0.1", c[4])
	}
}

func TestShapeResolve(t *testing.T) {
	if r := CapsuleShape().resolved(100, 40, [4]float32{}); r != [4]float32{20, 20, 20, 20} {
		t.Fatalf("capsule radii = %v", r)
	}
	if r := Rounded(8).resolved(100, 40, [4]float32{}); r != [4]float32{8, 8, 8, 8} {
		t.Fatalf("rounded radii = %v", r)
	}
	if r := (Shape{}).resolved(100, 40, [4]float32{4, 5, 6, 7}); r != [4]float32{4, 5, 6, 7} {
		t.Fatalf("fallback radii = %v", r)
	}
	if r := Rounded(100).resolved(100, 40, [4]float32{}); r[0] != 20 {
		t.Fatalf("clamped radius = %v, want 20", r[0])
	}
}

func TestGlassDraws(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Background(ui.RGB(30, 90, 200)).Padding(20).Children(func() {
			ui.Box(c).Size(200, 80).Radius(24).Material(Glass{
				Shape:     CapsuleShape(),
				Effects:   DefaultEffects(),
				Highlight: ptr(DefaultHighlight()),
			})
		})
	}, 240, 120)
	tt.Frame()
	img := tt.Image()
	r, g, b, _ := img.At(120, 60).RGBA()
	if r == 0 && g == 0 && b == 0 {
		t.Fatal("glass painted nothing")
	}
}

func ptr[T any](v T) *T { return &v }
