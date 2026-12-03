// Command gallery shows the liquid glass materials and controls over a
// moving, colorful background, so the blur, refraction, dispersion,
// highlight and shadows are visible.
package main

import (
	"log"
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	liquidglass "github.com/Glassous/mygo-liquid-glass"
)

type app struct {
	notifications bool
	volume        float64
	brightness    float64
	tab           int
	start         time.Time
	reduceMotion  bool
}

func (a *app) view(c *ui.Context) {
	a.reduceMotion = c.Preferences().ReduceMotion
	ui.Column(c).
		Fill().
		Padding(36).
		Gap(20).
		Draw(a.background).
		Children(func() {
			ui.Text(c, "Liquid Glass").FontSize(32).Bold().TextColor(ui.RGB(255, 255, 255))
			ui.Text(c, "A native MyGo backdrop, blur, lens and highlight pipeline.").
				FontSize(15).
				TextColor(ui.RGBA(255, 255, 255, 0.72))

			ui.Row(c).Gap(12).Children(func() {
				liquidglass.Button(c, "Cancel")
				liquidglass.Button(c, "Open", liquidglass.ButtonOptions{
					Tint:      ui.RGBA(0, 122, 255, 0.5),
					TextColor: ui.RGB(255, 255, 255),
				})
			})

			ui.Row(c).Gap(20).Children(func() {
				card(c, 320, 132, "Backdrop", "The window behind the surface, blurred and bent by the rim.")
				card(c, 320, 132, "Composited", "Vibrancy, tint and a hairline highlight over the lens.")
			})

			ui.Row(c).Gap(28).AlignItems(ui.End).Children(func() {
				ui.Column(c).Gap(8).Children(func() {
					label(c, "Notifications")
					liquidglass.Toggle(c, &a.notifications, liquidglass.ToggleOptions{Label: "Notifications"})
				})
				ui.Column(c).Gap(8).Children(func() {
					label(c, "Volume")
					liquidglass.Slider(c, &a.volume, liquidglass.SliderOptions{
						Label: "Volume", Min: 0, Max: 100, Step: 1, Width: 220,
					})
				})
				ui.Column(c).Gap(8).Children(func() {
					label(c, "Brightness")
					liquidglass.Slider(c, &a.brightness, liquidglass.SliderOptions{
						Label: "Brightness", Min: 0, Max: 1, Width: 220,
					})
				})
			})

			ui.Box(c).Grow(1)

			liquidglass.BottomTabs(c, &a.tab, []string{"Home", "Search", "Library", "Profile"},
				liquidglass.BottomTabsOptions{Label: "Sections"})
		})
}

func label(c *ui.Context, s string) ui.Element {
	return ui.Text(c, s).FontSize(12).Bold().TextColor(ui.RGBA(255, 255, 255, 0.66))
}

func card(c *ui.Context, w, h float32, title, body string) ui.Element {
	el := ui.Column(c).
		Width(w).
		Height(h).
		Radius(28).
		Padding(20).
		Gap(6).
		Material(liquidglass.Glass{
			Shape:     liquidglass.Rounded(28),
			Effects:   liquidglass.Effects{Blur: 3, Lens: liquidglass.Lens{Height: 16, Amount: 26, ChromaticAberration: true}, Color: liquidglass.VibrancyColorMatrix()},
			Highlight: ptr(liquidglass.DefaultHighlight()),
			Shadow:    ptr(liquidglass.DefaultShadow()),
			InnerShadow: ptr(liquidglass.InnerShadow{
				Radius: 10, OffsetY: 10, Color: ui.RGBA(0, 0, 0, 26), Alpha: 0.6,
			}),
			Surface: ui.RGBA(12, 16, 28, 0.22),
		})
	el.Children(func() {
		ui.Text(c, title).FontSize(18).Bold().TextColor(ui.RGB(255, 255, 255))
		ui.Text(c, body).FontSize(13).TextColor(ui.RGBA(255, 255, 255, 0.7))
	})
	return el
}

// background paints the moving scene the glass samples: a dark ground and
// three large soft color fields.
func (a *app) background(p *ui.Painter, r ui.Rect) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	p.Fill(r, ui.RGB(10, 14, 26), 0)
	if a.start.IsZero() {
		a.start = p.Now()
	}
	t := float32(0)
	if !a.reduceMotion {
		t = float32(p.Now().Sub(a.start).Seconds())
		if t < 0 {
			t = 0
		}
	}
	blob := func(cx, cy, radius float32, c ui.Color) {
		rect := ui.Rect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2}
		p.FillRadialGradient(rect, ui.RadialGradient{
			Stops: []ui.GradientStop{
				{Color: c, At: 0},
				{Color: c.Alpha(0.55), At: 0.55},
				{Color: c.Alpha(0), At: 1},
			},
			Radius: radius,
		}, 0)
	}
	blob(r.W*0.24+float32(math.Cos(float64(t)*0.33))*r.W*0.08,
		r.H*0.30+float32(math.Sin(float64(t)*0.27))*r.H*0.10,
		min(r.W, r.H)*0.62, ui.RGB(255, 118, 46))
	blob(r.W*0.72+float32(math.Cos(float64(t)*0.24+2.1))*r.W*0.09,
		r.H*0.24+float32(math.Sin(float64(t)*0.31+0.6))*r.H*0.08,
		min(r.W, r.H)*0.58, ui.RGB(46, 148, 255))
	blob(r.W*0.48+float32(math.Cos(float64(t)*0.21+4.2))*r.W*0.10,
		r.H*0.78+float32(math.Sin(float64(t)*0.25+1.7))*r.H*0.07,
		min(r.W, r.H)*0.55, ui.RGB(255, 54, 150))

	// A band of stripes behind the cards makes the refraction visible.
	x0 := r.X + r.W*0.60
	y0 := r.Y + r.H*0.42
	p.Clip(ui.Rect{X: x0, Y: y0, W: r.W * 0.38, H: r.H * 0.26}, 24, func() {
		for i := 0; i < 12; i++ {
			p.Fill(ui.Rect{
				X: x0,
				Y: y0 + float32(i)*14,
				W: r.W * 0.38,
				H: 7,
			}, ui.RGBA(255, 255, 255, 0.85), 3)
		}
	})
	if !a.reduceMotion {
		p.AnimationFrame()
	}
}

func main() {
	a := &app{volume: 46, brightness: 0.6, tab: 1}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Liquid Glass",
			Width:   860,
			Height:  680,
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func ptr[T any](v T) *T { return &v }
